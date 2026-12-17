<script lang="ts">
	import { Plus } from '@lucide/svelte';

	let {
		lines = $bindable(''),
		saving,
		disabled = false,
		onsubmit
	}: {
		lines?: string;
		saving: boolean;
		disabled?: boolean;
		onsubmit: (lines: string) => void;
	} = $props();

	function submit(event: SubmitEvent) {
		event.preventDefault();
		onsubmit(lines);
	}
</script>

<form onsubmit={submit} class="mt-5 rounded-2xl bg-cream p-4 sm:p-5">
	<label class="block">
		<span class="text-sm font-bold text-red-950">Eine Bingo-Aussage pro Zeile</span>
		<textarea
			bind:value={lines}
			rows="4"
			class="mt-2 w-full resize-y rounded-xl border border-red-900/15 bg-white px-4 py-3 text-sm outline-none focus:border-green-900 focus:ring-4 focus:ring-green-900/10"
		></textarea>
	</label>
	<div class="mt-3 flex flex-wrap items-center justify-between gap-3">
		<span class="text-xs text-red-950/55">Maximal 25 Aussagen</span>
		<button
			type="submit"
			disabled={saving || disabled || !lines.trim()}
			class="flex items-center gap-2 rounded-xl bg-red-900 px-4 py-2.5 text-sm font-bold text-white hover:bg-red-950 disabled:opacity-50"
		>
			<Plus size={16} aria-hidden="true" />
			{saving ? 'Wird gespeichert …' : 'Aussagen hinzufügen'}
		</button>
	</div>
</form>
