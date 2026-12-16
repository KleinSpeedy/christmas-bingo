package models

// User is an authenticated application user.
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

// GameSummary contains the public planning details for a game.
type GameSummary struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	InviteCode  string `json:"invite_code"`
	Status      string `json:"status"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	CreatorID   int64  `json:"creator_id"`
	PlayerCount int    `json:"player_count"`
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
