import { request, type User } from './client';

export type { User } from './client';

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
