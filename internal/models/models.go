package models

import "fmt"

// GameStatus is the effective lifecycle status of a game.
type GameStatus string

const (
	GameStatusPlanning   GameStatus = "planning"
	GameStatusIncomplete GameStatus = "incomplete"
	GameStatusActive     GameStatus = "active"
	GameStatusFinished   GameStatus = "finished"
)

// User is an authenticated application user.
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

// GameSummary contains the public planning details for a game.
type GameSummary struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	InviteCode  string     `json:"invite_code"`
	Status      GameStatus `json:"status"`
	StartsAt    string     `json:"starts_at"`
	EndsAt      string     `json:"ends_at"`
	CreatorID   int64      `json:"creator_id"`
	PlayerCount int        `json:"player_count"`
}

// GamePlayer identifies a player in a game.
type GamePlayer struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

// GamePrompt contains prompt voting state for one player.
type GamePrompt struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	VoteCount int    `json:"vote_count"`
	UserVoted bool   `json:"user_voted"`
}

// GameDetails contains a game and its participants and prompts.
type GameDetails struct {
	Game      GameSummary  `json:"game"`
	Players   []GamePlayer `json:"players"`
	Prompts   []GamePrompt `json:"prompts"`
	UserVotes int          `json:"user_votes"`
}

// PlayerCard contains one prompt on a player's bingo board.
type PlayerCard struct {
	ID         int64  `json:"id"`
	Position   int    `json:"position"`
	PromptText string `json:"prompt_text"`
	VoteCount  int    `json:"vote_count"`
	Checked    bool   `json:"checked"`
	CheckedAt  string `json:"checked_at"`
}

// PlayerBoardCard adds the participant identity to a persisted card row.
type PlayerBoardCard struct {
	PlayerID   int64
	Username   string
	ID         int64
	Position   int
	PromptText string
	VoteCount  int
	Checked    bool
	CheckedAt  string
}

// PlayerBoard contains a participant's cards and calculated results.
type PlayerBoard struct {
	PlayerID   int64        `json:"player_id"`
	Username   string       `json:"username"`
	Cards      []PlayerCard `json:"cards"`
	BingoCount int          `json:"bingo_count"`
	Score      int          `json:"score"`
}

// LeaderboardEntry contains one participant's ranked result.
type LeaderboardEntry struct {
	PlayerID   int64  `json:"player_id"`
	Username   string `json:"username"`
	BingoCount int    `json:"bingo_count"`
	Score      int    `json:"score"`
}

// PlayState contains the effective game status, boards, and leaderboard.
type PlayState struct {
	Status      GameStatus         `json:"status"`
	StartsAt    string             `json:"starts_at"`
	EndsAt      string             `json:"ends_at"`
	Leaderboard []LeaderboardEntry `json:"leaderboard"`
	Boards      []PlayerBoard      `json:"boards"`
}

// contains version information of app
type AppVersion struct {
	Major, Minor, Bugfix int
	Hash                 string
}

func (v AppVersion) String() string {
	if v.Hash == "" {
		return fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Bugfix)
	}
	return fmt.Sprintf("v%d.%d.%d-%s", v.Major, v.Minor, v.Bugfix, v.Hash)
}
