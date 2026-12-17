<script lang="ts">
	import { avatarInitials } from '../utils/formatting';

	let { players }: { players: { id: number; username: string }[] } = $props();
</script>

<section class="mt-8">
	<div class="flex items-center justify-between gap-3">
		<h2 class="text-xl font-bold text-green-900">Mitspieler</h2>
		<span class="text-sm text-red-950/55">{players.length} dabei</span>
	</div>
	<div class="mt-3 flex flex-wrap gap-3">
		{#each players as player (player.id)}
			<div
				class="flex items-center gap-2 rounded-full border border-red-900/10 bg-cream py-1.5 pr-3 pl-1.5"
			>
				<span
					class="flex size-9 items-center justify-center rounded-full bg-red-900 text-xs font-black text-white"
				>
					{avatarInitials(player.username)}
				</span>
				<span class="text-sm font-semibold text-red-950">{player.username}</span>
			</div>
		{/each}
	</div>
</section>
