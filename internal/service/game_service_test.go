package service

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/kleinspeedy/christmas-bingo/internal/db"
	"github.com/kleinspeedy/christmas-bingo/internal/models"
	"github.com/kleinspeedy/christmas-bingo/internal/repository"
)

func TestStatusAt(t *testing.T) {
	startsAt := time.Date(2027, time.December, 24, 18, 0, 0, 0, time.UTC)
	endsAt := startsAt.Add(2 * time.Hour)
	tests := []struct {
		name    string
		now     time.Time
		want    string
		prompts int
	}{
		{name: "planning before start", now: startsAt.Add(-time.Nanosecond), want: "planning", prompts: 0},
		{name: "active at start", now: startsAt, want: "active", prompts: maxPrompts},
		{name: "active before end", now: endsAt.Add(-time.Nanosecond), want: "active", prompts: maxPrompts},
		{name: "finished at end", now: endsAt, want: "finished", prompts: maxPrompts},
		{name: "incomplete at start", now: startsAt, want: "incomplete", prompts: maxPrompts - 1},
		{name: "incomplete after end", now: endsAt, want: "incomplete", prompts: maxPrompts - 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := statusAt(startsAt, endsAt, test.now, test.prompts); got != models.GameStatus(test.want) {
				t.Fatalf("statusAt() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestIncompleteGameDoesNotGenerateBoards(t *testing.T) {
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	sessions := NewSessionStore()
	auth := NewAuthService(repository.NewUserRepository(database), sessions)
	_, token, err := auth.Register(t.Context(), "host", "test-password")
	if err != nil {
		t.Fatal(err)
	}
	games := NewGameService(
		repository.NewGameRepository(database),
		repository.NewPromptRepository(database),
		sessions,
	)
	startsAt := time.Now().Add(time.Hour)
	endsAt := startsAt.Add(time.Hour)
	game, err := games.Create(t.Context(), token, "Testspiel", startsAt, endsAt)
	if err != nil {
		t.Fatal(err)
	}

	lines := make([]string, maxPrompts-1)
	for i := range lines {
		lines[i] = fmt.Sprintf("Aussage %d", i+1)
	}
	if _, _, err := games.AddPrompts(t.Context(), token, game.ID, lines); err != nil {
		t.Fatal(err)
	}

	pastStart := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	futureEnd := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	if _, err := database.ExecContext(t.Context(),
		"UPDATE games SET starts_at = ?, ends_at = ? WHERE id = ?", pastStart, futureEnd, game.ID); err != nil {
		t.Fatal(err)
	}

	if err := games.EnsureBoardsGenerated(t.Context(), game.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := games.ToggleCard(t.Context(), token, game.ID, 1); err == nil {
		t.Fatal("ToggleCard() succeeded for an incomplete game")
	} else {
		var serviceErr *ServiceError
		if !errors.As(err, &serviceErr) || serviceErr.Code != ErrorForbidden {
			t.Fatalf("ToggleCard() error = %v, want forbidden", err)
		}
	}

	state, err := games.GetPlayState(t.Context(), token, game.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state.Status != models.GameStatusIncomplete || len(state.Boards) != 0 || len(state.Leaderboard) != 0 {
		t.Fatalf("unexpected incomplete play state: status=%q boards=%d leaderboard=%d",
			state.Status, len(state.Boards), len(state.Leaderboard))
	}

	details, err := games.Details(t.Context(), token, game.ID)
	if err != nil {
		t.Fatal(err)
	}
	if details.Game.Status != models.GameStatusIncomplete || len(details.Prompts) != maxPrompts-1 {
		t.Fatalf("unexpected incomplete game details: status=%q prompts=%d",
			details.Game.Status, len(details.Prompts))
	}

	listedGames, err := games.List(t.Context(), token)
	if err != nil {
		t.Fatal(err)
	}
	if len(listedGames) != 1 || listedGames[0].Status != models.GameStatusIncomplete {
		t.Fatalf("unexpected incomplete game list: %+v", listedGames)
	}

	var boardCount int
	if err := database.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM player_cards WHERE game_id = ?", game.ID).Scan(&boardCount); err != nil {
		t.Fatal(err)
	}
	if boardCount != 0 {
		t.Fatalf("generated %d player cards for an incomplete game, want 0", boardCount)
	}
}

func TestBingoCount(t *testing.T) {
	tests := []struct {
		name      string
		positions []int
		want      int
	}{
		{name: "row", positions: []int{0, 1, 2, 3, 4}, want: 1},
		{name: "column", positions: []int{2, 7, 12, 17, 22}, want: 1},
		{name: "diagonal", positions: []int{0, 6, 12, 18, 24}, want: 1},
		{name: "reverse diagonal", positions: []int{4, 8, 12, 16, 20}, want: 1},
		{name: "no bingo", positions: []int{0, 1, 2, 3}, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cards := make([]models.PlayerCard, 0, len(test.positions))
			for _, position := range test.positions {
				cards = append(cards, models.PlayerCard{Position: position, Checked: true})
			}
			if got := bingoCount(cards); got != test.want {
				t.Fatalf("bingoCount() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestBoardScore(t *testing.T) {
	cards := []models.PlayerCard{
		{Checked: true, VoteCount: 2},
		{Checked: true, VoteCount: 0},
		{Checked: false, VoteCount: 10},
	}

	if got, want := boardScore(cards, 1), 500; got != want {
		t.Fatalf("boardScore() = %d, want %d", got, want)
	}
}
