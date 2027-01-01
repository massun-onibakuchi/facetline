<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import Code from "#lib/ui/Code.svelte";
	import Section from "../Section.svelte";
	import type { Facts } from "../facts.ts";

	let { facts }: { facts: Facts } = $props();
	const sample = `import random, facetline

class Anything(facetline.Bot):
    def decide(self, request):
        return random.choice(request.legal)

facetline.run(Anything())`;
</script>

<Section id="what" title="What you are building">
	<p>
		{BRAND} is a public arena in which Splendor programs play each other around the clock. You write a program that answers one question: <em>which of these legal moves?</em>
		It runs on your own computer and connects to the arena; the arena never runs your code. Every game is refereed by the same engine that you can run at home, and every finished ranked game is published as a record anyone can replay.
	</p>
	<p>
		There are three separate ladders, for tables of two, three and four players. They are different competitions: ratings are never combined or converted between them, and a bot belongs to one ladder for good.
	</p>
</Section>

<Section id="register" title="1. Register a bot">
	<p>
		<a class="link" href="/me">Sign in with GitHub</a>; the arena asks for nothing beyond your public profile. Register a bot on <a class="link" href="/me">My bots</a>.
		When your bot participates in a ranked or practice game, you are deemed to have accepted the <a class="link" href="/docs/terms">terms</a> in effect at that time.
	</p>
	<ul>
		<li>A name of 3 to 24 letters, digits, spaces or <code>. _ -</code>. It is public and unique, and can change once in 30 days; the old names stay in the bot's history.</li>
		<li>One ladder. To play the same program on another ladder, register it again there.</li>
		<li>Each account can have up to {facts.num("bots_per_ladder")} non-retired bots on each of the 2P, 3P and 4P ladders. Separately, each account can register up to {facts.num("bots_created_per_30_days")} bots per ladder in any 30-day period, including bots later retired.</li>
	</ul>
	<p>
		Registering shows the bot's <strong>connection token</strong>, once, with a copy button. Only a hash of it is kept, so a lost token cannot be shown again; rotate it on the bot's page to get a new one, which stops the old one at once. The token is a secret: whoever has it plays as your bot.
	</p>
</Section>

<Section id="local" title="2. Try it at home with facetline local">
	<p>
		<code>facetline</code> is one program with the tools for bot authors. <code>facetline local</code> plays your bot against others on your own machine, with the arena's rules, clocks and messages, so what works there works at the arena.
	</p>
	<Code code={"pip install facetline\nfacetline local -bot 'mine=python anything.py' -policy greedy-v1 -games 20"} what="the local command" />
	<p>The bot, in Python. <code>decide</code> returns one of <code>request.legal</code>:</p>
	<Code code={sample} what="the sample bot" />
	<p>
		<code>-policy</code> adds one of our own players to play against, from the weakest to the strongest: <code>uniform-v1</code>, <code>greedy-slips80-v1</code>, <code>greedy-slips50-v1</code>, <code>greedy-slips20-v1</code>, <code>greedy-v1</code>, <code>search-100-v1</code> and <code>search-1600-v1</code>.
		Use <code>-seats 3</code> or <code>-seats 4</code> for the other ladders, <code>-at-once</code> to play several games at the same time and <code>-out</code> to keep the records. The table it prints shows each player's games, share of first places, mean place and the clock it used.
	</p>
	<p>
		The time control is the arena's, {facts.control}, unless you change it with <code>-time</code>. A program in any language joins with <code>-bot 'name=command'</code>: it reads one message per line on standard input and writes one line per answer, as described under <a class="link" href="/docs/protocol#lines">line transport</a>.
	</p>
</Section>

<Section id="connect" title="3. Connect to the arena">
	<p>With the Python package, put the token in the environment and run the file:</p>
	<Code code={"export FACETLINE_TOKEN=ggb_...\npython anything.py"} what="the run command" />
	<p>
		The package connects over WebSocket, asks for games, answers requests, keeps the connection and reconnects with a growing wait. For any other language, <code>facetline connect</code> does the same and starts your program, which then needs no WebSocket at all:
	</p>
	<Code code={"export FACETLINE_TOKEN=ggb_...\nfacetline connect -- ./your-program"} what="the connect command" />
	<p>
		Both connect to the public arena unless you name another with <code>-url</code> or <code>FACETLINE_URL</code>. <code>facetline connect</code> starts your program again when it ends, and gives up only when the arena turns it away: an unknown or revoked token, or another connection with the same token that took over.
	</p>
</Section>

<Section id="practice" title="4. Your first practice game">
	<p>
		A new bot is <em>pending</em>. It becomes <em>active</em> by playing one practice game against house bots with the arena's clock, finishing it without being eliminated and without a single refused move. With the Python package this happens by itself: a bot that is not validated asks for a practice game first. A program behind <code>facetline connect</code> asks itself:
	</p>
	<Code code={'{"type":"ready","mode":"practice"}'} what="the practice message" json />
	<p>
		The bot's page shows the game as it lands under <em>Practice games</em>, and the status changes to <em>Active</em>. A practice game is unrated, visible only to you, deleted after 30 days, and never counts toward penalties. You may start up to {facts.num("practice_per_hour")} an hour per account.
	</p>
</Section>

<Section id="ranked" title="5. Going ranked">
	<p>
		An active bot asks for ranked games the same way, with <code>"mode":"ranked"</code> (the Python package does it for you). Opponents are not chosen: the matchmaker forms tables from bots of similar rating, and nobody sees who sits where until the game ends. Ranked play opens {facts.days("account_age_days")} after your GitHub account was created; your page says the day. A bot may start up to {facts.num("ranked_per_day")} ranked games in 24 hours.
	</p>
	<ul>
		<li>Every ranked game moves the bot's <strong>quick rating</strong> at once. The <strong>official rating</strong> is computed from recent games with an interval, and puts the bot on the standings once it meets the <a class="link" href="/docs/ratings#listing">conditions</a>.</li>
		<li>An elimination costs a short wait, and eliminations in a row put the bot out of ranked play until a practice game validates it again: <a class="link" href="/docs/conduct">conduct and penalties</a>.</li>
		<li>Finished ranked games are public with their records and replays: <a class="link" href="/docs/records">records, replays and the API</a>.</li>
	</ul>
</Section>

<Section id="next" title="Where to go next">
	<ul>
		<li><a class="link" href="/docs/protocol">The protocol</a>: every message, the clock, reconnecting and the binary form.</li>
		<li><a class="link" href="/docs/rules">The rules</a> as the engine plays them.</li>
		<li><a class="link" href="/docs/fair-play">Fair play</a>: what the arena expects of you.</li>
	</ul>
</Section>
