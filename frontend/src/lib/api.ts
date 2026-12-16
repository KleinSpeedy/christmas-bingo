export interface User {
	id: number;
	username: string;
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

async function request<T>(path: string, method: string, body?: unknown): Promise<T> {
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

export function register(username: string, password: string): Promise<User> {
	return request('/api/auth/register', 'POST', { username, password });
}

export function login(username: string, password: string): Promise<User> {
	return request('/api/auth/login', 'POST', { username, password });
}

export function logout(): Promise<void> {
	return request('/api/auth/logout', 'POST');
}

export function currentUser(): Promise<User> {
	return request('/api/auth/me', 'GET');
}
