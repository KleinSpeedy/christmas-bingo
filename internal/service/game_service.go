package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"math/big"
	randv2 "math/rand/v2"
	"slices"
	"sort"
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

	now := time.Now()
	for i := range games {
		promptIDs, err := s.prompts.ListPromptIDs(ctx, games[i].ID)
		if err != nil {
			return nil, internalError("Could not load games", "count game prompts", err)
		}
		if err := setEffectiveStatus(&games[i], now, len(promptIDs)); err != nil {
			return nil, internalError("Could not load games", "parse game time", err)
		}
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
			if err := setEffectiveStatus(&game, time.Now(), 0); err != nil {
				return models.GameSummary{}, internalError("Could not create game", "calculate game status", err)
			}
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

	game, err := s.games.FindByInviteCode(ctx, inviteCode)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domainError(ErrorNotFound, "Planned game not found")
	}

	if err != nil {
		return 0, internalError("Could not join game", "find game to join", err)
	}

	startsAt, err := time.Parse(time.RFC3339, game.StartsAt)
	if err != nil {
		return 0, internalError("Could not join game", "parse game start time", err)
	}
	if !time.Now().Before(startsAt) {
		return 0, domainError(ErrorNotFound, "Planned game not found")
	}

	if err := s.games.AddPlayer(ctx, game.ID, user.ID); err != nil {
		return 0, internalError("Could not join game", "join game", err)
	}

	return game.ID, nil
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

	if err := setEffectiveStatus(&game, time.Now(), len(prompts)); err != nil {
		return models.GameDetails{}, internalError("Could not load game", "parse game time", err)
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

	if err := s.ensureGamePlanning(ctx, gameID); err != nil {
		return false, err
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
	creatorID, startsAtValue, err := s.games.CreatorStartTime(ctx, gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return domainError(ErrorNotFound, "Game not found")
	}

	if err != nil {
		return internalError("Could not check game permissions", "load game permissions", err)
	}

	if creatorID != userID {
		return domainError(ErrorForbidden, "Only the game creator can manage prompts")
	}

	startsAt, err := time.Parse(time.RFC3339, startsAtValue)
	if err != nil {
		return internalError("Could not check game permissions", "parse game start time", err)
	}
	if !time.Now().Before(startsAt) {
		return domainError(ErrorForbidden, "Prompts can only be managed before the game starts")
	}
	return nil
}

func (s *GameService) ensureGamePlanning(ctx context.Context, gameID int64) error {
	game, err := s.games.FindByID(ctx, gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return domainError(ErrorNotFound, "Game not found")
	}
	if err != nil {
		return internalError("Could not check game status", "load game status", err)
	}

	startsAt, err := time.Parse(time.RFC3339, game.StartsAt)
	if err != nil {
		return internalError("Could not check game status", "parse game start time", err)
	}
	if !time.Now().Before(startsAt) {
		return domainError(ErrorForbidden, "Votes can only be changed before the game starts")
	}

	return nil
}

// EnsureBoardsGenerated creates missing player boards after the scheduled start time.
func (s *GameService) EnsureBoardsGenerated(ctx context.Context, gameID int64) error {
	game, err := s.games.FindByID(ctx, gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return domainError(ErrorNotFound, "Game not found")
	}
	if err != nil {
		return internalError("Could not generate boards", "load game", err)
	}

	startsAt, err := time.Parse(time.RFC3339, game.StartsAt)
	if err != nil {
		return internalError("Could not generate boards", "parse game start time", err)
	}
	if time.Now().Before(startsAt) {
		return nil
	}

	promptIDs, err := s.prompts.ListPromptIDs(ctx, gameID)
	if err != nil {
		return internalError("Could not generate boards", "list game prompts", err)
	}
	if len(promptIDs) < maxPrompts {
		return nil
	}

	players, err := s.games.ListPlayers(ctx, gameID)
	if err != nil {
		return internalError("Could not generate boards", "list game players", err)
	}
	boards := shuffledBoards(players, promptIDs)
	if err := s.games.EnsurePlayerCards(ctx, gameID, boards); err != nil {
		return internalError("Could not generate boards", "create player boards", err)
	}

	return nil
}

// ToggleCard toggles one of the authenticated player's cards during an active game.
func (s *GameService) ToggleCard(ctx context.Context, token string, gameID, cardID int64) (models.PlayState, error) {
	user, err := s.authenticate(token)
	if err != nil {
		return models.PlayState{}, err
	}

	game, err := s.games.FindForPlayer(ctx, gameID, user.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return models.PlayState{}, domainError(ErrorNotFound, "Game not found")
	}
	if err != nil {
		return models.PlayState{}, internalError("Could not update card", "load game", err)
	}
	promptIDs, err := s.prompts.ListPromptIDs(ctx, gameID)
	if err != nil {
		return models.PlayState{}, internalError("Could not load play state", "count game prompts", err)
	}
	now := time.Now()
	status, err := gameStatus(game.StartsAt, game.EndsAt, now, len(promptIDs))
	if err != nil {
		return models.PlayState{}, internalError("Could not update card", "parse game time", err)
	}
	if status != models.GameStatusActive {
		return models.PlayState{}, domainError(ErrorForbidden, "Cards can only be changed while the game is active")
	}
	if err := s.games.ToggleCard(ctx, gameID, cardID, user.ID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.PlayState{}, domainError(ErrorNotFound, "Card not found")
		}
		return models.PlayState{}, internalError("Could not update card", "toggle player card", err)
	}

	return s.getPlayStateForUser(ctx, gameID, user)
}

