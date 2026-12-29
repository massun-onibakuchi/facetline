<script lang="ts">
	import { read } from "@gemgate/client";
	import type { BotRef, Owner } from "@gemgate/client";
	import { afterNavigate } from "$app/navigation";
	import { words } from "#lib/text.ts";
	import Emblem from "#lib/ui/Emblem.svelte";

	/** A search box for opponents by bot or owner name; each suggestion is a link that adds it to the filters. */
	let { ladder, exclude, href, owners = false, label }: {
		ladder: string;
		exclude: number;
		href: (kind: "bot" | "owner", id: number) => string;
		owners?: boolean;
		label: string;
	} = $props();

	const text = words(
		{ placeholder: "Search opponent or owner", found: (n: number) => `${n} suggestions`, none: "No bot or owner of this name", bots: "Bots", owners: "Owners", failed: "Search is unavailable. Try again." },
		{ placeholder: "対戦相手・オーナーを検索", found: (n: number) => `候補${n}件`, none: "この名前のbotやオーナーはいません", bots: "bot", owners: "オーナー", failed: "検索できません。もう一度お試しください。" },
	);

	let query = $state("");
	let found = $state<{ bots: BotRef[]; owners: Owner[] } | null>(null);
	let failed = $state(false);
	const asked = $derived(query.trim());

	$effect(() => {
		const q = asked;
		found = null;
		failed = false;
		if (q.length < 2) return;
		const control = new AbortController();
		const timer = setTimeout(() => {
			read(fetch, "/v1/search", { query: { q, ladder: ladder as "2p" }, signal: control.signal })
				.then((answer) => { found = { bots: answer.bots.filter((b) => b.id !== exclude && b.ladder === ladder), owners: answer.owners }; })
				.catch((error: unknown) => { if (!(error instanceof DOMException)) failed = true; });
		}, 250);
		return () => { clearTimeout(timer); control.abort(); };
	});
	afterNavigate(() => { query = ""; });
</script>

<div class="picker" data-sveltekit-reset="false">
	<input class="input" type="search" bind:value={query} placeholder={text.now.placeholder} aria-label={label} autocomplete="off" maxlength="39" />
	{#if asked.length >= 2 && (found || failed)}
		<div class="results">
			{#if failed}
				<p class="caption" role="status">{text.now.failed}</p>
			{:else if found && !found.bots.length && !(owners && found.owners.length)}
				<p class="caption" role="status">{text.now.none}</p>
			{:else if found}
				<p class="sr" role="status">{text.now.found(found.bots.length + (owners ? found.owners.length : 0))}</p>
				<ul>
					{#each found.bots as b (b.id)}
						<li><a href={href("bot", b.id)}><Emblem id={b.id} house={b.kind === "house"} size={20} /><span class="clip">{b.name}</span><span class="muted clip">@{b.owner.login}</span></a></li>
					{/each}
					{#if owners}
						{#each found.owners as o (o.id)}
							<li><a href={href("owner", o.id)}><span class="owner clip">@{o.login}</span><span class="badge">{text.now.owners}</span></a></li>
						{/each}
					{/if}
				</ul>
			{/if}
		</div>
	{/if}
</div>

<style>
	.picker { position: relative; min-width: 0 }
	.results { position: absolute; z-index: 6; left: 0; right: 0; top: calc(100% + 4px); max-height: 320px; overflow-y: auto; background: var(--color-raised); border: 1px solid var(--color-divider); border-radius: var(--radius-md); padding: 4px }
	.results p { padding: 12px }
	li a { display: flex; align-items: center; gap: 10px; min-height: 44px; padding: 0 12px; border-radius: var(--radius-sm) }
	li a:hover { background: var(--color-hover) }
</style>
