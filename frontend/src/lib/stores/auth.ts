import { writable } from 'svelte/store';
import { ApiError } from '../api';
import { currentUser, login as loginRequest, logout as logoutRequest, type User } from '../api/auth';

interface AuthState {
	user: User | null;
	loading: boolean;
	error: string;
}

const state = writable<AuthState>({ user: null, loading: true, error: '' });

async function initAuth(): Promise<void> {
	state.update((current) => ({ ...current, loading: true, error: '' }));
	try {
		const user = await currentUser();
		state.update((current) => ({ ...current, user }));
	} catch (error) {
		if (error instanceof ApiError && error.status === 401) {
			state.update((current) => ({ ...current, user: null }));
		} else {
			state.update((current) => ({
				...current,
				user: null,
				error: 'Der Anmeldestatus konnte nicht geladen werden.'
			}));
		}
	} finally {
		state.update((current) => ({ ...current, loading: false }));
	}
}

async function login(username: string, password: string): Promise<User> {
	const user = await loginRequest(username, password);
	state.update((current) => ({ ...current, user, error: '' }));
	return user;
}

async function logout(): Promise<void> {
	await logoutRequest();
	state.update((current) => ({ ...current, user: null, error: '' }));
}

export const authStore = {
	subscribe: state.subscribe,
	initAuth,
	login,
	logout
};
