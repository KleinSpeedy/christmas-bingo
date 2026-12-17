<script lang="ts">
	import type { PlayBoard } from '../api/play';
	import { avatarInitials } from '../utils/formatting';

	let {
		boards,
		selectedPlayerId,
		onselect
	}: {
		boards: PlayBoard[];
		selectedPlayerId: number | null;
		onselect: (playerId: number) => void;
	} = $props();
</script>

<nav class="flex gap-2 overflow-x-auto py-1" aria-label="Spieler-Boards">
	{#each boards as board (board.player_id)}
		<button
			type="button"
			onclick={() => onselect(board.player_id)}
			aria-pressed={selectedPlayerId === board.player_id}
			class={`flex shrink-0 items-center gap-2 rounded-full border px-3 py-2 text-sm font-semibold ${
				selectedPlayerId === board.player_id
					? 'border-green-900 bg-green-900 text-white'
					: 'border-green-900/15 bg-white text-green-900 hover:bg-green-50'
			}`}
		>
			<span
				class="flex size-8 items-center justify-center rounded-full bg-red-900 text-xs font-black text-white"
			>
				{avatarInitials(board.username)}
			</span>
			{board.username}
		</button>
	{/each}
</nav>
