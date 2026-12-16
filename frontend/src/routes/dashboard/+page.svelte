<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { currentUser, logout, type User } from '../../lib/api/auth';
	import { ApiError } from '../../lib/api';
	import { createGame, joinGame, listGames, type GameSummary } from '../../lib/api/games';
	import { formatDateTime } from '../../lib/utils/date';

	let user = $state<User | null>(null);
	let games = $state<GameSummary[]>([]);
	let errorMessage = $state('');
	let isLoading = $state(true);
	let isLoggingOut = $state(false);
	let isCreating = $state(false);
	let isJoining = $state(false);
	let title = $state('');
	let startsAt = $state('');
	let endsAt = $state('');
	let inviteCode = $state('');

	onMount(async () => {
		try {
			user = await currentUser();
			games = await listGames();
		} catch (error) {
			if (error instanceof ApiError && error.status === 401) {
				await goto('/login');
				return;
			}
			errorMessage = 'Deine Spiele konnten gerade nicht geladen werden. Bitte lade die Seite erneut.';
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

	async function submitGame(event: SubmitEvent) {
		event.preventDefault();
		errorMessage = '';
		const start = new Date(startsAt);
		const end = new Date(endsAt);
		if (!Number.isFinite(start.getTime()) || !Number.isFinite(end.getTime()) || end <= start) {
			errorMessage = 'Das Enddatum muss nach dem Startdatum liegen.';
			return;
		}

		isCreating = true;
		try {
			const game = await createGame({
				title: title.trim(),
				starts_at: start.toISOString(),
				ends_at: end.toISOString()
			});
			await goto(`/game/${game.id}`);
		} catch (error) {
			errorMessage =
				error instanceof ApiError ? error.message : 'Das Spiel konnte nicht erstellt werden.';
		} finally {
			isCreating = false;
		}
	}

	async function submitJoin(event: SubmitEvent) {
		event.preventDefault();
		errorMessage = '';
		isJoining = true;
		try {
			const result = await joinGame(inviteCode.trim().toUpperCase());
			await goto(`/game/${result.game_id}`);
		} catch (error) {
			errorMessage =
				error instanceof ApiError ? error.message : 'Beitritt gerade nicht möglich.';
		} finally {
			isJoining = false;
		}
	}

	function statusLabel(status: GameSummary['status']): string {
		switch (status) {
			case 'planning':
				return 'Geplant';
			case 'active':
				return 'Aktiv';
			case 'finished':
				return 'Beendet';
		}
	}

	function statusClass(status: GameSummary['status']): string {
		switch (status) {
			case 'planning':
				return 'bg-amber-100 text-amber-900';
			case 'active':
				return 'bg-green-100 text-green-900';
			case 'finished':
				return 'bg-red-100 text-red-900';
		}
	}

</script>

<svelte:head>
	<title>Dashboard – Christmas Bingo</title>
</svelte:head>

<section class="mx-auto min-h-[calc(100vh-73px)] max-w-6xl px-5 py-10 sm:py-16">
	{#if isLoading}
		<div class="mx-auto max-w-4xl animate-pulse rounded-3xl bg-white/70 p-10 text-green-900">
			Dein Dashboard wird geladen …
		</div>
	{:else if user}
		<div class="mx-auto max-w-4xl">
			<div class="flex flex-col justify-between gap-5 sm:flex-row sm:items-start">
				<div>
					<h1 class="text-4xl font-black tracking-tight text-red-900 sm:text-5xl">{user.username}</h1>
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

			<div class="mt-8 grid gap-5 md:grid-cols-2">
				<form
					onsubmit={submitGame}
					class="rounded-2xl border border-green-900/10 bg-white/85 p-5 shadow-lg shadow-green-950/5 sm:p-6"
				>
					<h2 class="text-xl font-bold text-green-900">Neues Spiel erstellen</h2>
					<div class="mt-4 space-y-3">
						<label class="block">
							<span class="mb-1 block text-sm font-semibold text-red-950">Titel</span>
							<input
								bind:value={title}
								required
								maxlength="120"
								class="w-full rounded-xl border border-red-900/15 bg-cream px-3 py-2.5 outline-none focus:border-green-900 focus:ring-4 focus:ring-green-900/10"
							/>
						</label>
						<label class="block">
							<span class="mb-1 block text-sm font-semibold text-red-950">Startzeitpunkt</span>
							<input
								bind:value={startsAt}
								type="datetime-local"
								required
								class="w-full rounded-xl border border-red-900/15 bg-cream px-3 py-2.5 outline-none focus:border-green-900 focus:ring-4 focus:ring-green-900/10"
							/>
						</label>
						<label class="block">
							<span class="mb-1 block text-sm font-semibold text-red-950">Endzeitpunkt</span>
							<input
								bind:value={endsAt}
								type="datetime-local"
								required
								class="w-full rounded-xl border border-red-900/15 bg-cream px-3 py-2.5 outline-none focus:border-green-900 focus:ring-4 focus:ring-green-900/10"
							/>
						</label>
					</div>
					<button
						type="submit"
						disabled={isCreating}
						class="mt-4 w-full rounded-xl bg-red-900 px-4 py-3 font-bold text-white transition hover:-translate-y-0.5 hover:bg-red-950 disabled:opacity-60"
					>
						{isCreating ? 'Spiel wird erstellt …' : 'Spiel erstellen'}
					</button>
				</form>

				<form
					onsubmit={submitJoin}
					class="rounded-2xl border border-amber-500/30 bg-amber-50/70 p-5 shadow-lg shadow-amber-950/5 sm:p-6"
				>
					<h2 class="text-xl font-bold text-green-900">Mit Code beitreten</h2>
					<label class="mt-4 block">
						<span class="mb-1 block text-sm font-semibold text-red-950">Einladungscode</span>
						<input
							bind:value={inviteCode}
							oninput={() => (inviteCode = inviteCode.toUpperCase())}
							required
							minlength="6"
							maxlength="6"
							autocomplete="off"
							placeholder="ABC123"
							class="w-full rounded-xl border border-red-900/15 bg-white px-4 py-3 text-center font-mono text-xl font-black uppercase tracking-[0.3em] outline-none focus:border-green-900 focus:ring-4 focus:ring-green-900/10"
						/>
					</label>
					<button
						type="submit"
						disabled={isJoining || inviteCode.trim().length !== 6}
						class="mt-4 w-full rounded-xl bg-green-900 px-4 py-3 font-bold text-white transition hover:-translate-y-0.5 hover:bg-green-950 disabled:opacity-60"
					>
						{isJoining ? 'Beitritt läuft …' : 'Spiel beitreten'}
					</button>
				</form>
			</div>

			<section class="mt-10">
				<div class="flex items-end justify-between gap-4">
					<div>
						<h2 class="mt-1 text-2xl font-black text-red-900">Bingo-Spiele</h2>
					</div>
					<span class="text-sm text-red-950/55">{games.length} {games.length === 1 ? 'Spiel' : 'Spiele'}</span>
				</div>
				{#if games.length === 0}
					<div class="mt-4 rounded-2xl border border-dashed border-amber-500/60 bg-white/60 p-7 text-center">
						<p class="font-semibold text-green-900">Keine Spiele vorhanden</p>
					</div>
				{:else}
					<div class="mt-4 grid gap-3 sm:grid-cols-2">
						{#each games as game (game.id)}
							<a
								href={`/game/${game.id}`}
								class="group rounded-2xl border border-green-900/10 bg-white/85 p-5 shadow-sm transition hover:-translate-y-0.5 hover:border-amber-500/50 hover:shadow-lg"
							>
								<div class="flex items-start justify-between gap-3">
									<h3 class="text-lg font-bold text-red-900 group-hover:text-green-900">{game.title}</h3>
									<span class={`shrink-0 rounded-full px-3 py-1 text-xs font-bold ${statusClass(game.status)}`}>
										{statusLabel(game.status)}
									</span>
								</div>
								<p class="mt-3 text-sm text-red-950/65">Start: {formatDateTime(game.starts_at)}</p>
								<p class="mt-1 text-xs text-red-950/50">{game.player_count} {game.player_count === 1 ? 'Mitspieler' : 'Mitspieler'}</p>
							</a>
						{/each}
					</div>
				{/if}
			</section>
		</div>
	{:else}
		<div class="mx-auto max-w-xl rounded-3xl bg-white p-8 text-center shadow-xl">
			<p class="text-red-800" role="alert">{errorMessage}</p>
			<a href="/login" class="mt-5 inline-block font-bold text-green-900 underline">Zur Anmeldung</a>
		</div>
	{/if}
</section>
