<script lang="ts">
	import type { BotRef } from "@facetline/client";

	/**
	 * The picture of a bot: its owner's GitHub avatar. House bots, and those whose avatar is missing or does not
	 * load, get a faceted emblem derived from their id. Never shown where names are not public.
	 */
	let { bot, size = 24 }: { bot: BotRef; size?: number } = $props();
	const id = $derived(bot.id), house = $derived(bot.kind === "house");
	let broken = $state<string | null>(null);
	const avatar = $derived.by(() => {
		const url = house || !bot.owner.avatar_url ? null : URL.parse(bot.owner.avatar_url);
		url?.searchParams.set("s", size > 32 ? "128" : "64"); // two sizes, so that pages share what is cached
		return url && url.href !== broken ? url.href : null;
	});

	/** An `onerror` in the markup would be an inline script to the page's policy, and miss what failed before this ran. */
	function watch(img: HTMLImageElement): () => void {
		const fail = () => { broken = img.src; };
		if (img.complete && !img.naturalWidth) fail();
		img.addEventListener("error", fail);
		return () => img.removeEventListener("error", fail);
	}

	const drawn = $derived.by(() => {
		const hash = Math.imul(id ^ 0x9e3779b9, 0x85ebca6b) >>> 0, hue = hash % 360, sides = [4, 5, 6, 8][(hash >>> 9) % 4]!;
		const corner = (i: number, r: number) => {
			const a = (((sides === 4 ? 0 : -90) + (360 * i) / sides) * Math.PI) / 180;
			return `${(16 + r * Math.cos(a)).toFixed(2)} ${(16 + r * Math.sin(a)).toFixed(2)}`;
		};
		const all = Array.from({ length: sides }, (_, i) => i);
		return {
			facets: all.map((i) => ({
				path: `M16 16L${corner(i, 14)}L${corner(i + 1, 14)}Z`,
				tone: house ? `hsl(220 8% ${34 + ((i * 17) % 34)}%)` : `hsl(${hue} 72% ${38 + ((i * 17 + (hash >>> 13)) % 32)}%)`,
			})),
			table: `M${all.map((i) => corner(i, 6.3)).join("L")}Z`,
			light: house ? "hsl(220 8% 74%)" : `hsl(${hue} 80% 76%)`,
		};
	});
</script>

{#if avatar}
	<img src={avatar} alt="" width={size} height={size} loading="lazy" decoding="async" referrerpolicy="no-referrer" {@attach watch} />
{:else}
	<svg width={size} height={size} viewBox="0 0 32 32" aria-hidden="true" style="flex:none">
		{#each drawn.facets as facet, i (i)}<path d={facet.path} fill={facet.tone} />{/each}
		<path d={drawn.table} fill={drawn.light} opacity=".85" />
	</svg>
{/if}

<style>
	img { flex: none; border-radius: 50%; background: var(--color-raised); object-fit: cover }
</style>
