<script lang="ts">
	import { goto } from '$app/navigation';
	import { LogIn, LogOut, UserPlus } from '@lucide/svelte';
	import { authStore } from '../stores/auth';

	let isLoggingOut = $state(false);
	let errorMessage = $state('');

	async function signOut() {
		isLoggingOut = true;
		errorMessage = '';
		try {
			await authStore.logout();
			await goto('/');
		} catch {
			errorMessage = 'Abmelden gerade nicht möglich. Bitte versuche es erneut.';
		} finally {
			isLoggingOut = false;
		}
	}
</script>

<header class="border-b border-red-900/10 bg-white/70">
	<nav
		class="mx-auto flex max-w-6xl items-center justify-between px-5 py-4"
		aria-label="Hauptnavigation"
	>
		<a href="/" class="font-bold tracking-tight text-red-900">Christmas Bingo</a>
		{#if !$authStore.loading}
			<div class="flex items-center gap-4">
				{#if $authStore.user}
					<a href="/dashboard" class="text-sm font-semibold text-green-900">
						{$authStore.user.username}
					</a>
					<button
						type="button"
						onclick={signOut}
						disabled={isLoggingOut}
						class="flex items-center cursor-pointer gap-2 text-sm font-semibold text-red-900 disabled:opacity-60"
					>
						<LogOut size={18} aria-hidden="true" />
						<span>{isLoggingOut ? 'Abmeldung …' : 'Abmelden'}</span>
					</button>
				{:else}
					<a href="/login" class="flex items-center gap-2 text-sm font-semibold text-green-900">
						<LogIn size={18} aria-hidden="true" />
						<span>Anmelden</span>
					</a>
					<a href="/register" class="flex items-center gap-2 text-sm font-semibold text-green-900">
						<UserPlus size={18} aria-hidden="true" />
						<span>Registrieren</span>
					</a>
				{/if}
			</div>
		{/if}
	</nav>
	{#if errorMessage}
		<p class="mx-auto max-w-6xl px-5 pb-3 text-right text-sm text-red-800" role="alert">
			{errorMessage}
		</p>
	{/if}
</header>
