<script lang="ts">
	import { onMount } from 'svelte';
	import './layout.css';
	import favicon from '#lib/assets/favicon.ico';
	import Navbar from '../lib/components/Navbar.svelte';
	import { authStore } from '../lib/stores/auth';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	onMount(() => {
		void authStore.initAuth();
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<meta name="theme-color" content="#7f1d1d" />
	<meta name="description" content="Christmas Bingo" />
</svelte:head>

<div class="min-h-screen bg-cream text-red-950">
	<Navbar />
	<main>{@render children()}</main>
</div>
