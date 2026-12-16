package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/kleinspeedy/christmas-bingo/internal/models"
)

// GameRepository performs game and player persistence operations.
type GameRepository struct {
	database *sql.DB
}

// NewGameRepository creates a game repository backed by database.
func NewGameRepository(database *sql.DB) *GameRepository {
	return &GameRepository{database: database}
}

// Create inserts a game and adds its creator as the first player.
func (r *GameRepository) Create(ctx context.Context, title, code string, creatorID int64, startsAt, endsAt time.Time) (models.GameSummary, bool, error) {
	tx, err := r.database.BeginTx(ctx, nil)
	if err != nil {
		return models.GameSummary{}, false, fmt.Errorf("begin game creation: %w", err)
	}

	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		INSERT INTO games (title, invite_code, creator_id, starts_at, ends_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(invite_code) DO NOTHING`,
		title, code, creatorID, startsAt.UTC().Format(time.RFC3339), endsAt.UTC().Format(time.RFC3339))
	if err != nil {
		return models.GameSummary{}, false, fmt.Errorf("insert game: %w", err)
	}

	inserted, err := result.RowsAffected()
	if err != nil {
		return models.GameSummary{}, false, fmt.Errorf("check inserted game: %w", err)
	}

	if inserted == 0 {
		return models.GameSummary{}, false, nil
	}
	id, err := result.LastInsertId()
	if err != nil {
		return models.GameSummary{}, false, fmt.Errorf("read inserted game id: %w", err)
	}

	if _, err := tx.ExecContext(ctx, "INSERT INTO game_players (game_id, user_id) VALUES (?, ?)", id, creatorID); err != nil {
		return models.GameSummary{}, false, fmt.Errorf("add creator as game player: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return models.GameSummary{}, false, fmt.Errorf("commit game creation: %w", err)
	}

	return models.GameSummary{
		ID: id, Title: title, InviteCode: code, Status: "planning",
		StartsAt: startsAt.UTC().Format(time.RFC3339), EndsAt: endsAt.UTC().Format(time.RFC3339),
		CreatorID: creatorID, PlayerCount: 1,
	}, true, nil
}

// ListForPlayer returns games joined by userID ordered by their start time.
func (r *GameRepository) ListForPlayer(ctx context.Context, userID int64) ([]models.GameSummary, error) {
	rows, err := r.database.QueryContext(ctx, `
		SELECT g.id, g.title, g.invite_code, g.status, g.starts_at, g.ends_at, g.creator_id,
			(SELECT COUNT(*) FROM game_players gp2 WHERE gp2.game_id = g.id)
		FROM games g
		JOIN game_players gp ON gp.game_id = g.id
		WHERE gp.user_id = ?
		ORDER BY g.starts_at, g.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}

	defer rows.Close()
	games := make([]models.GameSummary, 0)
	for rows.Next() {
		var game models.GameSummary
		if err := rows.Scan(&game.ID, &game.Title, &game.InviteCode, &game.Status, &game.StartsAt, &game.EndsAt, &game.CreatorID, &game.PlayerCount); err != nil {
			return nil, fmt.Errorf("scan game: %w", err)
		}

		games = append(games, game)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate games: %w", err)
	}

	return games, nil
}

// FindByInviteCode returns the game matching code.
func (r *GameRepository) FindByInviteCode(ctx context.Context, code string) (models.GameSummary, error) {
	var game models.GameSummary
	err := r.database.QueryRowContext(ctx,
		`SELECT id, title, invite_code, status, starts_at, ends_at, creator_id
		FROM games WHERE invite_code = ?`, code,
	).Scan(&game.ID, &game.Title, &game.InviteCode, &game.Status, &game.StartsAt, &game.EndsAt, &game.CreatorID)
	if err != nil {
		return models.GameSummary{}, fmt.Errorf("find game by invite code: %w", err)
	}

	return game, nil
}

