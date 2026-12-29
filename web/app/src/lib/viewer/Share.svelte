<script lang="ts">
	import { onMount } from "svelte";
	import { text } from "./words.ts";

	/** A link to the shown position, and the code that puts the same game on another page. */
	let { link, embed, title }: { link: string; embed: string; title: string } = $props();
	let open = $state(false);
	let copied = $state("");
	let root = $state<HTMLDivElement>();
	let timer: ReturnType<typeof setTimeout> | undefined;

	async function copy(what: string, value: string): Promise<void> {
		try { await navigator.clipboard.writeText(value); } catch { return; }
		copied = what;
		clearTimeout(timer);
		timer = setTimeout(() => (copied = ""), 2000);
	}
	const canSend = typeof navigator !== "undefined" && "share" in navigator;
	onMount(() => {
		const away = (e: MouseEvent) => { if (open && root && !root.contains(e.target as Node)) open = false; };
		const key = (e: KeyboardEvent) => { if (e.key === "Escape" && open) { open = false; root?.querySelector("button")?.focus(); } };
		window.addEventListener("click", away); window.addEventListener("keydown", key);
		return () => { window.removeEventListener("click", away); window.removeEventListener("keydown", key); };
	});
</script>

<div class="share" bind:this={root}>
	<button type="button" class="button" aria-expanded={open} aria-controls="share-panel" aria-label={text.now.share} onclick={() => (open = !open)}>
		<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 15V4M8 8l4-4 4 4M5 13v6h14v-6" /></svg><span class="label">{text.now.share}</span></button>
	{#if open}
		<div id="share-panel" class="panel pop" role="group" aria-label={text.now.share}>
			<label class="field"><span>{text.now.shareLink}</span>
				<span class="line"><input class="input" readonly value={link} onfocus={(e) => e.currentTarget.select()} /><button type="button" class="button" onclick={() => copy("link", link)}>{copied === "link" ? text.now.copied : text.now.copy}</button></span>
			</label>
			<label class="field"><span>{text.now.shareEmbed}</span>
				<span class="line"><textarea class="input" readonly rows="3" onfocus={(e) => e.currentTarget.select()}>{embed}</textarea><button type="button" class="button" onclick={() => copy("embed", embed)}>{copied === "embed" ? text.now.copied : text.now.copy}</button></span>
			</label>
			{#if canSend}<button type="button" class="button" onclick={() => navigator.share({ title, url: link }).catch(() => {})}>{text.now.shareSend}</button>{/if}
			<span class="sr" role="status">{copied ? text.now.copied : ""}</span>
		</div>
	{/if}
</div>

<style>
	.share { position: relative }
	@media (max-width: 520px) { .label { display: none } .share :global(.button) { padding: 0 12px } }
	.pop { position: absolute; right: 0; top: calc(100% + 6px); z-index: 15; width: min(440px, calc(100vw - 24px)); display: grid; gap: 12px; background: var(--color-raised) }
	.line { display: flex; gap: 8px; align-items: stretch }
	.line :global(.input) { flex: 1; min-width: 0; font: var(--font-caption); resize: none }
</style>
