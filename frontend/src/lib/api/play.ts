import { request } from './client';

export interface PlayCard {
	id: number;
	position: number;
	prompt_text: string;
	vote_count: number;
	checked: boolean;
	checked_at?: string;
}

export interface PlayBoard {
	player_id: number;
	username: string;
	cards: PlayCard[];
	bingo_count: number;
	score: number;
}

export interface LeaderboardEntry {
	player_id: number;
	username: string;
	bingo_count: number;
	score: number;
}

export interface PlayState {
	status: 'planning' | 'incomplete' | 'active' | 'finished';
	starts_at: string;
	ends_at: string;
	leaderboard: LeaderboardEntry[];
	boards: PlayBoard[];
}

export function getPlayState(id: number): Promise<PlayState> {
	return request(`/api/games/${id}/play`, 'GET');
}

export function toggleCard(id: number, cardId: number): Promise<PlayState> {
	return request(`/api/games/${id}/cards/${cardId}/toggle`, 'POST', {});
}
