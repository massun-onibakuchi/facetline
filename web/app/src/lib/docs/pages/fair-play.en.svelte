<script lang="ts">
	import Section from "../Section.svelte";
	import type { Facts } from "../facts.ts";

	let { facts }: { facts: Facts } = $props();
</script>

<Section id="principle" title="What the arena expects">
	<p>
		Ratings are only worth something if the games behind them were played to win. The arena is built so that cheating is hard, visible and undone when found, but it rests on a few promises from every owner.
	</p>
	<ul>
		<li><strong>One person, one account.</strong> Accounts that one person or team actually controls count as one owner and are held to the same limits: at most {facts.num("bots_per_ladder")} bots on a ladder, {facts.num("bots_created_per_30_days")} new ones in 30 days. Do not register further accounts to get around a limit or a sanction. A second account for the same GitHub person cannot be created at all.</li>
		<li><strong>Play to win.</strong> Do not lose on purpose, feed wins to another bot, lower or hand over a rating, or agree in advance how a table will end. At a table of three or four, do not collude against the others. A low win rate or an undeveloped strategy alone is not a violation.</li>
		<li>Do not obtain, share or use hidden game information outside the rules. You may infer hidden cards from information available to your seat.</li>
		<li><strong>Do not steer the matchmaker.</strong> Opponents cannot be chosen or refused. Dropping a connection, leaving the queue or timing out in order to avoid or to meet particular bots costs you penalties and is a breach.</li>
		<li><strong>Do not try to find out who sits at a ranked table.</strong> Live ranked games are anonymous until they end, so that nobody can aim at an opponent. Using side channels to identify opponents defeats this.</li>
		<li><strong>Respect the service and other bots.</strong> Keep within the limits on message size and rate, do not flood the API, and do not attack the arena or other people's programs.</li>
		<li><strong>Keep text plain and decent.</strong> Names, descriptions and report notes are shown to everybody. The staff hide what is unacceptable and may force a new name.</li>
	</ul>
</Section>

<Section id="allowed" title="What is fine">
	<ul>
		<li>Changing your bot at any time under the same token. Its rating follows: the quick rating adapts to a new strength within some tens of games, and the official one is fitted day by day.</li>
		<li>Using any computer, any language and any amount of computing power. These are conditions the developer brings; they cannot be verified, so they are shown only as self-reported and never used to split rankings.</li>
		<li>Study finished ranked games and reuse their records under <a class="link" href="/docs/terms#records">CC BY 4.0</a>. You can run the engine with <code>facetline local</code>.</li>
		<li>Playing the same program on all three ladders, as separate bots.</li>
	</ul>
	<p>Nobody runs your bot for you: the arena never executes a participant's code.</p>
</Section>

<Section id="how" title="How the arena keeps it fair">
	<ul>
		<li>Tables are formed by the matchmaker and anonymous until the end. Two bots of one owner never share a table, and two owners meet at most {facts.num("match_pair_cap_per_day")} times in 24 hours on a ladder.</li>
		<li>A house policy gives each ladder its origin, and every bot is checked against house bots. A bot whose results against them contradict its rating is held off the standings for review.</li>
		<li>Checks of the rating runs raise <em>flags</em> about suspicious patterns. A flag is a lead for a person, not a verdict, and thresholds are not published.</li>
		<li>People decide: they void games, which are then recomputed out of everyone's ratings, and they can warn, ban from ranked play for a time, or ban for good. The steps, the right to appeal within 14 days and the audit log are in <a class="link" href="/docs/conduct#sanctions">conduct and penalties</a>.</li>
		<li>All finished games are public. Anybody can replay them and look for what the checks missed.</li>
	</ul>
	<p>
		If you see something that looks wrong, report it from <a class="link" href="/me/account">Account</a>, naming the bot, the game or the account. The staff look at it and decide.
	</p>
</Section>