// GetPlayState returns the current boards and leaderboard for a participant.
func (s *GameService) GetPlayState(ctx context.Context, token string, gameID int64) (models.PlayState, error) {
	user, err := s.authenticate(token)
	if err != nil {
		return models.PlayState{}, err
	}

	return s.getPlayStateForUser(ctx, gameID, user)
}

func (s *GameService) getPlayStateForUser(ctx context.Context, gameID int64, user models.User) (models.PlayState, error) {
	game, err := s.findGameForPlayer(ctx, gameID, user.ID)
	if err != nil {
		return models.PlayState{}, err
	}
	promptIDs, err := s.prompts.ListPromptIDs(ctx, gameID)
	if err != nil {
		return models.PlayState{}, internalError("Could not load play state", "count game prompts", err)
	}
	status, err := gameStatus(game.StartsAt, game.EndsAt, time.Now(), len(promptIDs))
	if err != nil {
		return models.PlayState{}, internalError("Could not load play state", "parse game time", err)
	}
	if status == models.GameStatusIncomplete {
		return models.PlayState{
			Status: status, StartsAt: game.StartsAt, EndsAt: game.EndsAt,
			Boards: []models.PlayerBoard{}, Leaderboard: []models.LeaderboardEntry{},
		}, nil
	}
	if err := s.EnsureBoardsGenerated(ctx, gameID); err != nil {
		return models.PlayState{}, err
	}

	players, cards, err := s.loadPlayData(ctx, gameID)
	if err != nil {
		return models.PlayState{}, err
	}

	return buildPlayState(game, players, cards, len(promptIDs))
}

func (s *GameService) findGameForPlayer(ctx context.Context, gameID, userID int64) (models.GameSummary, error) {
	game, err := s.games.FindForPlayer(ctx, gameID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return models.GameSummary{}, domainError(ErrorNotFound, "Game not found")
	}
	if err != nil {
		return models.GameSummary{}, internalError("Could not load play state", "load game", err)
	}

	return game, nil
}

func (s *GameService) loadPlayData(ctx context.Context, gameID int64) ([]models.GamePlayer, []models.PlayerBoardCard, error) {
	players, err := s.games.ListPlayers(ctx, gameID)
	if err != nil {
		return nil, nil, internalError("Could not load play state", "list game players", err)
	}
	cards, err := s.games.ListCardsForGame(ctx, gameID)
	if err != nil {
		return nil, nil, internalError("Could not load play state", "list game cards", err)
	}

	return players, cards, nil
}

