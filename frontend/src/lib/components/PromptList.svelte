<script lang="ts">
	import { Heart, Trash } from '@lucide/svelte';

	type Prompt = { id: number; text: string; vote_count: number; user_voted: boolean };
	let {
		prompts,
		userVotes,
		canManage,
		readOnly = false,
		onvote,
		ondelete
	}: {
		prompts: Prompt[];
		userVotes: number;
		canManage: boolean;
		readOnly?: boolean;
		onvote: (id: number) => void;
		ondelete: (id: number) => void;
	} = $props();
</script>

{#if prompts.length === 0}
	<p
		class="mt-5 rounded-2xl border border-dashed border-amber-500/50 p-7 text-center font-semibold text-green-900"
	>
		Noch keine Bingo-Aussagen
	</p>
{:else}
	<ul class="mt-5 divide-y divide-red-900/10">
		{#each prompts as prompt (prompt.id)}
			<li class="flex items-center gap-3 py-3">
				<p class="min-w-0 flex-1 text-sm leading-6 text-red-950 sm:text-base">{prompt.text}</p>
				{#if !readOnly && (prompt.user_voted || userVotes < 3)}
					<button
						type="button"
						onclick={() => onvote(prompt.id)}
						aria-label={prompt.user_voted ? 'Stimme zurückziehen' : 'Für diese Aussage stimmen'}
						aria-pressed={prompt.user_voted}
						class={`flex shrink-0 items-center gap-2 rounded-xl border px-3 py-2 text-sm font-bold ${
							prompt.user_voted
								? 'border-red-900 bg-red-900 text-white'
								: 'border-red-900/15 bg-white text-red-900 hover:border-red-900/40 hover:bg-red-50'
						}`}
					>
						<Heart
							size={16}
							fill={prompt.user_voted ? 'currentColor' : 'none'}
							aria-hidden="true"
						/>
						<span>{prompt.vote_count}</span>
					</button>
				{:else}
					<span
						class="flex shrink-0 items-center gap-2 rounded-xl border border-red-900/10 bg-cream px-3 py-2 text-sm font-bold text-red-950/50"
					>
						<Heart size={16} aria-hidden="true" />
						<span>{prompt.vote_count}</span>
					</span>
				{/if}
				{#if canManage && !readOnly}
					<button
						type="button"
						onclick={() => ondelete(prompt.id)}
						aria-label="Aussage löschen"
						class="rounded-lg p-2 text-red-800 hover:bg-red-50 hover:text-red-950"
					>
						<Trash size={18} aria-hidden="true" />
					</button>
				{/if}
			</li>
		{/each}
	</ul>
{/if}
<p class="mt-4 text-xs text-red-950/50">Stimmen: {userVotes} / 3</p>
