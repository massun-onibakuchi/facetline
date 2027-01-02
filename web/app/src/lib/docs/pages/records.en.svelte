<script lang="ts">
	import type { Facts } from "../facts.ts";
	import { page } from "$app/state";
	import Code from "#lib/ui/Code.svelte";
	import Section from "../Section.svelte";

	const origin = $derived(page.url.origin);
	const fetchRecord = $derived(`curl -L ${origin}/v1/games/123/record -o 123.json\nfacetline replay 123.json\nfacetline replay -seat 0 123.json > seat0.jsonl\nFACETLINE_LINES=1 python bot.py < seat0.jsonl   # the moves your bot would make`);
	const standings = $derived(`curl ${origin}/v1/ladders/2p/standings`);
	const games = $derived(`curl "${origin}/v1/games?ladder=2p&limit=10"`);
	const personal = $derived(`curl -H "Authorization: Bearer $FACETLINE_API_TOKEN" ${origin}/v1/me/bots`);

	// These pages quote no numbers.
	let {}: { facts?: Facts } = $props();
</script>

<Section id="files" title="The files of a game">
	<p>
		Finished ranked games are published under <a class="link" href="/docs/terms#records">CC BY 4.0</a>. The files are on the data host; the API operations for them answer with a redirect, so follow redirects. A game is published only after its record has passed a replay verification by the engine.
	</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>File</th><th>What it is</th><th>API</th></tr></thead>
			<tbody>
				<tr><td>Record <code>facetline-record-v1</code></td><td>The game as its referee kept it: the outcome of the secret shuffle (<code>setup</code>), every submitted move in order, the eliminations and the result. Replaying it needs no random numbers, only the rules. The arena adds the game's number, ladder, place in the result log, times, the bot in each seat and the stand-in policy. Names, rating changes and void marks are not in the file; the API has them.</td><td><code>GET /v1/games/{"{id}"}/record</code></td></tr>
				<tr><td>Replay bundle <code>facetline-replay-v1</code></td><td>Everything a viewer needs to replay without knowing the rules: the position before the first step, every public step with its events and clocks, the cards that were reserved unseen, and the result. It holds no names.</td><td><code>GET /v1/games/{"{id}"}/replay</code></td></tr>
				<tr><td>Reports <code>facetline-reports-v1</code></td><td>The analysis the bots attached to their moves, published only after the game and kept for 400 days. Not found while the game is live, after that time, or when no seat reported.</td><td><code>GET /v1/games/{"{id}"}/reports</code></td></tr>
				<tr><td>Catalog</td><td>The cards and nobles of a ruleset, immutable under its SHA-256 digest, which every ruleset names.</td><td>the link in <code>ruleset.catalog</code></td></tr>
				<tr><td>Daily archive</td><td>The records and facts of a ladder's day, with a digest and size.</td><td><code>GET /v1/archives</code></td></tr>
			</tbody>
		</table>
	</div>
	<p>Ranked games are public with their players once they finish. Practice games are private to their owner, are deleted after 30 days, and are reached through <code>/v1/me/games/{"{id}"}</code> with the owner's session or a personal API token. A live ranked game never shows who sits in it.</p>
	<p>
		<code>facetline replay</code> checks a record, with the engine, and prints its result; it takes a file, an address, or <code>-</code> for standard input. With <code>-bundle</code> it writes the replay bundle instead. With <code>-seat 0</code> it writes what the first seat was told, message by message, so a bot can go through a finished game as if it were played.
	</p>
	<Code code={fetchRecord} what="the replay commands" />
</Section>