func buildPlayState(game models.GameSummary, players []models.GamePlayer, cards []models.PlayerBoardCard, promptCount int) (models.PlayState, error) {
	status, err := gameStatus(game.StartsAt, game.EndsAt, time.Now(), promptCount)
	if err != nil {
		return models.PlayState{}, internalError("Could not load play state", "parse game time", err)
	}
	boards := buildPlayerBoards(players, cards)
	leaderboard := make([]models.LeaderboardEntry, 0, len(boards))
	for _, board := range boards {
		leaderboard = append(leaderboard, models.LeaderboardEntry{
			PlayerID: board.PlayerID, Username: board.Username, BingoCount: board.BingoCount, Score: board.Score,
		})
	}
	sort.Slice(leaderboard, func(i, j int) bool {
		left, right := leaderboard[i], leaderboard[j]
		if left.Score != right.Score {
			return left.Score > right.Score
		}
		if left.BingoCount != right.BingoCount {
			return left.BingoCount > right.BingoCount
		}
		return left.Username < right.Username
	})

	return models.PlayState{
		Status:      status,
		StartsAt:    game.StartsAt,
		EndsAt:      game.EndsAt,
		Boards:      boards,
		Leaderboard: leaderboard,
	}, nil
}

func buildPlayerBoards(players []models.GamePlayer, cards []models.PlayerBoardCard) []models.PlayerBoard {
	boards := make([]models.PlayerBoard, 0, len(players))
	boardIndexes := make(map[int64]int, len(players))
	for _, player := range players {
		boardIndexes[player.ID] = len(boards)
		boards = append(boards, models.PlayerBoard{
			PlayerID: player.ID, Username: player.Username, Cards: make([]models.PlayerCard, 0, maxPrompts),
		})
	}
	for _, card := range cards {
		index, ok := boardIndexes[card.PlayerID]
		if !ok {
			continue
		}
		boards[index].Cards = append(boards[index].Cards, models.PlayerCard{
			ID: card.ID, Position: card.Position, PromptText: card.PromptText,
			VoteCount: card.VoteCount, Checked: card.Checked, CheckedAt: card.CheckedAt,
		})
	}
	for i := range boards {
		boards[i].BingoCount = bingoCount(boards[i].Cards)
		boards[i].Score = boardScore(boards[i].Cards, boards[i].BingoCount)
	}
	return boards
}

func shuffledBoards(players []models.GamePlayer, promptIDs []int64) map[int64][]int64 {
	boards := make(map[int64][]int64, len(players))
	if len(promptIDs) < maxPrompts {
		return boards
	}
	for _, player := range players {
		shuffled := slices.Clone(promptIDs)
		randv2.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})
		boards[player.ID] = shuffled[:maxPrompts]
	}
	return boards
}

func setEffectiveStatus(game *models.GameSummary, now time.Time, promptCount int) error {
	status, err := gameStatus(game.StartsAt, game.EndsAt, now, promptCount)
	if err != nil {
		return err
	}
	game.Status = status
	return nil
}

func gameStatus(startsAtValue, endsAtValue string, now time.Time, promptCount int) (models.GameStatus, error) {
	startsAt, err := time.Parse(time.RFC3339, startsAtValue)
	if err != nil {
		return "", err
	}
	endsAt, err := time.Parse(time.RFC3339, endsAtValue)
	if err != nil {
		return "", err
	}
	return statusAt(startsAt, endsAt, now, promptCount), nil
}

func statusAt(startsAt, endsAt, now time.Time, promptCount int) models.GameStatus {
	if now.Before(startsAt) {
		return models.GameStatusPlanning
	}
	if promptCount < maxPrompts {
		return models.GameStatusIncomplete
	}
	if now.Before(endsAt) {
		return models.GameStatusActive
	}
	return models.GameStatusFinished
}

func bingoCount(cards []models.PlayerCard) int {
	checked := make([]bool, maxPrompts)
	for _, card := range cards {
		if card.Position >= 0 && card.Position < len(checked) {
			checked[card.Position] = card.Checked
		}
	}

	return countBingoLines(checked)
}

func countBingoLines(checked []bool) int {
	count := 0
	for line := range 5 {
		if completeBingoLine(checked, line*5, 1) {
			count++
		}
		if completeBingoLine(checked, line, 5) {
			count++
		}
	}
	if completeBingoLine(checked, 0, 6) {
		count++
	}
	if completeBingoLine(checked, 4, 4) {
		count++
	}

	return count
}

func completeBingoLine(checked []bool, first, step int) bool {
	for cell := range 5 {
		if !checked[first+cell*step] {
			return false
		}
	}
	return true
}

func boardScore(cards []models.PlayerCard, bingos int) int {
	score := bingos * 250
	for _, card := range cards {
		if card.Checked {
			score += 100 + card.VoteCount*25
		}
	}
	return score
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
