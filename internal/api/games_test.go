package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/kleinspeedy/christmas-bingo/internal/db"
	"github.com/kleinspeedy/christmas-bingo/internal/models"
	"github.com/kleinspeedy/christmas-bingo/internal/repository"
	"github.com/kleinspeedy/christmas-bingo/internal/service"
)

type gameTestApp struct {
	handler     http.Handler
	database    *sql.DB
	hostToken   string
	playerToken string
}

func TestGameEndpointsRequireAuthentication(t *testing.T) {
	app := newGameTestApp(t)
	response := requestJSON(t, app.handler, http.MethodGet, "/api/games", "", "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestGameEndpointsValidateRequestBeforeService(t *testing.T) {
	app := newGameTestApp(t)
	requests := []struct {
		path string
		body string
	}{
		{"/api/games", `{"title":"   ","starts_at":"2027-12-24T18:00:00Z","ends_at":"2027-12-26T23:00:00Z"}`},
		{"/api/games", `{"title":"Game","starts_at":"invalid","ends_at":"2027-12-26T23:00:00Z"}`},
		{"/api/games/join", `{"invite_code":" abc "}`},
		{"/api/games/1/prompts", `{"lines":"   \n  "}`},
	}
	for _, request := range requests {
		response := requestJSON(t, app.handler, http.MethodPost, request.path, "", request.body)
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s status = %d, want %d; body = %s", request.path, response.Code, http.StatusBadRequest, response.Body.String())
		}
	}
}

