<script lang="ts">
	import { Trophy } from '@lucide/svelte';
	import type { LeaderboardEntry } from '../api/play';

	let {
		entries,
		status
	}: { entries: LeaderboardEntry[]; status: 'planning' | 'incomplete' | 'active' | 'finished' } =
		$props();
</script>

<section class="rounded-2xl border border-green-900/10 bg-white p-5">
	<div class="flex items-center justify-between gap-3">
		<h2 class="flex items-center gap-2 text-xl font-black text-red-900">
			<Trophy size={20} aria-hidden="true" />
			Rangliste
		</h2>
		{#if status === 'finished'}
			<span class="text-sm font-bold text-green-900">Spiel beendet</span>
		{/if}
	</div>
	<ol class="mt-4 divide-y divide-red-900/10">
		{#each entries as entry, index (entry.player_id)}
			<li class="flex items-center gap-3 py-3">
				<span class="w-7 font-black text-green-900">{index + 1}.</span>
				<span class="min-w-0 flex-1 truncate font-semibold text-red-950">{entry.username}</span>
				<span class="text-sm text-red-950/65">{entry.bingo_count} Bingo</span>
				<span class="w-16 text-right font-black text-red-900">{entry.score}</span>
			</li>
		{/each}
	</ol>
</section>
