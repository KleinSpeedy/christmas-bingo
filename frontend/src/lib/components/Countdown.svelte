<script lang="ts">
	import { onMount } from 'svelte';
	import { countdownParts, secondsUntil } from '../utils/formatting';

	let { startsAt, onComplete }: { startsAt: string; onComplete?: () => void } = $props();
	let remainingSeconds = $state(0);
	let parts = $derived(countdownParts(remainingSeconds));

	onMount(() => {
		let completed = false;
		const update = () => {
			remainingSeconds = secondsUntil(startsAt);
			if (remainingSeconds === 0 && !completed) {
				completed = true;
				onComplete?.();
			}
		};
		update();
		const timer = setInterval(update, 1000);
		return () => clearInterval(timer);
	});
</script>

<section class="mt-7 rounded-2xl bg-green-900 p-5 text-white sm:p-6" aria-label="Countdown">
	{#if remainingSeconds > 0}
		<div class="grid grid-cols-4 gap-2 text-center">
			<div class="rounded-xl bg-white/10 p-3">
				<span class="block text-2xl font-black sm:text-3xl">{parts.days}</span>
				<span class="text-xs text-white/75">Tage</span>
			</div>
			<div class="rounded-xl bg-white/10 p-3">
				<span class="block text-2xl font-black sm:text-3xl">{parts.hours}</span>
				<span class="text-xs text-white/75">Stunden</span>
			</div>
			<div class="rounded-xl bg-white/10 p-3">
				<span class="block text-2xl font-black sm:text-3xl">{parts.minutes}</span>
				<span class="text-xs text-white/75">Minuten</span>
			</div>
			<div class="rounded-xl bg-white/10 p-3">
				<span class="block text-2xl font-black sm:text-3xl">{parts.seconds}</span>
				<span class="text-xs text-white/75">Sekunden</span>
			</div>
		</div>
	{:else}
		<p class="text-xl font-bold">Startzeit erreicht</p>
	{/if}
</section>
