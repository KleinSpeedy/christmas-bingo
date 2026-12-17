<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onDestroy } from 'svelte';
	import { ArrowLeft, Check, Copy } from '@lucide/svelte';
	import BingoGrid from '../../../lib/components/BingoGrid.svelte';
	import Countdown from '../../../lib/components/Countdown.svelte';
	import Leaderboard from '../../../lib/components/Leaderboard.svelte';
	import PlayerList from '../../../lib/components/PlayerList.svelte';
	import PlayerSwitcher from '../../../lib/components/PlayerSwitcher.svelte';
	import PromptForm from '../../../lib/components/PromptForm.svelte';
	import PromptList from '../../../lib/components/PromptList.svelte';
	import type { User } from '../../../lib/api/client';
	import {
		ApiError,
		addPrompts,
		deletePrompt,
		getGame,
		togglePromptVote,
		type GameDetails
	} from '../../../lib/api';
	import { getPlayState, toggleCard, type PlayState } from '../../../lib/api/play';
	import { authStore } from '../../../lib/stores/auth';
	import { formatDateTime } from '../../../lib/utils/date';

	let user = $state<User | null>(null);
	let details = $state<GameDetails | null>(null);
	let playState = $state<PlayState | null>(null);
	let selectedPlayerId = $state<number | null>(null);
	let errorMessage = $state('');
	let isLoading = $state(true);
	let isLoadingPlay = $state(false);
	let isSavingPrompts = $state(false);
	let isCopying = $state(false);
	let isCopied = $state(false);
	let promptLines = $state('');
	let pollTimer: ReturnType<typeof setInterval> | null = null;
	let transitionTimer: ReturnType<typeof setTimeout> | null = null;

	const gameId = $derived(Number(page.params.id));
	const status = $derived(playState?.status ?? details?.game.status ?? 'planning');
	const isActive = $derived(playState?.status === 'active');
	const selectedBoard = $derived(
		playState?.boards.find((board) => board.player_id === selectedPlayerId) ?? null
	);

	$effect(() => {
		if ($authStore.loading) return;
		if (!$authStore.user) {
			if ($authStore.error) {
				errorMessage = $authStore.error;
				isLoading = false;
			} else {
				void goto('/login');
			}
			return;
		}
		const id = gameId;
		errorMessage = '';
		details = null;
		playState = null;
		selectedPlayerId = null;
		if (transitionTimer) clearTimeout(transitionTimer);
		transitionTimer = null;
		user = null;
		isLoading = true;
		user = $authStore.user;
		void loadGame(id);
	});

	async function loadGame(id: number) {
		if (!Number.isSafeInteger(id) || id < 1) {
			errorMessage = 'Dieses Spiel wurde nicht gefunden.';
			isLoading = false;
			return;
		}
		try {
			const loadedDetails = await getGame(id);
			if (id !== gameId) return;
			details = loadedDetails;
			if (loadedDetails.game.status !== 'planning') {
				await loadPlayState(id);
			}
		} catch (error) {
			if (id !== gameId) return;
			if (error instanceof ApiError && error.status === 401) {
				await goto('/login');
				return;
			}
			errorMessage =
				error instanceof ApiError && error.status === 404
					? 'Dieses Spiel wurde nicht gefunden oder du bist nicht beigetreten.'
					: 'Das Spiel konnte gerade nicht geladen werden.';
		} finally {
			if (id === gameId) isLoading = false;
		}
	}

	async function loadPlayState(id: number) {
		if (isLoadingPlay) return;
		isLoadingPlay = true;
		try {
			const loadedState = await getPlayState(id);
			if (id !== gameId) return;
			playState = loadedState;
			if (loadedState.status !== 'planning' && transitionTimer) {
				clearTimeout(transitionTimer);
				transitionTimer = null;
			}
			if (
				selectedPlayerId === null ||
				!loadedState.boards.some((board) => board.player_id === selectedPlayerId)
			) {
				selectedPlayerId = user?.id ?? loadedState.boards[0]?.player_id ?? null;
			}
		} catch (error) {
			if (id === gameId) {
				if (error instanceof ApiError && error.status === 401) {
					await goto('/login');
					return;
				}
				errorMessage =
					error instanceof ApiError ? error.message : 'Das Spielfeld konnte nicht geladen werden.';
			}
		} finally {
			isLoadingPlay = false;
		}
	}

	async function countdownComplete() {
		await loadPlayState(gameId);
		if (playState?.status === 'planning' && !transitionTimer) {
			transitionTimer = setTimeout(() => {
				transitionTimer = null;
				void countdownComplete();
			}, 1000);
		}
	}

	async function toggleMyCard(cardId: number) {
		errorMessage = '';
		try {
			playState = await toggleCard(gameId, cardId);
		} catch (error) {
			errorMessage =
				error instanceof ApiError ? error.message : 'Das Feld konnte nicht geändert werden.';
		}
	}

	$effect(() => {
		if (!isActive) return;
		const id = gameId;
		pollTimer = setInterval(() => void loadPlayState(id), 5000);
		return () => {
			if (pollTimer) clearInterval(pollTimer);
			pollTimer = null;
		};
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
		if (transitionTimer) clearTimeout(transitionTimer);
	});

	async function refreshGame() {
		const id = gameId;
		try {
			const loadedDetails = await getGame(id);
			if (id === gameId) details = loadedDetails;
		} catch (error) {
			if (id === gameId) {
				errorMessage =
					error instanceof ApiError ? error.message : 'Das Spiel konnte nicht aktualisiert werden.';
			}
		}
	}

	async function copyInviteCode() {
		if (!details) return;
		errorMessage = '';
		isCopying = true;
		isCopied = false;
		try {
			await navigator.clipboard.writeText(details.game.invite_code);
			isCopied = true;
		} catch {
			errorMessage = 'Der Einladungscode konnte nicht kopiert werden.';
		} finally {
			isCopying = false;
		}
	}

	async function submitPrompts(lines: string) {
		if (!details) return;
		errorMessage = '';
		isSavingPrompts = true;
		try {
			const result = await addPrompts(gameId, lines);
			promptLines = '';
			await refreshGame();
			if (result.added === 0) {
				errorMessage =
					'Es konnten keine Aussagen hinzugefügt werden. Das Limit von 25 ist möglicherweise erreicht.';
			}
		} catch (error) {
			errorMessage =
				error instanceof ApiError
					? error.message
					: 'Die Aussagen konnten nicht gespeichert werden.';
		} finally {
			isSavingPrompts = false;
		}
	}

	async function removePrompt(promptId: number) {
		errorMessage = '';
		try {
			await deletePrompt(gameId, promptId);
			await refreshGame();
		} catch (error) {
			errorMessage =
				error instanceof ApiError ? error.message : 'Die Aussage konnte nicht gelöscht werden.';
		}
	}

	async function toggleVote(promptId: number) {
		errorMessage = '';
		try {
			await togglePromptVote(gameId, promptId);
			await refreshGame();
		} catch (error) {
			errorMessage =
				error instanceof ApiError ? error.message : 'Deine Stimme konnte nicht geändert werden.';
		}
	}
