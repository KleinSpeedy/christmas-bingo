package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"math/big"
	"time"

	"github.com/kleinspeedy/christmas-bingo/internal/models"
	"github.com/kleinspeedy/christmas-bingo/internal/repository"
)

const (
	maxPrompts         = 25
	maxVotes           = 3
	inviteCodeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

// GameService implements game planning, membership, prompt, and voting rules.
type GameService struct {
	games    *repository.GameRepository
	prompts  *repository.PromptRepository
	sessions *SessionStore
}

// NewGameService creates a game service.
func NewGameService(games *repository.GameRepository, prompts *repository.PromptRepository, sessions *SessionStore) *GameService {
	return &GameService{games: games, prompts: prompts, sessions: sessions}
}

func (s *GameService) authenticate(token string) (models.User, error) {
	user, err := s.sessions.Authenticate(token)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

// List returns games the authenticated user has joined.
func (s *GameService) List(ctx context.Context, token string) ([]models.GameSummary, error) {
	user, err := s.authenticate(token)
	if err != nil {
		return nil, err
	}

	games, err := s.games.ListForPlayer(ctx, user.ID)
	if err != nil {
		return nil, internalError("Could not load games", "load games", err)
	}

	return games, nil
}

// Create creates a planned game after validating its time range.
func (s *GameService) Create(ctx context.Context, token, title string, startsAt, endsAt time.Time) (models.GameSummary, error) {
	user, err := s.authenticate(token)
	if err != nil {
		return models.GameSummary{}, err
	}

	if !endsAt.After(startsAt) {
		return models.GameSummary{}, domainError(ErrorInvalid, "End time must be after start time")
	}
	for range 10 {
		code, err := newInviteCode()
		if err != nil {
			return models.GameSummary{}, internalError("Could not create game", "generate game invite code", err)
		}

		game, created, err := s.games.Create(ctx, title, code, user.ID, startsAt, endsAt)
		if err != nil {
			return models.GameSummary{}, internalError("Could not create game", "create game", err)
		}

		if created {
			return game, nil
		}
	}
	return models.GameSummary{}, internalError("Could not create game", "create game", errors.New("could not generate unique invite code after retries"))
}

// Join adds the authenticated user to a planned game by invite code.
func (s *GameService) Join(ctx context.Context, token, inviteCode string) (int64, error) {
	user, err := s.authenticate(token)
	if err != nil {
		return 0, err
	}

	gameID, err := s.games.FindPlannedByInviteCode(ctx, inviteCode)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domainError(ErrorNotFound, "Planned game not found")
	}

	if err != nil {
		return 0, internalError("Could not join game", "find game to join", err)
	}

	if err := s.games.AddPlayer(ctx, gameID, user.ID); err != nil {
		return 0, internalError("Could not join game", "join game", err)
	}

	return gameID, nil
}

// Details returns game details to an authenticated participant.
func (s *GameService) Details(ctx context.Context, token string, gameID int64) (models.GameDetails, error) {
	user, err := s.authenticate(token)
	if err != nil {
		return models.GameDetails{}, err
	}

	game, err := s.games.FindForPlayer(ctx, gameID, user.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return models.GameDetails{}, domainError(ErrorNotFound, "Game not found")
	}

	if err != nil {
		return models.GameDetails{}, internalError("Could not load game", "load game details", err)
	}

	players, err := s.games.ListPlayers(ctx, gameID)
	if err != nil {
		return models.GameDetails{}, internalError("Could not load game", "load game players", err)
	}

	prompts, votes, err := s.prompts.ListForPlayer(ctx, gameID, user.ID)
	if err != nil {
		return models.GameDetails{}, internalError("Could not load game", "load game prompts", err)
	}

	return models.GameDetails{Game: game, Players: players, Prompts: prompts, UserVotes: votes}, nil
}

// AddPrompts adds prompts when the authenticated user is the game creator.
func (s *GameService) AddPrompts(ctx context.Context, token string, gameID int64, prompts []string) (int, int, error) {
	user, err := s.authenticate(token)
	if err != nil {
		return 0, 0, err
	}

	if err := s.ensureGameHost(ctx, gameID, user.ID); err != nil {
		return 0, 0, err
	}

	added, total, err := s.prompts.AddToGame(ctx, gameID, prompts, maxPrompts)
	if err != nil {
		return 0, 0, internalError("Could not add prompts", "add game prompts", err)
	}

	return added, total, nil
}

// DeletePrompt removes a prompt after checking creator and planning permissions.
func (s *GameService) DeletePrompt(ctx context.Context, token string, gameID, promptID int64) error {
	user, err := s.authenticate(token)
	if err != nil {
		return err
	}

	if err := s.ensureGameHost(ctx, gameID, user.ID); err != nil {
		return err
	}

	deleted, err := s.prompts.Delete(ctx, gameID, promptID)
	if err != nil {
		return internalError("Could not delete prompt", "delete game prompt", err)
	}

	if !deleted {
		return domainError(ErrorNotFound, "Prompt not found")
	}
	return nil
}

// ToggleVote changes a participant's prompt vote while enforcing the per-game limit.
func (s *GameService) ToggleVote(ctx context.Context, token string, gameID, promptID int64) (bool, error) {
	user, err := s.authenticate(token)
	if err != nil {
		return false, err
	}

	isPlayer, err := s.games.IsPlayer(ctx, gameID, user.ID)
	if err != nil {
		return false, internalError("Could not update vote", "check game voter membership", err)
	}

	if !isPlayer {
		return false, domainError(ErrorNotFound, "Game not found")
	}

	voted, err := s.prompts.ToggleVote(ctx, gameID, promptID, user.ID, func(count int) error {
		if count >= maxVotes {
			return domainError(ErrorConflict, "A maximum of 3 votes is allowed per game")
		}
		return nil
	})
	if err != nil {
		var serviceErr *ServiceError
		if errors.As(err, &serviceErr) {
			return false, err
		}

		return false, internalError("Could not update vote", "update game vote", err)
	}

	return voted, nil
}

func (s *GameService) ensureGameHost(ctx context.Context, gameID, userID int64) error {
	creatorID, status, err := s.games.CreatorStatus(ctx, gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return domainError(ErrorNotFound, "Game not found")
	}

	if err != nil {
		return internalError("Could not check game permissions", "load game permissions", err)
	}

	if creatorID != userID {
		return domainError(ErrorForbidden, "Only the game creator can manage prompts")
	}
	if status != "planning" {
		return domainError(ErrorForbidden, "Prompts can only be managed while planning")
	}
	return nil
}

func newInviteCode() (string, error) {
	code := make([]byte, 6)
	for i := range code {
		value, err := rand.Int(rand.Reader, big.NewInt(int64(len(inviteCodeAlphabet))))
		if err != nil {
			return "", err
		}

		code[i] = inviteCodeAlphabet[value.Int64()]
	}
	return string(code), nil
}
