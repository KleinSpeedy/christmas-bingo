package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/kleinspeedy/christmas-bingo/internal/models"
	"github.com/kleinspeedy/christmas-bingo/internal/service"
)

type authenticatedInput struct {
	Cookie string `header:"Cookie"`
}

type gamePathInput struct {
	ID     int64  `path:"id"`
	Cookie string `header:"Cookie"`
}

type promptPathInput struct {
	ID       int64  `path:"id"`
	PromptID int64  `path:"prompt_id"`
	Cookie   string `header:"Cookie"`
}

type cardPathInput struct {
	ID     int64  `path:"id"`
	CardID int64  `path:"card_id"`
	Cookie string `header:"Cookie"`
}

type gameListOutput struct {
	Body struct {
		Games []models.GameSummary `json:"games"`
	}
}

type createGameInput struct {
	Body struct {
		Title    string `json:"title" doc:"Game title"`
		StartsAt string `json:"starts_at" doc:"Start time in RFC3339 format"`
		EndsAt   string `json:"ends_at" doc:"End time in RFC3339 format"`
	}
	Cookie string `header:"Cookie"`
}

type gameOutput struct {
	Body models.GameSummary
}

type joinGameInput struct {
	Body struct {
		InviteCode string `json:"invite_code" doc:"Six-character invite code"`
	}
	Cookie string `header:"Cookie"`
}

type joinGameOutput struct {
	Body struct {
		GameID int64 `json:"game_id"`
	}
}

type gameDetailsOutput struct {
	Body models.GameDetails
}

type playStateOutput struct {
	Body models.PlayState
}

type addPromptsInput struct {
	ID   int64 `path:"id"`
	Body struct {
		Lines string `json:"lines" doc:"One prompt per line"`
	}
	Cookie string `header:"Cookie"`
}

type promptsOutput struct {
	Body struct {
		Added int `json:"added"`
		Total int `json:"total"`
	}
}

type voteOutput struct {
	Body struct {
		Voted bool `json:"voted"`
	}
}

type gameHandler struct {
	service *service.GameService
}