<Section id="api" title="The public API">
	<p>
		Everything the web app shows comes from this API, and none of it needs an account. It is a JSON API under <code>/v1</code>; every answer is shared by the CDN and carries <code>ETag</code> and <code>Cache-Control</code>, and any origin may read it from a browser.
	</p>
	<ul>
		<li>Seats are 0-based; times are RFC 3339 in UTC. Ratings are points on one scale per ladder and never comparable across ladders.</li>
		<li>A list pages with an opaque <code>cursor</code>; <code>next</code> is null on the last page.</li>
		<li>Unknown query parameters are refused with 400.</li>
		<li>Errors are RFC 9457 problem documents; their <code>code</code> is stable, their text is not.</li>
		<li>Rate limits are reported in <code>RateLimit-Limit</code>, <code>RateLimit-Remaining</code> and <code>RateLimit-Reset</code>. A refused request gets 429 and <code>Retry-After</code>.</li>
		<li>Public answers never reveal who sits in a live ranked game, who is queued or connected, or that a practice game exists.</li>
	</ul>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>Read</th><th>Path</th></tr></thead>
			<tbody>
				<tr><td>Service state, queue and live counts</td><td><code>/v1/status</code></td></tr>
				<tr><td>Ladders: ruleset, time control, anchor, current run</td><td><code>/v1/ladders</code></td></tr>
				<tr><td>Standings; provisional bots; house bots</td><td><code>/v1/ladders/{"{ladder}"}/standings</code>, <code>…/standings/provisional</code>, <code>…/standings/house</code></td></tr>
				<tr><td>Rating history, head-to-head, rating health, recomputations</td><td><code>/v1/ladders/{"{ladder}"}/rating-history</code>, <code>…/quick-rating-history</code>, <code>…/head-to-head</code>, <code>…/rating-health</code>, <code>…/recomputations</code></td></tr>
				<tr><td>Finished games, with filters</td><td><code>/v1/games</code></td></tr>
				<tr><td>A game, its files and its position</td><td><code>/v1/games/{"{id}"}</code>, <code>…/record</code>, <code>…/replay</code>, <code>…/reports</code>, <code>…/snapshot</code></td></tr>
				<tr><td>A bot: profile, games, ratings, activity, statistics, style</td><td><code>/v1/bots/{"{id}"}</code>, <code>…/games</code>, <code>…/ratings</code>, <code>…/activity</code>, <code>…/stats</code>, <code>…/style</code></td></tr>
				<tr><td>An owner and their bots; search by name</td><td><code>/v1/owners/{"{id}"}</code>, <code>/v1/search</code></td></tr>
				<tr><td>Settings in force with their history; announcements; archives</td><td><code>/v1/settings</code>, <code>/v1/announcements</code>, <code>/v1/archives</code></td></tr>
				<tr><td>Live: the arena grid and one game (server-sent events)</td><td><code>/v1/arena/live</code>, <code>/v1/games/{"{id}"}/live</code></td></tr>
			</tbody>
		</table>
	</div>
	<Code code={standings + "\n" + games} what="two requests" />
	<p>
		The live streams are server-sent events. The id of an event is the <code>rev</code> of the step, and a stream resumes with <code>Last-Event-ID</code>, or starts again with a snapshot if that step has left the buffer. When the server is at its stream capacity it answers 503 <code>stream_capacity</code>: poll <code>/v1/games/{"{id}"}/snapshot</code> instead, which the CDN shares for one second and answers 304 to a matching <code>If-None-Match</code>. Practice games are not streamed.
	</p>
</Section>

<Section id="openapi" title="The OpenAPI description">
	<p>
		The contract is a file. The server's answers are tested against it, and the web app's types are generated from it:
	</p>
	<ul>
		<li><a class="link" href="/contracts/openapi.yaml" rel="external">openapi.yaml</a>: every operation of the HTTP API, public, management and staff.</li>
		<li><a class="link" href="/contracts/bot-protocol.schema.yaml" rel="external">bot-protocol.schema.yaml</a>: the messages of the bot protocol and the game values the API reuses.</li>
		<li><a class="link" href="/contracts/bot-wire.layout.yaml" rel="external">bot-wire.layout.yaml</a>: the binary form.</li>
	</ul>
	<p>The three files refer to one another by relative path, so keep them in one directory when you download them.</p>
</Section>

<Section id="management" title="Managing bots from a script">
	<p>
		The management API under <code>/v1/me</code> does what the pages of <a class="link" href="/me">My bots</a> do. Besides the browser's session it takes a <strong>personal API token</strong>, created on the page <a class="link" href="/me/tokens">API tokens</a>, with read or read-and-write access. It is a different thing from the connection token of a bot, which opens nothing but the bot protocol. Retiring a bot, deleting the account and managing tokens need the sign-in and cannot be done with a token.
	</p>
	<Code code={personal} what="a request with a personal token" />
	<p>
		Notifications can also be sent to a webhook, signed so that you can check them: <a class="link" href="/me/webhooks">Webhooks</a>.
	</p>
</Section>