func TestGameCreationAndJoining(t *testing.T) {
	app := newGameTestApp(t)
	game := createTestGame(t, app)
	if len(game.InviteCode) != 6 || strings.ToUpper(game.InviteCode) != game.InviteCode || game.PlayerCount != 1 {
		t.Fatalf("created game has unexpected invite code or player count: %+v", game)
	}
	response := requestJSON(t, app.handler, http.MethodPost, "/api/games/join", app.playerToken,
		`{"invite_code":"`+strings.ToLower(game.InviteCode)+`"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("join game status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestPromptLimitPermissionsAndVoting(t *testing.T) {
	app := newGameTestApp(t)
	game := createTestGame(t, app)
	joinTestGame(t, app, game.InviteCode)
	addTestPrompts(t, app, game.ID, 30)

	response := requestJSON(t, app.handler, http.MethodPost, fmt.Sprintf("/api/games/%d/prompts", game.ID), app.playerToken, `{"lines":"Not erlaubt"}`)
	if response.Code != http.StatusForbidden {
		t.Fatalf("non-host prompt creation status = %d, want %d", response.Code, http.StatusForbidden)
	}
	voteForFirstThreePrompts(t, app, game.ID)

	response = requestJSON(t, app.handler, http.MethodPost, fmt.Sprintf("/api/games/%d/prompts/4/vote", game.ID), app.playerToken, `{}`)
	if response.Code != http.StatusConflict {
		t.Fatalf("fourth vote status = %d, want %d", response.Code, http.StatusConflict)
	}
	toggleTestVote(t, app, game.ID, 1)
	toggleTestVote(t, app, game.ID, 4)
}

func TestGameDetailsAndPromptDeletion(t *testing.T) {
	app := newGameTestApp(t)
	game := createTestGame(t, app)
	joinTestGame(t, app, game.InviteCode)
	addTestPrompts(t, app, game.ID, 2)

	response := requestJSON(t, app.handler, http.MethodGet, fmt.Sprintf("/api/games/%d", game.ID), app.playerToken, "")
	if response.Code != http.StatusOK {
		t.Fatalf("get game details status = %d, body = %s", response.Code, response.Body.String())
	}
	var details models.GameDetails
	if err := json.Unmarshal(response.Body.Bytes(), &details); err != nil {
		t.Fatal(err)
	}

	if details.UserVotes != 0 || len(details.Players) != 2 || len(details.Prompts) != 2 {
		t.Fatalf("unexpected game details counts: votes=%d players=%d prompts=%d", details.UserVotes, len(details.Players), len(details.Prompts))
	}

	response = requestJSON(t, app.handler, http.MethodDelete, fmt.Sprintf("/api/games/%d/prompts/1", game.ID), app.hostToken, "")
	if response.Code != http.StatusNoContent && response.Code != http.StatusOK {
		t.Fatalf("delete prompt status = %d, body = %s", response.Code, response.Body.String())
	}
	if response.Code != http.StatusNoContent && !json.Valid(bytes.TrimSpace(response.Body.Bytes())) {
		t.Fatalf("delete prompt response is not valid JSON: %s", response.Body.String())
	}
}

func TestPlayStateGeneratesBoardsAndTogglesOnlyOwnedCards(t *testing.T) {
	app := newGameTestApp(t)
	game := createTestGame(t, app)
	joinTestGame(t, app, game.InviteCode)
	addTestPrompts(t, app, game.ID, 25)
	toggleTestVote(t, app, game.ID, 1)

	startsAt := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	endsAt := time.Now().Add(time.Minute).UTC().Format(time.RFC3339)
	if _, err := app.database.Exec("UPDATE games SET starts_at = ?, ends_at = ? WHERE id = ?", startsAt, endsAt, game.ID); err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("/api/games/%d/play", game.ID)
	response := requestJSON(t, app.handler, http.MethodGet, path, app.playerToken, "")
	if response.Code != http.StatusOK {
		t.Fatalf("get play state status = %d, body = %s", response.Code, response.Body.String())
	}
	var state models.PlayState
	if err := json.Unmarshal(response.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if state.Status != "active" || len(state.Boards) != 2 || len(state.Leaderboard) != 2 {
		t.Fatalf("unexpected play state: status=%q boards=%d leaderboard=%d", state.Status, len(state.Boards), len(state.Leaderboard))
	}

	var playerBoard, otherBoard *models.PlayerBoard
	for i := range state.Boards {
		board := &state.Boards[i]
		if len(board.Cards) != 25 {
			t.Fatalf("player %q has %d cards, want 25", board.Username, len(board.Cards))
		}
		if board.Username == "player" {
			playerBoard = board
		} else {
			otherBoard = board
		}
	}
	if playerBoard == nil || otherBoard == nil {
		t.Fatalf("expected boards for both players: %+v", state.Boards)
	}

	var votedCard models.PlayerCard
	for _, card := range playerBoard.Cards {
		if card.VoteCount == 1 {
			votedCard = card
			break
		}
	}
	if votedCard.ID == 0 {
		t.Fatal("player board has no card for the voted prompt")
	}

	togglePath := fmt.Sprintf("/api/games/%d/cards/%d/toggle", game.ID, votedCard.ID)
	response = requestJSON(t, app.handler, http.MethodPost, togglePath, app.playerToken, `{}`)
	if response.Code != http.StatusOK {
		t.Fatalf("toggle own card status = %d, body = %s", response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	for _, board := range state.Boards {
		if board.Username == "player" && (board.Score != 125 || !board.Cards[votedCard.Position].Checked || board.Cards[votedCard.Position].CheckedAt == "") {
			t.Fatalf("player board score/state = %d/%v/%q, want 125/checked/timestamp", board.Score, board.Cards[votedCard.Position].Checked, board.Cards[votedCard.Position].CheckedAt)
		}
	}

	response = requestJSON(t, app.handler, http.MethodPost, togglePath, app.playerToken, `{}`)
	if response.Code != http.StatusOK {
		t.Fatalf("toggle own card off status = %d, body = %s", response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	for _, board := range state.Boards {
		if board.Username == "player" && (board.Score != 0 || board.Cards[votedCard.Position].Checked || board.Cards[votedCard.Position].CheckedAt != "") {
			t.Fatalf("player board after untoggle = score %d, card %+v; want zero and unchecked", board.Score, board.Cards[votedCard.Position])
		}
	}

	foreignCardPath := fmt.Sprintf("/api/games/%d/cards/%d/toggle", game.ID, otherBoard.Cards[0].ID)
	response = requestJSON(t, app.handler, http.MethodPost, foreignCardPath, app.playerToken, `{}`)
	if response.Code != http.StatusNotFound {
		t.Fatalf("toggle other player's card status = %d, want %d", response.Code, http.StatusNotFound)
	}

	response = requestJSON(t, app.handler, http.MethodPost, fmt.Sprintf("/api/games/%d/prompts", game.ID), app.hostToken, `{"lines":"Zu spät"}`)
	if response.Code != http.StatusForbidden {
		t.Fatalf("add prompt after game start status = %d, want %d", response.Code, http.StatusForbidden)
	}
	response = requestJSON(t, app.handler, http.MethodDelete, fmt.Sprintf("/api/games/%d/prompts/1", game.ID), app.hostToken, "")
	if response.Code != http.StatusForbidden {
		t.Fatalf("delete prompt after game start status = %d, want %d", response.Code, http.StatusForbidden)
	}
	response = requestJSON(t, app.handler, http.MethodPost, fmt.Sprintf("/api/games/%d/prompts/1/vote", game.ID), app.playerToken, `{}`)
	if response.Code != http.StatusForbidden {
		t.Fatalf("toggle vote after game start status = %d, want %d", response.Code, http.StatusForbidden)
	}
	response = requestJSON(t, app.handler, http.MethodPost, "/api/games/join", app.playerToken, `{"invite_code":"`+game.InviteCode+`"}`)
	if response.Code != http.StatusNotFound {
		t.Fatalf("join game after start status = %d, want %d", response.Code, http.StatusNotFound)
	}

	finishedAt := time.Now().Add(-time.Second).UTC().Format(time.RFC3339)
	if _, err := app.database.Exec("UPDATE games SET ends_at = ? WHERE id = ?", finishedAt, game.ID); err != nil {
		t.Fatal(err)
	}
	response = requestJSON(t, app.handler, http.MethodGet, path, app.playerToken, "")
	if err := json.Unmarshal(response.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if state.Status != "finished" {
		t.Fatalf("play state status = %q, want finished", state.Status)
	}
	response = requestJSON(t, app.handler, http.MethodPost, togglePath, app.playerToken, `{}`)
	if response.Code != http.StatusForbidden {
		t.Fatalf("toggle after game end status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

func newGameTestApp(t *testing.T) *gameTestApp {
	t.Helper()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	users := repository.NewUserRepository(database)
	sessions := service.NewSessionStore()
	auth := service.NewAuthService(users, sessions)
	_, hostToken, err := auth.Register(t.Context(), "host", "test-password")
	if err != nil {
		t.Fatal(err)
	}

	_, playerToken, err := auth.Register(t.Context(), "player", "test-password")
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("Test API", "1.0.0"))
	games := service.NewGameService(
		repository.NewGameRepository(database),
		repository.NewPromptRepository(database),
		sessions,
	)
	RegisterGameRoutes(api, games)
	return &gameTestApp{handler: mux, database: database, hostToken: hostToken, playerToken: playerToken}
}

func createTestGame(t *testing.T, app *gameTestApp) models.GameSummary {
	t.Helper()
	body := `{"title":"Weihnachtsabend","starts_at":"2027-12-24T18:00:00Z","ends_at":"2027-12-26T23:00:00Z"}`
	response := requestJSON(t, app.handler, http.MethodPost, "/api/games", app.hostToken, body)
	if response.Code != http.StatusCreated {
		t.Fatalf("create game status = %d, body = %s", response.Code, response.Body.String())
	}
	var game models.GameSummary
	if err := json.Unmarshal(response.Body.Bytes(), &game); err != nil {
		t.Fatal(err)
	}

	return game
}

func joinTestGame(t *testing.T, app *gameTestApp, inviteCode string) {
	t.Helper()
	body := `{"invite_code":"` + inviteCode + `"}`
	response := requestJSON(t, app.handler, http.MethodPost, "/api/games/join", app.playerToken, body)
	if response.Code != http.StatusOK {
		t.Fatalf("join game status = %d, body = %s", response.Code, response.Body.String())
	}
}

func addTestPrompts(t *testing.T, app *gameTestApp, gameID int64, count int) {
	t.Helper()
	lines := make([]string, count)
	for i := range lines {
		lines[i] = fmt.Sprintf("Aussage %d", i+1)
	}
	path := fmt.Sprintf("/api/games/%d/prompts", gameID)
	response := requestJSON(t, app.handler, http.MethodPost, path, app.hostToken, `{"lines":"`+strings.Join(lines, `\n`)+`"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("add prompts status = %d, body = %s", response.Code, response.Body.String())
	}
	var result struct {
		Added int `json:"added"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	want := count
	if want > 25 {
		want = 25
	}
	if result.Added != want || result.Total != want {
		t.Fatalf("added prompts = %+v, want %d prompts", result, want)
	}
}

func voteForFirstThreePrompts(t *testing.T, app *gameTestApp, gameID int64) {
	t.Helper()
	for promptID := 1; promptID <= 3; promptID++ {
		toggleTestVote(t, app, gameID, int64(promptID))
	}
}

func toggleTestVote(t *testing.T, app *gameTestApp, gameID, promptID int64) {
	t.Helper()
	path := fmt.Sprintf("/api/games/%d/prompts/%d/vote", gameID, promptID)
	response := requestJSON(t, app.handler, http.MethodPost, path, app.playerToken, `{}`)
	if response.Code != http.StatusOK {
		t.Fatalf("toggle vote status = %d, body = %s", response.Code, response.Body.String())
	}
}

func requestJSON(t *testing.T, handler http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var requestBody *bytes.Reader
	if body == "" {
		requestBody = bytes.NewReader(nil)
	} else {
		requestBody = bytes.NewReader([]byte(body))
	}
	request := httptest.NewRequest(method, path, requestBody)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
