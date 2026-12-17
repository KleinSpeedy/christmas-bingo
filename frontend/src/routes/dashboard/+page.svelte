<script lang="ts">
	import { goto } from '$app/navigation';
	import DashboardView from '../../lib/components/DashboardView.svelte';
	import { authStore } from '../../lib/stores/auth';

	$effect(() => {
		if (!$authStore.loading && !$authStore.user && !$authStore.error) {
			void goto('/login');
		}
	});
</script>

{#if $authStore.loading}
	<p class="mx-auto max-w-6xl px-5 py-10 text-green-900">Laden …</p>
{:else if $authStore.error}
	<p class="mx-auto max-w-6xl px-5 py-10 text-red-800" role="alert">{$authStore.error}</p>
{:else if $authStore.user}
	<DashboardView user={$authStore.user} />
{/if}
