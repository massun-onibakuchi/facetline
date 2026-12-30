<script lang="ts">
	import { words } from "#lib/text.ts";

	/** Puts a value on the clipboard. `what` names it for people who cannot see the button's surroundings. */
	let { value, what, quiet = false }: { value: string; what: string; quiet?: boolean } = $props();
	const text = words(
		{ copy: "Copy", copied: "Copied", to: (what: string) => `Copy ${what}`, failed: "Could not copy. Select the text instead." },
		{ copy: "コピー", copied: "コピーしました", to: (what: string) => `${what}をコピー`, failed: "コピーできませんでした。文字を選択してコピーしてください。" },
	);
	let state = $state<"idle" | "done" | "failed">("idle");
	let timer: ReturnType<typeof setTimeout> | undefined;

	async function copy() {
		try {
			await navigator.clipboard.writeText(value);
			state = "done";
		} catch {
			state = "failed";
		}
		clearTimeout(timer);
		timer = setTimeout(() => (state = "idle"), 2500);
	}
</script>

<button type="button" class={["button", quiet && "quiet"]} onclick={copy} aria-label={text.now.to(what)}>{state === "done" ? text.now.copied : text.now.copy}</button>
<span class="sr" role="status">{state === "done" ? text.now.copied : state === "failed" ? text.now.failed : ""}</span>
{#if state === "failed"}<span class="caption">{text.now.failed}</span>{/if}
