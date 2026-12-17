<script lang="ts">
	import type { PlayBoard, PlayCard } from '../api/play';
	import { winningIndexes } from '../utils/bingo';

	let {
		board,
		status,
		isOwnBoard,
		ontoggle
	}: {
		board: PlayBoard;
		status: 'planning' | 'incomplete' | 'active' | 'finished';
		isOwnBoard: boolean;
		ontoggle: (cardId: number) => void;
	} = $props();

	let winners = $derived(new Set(winningIndexes(board.cards)));
	let cards = $derived([...board.cards].sort((a, b) => a.position - b.position));

	function cardClass(card: PlayCard) {
		return [
			'flex aspect-square min-w-0 flex-col justify-between rounded-xl border p-2 text-left text-xs sm:p-3 sm:text-sm',
			card.checked
				? 'border-green-900 bg-green-900 text-white'
				: 'border-red-900/15 bg-white text-red-950',
			winners.has(card.position) ? 'ring-2 ring-amber-500 ring-offset-1' : '',
			isOwnBoard && status === 'active' ? 'cursor-pointer hover:border-green-900' : 'cursor-default'
		].join(' ');
	}
</script>

<section class="rounded-2xl border border-green-900/10 bg-white p-4 sm:p-6">
	<div class="mb-4 flex items-center justify-between gap-3">
		<h2 class="text-xl font-black text-red-900">{board.username}</h2>
		<p class="text-sm font-bold text-green-900">{board.bingo_count} Bingo · {board.score} Punkte</p>
	</div>
	{#if cards.length !== 25}
		<p class="rounded-xl bg-amber-50 p-4 text-sm font-semibold text-red-950">
			Das Spielfeld ist noch nicht verfügbar.
		</p>
	{:else}
		<div class="grid grid-cols-5 gap-1.5 sm:gap-2">
			{#each cards as card (card.id)}
				<button
					type="button"
					onclick={() => ontoggle(card.id)}
					disabled={!isOwnBoard || status !== 'active'}
					aria-pressed={card.checked}
					class={cardClass(card)}
				>
					<span class="line-clamp-4 wrap-break-words">{card.prompt_text}</span>
					<span class={`mt-1 text-[10px] ${card.checked ? 'text-white/75' : 'text-red-950/50'}`}>
						{card.vote_count} Stimmen
					</span>
				</button>
			{/each}
		</div>
	{/if}
</section>
