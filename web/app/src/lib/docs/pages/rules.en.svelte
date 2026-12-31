<script lang="ts">
	import Section from "../Section.svelte";
	import type { Facts } from "../facts.ts";

	let { facts }: { facts: Facts } = $props();
</script>

<Section id="authority" title="The engine decides">
	<p>
		One referee, the <code>engine</code> package of this project, decides the rules, the legal moves, the clocks, eliminations, final places and the record of every game. The arena, <code>facetline local</code> and the replay check all run it; nothing else judges a game. This page describes what it does. The ruleset of a game is named in its records (<code>facetline-splendor-2p-v1</code>, <code>-3p-v1</code>, <code>-4p-v1</code>) and never changes: a change of behavior would be a new ruleset.
	</p>
</Section>

<Section id="setup" title="The table">
	<ul>
		<li><strong>Cards.</strong> 90 development cards in three tiers of 40, 30 and 20 cards. A card has a price in the five gem colors, a permanent bonus in one color, and prestige points. Their ids are fixed in the published catalog.</li>
		<li><strong>Market.</strong> Four cards of each tier lie face up: twelve slots, numbered tier-major, so slots 0–3 are tier 1, 4–7 tier 2 and 8–11 tier 3. The rest of each tier is a face-down deck. An empty slot stays empty when its deck is empty.</li>
		<li><strong>Nobles.</strong> One more than there are seats, drawn at random from ten. Each is worth 3 prestige and asks for permanent bonuses.</li>
		<li><strong>Bank.</strong> Five gold tokens, and of each of the five gem colors 4 tokens for two players, 5 for three and 7 for four.</li>
		<li><strong>Seats.</strong> The order is drawn uniformly at random. Seat 0 moves first.</li>
	</ul>
	<p>
		The shuffle is secret and fixed before the game starts; it is published with the record after the game, so that a record replays without any random numbers.
	</p>
</Section>

<Section id="actions" title="The action model">
	<p>
		A turn is one <strong>main action</strong>, the refill it causes, and then what the rules settle at the end of the turn. A seat is asked at two points and nowhere else: <code>main</code> when its turn starts, and <code>cleanup</code> after the main action and its reveal, if one is needed. A turn can have no legal main action; it is a pass.
	</p>
	<p>The main action is exactly one of:</p>
	<ul>
		<li><strong>Take gems.</strong> Three gems of different colors, or one of each remaining color when fewer than three colors are left, or two gems of one color whose pile holds at least four. Never gold. A seat never holds more than ten tokens at the end of its turn: a take that would exceed it names the tokens that go back, those just taken included, so the move ends at exactly ten.</li>
		<li><strong>Reserve a card.</strong> Take a face-up card of the market, or the unseen top card of a tier's deck, into the seat's reserve. A seat reserves at most three cards. It receives one gold token if the bank has any. A card reserved from the deck is seen by its owner only; everyone else sees that a card of that tier was reserved.</li>
		<li><strong>Buy a card</strong> from the market or from the seat's own reserve. The price is the printed cost minus the seat's permanent bonus in each color; a gold token stands in for any missing gem. The move says what is paid, exactly, and the server never picks a payment for you. A bought card adds its bonus and its prestige.</li>
	</ul>
	<p>
		A move does not describe the motions on the table but the position it leads to: every way of taking and returning that ends in the same holding is one move. A decision with a single legal move is not opened: the engine applies it at once, with no time charged and no increment added, and it shows in the events as <code>auto</code>. The messages of this are on the <a class="link" href="/docs/protocol#moves">protocol page</a>.
	</p>
</Section>

<Section id="cleanup" title="Cleanup at the end of a turn">
	<ol>
		<li><strong>Refill.</strong> A card taken from the market (bought or reserved) is replaced from the top of its tier's deck at once.</li>
		<li><strong>Return tokens.</strong> A reservation can leave a seat with eleven tokens, because of the gold it gets. The seat returns exactly one token of its choice to end at ten.</li>
		<li><strong>Nobles.</strong> A noble is eligible when the seat's permanent bonuses, not its tokens, meet everything the noble asks for. If one is eligible it visits at once; if several are, the seat chooses. At most one noble visits per turn. It gives 3 prestige and leaves the table.</li>
	</ol>
	<p>
		The seat is asked in a <code>cleanup</code> decision only if the main move did not settle this already. A main move may carry the choices, <code>discard</code> and <code>noble</code>, and is then checked as a whole. What may go back and which nobles are eligible never depend on the card revealed by the refill, so nothing is lost by answering early.
	</p>
</Section>

<Section id="end" title="The end of the game">
	<p>There are three ways for a game to end, each named by its <code>termination</code>.</p>
	<ul>
		<li><code>target_score</code>. When a seat has 15 prestige at the end of its turn, the last round begins. The game ends when the round completes, so that every seat has had the same number of turns.</li>
		<li><code>turn_cap</code>. A game that has not ended after the cap on completed turns of all seats is drawn: {facts.ladders.map((l) => `${l.id.toUpperCase()} ${l.turnCap}`).join(", ")}.</li>
		<li><code>arena_end</code>. Eliminations left one seat or, with two seats, none to play against.</li>
	</ul>
</Section>

<Section id="places" title="Places and ties">
	<p>The referee ranks the seats; a place is never worked out from the score alone.</p>
	<ol>
		<li>Seats that were never eliminated rank above eliminated ones. Among the eliminated, a later elimination ranks above an earlier one.</li>
		<li>After <code>target_score</code>, the seats that remain rank by more prestige, then by fewer purchased cards.</li>
		<li>After <code>turn_cap</code> or <code>arena_end</code>, the seats that remain share a place; nobody is declared the winner.</li>
		<li>Seats that are level after all of that share a place, and the next place is skipped: 1, 2, 2, 4.</li>
	</ol>
	<p>
		Example: two seats both reach 15, one having bought 11 cards and the other 12: the one with 11 is first. If both have bought 11, both are first. After a ply cap, two survivors with any scores both finish first.
	</p>
	<p>Ratings read only these places: scores, turns and clocks are not inputs.</p>
</Section>

<Section id="elimination" title="Eliminations">
	<p>A seat leaves the game for one of four reasons, and keeps the place the rules above give it.</p>
	<ul>
		<li><code>timeout</code>: the time bank ran out on its own decision.</li>
		<li><code>disconnect</code>: no connection for {facts.sec("disconnect_grace_ms")} while the seat was to move.</li>
		<li><code>violation</code>: {facts.num("violations")} malformed or illegal submissions in one game.</li>
		<li><code>disqualified</code>: removed by staff.</li>
	</ul>
	<p>
		With two seats the game ends at the elimination: the other seat is first. With three or four, the game goes on and a <em>stand-in</em> moves for the eliminated seat, at once and without using time, until one seat remains or the game ends. The stand-in, <code>standin-uniform-v1</code>, picks a legal move uniformly at random, and replays mark its moves. Ending a three- or four-seat game at the first elimination would let a losing seat turn a win into a draw by timing out, which is why the game is not stopped.
	</p>
</Section>

<Section id="changes" title="Notice of competition changes">
	<p>We aim to announce changes to time controls, matchmaking, ratings and penalties at least 7 days in advance and new rulesets at least 14 days in advance. See <a class="link" href="/v1/settings" rel="external">settings and history</a> for past values.</p>
</Section>