// RegisterGameRoutes registers game endpoints.
func RegisterGameRoutes(api huma.API, games *service.GameService) {
	handler := &gameHandler{service: games}
	huma.Register(api, huma.Operation{
		OperationID: "listGames", Method: http.MethodGet, Path: "/api/games",
		Summary: "List games for the current player", Tags: []string{"Games"},
		Errors: []int{http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.list)

	huma.Register(api, huma.Operation{
		OperationID: "createGame", Method: http.MethodPost, Path: "/api/games",
		Summary: "Create a game", Tags: []string{"Games"}, DefaultStatus: http.StatusCreated,
		Errors: []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.create)

	huma.Register(api, huma.Operation{
		OperationID: "joinGame", Method: http.MethodPost, Path: "/api/games/join",
		Summary: "Join a planned game", Tags: []string{"Games"}, DefaultStatus: http.StatusOK,
		Errors: []int{http.StatusBadRequest, http.StatusNotFound, http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.join)

	huma.Register(api, huma.Operation{
		OperationID: "getGame", Method: http.MethodGet, Path: "/api/games/{id}",
		Summary: "Get game details", Tags: []string{"Games"},
		Errors: []int{http.StatusNotFound, http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.details)

	huma.Register(api, huma.Operation{
		OperationID: "addGamePrompts", Method: http.MethodPost, Path: "/api/games/{id}/prompts",
		Summary: "Add prompts to a planned game", Tags: []string{"Games"}, DefaultStatus: http.StatusCreated,
		Errors: []int{http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound, http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.addPrompts)

	huma.Register(api, huma.Operation{
		OperationID: "deleteGamePrompt", Method: http.MethodDelete, Path: "/api/games/{id}/prompts/{prompt_id}",
		Summary: "Delete a prompt from a planned game", Tags: []string{"Games"},
		Errors: []int{http.StatusForbidden, http.StatusNotFound, http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.deletePrompt)

	huma.Register(api, huma.Operation{
		OperationID: "toggleGamePromptVote", Method: http.MethodPost, Path: "/api/games/{id}/prompts/{prompt_id}/vote",
		Summary: "Toggle a vote for a prompt", Tags: []string{"Games"},
		Errors: []int{http.StatusConflict, http.StatusForbidden, http.StatusNotFound, http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.toggleVote)

	huma.Register(api, huma.Operation{
		OperationID: "getGamePlayState", Method: http.MethodGet, Path: "/api/games/{id}/play",
		Summary: "Get game boards and leaderboard", Tags: []string{"Games"},
		Errors: []int{http.StatusNotFound, http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.playState)

	huma.Register(api, huma.Operation{
		OperationID: "toggleGameCard", Method: http.MethodPost, Path: "/api/games/{id}/cards/{card_id}/toggle",
		Summary: "Toggle a card on the current player's board", Tags: []string{"Games"},
		Errors: []int{http.StatusForbidden, http.StatusNotFound, http.StatusUnauthorized, http.StatusInternalServerError},
	}, handler.toggleCard)
}

func (h *gameHandler) list(ctx context.Context, input *authenticatedInput) (*gameListOutput, error) {
	games, err := h.service.List(ctx, sessionToken(input.Cookie))
	if err != nil {
		return nil, mapServiceError(err)
	}

	output := &gameListOutput{}
	output.Body.Games = games
	return output, nil
}

func (h *gameHandler) create(ctx context.Context, input *createGameInput) (*gameOutput, error) {
	title := strings.TrimSpace(input.Body.Title)
	if title == "" || len(title) > 120 {
		return nil, huma.NewError(http.StatusBadRequest, "Provide a title and a valid time range")
	}
	startsAt, err := time.Parse(time.RFC3339, input.Body.StartsAt)
	if err != nil {
		return nil, huma.NewError(http.StatusBadRequest, "Provide a title and a valid time range")
	}
	endsAt, err := time.Parse(time.RFC3339, input.Body.EndsAt)
	if err != nil {
		return nil, huma.NewError(http.StatusBadRequest, "Provide a title and a valid time range")
	}

	game, err := h.service.Create(ctx, sessionToken(input.Cookie), title, startsAt, endsAt)
	if err != nil {
		return nil, mapServiceError(err)
	}

	return &gameOutput{Body: game}, nil
}

func (h *gameHandler) join(ctx context.Context, input *joinGameInput) (*joinGameOutput, error) {
	inviteCode := strings.ToUpper(strings.TrimSpace(input.Body.InviteCode))
	if len(inviteCode) != 6 {
		return nil, huma.NewError(http.StatusBadRequest, "Invite code must contain 6 characters")
	}

	gameID, err := h.service.Join(ctx, sessionToken(input.Cookie), inviteCode)
	if err != nil {
		return nil, mapServiceError(err)
	}

	output := &joinGameOutput{}
	output.Body.GameID = gameID
	return output, nil
}

func (h *gameHandler) details(ctx context.Context, input *gamePathInput) (*gameDetailsOutput, error) {
	details, err := h.service.Details(ctx, sessionToken(input.Cookie), input.ID)
	if err != nil {
		return nil, mapServiceError(err)
	}

	return &gameDetailsOutput{Body: details}, nil
}

func (h *gameHandler) addPrompts(ctx context.Context, input *addPromptsInput) (*promptsOutput, error) {
	lines := normalizePromptLines(input.Body.Lines)
	if len(lines) == 0 {
		return nil, huma.NewError(http.StatusBadRequest, "At least one prompt is required")
	}

	added, total, err := h.service.AddPrompts(ctx, sessionToken(input.Cookie), input.ID, lines)
	if err != nil {
		return nil, mapServiceError(err)
	}

	output := &promptsOutput{}
	output.Body.Added, output.Body.Total = added, total
	return output, nil
}

func normalizePromptLines(lines string) []string {
	prompts := make([]string, 0)
	for _, line := range strings.Split(lines, "\n") {
		if prompt := strings.TrimSpace(line); prompt != "" {
			prompts = append(prompts, prompt)
		}
	}
	return prompts
}

func (h *gameHandler) deletePrompt(ctx context.Context, input *promptPathInput) (*struct{}, error) {
	if err := h.service.DeletePrompt(ctx, sessionToken(input.Cookie), input.ID, input.PromptID); err != nil {
		return nil, mapServiceError(err)
	}

	return nil, nil
}

func (h *gameHandler) toggleVote(ctx context.Context, input *promptPathInput) (*voteOutput, error) {
	voted, err := h.service.ToggleVote(ctx, sessionToken(input.Cookie), input.ID, input.PromptID)
	if err != nil {
		return nil, mapServiceError(err)
	}

	output := &voteOutput{}
	output.Body.Voted = voted
	return output, nil
}

func (h *gameHandler) playState(ctx context.Context, input *gamePathInput) (*playStateOutput, error) {
	state, err := h.service.GetPlayState(ctx, sessionToken(input.Cookie), input.ID)
	if err != nil {
		return nil, mapServiceError(err)
	}

	return &playStateOutput{Body: state}, nil
}

func (h *gameHandler) toggleCard(ctx context.Context, input *cardPathInput) (*playStateOutput, error) {
	state, err := h.service.ToggleCard(ctx, sessionToken(input.Cookie), input.ID, input.CardID)
	if err != nil {
		return nil, mapServiceError(err)
	}

	return &playStateOutput{Body: state}, nil
}
