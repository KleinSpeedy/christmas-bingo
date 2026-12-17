export interface User {
	id: number;
	username: string;
}

export interface GameSummary {
	id: number;
	title: string;
	invite_code: string;
	status: 'planning' | 'incomplete' | 'active' | 'finished';
	starts_at: string;
	ends_at: string;
	creator_id: number;
	player_count: number;
}

export interface GameDetails {
	game: GameSummary;
	players: { id: number; username: string }[];
	prompts: { id: number; text: string; vote_count: number; user_voted: boolean }[];
	user_votes: number;
}

export class ApiError extends Error {
	constructor(
		message: string,
		public readonly status: number
	) {
		super(message);
		this.name = 'ApiError';
	}
}

export async function request<T>(path: string, method: string, body?: unknown): Promise<T> {
	const response = await fetch(path, {
		method,
		credentials: 'include',
		headers: body ? { 'Content-Type': 'application/json' } : undefined,
		body: body ? JSON.stringify(body) : undefined
	});

	if (response.status === 204) {
		return undefined as T;
	}

	const result: unknown = await response.json();
	if (!response.ok) {
		const detail =
			typeof result === 'object' && result !== null && 'detail' in result
				? String(result.detail)
				: 'Die Anfrage ist fehlgeschlagen.';
		throw new ApiError(detail, response.status);
	}
	return result as T;
}