// FindByID returns a game by its ID.
func (r *GameRepository) FindByID(ctx context.Context, gameID int64) (models.GameSummary, error) {
	var game models.GameSummary
	err := r.database.QueryRowContext(ctx, `
		SELECT id, title, invite_code, status, starts_at, ends_at, creator_id
		FROM games WHERE id = ?`, gameID,
	).Scan(&game.ID, &game.Title, &game.InviteCode, &game.Status, &game.StartsAt, &game.EndsAt, &game.CreatorID)
	if err != nil {
		return models.GameSummary{}, fmt.Errorf("find game by ID: %w", err)
	}

	return game, nil
}

// AddPlayer adds userID to gameID, ignoring an existing membership.
func (r *GameRepository) AddPlayer(ctx context.Context, gameID, userID int64) error {
	if _, err := r.database.ExecContext(ctx,
		"INSERT INTO game_players (game_id, user_id) VALUES (?, ?) ON CONFLICT(game_id, user_id) DO NOTHING",
		gameID, userID); err != nil {
		return fmt.Errorf("add game player: %w", err)
	}

	return nil
}

// FindForPlayer returns a game only when userID is a participant.
func (r *GameRepository) FindForPlayer(ctx context.Context, gameID, userID int64) (models.GameSummary, error) {
	var game models.GameSummary
	err := r.database.QueryRowContext(ctx, `
		SELECT g.id, g.title, g.invite_code, g.status, g.starts_at, g.ends_at, g.creator_id,
			(SELECT COUNT(*) FROM game_players gp2 WHERE gp2.game_id = g.id)
		FROM games g
		WHERE g.id = ?
			AND EXISTS (SELECT 1 FROM game_players gp WHERE gp.game_id = g.id AND gp.user_id = ?)`,
		gameID, userID,
	).Scan(&game.ID, &game.Title, &game.InviteCode, &game.Status, &game.StartsAt, &game.EndsAt, &game.CreatorID, &game.PlayerCount)
	if err != nil {
		return models.GameSummary{}, fmt.Errorf("find game for player: %w", err)
	}

	return game, nil
}

// ListPlayers returns game participants in join order.
func (r *GameRepository) ListPlayers(ctx context.Context, gameID int64) ([]models.GamePlayer, error) {
	rows, err := r.database.QueryContext(ctx, `
		SELECT u.id, u.username
		FROM game_players gp
		JOIN users u ON u.id = gp.user_id
		WHERE gp.game_id = ?
		ORDER BY gp.joined_at, u.username`, gameID)
	if err != nil {
		return nil, fmt.Errorf("list game players: %w", err)
	}

	defer rows.Close()
	players := make([]models.GamePlayer, 0)
	for rows.Next() {
		var player models.GamePlayer
		if err := rows.Scan(&player.ID, &player.Username); err != nil {
			return nil, fmt.Errorf("scan game player: %w", err)
		}

		players = append(players, player)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate game players: %w", err)
	}

	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close game player rows: %w", err)
	}

	return players, nil
}

// CreatorStartTime returns the creator ID and scheduled start time for a game.
func (r *GameRepository) CreatorStartTime(ctx context.Context, gameID int64) (int64, string, error) {
	var creatorID int64
	var startsAt string
	err := r.database.QueryRowContext(ctx, "SELECT creator_id, starts_at FROM games WHERE id = ?", gameID).Scan(&creatorID, &startsAt)
	if err != nil {
		return 0, "", fmt.Errorf("load game creator and start time: %w", err)
	}

	return creatorID, startsAt, nil
}

// EnsurePlayerCards atomically creates a shuffled 25-card board for each participant missing one.
func (r *GameRepository) EnsurePlayerCards(ctx context.Context, gameID int64, boards map[int64][]int64) error {
	tx, err := r.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin board generation: %w", err)
	}

	defer tx.Rollback()
	if err := ensurePlayerBoards(ctx, tx, gameID, boards); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit board generation: %w", err)
	}

	return nil
}

func ensurePlayerBoards(ctx context.Context, tx *sql.Tx, gameID int64, boards map[int64][]int64) error {
	var promptCount int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM prompts WHERE game_id = ?", gameID).Scan(&promptCount); err != nil {
		return fmt.Errorf("count prompts for board generation: %w", err)
	}
	if promptCount < 25 {
		return nil
	}

	playerIDs, err := listPlayerIDs(ctx, tx, gameID)
	if err != nil {
		return err
	}

	for _, userID := range playerIDs {
		if err := ensurePlayerBoard(ctx, tx, gameID, userID, boards[userID]); err != nil {
			return err
		}
	}

	return nil
}

