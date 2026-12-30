<script lang="ts">
	import Copy from "./Copy.svelte";

	/** A block of code or of JSON that can be copied whole. `what` names it for the copy button. */
	let { code, what, json = false, height }: { code: string; what: string; json?: boolean; height?: number } = $props();

	const pattern = /("(?:[^"\\]|\\.)*")(\s*:)?|\b(?:true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|[{}[\],:]/g;
	const parts = $derived.by(() => {
		if (!json) return [{ text: code, kind: "" }];
		const out: { text: string; kind: string }[] = [];
		let last = 0;
		for (const match of code.matchAll(pattern)) {
			if (match.index > last) out.push({ text: code.slice(last, match.index), kind: "" });
			if (match[1]) {
				out.push({ text: match[1], kind: match[2] ? "key" : "string" });
				if (match[2]) out.push({ text: match[2], kind: "punct" });
			} else out.push({ text: match[0], kind: /^[{}[\],:]$/.test(match[0]) ? "punct" : "literal" });
			last = match.index + match[0].length;
		}
		if (last < code.length) out.push({ text: code.slice(last), kind: "" });
		return out;
	});
</script>

<div class="block">
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<pre tabindex="0" style:max-height={height ? `${height}px` : undefined}><code>{#each parts as part, i (i)}{#if part.kind}<span class={part.kind}>{part.text}</span>{:else}{part.text}{/if}{/each}</code></pre>
	<div class="copy"><Copy value={code} {what} quiet /></div>
</div>

<style>
	.block { position: relative; background: var(--color-background); border: 1px solid var(--color-divider); border-radius: var(--radius-md); min-width: 0 }
	pre { margin: 0; padding: 12px 96px 12px 16px; overflow: auto; font: 500 13px/1.55 ui-monospace, "SF Mono", Menlo, Consolas, monospace; color: var(--color-text); tab-size: 2 }
	.copy { position: absolute; top: 4px; right: 4px; display: flex; align-items: center; gap: 8px; background: var(--color-background); border-radius: var(--radius-md) }
	.copy :global(.button) { min-height: 36px; padding: 0 12px }
	@media (max-width: 599px) {
		pre { padding-right: 16px }
		.copy { position: static; justify-content: flex-end; border-top: 1px solid var(--color-divider); border-radius: 0 0 var(--radius-md) var(--radius-md); padding: 2px 4px }
	}
	.key { color: var(--color-series-two) }
	.string { color: var(--color-text) }
	.literal { color: var(--color-series-three) }
	.punct { color: var(--color-muted) }
</style>
