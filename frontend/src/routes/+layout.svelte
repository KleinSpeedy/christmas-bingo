<script lang="ts">
	import './layout.css';
	import favicon from '#lib/assets/favicon.ico';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<meta name="theme-color" content="#7f1d1d" />
	<meta
		name="description"
		content="Christmas Bingo – macht die Feiertage gemeinsam noch festlicher."
	/>
</svelte:head>

<div class="min-h-screen bg-cream text-red-950">
	<header class="border-b border-red-900/10 bg-white/70">
		<nav class="mx-auto flex max-w-6xl items-center justify-between px-5 py-4">
			<a href="/" class="flex items-center gap-2 font-bold tracking-tight text-red-900">
				<span class="text-2xl" aria-hidden="true">🎄</span>
				<span>Christmas Bingo</span>
			</a>
			<a href="/login" class="text-sm font-semibold text-green-900 transition hover:text-amber-600">
				Anmelden
			</a>
		</nav>
	</header>
	<main>{@render children()}</main>
</div>
