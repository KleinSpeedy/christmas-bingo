<script lang="ts">
	import { goto } from '$app/navigation';
	import { ApiError, register } from '../../lib/api';

	let username = $state('');
	let password = $state('');
	let passwordRepeat = $state('');
	let errorMessage = $state('');
	let isSubmitting = $state(false);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		errorMessage = '';
		if (password !== passwordRepeat) {
			errorMessage = 'Die Passwörter stimmen nicht überein.';
			return;
		}

		isSubmitting = true;
		try {
			await register(username, password);
			await goto('/dashboard');
		} catch (error) {
			errorMessage =
				error instanceof ApiError
					? error.message
					: 'Registrierung gerade nicht möglich. Bitte versuche es erneut.';
		} finally {
			isSubmitting = false;
		}
	}
</script>

<svelte:head>
	<title>Registrieren – Christmas Bingo</title>
</svelte:head>

<section class="mx-auto flex min-h-[calc(100vh-73px)] max-w-6xl items-center justify-center px-5 py-12">
	<div class="w-full max-w-md rounded-3xl border border-green-900/10 bg-white/85 p-7 shadow-xl shadow-green-950/5 sm:p-10">
		<a href="/" class="text-sm font-semibold text-green-900 hover:text-amber-600">← Zur Startseite</a>
		<div class="mt-7">
			<p class="text-sm font-bold uppercase tracking-[0.18em] text-green-900">Dabei sein</p>
			<h1 class="mt-2 text-3xl font-black tracking-tight text-red-900">Dein Platz am Spieltisch.</h1>
			<p class="mt-3 text-sm leading-6 text-red-950/65">Erstelle dein Konto – ganz ohne E-Mail-Adresse.</p>
		</div>

		<form class="mt-8 space-y-4" onsubmit={submit}>
			<label class="block space-y-2">
				<span class="text-sm font-semibold text-red-950">Username</span>
				<input
					bind:value={username}
					autocomplete="username"
					required
					minlength="3"
					maxlength="32"
					class="w-full rounded-xl border border-red-900/15 bg-cream px-4 py-3 text-red-950 outline-none transition placeholder:text-red-950/35 focus:border-green-900 focus:ring-4 focus:ring-green-900/10"
					placeholder="Dein Username"
				/>
			</label>
			<label class="block space-y-2">
				<span class="text-sm font-semibold text-red-950">Passwort</span>
				<input
					bind:value={password}
					type="password"
					autocomplete="new-password"
					required
					minlength="8"
					maxlength="72"
					class="w-full rounded-xl border border-red-900/15 bg-cream px-4 py-3 text-red-950 outline-none transition placeholder:text-red-950/35 focus:border-green-900 focus:ring-4 focus:ring-green-900/10"
					placeholder="Mindestens 8 Zeichen"
				/>
			</label>
			<label class="block space-y-2">
				<span class="text-sm font-semibold text-red-950">Passwort wiederholen</span>
				<input
					bind:value={passwordRepeat}
					type="password"
					autocomplete="new-password"
					required
					minlength="8"
					maxlength="72"
					class="w-full rounded-xl border border-red-900/15 bg-cream px-4 py-3 text-red-950 outline-none transition placeholder:text-red-950/35 focus:border-green-900 focus:ring-4 focus:ring-green-900/10"
					placeholder="Passwort erneut eingeben"
				/>
			</label>
			{#if errorMessage}
				<p class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-800" role="alert">{errorMessage}</p>
			{/if}
			<button
				type="submit"
				disabled={isSubmitting}
				class="w-full rounded-xl bg-green-900 px-5 py-3.5 font-bold text-white shadow-lg shadow-green-950/10 transition hover:-translate-y-0.5 hover:bg-green-950 focus:outline-none focus:ring-4 focus:ring-green-800/25 disabled:cursor-wait disabled:opacity-60"
			>
				{isSubmitting ? 'Konto wird erstellt …' : 'Konto erstellen'}
			</button>
		</form>
		<p class="mt-6 text-center text-sm text-red-950/65">
			Du hast schon ein Konto?
			<a href="/login" class="font-bold text-green-900 hover:text-amber-600">Anmelden</a>
		</p>
	</div>
</section>
