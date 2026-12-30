<script lang="ts">
	import { onMount } from "svelte";
	import Copy from "#lib/ui/Copy.svelte";
	import { words } from "#lib/text.ts";
	import Connect from "./Connect.svelte";

	/** A secret that is shown once, with what to do with it. `steps` adds the commands that use it. */
	let { token, title, note, done, steps = false, close }: {
		token: string;
		title: string;
		note: string;
		done: string;
		steps?: boolean;
		close: () => void;
	} = $props();
	const text = words(
		{ once: "Shown once", what: "the token" },
		{ once: "表示はこの 1 回だけ", what: "トークン" },
	);
	onMount(() => {
		const warn = (event: BeforeUnloadEvent) => event.preventDefault();
		addEventListener("beforeunload", warn);
		return () => removeEventListener("beforeunload", warn);
	});
</script>

<section class="panel reveal" aria-labelledby="token-title">
	<div class="head">
		<h2 id="token-title">{title}</h2>
		<span class="badge">{text.now.once}</span>
	</div>
	<p class="secondary">{note}</p>
	<div class="secret">
		<code>{token}</code>
		<Copy value={token} what={text.now.what} />
	</div>
	{#if steps}<Connect {token} />{/if}
	<div><button type="button" class="button primary" onclick={close}>{done}</button></div>
</section>

<style>
	.reveal { display: grid; gap: 16px; border-color: var(--color-primary) }
	.head { display: flex; flex-wrap: wrap; align-items: center; gap: 12px }
	.secret { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; background: var(--color-background); border: 1px solid var(--color-divider); border-radius: var(--radius-md); padding: 8px 8px 8px 16px }
	code { flex: 1 1 280px; min-width: 0; overflow-wrap: anywhere; font: 600 14px/1.5 ui-monospace, "SF Mono", Menlo, Consolas, monospace; user-select: all }
</style>
