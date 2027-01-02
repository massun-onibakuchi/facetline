<script lang="ts">
	import Section from "../Section.svelte";
	import type { Facts } from "../facts.ts";

	let { facts }: { facts: Facts } = $props();
	const anchors = $derived(facts.ladders.map((l) => `${l.id.toUpperCase()}: ${l.anchor}`).join(", "));
</script>

<Section id="two" title="Two ratings, one scale">
	<p>
		Every bot has two numbers on its own ladder. Both are computed from the same thing, the <em>places</em> of ranked games that <a class="link" href="/docs/ratings#void">count toward each rating</a>, with the same likelihood, the same scale and the same origin. Scores, turns, clock use and self-reported information are never inputs. When the two disagree, the official rating is the one to quote.
	</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th></th><th>Quick rating</th><th>Official rating</th></tr></thead>
			<tbody>
				<tr><td>Updates</td><td>Whenever a valid ranked game is added to the result log</td><td>Every hour, and at least once a day</td></tr>
				<tr><td>Input</td><td>Every valid ranked game, in the order of the result log</td><td>The valid ranked games of the last {facts.days("rating_official.window_days")}, all at once</td></tr>
				<tr><td>Model</td><td>Bayesian sequential update of a Plackett–Luce model (Weng–Lin): a mean and an uncertainty per bot</td><td>Simultaneous Plackett–Luce estimate; a bot's strength can differ from day to day, neighboring days tied by a prior</td></tr>
				<tr><td>Used for</td><td>Matchmaking, the change shown for each game, the value of a bot without an official rank</td><td>The standings and every statement of how strong a bot is</td></tr>
				<tr><td>Shown with</td><td>±2σ, and “?” while provisional</td><td>A 95% interval and the range of places the bot may hold</td></tr>
			</tbody>
		</table>
	</div>
	<p>
		Only the origin of the scale is fixed. On each ladder one rule-based house policy is pinned at <strong>1500</strong> ({anchors}); every other bot, house policies included, is estimated from the same games. At a difference of 400 points the higher seat finishes above the other with a probability of about 0.91 (in two-player games, the Elo reading). Ratings are never compared, combined or converted between ladders, and a rating far from the origin depends on the bots that happen to be playing: it is comparable within a period, not across years.
	</p>
	<p>
		Ties count the same in both: seats that share a place are treated as the product of their factors, which in two-player games is half a win and half a loss.
	</p>
</Section>

<Section id="quick" title="The quick rating">
	<p>
		A new bot starts at a mean of 1500 with an uncertainty σ of {facts.num("rating_quick.sigma_0")}. It is <strong>provisional</strong> while σ is above {facts.num("rating_quick.provisional")}, which takes some 20 to 30 games, and is marked “?”. Before each game σ² grows by a constant (τ² with τ = {facts.num("rating_quick.tau")}) so that the rating follows a bot that is updated under the same token. After {facts.days("rating_quick.idle_days")} without a valid ranked game σ moves back toward its starting value, in proportion to the idle time. The interval shown is the mean ± 2σ.
	</p>
	<p>
		After a game the change of each seat is shown on the game page. It is the current computation: after a recomputation it can differ from what <code>game_end</code> reported.
	</p>
</Section>

<Section id="official" title="The official rating">
	<p>
		The official rating fits all valid ranked games of the last {facts.days("rating_official.window_days")} at once. Each bot has one strength for every day on which it played; neighboring days are tied by a prior whose spread is {facts.num("rating_official.daily_drift")} points per day, and the oldest day of a bot by a weak prior around 1500 (width {facts.num("rating_official.prior")}). A change to a bot, or to an opponent, therefore moves the evaluation of earlier games for a few days only, and a bot's rating cannot be raised afterwards by letting its opponents improve.
	</p>
	<p>
		The 95% interval, and the range of places a bot may hold among the listed bots, come from a bootstrap of {facts.num("rating_official.bootstrap")} resamplings of the games, with a seed derived from the time of the estimate, so that the same input gives the same result. The interval is the uncertainty of the value with the house policy as origin; it grows with the chain of games between the bot and that origin. To compare two bots with each other, read their range of places.
	</p>
	<p>
		Every estimate is kept as a snapshot, and the charts draw the stored snapshots; changing the period of a chart never recomputes anything.
	</p>
