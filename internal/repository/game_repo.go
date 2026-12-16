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

// FindPlannedByInviteCode returns the ID of a planned game matching code.
func (r *GameRepository) FindPlannedByInviteCode(ctx context.Context, code string) (int64, error) {
	var gameID int64
	err := r.database.QueryRowContext(ctx,
		"SELECT id FROM games WHERE invite_code = ? AND status = 'planning'", code,
	).Scan(&gameID)
	if err != nil {
		return 0, fmt.Errorf("find planned game: %w", err)
	}

	return gameID, nil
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

// CreatorStatus returns the creator ID and status for a game.
func (r *GameRepository) CreatorStatus(ctx context.Context, gameID int64) (int64, string, error) {
	var creatorID int64
	var status string
	err := r.database.QueryRowContext(ctx, "SELECT creator_id, status FROM games WHERE id = ?", gameID).Scan(&creatorID, &status)
	if err != nil {
		return 0, "", fmt.Errorf("load game creator and status: %w", err)
	}

	return creatorID, status, nil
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
