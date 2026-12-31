<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import type { BotRef } from "@facetline/client";
	import { words } from "#lib/text.ts";
	import Notice from "#lib/ui/Notice.svelte";
	import Emblem from "#lib/ui/Emblem.svelte";

	let { data } = $props();

	const text = words(
		{
			owner: "Owner", staff: "Operator", github: "GitHub profile", games: "Games of this owner", bots: (n: number) => (n === 1 ? "1 bot" : `${n} bots`),
			ladder: (name: string) => `${name} ladder`, standings: "Standings", house: "House bot", none: "This owner has no bots", noneWhy: "Bots appear here once they are registered on a ladder.",
			about: (login: string, n: number) => `${login} on ${BRAND}: ${n === 1 ? "1 bot" : `${n} bots`} in the Splendor AI arena.`,
		},
		{
			owner: "オーナー", staff: "運営", github: "GitHub のプロフィール", games: "このオーナーの対局", bots: (n: number) => `bot ${n} 体`,
			ladder: (name: string) => `${name}部門`, standings: "Ranking", house: "ハウス bot", none: "このオーナーの bot はありません", noneWhy: "部門に登録された bot がここに表示されます。",
			about: (login: string, n: number) => `${BRAND} の ${login}:Splendor AI アリーナで ${n} 体の bot が参戦しています。`,
		},
	);

	const groups = $derived.by(() => {
		const by = new Map<string, BotRef[]>();
		for (const bot of data.bots.toSorted((a, b) => a.name.localeCompare(b.name))) by.set(bot.ladder, [...(by.get(bot.ladder) ?? []), bot]);
		return [...by].sort(([a], [b]) => a.localeCompare(b));
	});
	const title = $derived(`${data.owner.login} · ${BRAND}`);
</script>

<svelte:head>
	<title>{title}</title>
	<meta name="description" content={text.now.about(data.owner.login, data.bots.length)} />
	<meta property="og:title" content={title} />
	<meta property="og:description" content={text.now.about(data.owner.login, data.bots.length)} />
	<meta property="og:type" content="profile" />
</svelte:head>

<div class="page">
	<header>
		{#if data.owner.avatar_url}<img src={data.owner.avatar_url} alt="" width="64" height="64" referrerpolicy="no-referrer" />{:else}<span class="blank" aria-hidden="true">{data.owner.login.slice(0, 1).toUpperCase()}</span>{/if}
		<div class="id">
			<p class="caption">{text.now.owner}</p>
			<h1 class="clip">{data.owner.login}</h1>
			<p class="secondary">{text.now.bots(data.bots.length)}{#if data.owner.staff} <span class="badge">{text.now.staff}</span>{/if}</p>
		</div>
		<nav class="actions">
			<a class="button primary" href="/replays?owner={data.owner.id}">{text.now.games}</a>
			<a class="button" href="https://github.com/{encodeURIComponent(data.owner.login)}" rel="noopener noreferrer">{text.now.github}</a>
		</nav>
	</header>

	{#each groups as [ladder, bots] (ladder)}
		<section>
			<div class="head">
				<h2>{text.now.ladder(ladder.toUpperCase())}</h2>
				<a class="link" href="/standings/{ladder}">{text.now.standings}</a>
			</div>
			<ul>
				{#each bots as bot (bot.id)}
					<li>
						<a class="panel bot" href="/bots/{bot.id}">
							<Emblem bot={bot} size={32} />
							<span class="clip name">{bot.name}</span>
							{#if bot.kind === "house"}<span class="badge">{text.now.house}</span>{/if}
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{:else}
		<Notice title={text.now.none}>{text.now.noneWhy}</Notice>
	{/each}
</div>

<style>
	header { display: flex; flex-wrap: wrap; align-items: center; gap: 16px; padding-bottom: 20px; border-bottom: 1px solid var(--color-divider); margin-bottom: 24px }
	img, .blank { width: 64px; height: 64px; border-radius: 50%; flex: none; background: var(--color-raised) }
	.blank { display: grid; place-items: center; font: 700 28px/1 var(--sans); color: var(--color-secondary) }
	.id { min-width: 0; flex: 1 1 200px }
	.actions { display: flex; flex-wrap: wrap; gap: 8px }
	section + section { margin-top: 32px }
	.head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; margin-bottom: 12px }
	ul { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px }
	.bot { display: flex; align-items: center; gap: 12px; min-height: 56px; padding: 10px 14px; transition: background-color 120ms ease-out }
	.bot:hover { background: var(--color-raised) }
	.name { font: var(--font-label); flex: 1 }
	@media (max-width: 1199px) { ul { grid-template-columns: repeat(2, minmax(0, 1fr)) } }
	@media (max-width: 767px) { ul { grid-template-columns: minmax(0, 1fr) } .actions { width: 100% } .actions .button { flex: 1 } }
</style>
