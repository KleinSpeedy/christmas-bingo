import { request, type GameDetails, type GameSummary } from './client';

export type { GameDetails, GameSummary } from './client';

export async function listGames(): Promise<GameSummary[]> {
	const result = await request<{ games: GameSummary[] }>('/api/games', 'GET');
	return result.games;
}

export function createGame(game: {
	title: string;
	starts_at: string;
	ends_at: string;
}): Promise<GameSummary> {
	return request('/api/games', 'POST', game);
}

export function joinGame(invite_code: string): Promise<{ game_id: number }> {
	return request('/api/games/join', 'POST', { invite_code });
}

export function getGame(id: number): Promise<GameDetails> {
	return request(`/api/games/${id}`, 'GET');
}

export function addPrompts(id: number, lines: string): Promise<{ added: number; total: number }> {
	return request(`/api/games/${id}/prompts`, 'POST', { lines });
}

export function deletePrompt(id: number, promptId: number): Promise<void> {
	return request(`/api/games/${id}/prompts/${promptId}`, 'DELETE');
}

export function togglePromptVote(id: number, promptId: number): Promise<{ voted: boolean }> {
	return request(`/api/games/${id}/prompts/${promptId}/vote`, 'POST', {});
}
