<script lang="ts">
	import type { Snippet } from "svelte";
	import Problem from "./Problem.svelte";
	import { task } from "./task.svelte.ts";
	import { words } from "#lib/text.ts";

	/**
	 * A destructive action that names what it does and asks once. With `typed`, the person has to type
	 * that text before the last button works.
	 */
	let { label, confirm, children, onconfirm, typed, disabled = false }: {
		label: string;
		confirm: string;
		children: Snippet;
		onconfirm: () => Promise<unknown>;
		typed?: string;
		disabled?: boolean;
	} = $props();
	const text = words(
		{ cancel: "Cancel", type: (what: string) => `Type ${what} to confirm` },
		{ cancel: "やめる", type: (what: string) => `確認のため ${what} と入力してください` },
	);
	let open = $state(false);
	let entered = $state("");
	let cancel = $state<HTMLButtonElement>();
	const sure = task(async () => {
		await onconfirm();
		open = false;
	});

	function ask() {
		open = true;
		entered = "";
		sure.clear();
		queueMicrotask(() => cancel?.focus());
	}
</script>

{#if open}
	<div class="ask panel" role="group" aria-label={label}>
		<div class="what secondary">{@render children()}</div>
		{#if typed}
			<label class="field">
				<span>{text.now.type(typed)}</span>
				<input class="input" bind:value={entered} autocomplete="off" spellcheck="false" />
			</label>
		{/if}
		<Problem message={sure.failure} />
		<div class="row">
			<button type="button" class="button" bind:this={cancel} onclick={() => (open = false)}>{text.now.cancel}</button>
			<button type="button" class="button danger" disabled={sure.busy || (typed !== undefined && entered !== typed)} onclick={() => sure.run()}>{confirm}</button>
		</div>
	</div>
{:else}
	<button type="button" class="button danger quiet" {disabled} onclick={ask}>{label}</button>
{/if}

<style>
	.ask { display: grid; gap: 12px; border-color: var(--color-negative); background: var(--color-background); max-width: 560px }
	.row { display: flex; flex-wrap: wrap; gap: 8px }
	.button.danger { color: var(--color-negative); border-color: var(--color-negative) }
	.button.danger:hover:not(:disabled) { background: color-mix(in srgb, var(--color-negative) 12%, transparent) }
	.button.danger.quiet { border-color: transparent }
	.what { display: grid; gap: 8px }
</style>
