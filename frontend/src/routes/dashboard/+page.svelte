<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { ApiError, currentUser, logout, type User } from '../../lib/api';

	let user = $state<User | null>(null);
	let errorMessage = $state('');
	let isLoading = $state(true);
	let isLoggingOut = $state(false);

	onMount(async () => {
		try {
			user = await currentUser();
		} catch (error) {
			if (error instanceof ApiError && error.status === 401) {
				await goto('/login');
				return;
			}
			errorMessage = 'Dein Konto konnte gerade nicht geladen werden. Bitte lade die Seite erneut.';
		} finally {
			isLoading = false;
		}
	});

	async function signOut() {
		errorMessage = '';
		isLoggingOut = true;
		try {
			await logout();
			await goto('/login');
		} catch {
			errorMessage = 'Abmelden gerade nicht möglich. Bitte versuche es erneut.';
		} finally {
			isLoggingOut = false;
		}
	}
</script>

<svelte:head>
	<title>Dashboard – Christmas Bingo</title>
</svelte:head>

<section class="mx-auto min-h-[calc(100vh-73px)] max-w-6xl px-5 py-12 sm:py-20">
	{#if isLoading}
		<div class="mx-auto max-w-3xl animate-pulse rounded-3xl bg-white/70 p-10 text-green-900">
			Dein Dashboard wird geladen …
		</div>
	{:else if user}
		<div class="mx-auto max-w-3xl rounded-3xl border border-green-900/10 bg-white/85 p-7 shadow-xl shadow-green-950/5 sm:p-12">
			<div class="flex flex-col justify-between gap-6 sm:flex-row sm:items-start">
				<div>
					<p class="text-sm font-bold uppercase tracking-[0.18em] text-green-900">Dein Spielbereich</p>
					<h1 class="mt-3 text-4xl font-black tracking-tight text-red-900 sm:text-5xl">
						Hallo {user.username}!
					</h1>
					<p class="mt-4 max-w-xl leading-7 text-red-950/65">
						Willkommen bei Christmas Bingo. Hier findest du bald deine geplanten und aktiven
						Spielrunden.
					</p>
				</div>
				<button
					type="button"
					onclick={signOut}
					disabled={isLoggingOut}
					class="shrink-0 rounded-xl border border-red-900/20 px-5 py-3 font-semibold text-red-900 transition hover:bg-red-50 disabled:opacity-60"
				>
					{isLoggingOut ? 'Abmeldung …' : 'Abmelden'}
				</button>
			</div>
			{#if errorMessage}
				<p class="mt-5 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-800" role="alert">{errorMessage}</p>
			{/if}
			<div class="mt-10 rounded-2xl border border-dashed border-amber-500/60 bg-amber-50/60 p-7 text-center">
				<span class="text-4xl" aria-hidden="true">🎁</span>
				<h2 class="mt-3 text-xl font-bold text-green-900">Deine Bingo-Runden kommen bald</h2>
				<p class="mt-2 text-sm text-red-950/60">Das Grundgerüst steht – die Spiellogik folgt als nächster Schritt.</p>
			</div>
		</div>
	{:else}
		<div class="mx-auto max-w-xl rounded-3xl bg-white p-8 text-center shadow-xl">
			<p class="text-red-800" role="alert">{errorMessage}</p>
			<a href="/login" class="mt-5 inline-block font-bold text-green-900 underline">Zur Anmeldung</a>
		</div>
	{/if}
</section>