func listPlayerIDs(ctx context.Context, tx *sql.Tx, gameID int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, "SELECT user_id FROM game_players WHERE game_id = ?", gameID)
	if err != nil {
		return nil, fmt.Errorf("list players for board generation: %w", err)
	}

	defer rows.Close()
	playerIDs := make([]int64, 0)
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("scan player for board generation: %w", err)
		}

		playerIDs = append(playerIDs, userID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate players for board generation: %w", err)
	}

	return playerIDs, nil
}

func ensurePlayerBoard(ctx context.Context, tx *sql.Tx, gameID, userID int64, promptIDs []int64) error {
	var cardCount int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM player_cards WHERE game_id = ? AND user_id = ?", gameID, userID,
	).Scan(&cardCount); err != nil {
		return fmt.Errorf("count existing player cards: %w", err)
	}
	if cardCount == 25 {
		return nil
	}
	if len(promptIDs) != 25 {
		return fmt.Errorf("missing shuffled prompts for player %d", userID)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM player_cards WHERE game_id = ? AND user_id = ?", gameID, userID); err != nil {
		return fmt.Errorf("remove incomplete player board: %w", err)
	}
	for position, promptID := range promptIDs {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO player_cards (game_id, user_id, prompt_id, position) VALUES (?, ?, ?, ?)",
			gameID, userID, promptID, position,
		); err != nil {
			return fmt.Errorf("insert player card: %w", err)
		}
	}

	return nil
}

// ListCardsForGame returns every generated card, including prompt votes and checked state.
func (r *GameRepository) ListCardsForGame(ctx context.Context, gameID int64) ([]models.PlayerBoardCard, error) {
	rows, err := r.database.QueryContext(ctx, `
		SELECT pc.user_id, u.username, pc.id, pc.position, p.text,
			(SELECT COUNT(*) FROM votes v WHERE v.prompt_id = p.id),
			pc.checked, COALESCE(pc.checked_at, '')
		FROM player_cards pc
		JOIN users u ON u.id = pc.user_id
		JOIN prompts p ON p.id = pc.prompt_id
		WHERE pc.game_id = ?
		ORDER BY pc.user_id, pc.position`, gameID)
	if err != nil {
		return nil, fmt.Errorf("list game cards: %w", err)
	}

	defer rows.Close()
	cards := make([]models.PlayerBoardCard, 0)
	for rows.Next() {
		var card models.PlayerBoardCard
		if err := rows.Scan(&card.PlayerID, &card.Username, &card.ID, &card.Position, &card.PromptText,
			&card.VoteCount, &card.Checked, &card.CheckedAt); err != nil {
			return nil, fmt.Errorf("scan game card: %w", err)
		}

		cards = append(cards, card)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate game cards: %w", err)
	}

	return cards, nil
}

// ToggleCard toggles a card only when it belongs to the specified player and game.
func (r *GameRepository) ToggleCard(ctx context.Context, gameID, cardID, userID int64) error {
	result, err := r.database.ExecContext(ctx, `
		UPDATE player_cards
		SET checked_at = CASE checked WHEN 0 THEN strftime('%Y-%m-%dT%H:%M:%fZ', 'now') ELSE NULL END,
			checked = CASE checked WHEN 0 THEN 1 ELSE 0 END
		WHERE id = ? AND game_id = ? AND user_id = ?`, cardID, gameID, userID)
	if err != nil {
		return fmt.Errorf("toggle player card: %w", err)
	}

	updated, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check toggled player card: %w", err)
	}
	if updated == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// IsPlayer reports whether userID belongs to gameID.
func (r *GameRepository) IsPlayer(ctx context.Context, gameID, userID int64) (bool, error) {
	var isPlayer bool
	err := r.database.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM game_players WHERE game_id = ? AND user_id = ?)", gameID, userID,
	).Scan(&isPlayer)
	if err != nil {
		return false, fmt.Errorf("check game membership: %w", err)
	}

	return isPlayer, nil
}
