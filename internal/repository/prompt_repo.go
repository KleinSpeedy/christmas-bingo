package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/kleinspeedy/christmas-bingo/internal/models"
)

// PromptRepository performs prompt and vote persistence operations.
type PromptRepository struct {
	database *sql.DB
}

// NewPromptRepository creates a prompt repository backed by database.
func NewPromptRepository(database *sql.DB) *PromptRepository {
	return &PromptRepository{database: database}
}

// ListForPlayer returns prompts and vote state for a participant.
func (r *PromptRepository) ListForPlayer(ctx context.Context, gameID, userID int64) ([]models.GamePrompt, int, error) {
	rows, err := r.database.QueryContext(ctx, `
		SELECT p.id, p.text, COUNT(v.user_id),
			EXISTS (SELECT 1 FROM votes uv WHERE uv.prompt_id = p.id AND uv.user_id = ?)
		FROM prompts p
		LEFT JOIN votes v ON v.prompt_id = p.id
		WHERE p.game_id = ?
		GROUP BY p.id
		ORDER BY p.id`, userID, gameID)
	if err != nil {
		return nil, 0, fmt.Errorf("list game prompts: %w", err)
	}

	defer rows.Close()
	prompts := make([]models.GamePrompt, 0)
	for rows.Next() {
		var prompt models.GamePrompt
		if err := rows.Scan(&prompt.ID, &prompt.Text, &prompt.VoteCount, &prompt.UserVoted); err != nil {
			return nil, 0, fmt.Errorf("scan game prompt: %w", err)
		}

		prompts = append(prompts, prompt)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate game prompts: %w", err)
	}

	if err := rows.Close(); err != nil {
		return nil, 0, fmt.Errorf("close game prompt rows: %w", err)
	}

	votes, err := r.CountVotes(ctx, gameID, userID)
	if err != nil {
		return nil, 0, err
	}

	return prompts, votes, nil
}

// AddToGame inserts prompt texts in one transaction up to the supplied maximum.
func (r *PromptRepository) AddToGame(ctx context.Context, gameID int64, texts []string, maximum int) (int, int, error) {
	tx, err := r.database.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("begin prompt creation: %w", err)
	}

	defer tx.Rollback()
	var total int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM prompts WHERE game_id = ?", gameID).Scan(&total); err != nil {
		return 0, 0, fmt.Errorf("count existing prompts: %w", err)
	}

	added := 0
	for _, text := range texts {
		if total >= maximum {
			break
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO prompts (game_id, text) VALUES (?, ?)", gameID, text); err != nil {
			return 0, total, fmt.Errorf("insert game prompt: %w", err)
		}

		added++
		total++
	}
	if err := tx.Commit(); err != nil {
		return 0, total, fmt.Errorf("commit game prompts: %w", err)
	}

	return added, total, nil
}

// Delete removes a prompt belonging to a game and reports whether it existed.
func (r *PromptRepository) Delete(ctx context.Context, gameID, promptID int64) (bool, error) {
	result, err := r.database.ExecContext(ctx, "DELETE FROM prompts WHERE id = ? AND game_id = ?", promptID, gameID)
	if err != nil {
		return false, fmt.Errorf("delete game prompt: %w", err)
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check deleted game prompt: %w", err)
	}

	return deleted > 0, nil
}

// CountVotes returns userID's votes within gameID.
func (r *PromptRepository) CountVotes(ctx context.Context, gameID, userID int64) (int, error) {
	var count int
	err := r.database.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM votes v
		JOIN prompts p ON p.id = v.prompt_id
		WHERE p.game_id = ? AND v.user_id = ?`, gameID, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count user game votes: %w", err)
	}

	return count, nil
}

// ListPromptIDs returns the prompt IDs belonging to a game.
func (r *PromptRepository) ListPromptIDs(ctx context.Context, gameID int64) ([]int64, error) {
	rows, err := r.database.QueryContext(ctx, "SELECT id FROM prompts WHERE game_id = ? ORDER BY id", gameID)
	if err != nil {
		return nil, fmt.Errorf("list game prompt IDs: %w", err)
	}

	defer rows.Close()
	promptIDs := make([]int64, 0)
	for rows.Next() {
		var promptID int64
		if err := rows.Scan(&promptID); err != nil {
			return nil, fmt.Errorf("scan game prompt ID: %w", err)
		}

		promptIDs = append(promptIDs, promptID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate game prompt IDs: %w", err)
	}

	return promptIDs, nil
}

// ToggleVote changes a vote atomically and asks policy before inserting.
func (r *PromptRepository) ToggleVote(ctx context.Context, gameID, promptID, userID int64, allowVote func(int) error) (bool, error) {
	tx, err := r.database.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin game vote: %w", err)
	}

	defer tx.Rollback()
	var exists bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM votes v
			JOIN prompts p ON p.id = v.prompt_id
			WHERE p.id = ? AND p.game_id = ? AND v.user_id = ?
		)`, promptID, gameID, userID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check existing prompt vote: %w", err)
	}

	if exists {
		if _, err := tx.ExecContext(ctx, "DELETE FROM votes WHERE prompt_id = ? AND user_id = ?", promptID, userID); err != nil {
			return false, fmt.Errorf("remove prompt vote: %w", err)
		}
	} else {
		var count int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM votes v
			JOIN prompts p ON p.id = v.prompt_id
			WHERE p.game_id = ? AND v.user_id = ?`, gameID, userID).Scan(&count); err != nil {
			return false, fmt.Errorf("count user votes: %w", err)
		}

		if err := allowVote(count); err != nil {
			return false, err
		}

		if _, err := tx.ExecContext(ctx, "INSERT INTO votes (prompt_id, user_id) VALUES (?, ?)", promptID, userID); err != nil {
			return false, fmt.Errorf("add prompt vote: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit game vote: %w", err)
	}

	return !exists, nil
}
