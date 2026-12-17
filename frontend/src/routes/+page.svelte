<script lang="ts">
	import DashboardView from '../lib/components/DashboardView.svelte';
	import { authStore } from '../lib/stores/auth';
</script>

<svelte:head>
	<title>Christmas Bingo</title>
</svelte:head>

{#if $authStore.loading}
	<p class="mx-auto max-w-6xl px-5 py-10 text-green-900">Laden …</p>
{:else if $authStore.user}
	<DashboardView user={$authStore.user} />
{:else}
	<section class="mx-auto flex min-h-[calc(100vh-73px)] max-w-6xl flex-col items-center justify-center gap-8 px-5 py-16 text-center">
		{#if $authStore.error}
			<p class="text-red-800" role="alert">{$authStore.error}</p>
		{/if}
		<h1 class="text-5xl font-black tracking-tight text-red-900 sm:text-6xl">Christmas Bingo</h1>
		<div class="flex flex-col gap-3 sm:flex-row">
			<a href="/register" class="rounded-xl bg-green-900 px-6 py-3.5 text-center font-bold text-white hover:bg-green-950">
				Konto erstellen
			</a>
			<a href="/login" class="rounded-xl border border-red-900/20 bg-white px-6 py-3.5 text-center font-bold text-red-900 hover:bg-red-50">
				Anmelden
			</a>
		</div>
	</section>
{/if}
