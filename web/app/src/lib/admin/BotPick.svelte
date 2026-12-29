<script lang="ts">
	import { type BotProfile, read } from "@gemgate/client";
	import { words } from "#lib/text.ts";
	import Emblem from "#lib/ui/Emblem.svelte";
	import Problem from "#lib/ui/Problem.svelte";
	import { task } from "#lib/ui/task.svelte.ts";

	/** Chooses one bot, by its number or by searching its name, and shows what it is before anything is done to it. */
	let { value = $bindable(null) }: { value: BotProfile | null } = $props();
	const text = words(
		{
			label: "Bot",
			hint: "A number, or a name to search for.",
			find: "Find",
			pick: "Choose",
			none: "No bot matches.",
			change: "Choose another",
			selected: "Chosen bot",
			description: "Description (self-reported)",
			address: "Address (self-reported)",
			empty: "empty",
			owner: "Owner",
		},
		{
			label: "bot",
			hint: "番号、または検索する名前。",
			find: "探す",
			pick: "選ぶ",
			none: "該当する bot がありません。",
			change: "選び直す",
			selected: "選んだ bot",
			description: "説明（自己申告）",
			address: "アドレス（自己申告）",
			empty: "空",
			owner: "オーナー",
		},
	);
	let query = $state("");
	let found = $state<{ id: number; name: string; ladder: string; owner: string }[] | null>(null);
	async function choose(id: number) {
		value = await read(fetch, "/v1/bots/{bot_id}", { params: { bot_id: id } });
		found = null;
	}
	const pick = task(choose);
	const find = task(async () => {
		const typed = query.trim();
		if (/^\d+$/.test(typed)) return choose(Number(typed));
		found = (await read(fetch, "/v1/search", { query: { q: typed } })).bots.map((b) => ({ id: b.id, name: b.name, ladder: b.ladder, owner: b.owner.login }));
	});
	const failure = $derived(find.failure || pick.failure);
</script>

<div class="pick">
	{#if value}
		<div class="chosen" role="group" aria-label={text.now.selected}>
			<div class="top">
				<Emblem id={value.bot.id} house={value.bot.kind === "house"} size={24} />
				<strong>{value.bot.name}</strong>
				<span class="caption">#{value.bot.id} · {value.bot.ladder.toUpperCase()} · {text.now.owner} <a class="link" href="/admin/accounts?account={value.bot.owner.id}">{value.bot.owner.login}</a></span>
			</div>
			<dl class="facts">
				<div><dt>{text.now.description}</dt><dd>{value.description || text.now.empty}</dd></div>
				<div><dt>{text.now.address}</dt><dd>{value.url || text.now.empty}</dd></div>
			</dl>
			<div><button type="button" class="button quiet" onclick={() => (value = null)}>{text.now.change}</button></div>
		</div>
	{:else}
		<div class="field">
			<label for="bot-pick"><span class="label">{text.now.label}</span></label>
			<div class="row">
				<input id="bot-pick" class="input" bind:value={query} aria-describedby="bot-pick-hint" onkeydown={(event) => { if (event.key === "Enter") { event.preventDefault(); void find.run(); } }} />
				<button type="button" class="button" disabled={find.busy || query.trim().length < 1} onclick={() => find.run()}>{text.now.find}</button>
			</div>
			<span class="caption" id="bot-pick-hint">{text.now.hint}</span>
		</div>
		<Problem message={failure} />
		{#if found}
			{#if found.length === 0}
				<p class="caption">{text.now.none}</p>
			{:else}
				<ul>
					{#each found as bot (bot.id)}
						<li><span>{bot.name} <span class="caption">#{bot.id} · {bot.ladder.toUpperCase()} · {bot.owner}</span></span><button type="button" class="button quiet" onclick={() => pick.run(bot.id)}>{text.now.pick}</button></li>
					{/each}
				</ul>
			{/if}
		{/if}
	{/if}
</div>

<style>
	.pick { display: grid; gap: 8px }
	.row { display: flex; gap: 8px }
	.label { font: var(--font-label) }
	.chosen { display: grid; gap: 8px; padding: 12px; border: 1px solid var(--color-divider); border-radius: var(--radius-md) }
	.top { display: flex; flex-wrap: wrap; align-items: center; gap: 8px }
	.facts { display: grid; gap: 4px }
	.facts div { display: grid; gap: 2px }
	.facts dt { color: var(--color-muted); font: var(--font-caption) }
	.facts dd { overflow-wrap: anywhere }
	li { display: flex; align-items: center; justify-content: space-between; gap: 8px; min-height: 44px }
</style>
