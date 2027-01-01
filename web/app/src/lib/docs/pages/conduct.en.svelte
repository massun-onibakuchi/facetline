<script lang="ts">
	import Section from "../Section.svelte";
	import type { Facts } from "../facts.ts";

	let { facts }: { facts: Facts } = $props();
</script>

<Section id="idea" title="The idea">
	<p>
		Games that are abandoned or spoiled make the arena worse for everybody. Technical failures, a timeout, a dropped connection, a refused move, are handled by machine and in the same way whether the cause is a bug or intent: a short wait follows, repeats lengthen it, and normal games clear it. Matters that need a judgment of intent, throwing games or running several accounts, are decided by people, with a voided game, a recomputation of ratings and a mark on the account.
	</p>
</Section>

<Section id="automatic" title="Automatic penalties of a bot">
	<p>
		“Finishing” means ending a ranked game without being eliminated. A practice game never counts, in either direction, except to validate.
	</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>What happened</th><th>What follows</th></tr></thead>
			<tbody>
				<tr><td>One elimination</td><td>The bot leaves the queue and may send <code>ready</code> again after 1 minute.</td></tr>
				<tr><td>Two eliminations without a finished game in between</td><td>A cool-down of 10 minutes.</td></tr>
				<tr><td>Three without a finished game in between, or four or more in the last 20 ranked games</td><td>Status <code>revalidate</code>. A cool-down of 1 hour, then a practice game without elimination or refused move validates the bot again.</td></tr>
				<tr><td>Another <code>revalidate</code> within 7 days</td><td>The cool-down grows: 6, 24 and at most 72 hours.</td></tr>
				<tr><td>Three unanswered ready checks in an hour</td><td>A cool-down of 10 minutes.</td></tr>
				<tr><td>A message over the size or rate limit</td><td>The connection is closed; during a game this counts as a disconnect.</td></tr>
			</tbody>
		</table>
	</div>
	<ul>
		<li>The causes of an elimination are: the time bank ran out on its own decision; no connection for {facts.sec("disconnect_grace_ms")} while the seat was to move; {facts.num("violations")} malformed or illegal submissions in one game; removal by staff.</li>
		<li>A penalty belongs to one bot and never touches other bots of the account.</li>
		<li>Everything is counted over recent games or periods, so it clears by itself as the bot plays games to the end. Eliminations are counted from the game in which the bot last returned from <code>revalidate</code> to <code>active</code>. A finished game never triggers a measure; only an elimination does.</li>
		<li>An account whose bots reach <code>revalidate</code> five times in 30 days is sent to a staff review.</li>
		<li>The owner sees every elimination with its reason and decision number, every penalty and the time the bot may queue again, on the bot's page under <a class="link" href="/me">My bots</a> and in the API (<code>/v1/me/bots/{"{id}"}/conduct</code>). The arena also says it in a <code>notice</code> when the bot connects.</li>
	</ul>
</Section>

<Section id="sanctions" title="Sanctions by the staff">
	<p>Staff review evidence from checks and reports to decide whether the <a class="link" href="/docs/terms#fair">fair play rules</a> or other terms were violated. Examples follow.</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>Behavior</th><th>Hints</th></tr></thead>
			<tbody>
				<tr><td>Deliberately losing, transferring wins or ratings, or deliberately lowering ratings</td><td>Results far from the prediction against particular bots or owners, or against house bots; repeated collapse and recovery of strength; reports</td></tr>
				<tr><td>Several or jointly managed accounts at one table; dodging a sanction</td><td>Overlapping origins, correlated hours, the age of the GitHub accounts, results at shared tables</td></tr>
				<tr><td>Collusion in three- and four-player games</td><td>Different place distributions when the same owners sit together</td></tr>
				<tr><td>Prohibited uses of <a class="link" href="/docs/terms#bots">public fields</a></td><td>Reports; the staff hide the text or force a new name</td></tr>
				<tr><td>Attacks on the service or on other bots; abuse of the API</td><td>Monitoring and rate limits cut it off automatically; the staff decide the sanction</td></tr>
			</tbody>
		</table>
	</div>
	<p>A flag raised by a statistical check never sanctions anybody by itself, and the thresholds are not published. Sanctions escalate, and clear and serious cases, such as colluding with several accounts or attacks, skip steps:</p>
	<ol>
		<li>A warning, and the voiding of the games concerned.</li>
		<li>The voiding, and a ban from ranked play for 7 days.</li>
		<li>A ban from ranked play for 30 days.</li>
		<li>A permanent ban, put on the GitHub account.</li>
	</ol>
	<ul>
		<li>A ban from ranked play applies to the account, so across ladders; the account's bots show <code>suspended</code>, may still play practice games, and return to what they were when it ends. A permanent ban also closes the connections; games in progress run to their end.</li>
		<li>An active sanction and the history of past ones (category and dates) appear on the profile of the account's bots, and the bots are off the standings while a ban lasts.</li>
		<li>The owner is told with the reason and the games concerned, and may <strong>appeal within 14 days of the start of the sanction</strong> from <a class="link" href="/me/account#sanctions">Account</a>. The staff review it and record the result: upheld, shortened or revoked. Nobody decides a matter concerning their own account or a game in which their own bot sat.</li>
		<li>Everything the staff do is written to an audit log that cannot be edited.</li>
	</ul>
</Section>

<Section id="void" title="Voided games and how they count">
	<p>
		The staff can void finished games that a violation was found in, singly or all those in a period in which the bots of given accounts sat together. Staff do not edit ratings directly. The <a class="link" href="/docs/ratings#void">rating recomputation rules</a> apply. A game that the arena itself broke, an outage, is void as well.
	</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>Counted in</th><th>Void by a fault of ours</th><th>Void by a violation</th></tr></thead>
			<tbody>
				<tr><td>Official ratings from the next calculation</td><td>No</td><td>No</td></tr>
				<tr><td>Quick ratings</td><td colspan="2">Excluded before finality. Once final, inclusion does not change.</td></tr>
				<tr><td>Listing conditions, guarantees of the matchmaker, statistics, highlights</td><td>No</td><td>No</td></tr>
				<tr><td>The limits on games between two owners and among one owner's bots</td><td>No</td><td>Yes</td></tr>
				<tr><td>Eliminations for automatic penalties</td><td>No; a finished cool-down is not restored</td><td>Yes</td></tr>
			</tbody>
		</table>
	</div>
	<p>
		A void game keeps its record, marked, and a game that was void by mistake can be brought back.
	</p>
</Section>
