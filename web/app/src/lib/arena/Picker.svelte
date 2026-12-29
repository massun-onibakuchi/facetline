<script module lang="ts">
	import type { BotRef, Owner } from "@gemgate/client";

	export type Pick = { kind: "bot"; bot: BotRef } | { kind: "owner"; owner: Owner } | { kind: "name"; text: string };
</script>

<script lang="ts">
	import { read } from "@gemgate/client";
	import { words } from "#lib/text.ts";
	import Emblem from "#lib/ui/Emblem.svelte";

	let { ladder, pick }: { ladder: string | null; pick: (chosen: Pick) => void } = $props();

	const text = words(
		{
			label: "Bot or owner", hint: "Type a name, then choose a bot or an owner.", placeholder: "Search by bot or owner name",
			name: (q: string) => `Games with “${q}” in a name`, bot: "Bot", owner: "Owner", house: "House bot",
			none: "No bot or owner has this name.", failed: "Suggestions could not be loaded. You can still search by the name as typed.",
			count: (n: number) => (n === 1 ? "1 suggestion" : `${n} suggestions`),
		},
		{
			label: "bot・オーナー", hint: "名前を入力して、bot かオーナーを選びます。", placeholder: "bot 名・オーナー名で検索",
			name: (q: string) => `名前に「${q}」を含む対局`, bot: "bot", owner: "オーナー", house: "ハウス bot",
			none: "この名前の bot もオーナーも見つかりません。", failed: "候補を読み込めませんでした。入力した名前での検索はできます。",
			count: (n: number) => `候補 ${n} 件`,
		},
	);

	const id = $props.id();
	let value = $state("");
	let open = $state(false);
	let bots = $state.raw<BotRef[]>([]);
	let owners = $state.raw<Owner[]>([]);
	let asked = $state("");
	let failed = $state(false);
	let active = $state(-1);
	let timer: ReturnType<typeof setTimeout> | undefined;
	let controller: AbortController | undefined;

	const typed = $derived(value.trim());
	const options = $derived<Pick[]>([
		...(typed ? [{ kind: "name" as const, text: typed }] : []),
		...owners.map((owner) => ({ kind: "owner" as const, owner })),
		...bots.map((bot) => ({ kind: "bot" as const, bot })),
	]);
	const settled = $derived(asked === typed && typed.length >= 2 && !failed);

	function suggest(): void {
		clearTimeout(timer);
		controller?.abort();
		failed = false;
		if (typed.length < 2) { bots = []; owners = []; asked = ""; return; }
		timer = setTimeout(async () => {
			controller = new AbortController();
			const q = typed;
			try {
				const found = await read(fetch, "/v1/search", { query: { q, ladder: ladder ?? undefined }, signal: controller.signal });
				bots = found.bots.slice(0, 8); owners = found.owners.slice(0, 5); asked = q; active = -1;
			} catch (problem) {
				if ((problem as Error).name !== "AbortError") { failed = true; bots = []; owners = []; }
			}
		}, 200);
	}

	function choose(option: Pick | undefined): void {
		if (!option) return;
		clearTimeout(timer);
		controller?.abort();
		pick(option);
		value = ""; bots = []; owners = []; asked = ""; active = -1; open = false;
	}

	function keys(e: KeyboardEvent): void {
		if (e.key === "ArrowDown" || e.key === "ArrowUp") {
			if (!options.length) return;
			e.preventDefault();
			open = true;
			active = (active + (e.key === "ArrowDown" ? 1 : -1) + options.length + (active < 0 && e.key === "ArrowUp" ? 1 : 0)) % options.length;
		} else if (e.key === "Enter") {
			if (typed) { e.preventDefault(); choose(options[active >= 0 ? active : 0]); }
		} else if (e.key === "Escape" && open) {
			e.preventDefault();
			open = false; active = -1;
		}
	}
</script>

<div class="picker">
	<div class="field">
		<label for="{id}-input">{text.now.label}</label>
		<div class="box">
			<input
				id="{id}-input" class="input" type="text" role="combobox" autocomplete="off" maxlength="39" placeholder={text.now.placeholder} aria-describedby="{id}-hint"
				aria-expanded={open && options.length > 0} aria-controls="{id}-list" aria-autocomplete="list" aria-activedescendant={active >= 0 ? `${id}-${active}` : undefined}
				bind:value oninput={() => { open = true; suggest(); }} onkeydown={keys} onfocus={() => (open = typed.length > 0)} onblur={() => { open = false; active = -1; }}
			/>
			<ul id="{id}-list" class="list" role="listbox" aria-label={text.now.label} hidden={!open || options.length === 0}>
				{#each options as option, i (i)}
					<!-- svelte-ignore a11y_click_events_have_key_events -->
					<li id="{id}-{i}" role="option" aria-selected={i === active} class={{ active: i === active }} onmousedown={(e) => e.preventDefault()} onclick={() => choose(option)}>
						{#if option.kind === "name"}
							<span class="what">{text.now.name(option.text)}</span>
						{:else if option.kind === "bot"}
							<Emblem id={option.bot.id} house={option.bot.kind === "house"} size={20} />
							<span class="what clip">{option.bot.name}</span>
							<span class="caption clip">{option.bot.kind === "house" ? text.now.house : text.now.bot} · {option.bot.ladder.toUpperCase()}{option.bot.kind === "user" ? ` · ${option.bot.owner.login}` : ""}</span>
						{:else}
							<span class="what clip">{option.owner.login}</span>
							<span class="caption">{text.now.owner}</span>
						{/if}
					</li>
				{/each}
			</ul>
		</div>
	</div>
	<p id="{id}-hint" class="sr">{text.now.hint}</p>
	<p class="caption note" role="status">
		{#if open && failed}{text.now.failed}{:else if open && typed.length >= 2 && settled && !bots.length && !owners.length}{text.now.none}{:else if open && settled}<span class="sr">{text.now.count(options.length - 1)}</span>{/if}
	</p>
</div>

<style>
	.picker { min-width: 0 }
	.field > label { font: var(--font-label) }
	.box { position: relative }
	.list { position: absolute; z-index: 5; left: 0; right: 0; top: calc(100% + 4px); max-height: 340px; overflow-y: auto; background: var(--color-raised); border: 1px solid var(--color-outline); border-radius: var(--radius-md); padding: 4px }
	li { display: flex; align-items: center; gap: 10px; min-height: 44px; padding: 6px 10px; border-radius: var(--radius-sm); cursor: pointer; min-width: 0 }
	li:hover, li.active { background: var(--color-hover) }
	li.active { outline: 2px solid var(--color-focus); outline-offset: -2px }
	.what { font: var(--font-label) }
	li .caption { margin-left: auto; white-space: nowrap }
	.note { min-height: 0; margin-top: 4px }
	.note:empty { display: none }
</style>