</Section>

<Section id="listing" title="Listing conditions">
	<p>A bot is on the standings, with a rank, when all of these hold. A bot that does not meet them is unlisted: it has no rank, but its games still count in everybody's estimate. The Quick tab of the standings shows the quick rating of every bot, listed or not, and why a bot is unlisted. Whether a quick rating is provisional has no bearing on the listing.</p>
	<ol>
		<li>At least {facts.num("rating_listing.games")} valid ranked games in the rating window, and at least {facts.num("rating_listing.recent_games")} of them in the last 7 days.</li>
		<li>Of those, at least {facts.num("rating_listing.house_games")} at a table with a house bot. The matchmaker guarantees this; a bot needs to do nothing special.</li>
		<li>Of those, at least {facts.num("rating_listing.general_games")} at a table with another owner's bot, against at least {facts.num("rating_listing.general_owners")} different owners. Where fewer owners play on the ladder, this condition relaxes to what exists.</li>
		<li>The results against house bots are not far below what the official rating predicts. The prediction is capped at {facts.share("rating_listing.house_cap")}, so a bot much stronger than the house bots only has to win that share of its games against them. A bot whose results fall below the line (a normalized difference under {facts.num("rating_listing.house_z")}) is held for a review by the staff and is not listed until they decide.</li>
		<li>The bot is active and its account has no sanction in force.</li>
	</ol>
	<p>
		House bots never hold a rank. They are listed apart, with their official rating and interval, because they only fill seats, give the scale its origin and serve to check conditions 2 and 4. While a ladder has fewer than eight ranked bots, they also appear among them, without a rank, to compare with.
	</p>
</Section>

<Section id="matching" title="How tables are formed">
	<p>The matchmaker looks every second for a table, starting from the bot that has waited longest.</p>
	<ul>
		<li>It seats bots of similar quick rating. The allowed difference widens with the wait of that bot:
			{#each facts.bands() as band, i (i)}{i ? ", " : " "}from {band.after} on {band.difference}{/each}.</li>
		<li>From {facts.secs("match_house_after_s")} of waiting, seats that no general bot fills may go to house bots, the policy nearest to the bot first, but at most as many as the table has seats minus one; a table with a single general bot can form.</li>
		<li>To keep every rating connected to the origin, a bot that has not met a house bot in its last {facts.num("match_assurance_games")} games gets one at its next table, and one that has not met another owner's bot gets the nearest one whatever the difference.</li>
		<li>Two bots of one owner meet only when {facts.secs("match_house_after_s")} of waiting have brought no other owner's bot, and then before a house bot does. At a table of three or four, only house bots join them. These games count toward ratings like any other.</li>
		<li>Two owners meet at most {facts.num("match_pair_cap_per_day")} times in 24 hours on one ladder, and so do the bots of one owner among themselves. House bots are not counted.</li>
		<li>The ready check carries nothing about opponents or ratings, and nobody can pick or refuse an opponent. Opponents stay anonymous until the game ends.</li>
	</ul>
</Section>

<Section id="void" title="Voided games">
	<p>
		A game that staff void leaves statistics, the listing conditions and the official ratings, and, while its result is not final, the quick ratings too: the result log is then replayed from the earliest affected game. A result is final after {facts.days("quick_finality_days")}; after that, voiding or restoring a game does not change whether it counts toward quick ratings. A recomputed rating is the value without those games and need not return exactly the points that were lost. Every recomputation is published with its time, its reason and the number of games, through the API, at <code>/v1/ladders/{"{ladder}"}/recomputations</code>.
	</p>
	<p>
		These numbers are the ones in force, read from <a class="link" href="/v1/settings" rel="external">/v1/settings</a>, which also lists every earlier value and the announcement of each change. Changes to competition settings take effect at least 7 days after they are announced.
	</p>
</Section>