</script>

<svelte:head>
	<title>{details?.game.title ?? 'Spiel'} - Christmas Bingo</title>
</svelte:head>

<section class="mx-auto min-h-[calc(100vh-73px)] max-w-5xl px-5 py-10 sm:py-16">
	{#if isLoading}
		<p class="rounded-2xl bg-white p-6 text-green-900">Spiel wird geladen …</p>
	{:else if details && user}
		<a
			href="/dashboard"
			class="flex items-center gap-2 text-sm font-semibold text-green-900 hover:text-amber-600"
		>
			<ArrowLeft size={18} aria-hidden="true" />
			Zurück zu den Spielen
		</a>
		<div class="mt-5 grid gap-5 lg:grid-cols-[1fr_19rem]">
			<div
				class="rounded-3xl border border-green-900/10 bg-white p-6 shadow-xl shadow-green-950/5 sm:p-9"
			>
				<div class="flex flex-wrap items-start justify-between gap-4">
					<div>
						<h1 class="text-3xl font-black tracking-tight text-red-900 sm:text-4xl">
							{details.game.title}
						</h1>
						<p class="mt-3 text-sm text-red-950/60">
							{formatDateTime(details.game.starts_at)} – {formatDateTime(details.game.ends_at)}
						</p>
					</div>
					<span
						class={`rounded-full px-3 py-1.5 text-sm font-bold ${
							status === 'incomplete'
								? 'bg-red-100 text-red-900'
								: status === 'planning'
									? 'bg-amber-100 text-amber-900'
									: status === 'active'
										? 'bg-green-100 text-green-900'
										: 'bg-red-100 text-red-900'
						}`}
					>
						{status === 'incomplete'
							? 'Unvollständig / Nicht gestartet'
							: status === 'planning'
								? 'Geplant'
								: status === 'active'
									? 'Aktiv'
									: 'Beendet'}
					</span>
				</div>

				{#if status === 'planning'}
					<Countdown startsAt={details.game.starts_at} onComplete={countdownComplete} />
				{/if}

				{#if status === 'planning'}
					<PlayerList players={details.players} />
				{/if}
				{#if status === 'incomplete'}
					<p class="mt-7 rounded-xl bg-red-50 p-4 text-sm font-semibold text-red-900" role="status">
						Das Spiel wurde nicht gestartet, da weniger als 25 Aussagen vorhanden sind ({details
							.prompts.length} / 25).
					</p>
				{/if}
			</div>

			{#if status === 'planning'}
				<aside
					class="rounded-3xl border border-amber-500/30 bg-amber-50/80 p-6 shadow-lg shadow-amber-950/5"
				>
					<h2 class="text-sm font-bold uppercase tracking-[0.14em] text-green-900">
						Einladungscode
					</h2>
					<p class="mt-3 font-mono text-3xl font-black tracking-[0.2em] text-red-900">
						{details.game.invite_code}
					</p>
					<button
						type="button"
						onclick={copyInviteCode}
						disabled={isCopying}
						class="mt-4 flex w-full items-center justify-center gap-2 rounded-xl bg-green-900 px-4 py-3 font-bold text-white hover:bg-green-950 disabled:opacity-60"
					>
						{#if isCopied}
							<Check size={18} aria-hidden="true" />
						{:else}
							<Copy size={18} aria-hidden="true" />
						{/if}
						{isCopying ? 'Wird kopiert …' : 'Code kopieren'}
					</button>
					{#if isCopied}
						<p class="mt-2 text-center text-sm font-semibold text-green-900" role="status">
							Code kopiert
						</p>
					{/if}
				</aside>
			{/if}
		</div>

		{#if errorMessage}
			<p class="mt-5 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-800" role="alert">
				{errorMessage}
			</p>
		{/if}

		{#if status === 'planning'}
			<section
				class="mt-8 rounded-3xl border border-green-900/10 bg-white p-6 shadow-xl shadow-green-950/5 sm:p-9"
			>
				<div class="flex flex-wrap items-end justify-between gap-3">
					<h2 class="text-2xl font-black text-red-900">Aussagen zum Abstimmen</h2>
					<p class="font-bold text-green-900">{details.prompts.length} / 25</p>
				</div>

				{#if details.game.creator_id === user.id}
					<PromptForm
						bind:lines={promptLines}
						saving={isSavingPrompts}
						disabled={details.prompts.length >= 25}
						onsubmit={submitPrompts}
					/>
				{/if}

				<PromptList
					prompts={details.prompts}
					userVotes={details.user_votes}
					canManage={details.game.creator_id === user.id}
					onvote={toggleVote}
					ondelete={removePrompt}
				/>
			</section>
		{:else if status === 'incomplete'}
			<section
				class="mt-8 rounded-3xl border border-green-900/10 bg-white p-6 shadow-xl shadow-green-950/5 sm:p-9"
			>
				<div class="flex flex-wrap items-end justify-between gap-3">
					<h2 class="text-2xl font-black text-red-900">Bisherige Aussagen</h2>
					<p class="font-bold text-green-900">{details.prompts.length} / 25</p>
				</div>
				<PromptList
					prompts={details.prompts}
					userVotes={details.user_votes}
					canManage={false}
					readOnly={true}
					onvote={toggleVote}
					ondelete={removePrompt}
				/>
			</section>
		{:else}
			<section class="mt-8 grid gap-5 lg:grid-cols-[minmax(0,1fr)_20rem]">
				<div class="min-w-0 space-y-4">
					{#if playState && selectedBoard}
						<PlayerSwitcher
							boards={playState.boards}
							{selectedPlayerId}
							onselect={(playerId) => (selectedPlayerId = playerId)}
						/>
						<BingoGrid
							board={selectedBoard}
							status={playState.status}
							isOwnBoard={selectedBoard.player_id === user.id}
							ontoggle={toggleMyCard}
						/>
					{:else if isLoadingPlay}
						<p class="rounded-2xl bg-white p-6 text-green-900">Spielfeld wird geladen …</p>
					{/if}
				</div>
				{#if playState}
					<Leaderboard entries={playState.leaderboard} status={playState.status} />
				{/if}
			</section>
		{/if}
	{:else}
		<div class="mx-auto max-w-xl rounded-2xl bg-white p-8 text-center shadow-xl">
			<p class="text-red-800" role="alert">{errorMessage || 'Dieses Spiel ist nicht verfügbar.'}</p>
			<a href="/dashboard" class="mt-5 inline-block font-bold text-green-900 underline">
				Zum Dashboard
			</a>
		</div>
	{/if}
</section>
