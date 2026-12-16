package service

import (
	"testing"
	"time"

	"github.com/kleinspeedy/christmas-bingo/internal/models"
)

func TestStatusAt(t *testing.T) {
	startsAt := time.Date(2027, time.December, 24, 18, 0, 0, 0, time.UTC)
	endsAt := startsAt.Add(2 * time.Hour)
	tests := []struct {
		name string
		now  time.Time
		want string
	}{
		{name: "planning before start", now: startsAt.Add(-time.Nanosecond), want: "planning"},
		{name: "active at start", now: startsAt, want: "active"},
		{name: "active before end", now: endsAt.Add(-time.Nanosecond), want: "active"},
		{name: "finished at end", now: endsAt, want: "finished"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := statusAt(startsAt, endsAt, test.now); got != test.want {
				t.Fatalf("statusAt() = %q, want %q", got, test.want)
			}
		})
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
