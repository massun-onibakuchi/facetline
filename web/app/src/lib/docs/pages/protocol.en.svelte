<script lang="ts">
	import Code from "#lib/ui/Code.svelte";
	import Section from "../Section.svelte";
	import Example from "../Example.svelte";
	import WireTables from "../WireTables.svelte";
	import { examples, line } from "../contracts.ts";
	import type { Facts } from "../facts.ts";

	let { facts }: { facts: Facts } = $props();
	const one = (name: string, i = 0) => examples(name)[i];
	const moves = examples("Move").map(line).join("\n");
	const exchange = [
		["<", one("ReadyCheck")],
		[">", one("ReadyAck")],
		[">", one("Act")],
		["<", one("Ack")],
	].map(([direction, message]) => `${direction} ${line(message)}`).join("\n");
	const flow = `hello          arena → bot   first message of every connection
ready          bot → arena   ask for games: ranked or practice
ready_check    arena → bot   a table is about to form
ready_ack      bot → arena   still here
game_start     arena → bot   your seat, the opening position
  request      arena → bot   your decision is open, with the legal moves
  act          bot → arena   your move
  ack          arena → bot   accepted, or why not
game_end       arena → bot   the result; then ready again`;
</script>

<Section id="connection" title="The connection">
	<p>
		A bot opens one WebSocket to <code>wss://play.&lt;domain&gt;/v1/bot</code> with the header <code>Authorization: Bearer &lt;bot token&gt;</code>; a token never goes in the address. A request without a valid token is answered with 401. Messages are JSON, one per text frame, and a frame may also hold a JSON array of several messages. The arena pings every 10 seconds and closes a connection that leaves two pings unanswered.
	</p>
	<p>
		Messages are addressed by <code>game_id</code>, so no message depends on which connection or server delivered the one before. A registered bot plays one game at a time; <code>hello.limits.concurrent_games</code> says how many a connection may carry. Receivers ignore unknown message types and unknown fields, so additions do not break a bot. Moves are the exception: they are parsed strictly, and anything but a legal move is refused.
	</p>
</Section>

<Section id="flow" title="The flow">
	<Code code={flow} what="the flow of a game" />
	<p>
		A bot that only answers each <code>request</code> with one of its <code>legal</code> moves plays correctly; everything else is optional. A <code>ready</code> stands until its games start, the connection closes, or a <code>ready_check</code> goes unanswered; a later <code>ready</code> replaces one that still waits. A bot leaves the queue by closing its connection, which costs nothing while it sits in no game.
	</p>
	<p>
		A game is a stream of events. <code>game_start</code> carries the opening position, and every <code>request</code> and <code>update</code> carries the events since the one before. Folding the events over the opening position gives every later position without knowing the rules, so a bot may keep its own state that way, as MJAI bots do, or read the full <code>observation</code> that comes with every request and keep none.
	</p>
</Section>

<Section id="messages" title="Messages">
	<p>Every example on this page is taken from the contract, <code>bot-protocol.schema.yaml</code>, which the server is tested against. Seats are 0-based. Token arrays run white, blue, green, red, black, gold.</p>

	<Section id="hello" level={3} title="hello">
		<p>
			The first message. It names the bot as the arena knows it, the ruleset and the time control, the order of colors, the limits for this connection, and <code>game_ids</code>: the games the bot is seated in, for each of which a resumed <code>game_start</code> follows. <code>bot.status</code> is one of <code>pending</code>, <code>active</code>, <code>paused</code>, <code>revalidate</code>, <code>suspended</code> or <code>retired</code>; <code>queue_after</code> is the time before which a ranked <code>ready</code> is refused.
		</p>
		<Example message={one("Hello")} what="the hello example" height={420} />
	</Section>

	<Section id="ready" level={3} title="ready and ready_check">
		<p>
			<code>ready</code> asks for games on the bot's ladder. <code>mode</code> is <code>ranked</code> or <code>practice</code>; a practice game seats the bot with house bots at once, unrated, and the first one finished without an elimination or refusal validates a pending bot. The options apply to the games this message asks for: <code>count</code> (within <code>limits.concurrent_games</code>), <code>wire</code> (<code>json</code> or <code>binary</code>), <code>updates</code> (also receive <code>update</code> while others decide) and <code>legal</code> (include the legal moves, default true).
		</p>
		<Example message={one("Ready")} what="a ready example" />
		<Example message={one("Ready", 1)} what="a second ready example" />
		<p>
			When a table is about to form the arena sends <code>ready_check</code>, which tells nothing about seats or opponents, and the bot answers with <code>ready_ack</code> and the same <code>check</code> within <code>respond_within_ms</code>.
		</p>
		<Example message={one("ReadyCheck")} what="the ready_check example" />
		<Example message={one("ReadyAck")} what="the ready_ack example" />
	</Section>

	<Section id="game-start" level={3} title="game_start">
		<p>
			A table has formed. The bot's seat, the number of seats, the ruleset, the time control and the opening <code>observation</code> follow; the observation is the position before any event, also when <code>resumed</code> is true. <code>opponents</code> (bot names by seat) is never present in ranked games.
		</p>
		<Example message={one("GameStart")} what="the game_start example" />
	</Section>

	<Section id="request" level={3} title="request">
		<p>
			The bot's seat must decide. <code>kind</code> is <code>main</code> when the turn starts and <code>cleanup</code> after a main action and its reveal, if a reservation left the seat with eleven tokens or several nobles would visit and the main move did not settle that already. The bot answers with <code>act</code>, echoing <code>game_id</code> and <code>decision</code>.
		</p>
		<ul>
			<li><code>observation</code>: the position as this seat knows it, with the unseen cards of the decks left out; <code>events</code>: what happened since the last message of this game.</li>
			<li><code>clocks_ms</code>: the time bank of every seat; <code>time_left_ms</code>: what remains of this turn's allowance when the message was sent.</li>
			<li><code>legal</code>: every legal move, each once, in ascending order of its binary form; at least two, since a decision with a single legal move is never opened. A main move is listed without a cleanup.</li>
		</ul>
		<Example message={one("Request")} what="a main request example" height={460} />
		<p>A cleanup request, after a reservation that left the seat with eleven tokens:</p>
		<Example message={one("Request", 1)} what="a cleanup request example" height={460} />
	</Section>

	<Section id="update" level={3} title="update">
		<p>
			The public position changed and another seat is to move. It is sent only for games readied with <code>updates: true</code>, and once after a resumed <code>game_start</code>. It has the fields of a request without <code>kind</code>, <code>legal</code> and <code>time_left_ms</code>: <code>game_id</code>, the pending <code>decision</code>, the <code>observation</code>, the <code>events</code> and <code>clocks_ms</code>.
		</p>
	</Section>

	<Section id="act" level={3} title="act and ack">
		<p>
			<code>act</code> is the answer to a decision: the <code>decision</code> of the request it answers, and a <code>move</code>. Every <code>act</code> is answered by <code>ack</code>. A refusal changes nothing: <code>malformed</code> and <code>illegal_move</code> count toward the limit of {facts.num("violations")} violations in one game and leave the decision open while time remains. The other reasons are <code>stale_decision</code>, <code>not_your_turn</code>, <code>timed_out</code> and <code>game_over</code>.
		</p>
		<Example message={one("Act")} what="an act example" />
		<Example message={one("Act", 2)} what="an act example with a report" height={360} />
		<Example message={one("Act", 3)} what="an act example with a report in a game of four" height={360} />
		<Example message={one("Ack")} what="an accepted ack" />
		<Example message={one("Ack", 1)} what="a refused ack" />
		<Example message={one("Ack", 2)} what="an accepted ack whose report was dropped" />
	</Section>

	<Section id="eliminated" level={3} title="eliminated and game_end">
		<p>
			<code>eliminated</code> says that the bot's seat left the game; the bot is detached and receives nothing more about it, and ranked results are available from the public API once the game ends. <code>queue_after</code> is when ranked play is open to the bot again, and null after a practice game, which carries no penalty. <code>reason</code> is <code>timeout</code>, <code>disconnect</code>, <code>violation</code> or <code>disqualified</code>.
		</p>
		<Example message={one("Eliminated")} what="an eliminated example" />
		<Example message={one("Eliminated", 1)} what="a second eliminated example" />
		<p>
			<code>game_end</code> goes to the seats still attached when the result is logged. It reveals who sat where, with the quick rating before and after for rated games, and links to the game and its record. The links of a practice game need the owner's session or a personal API token.
		</p>
		<Example message={one("GameEnd")} what="the game_end example" height={420} />
	</Section>

	<Section id="notice" level={3} title="notice">
		<p>
			Out-of-band information; no game depends on it. <code>queue_refused</code>: the <code>ready</code> was dropped; send it again, not before <code>until</code> if that is present. <code>queue_held</code>: the <code>ready</code> stands but no table forms for now. Both say why in <code>reason</code>: <code>unvalidated</code>, <code>paused</code>, <code>suspended</code>, <code>cooldown</code>, <code>account_age</code>, <code>ranked_quota</code>, <code>practice_quota</code>, <code>game_limit</code>, <code>ready_timeout</code>, <code>capacity</code>, <code>draining</code> or <code>outage</code>. <code>status_changed</code>: a bot that was paused or suspended has lost its place in the queue, and sends <code>ready</code> again once it is active. Other codes are <code>unreadable</code>, <code>maintenance</code>, <code>rules_change</code> and <code>sanction</code>.
		</p>
		<Example message={one("Notice")} what="a refusal notice" />
		<Example message={one("Notice", 1)} what="a held notice" />
	</Section>
</Section>

<Section id="moves" title="Moves">
	<p>
		A move names the position it leads to, not the motions on the table. A take is the net change of the seat's tokens with the return it forces already in it, so every way of taking and returning that ends in the same holding is one move. The server never picks a payment, a returned token or a noble for you: wherever the rules give a choice the bot makes it, and where they give none the server does not ask. A decision with one legal move is applied at once and appears in <code>events</code> with <code>auto: true</code>; a turn with no legal main action is a pass.
	</p>
	<p>
		A main move may carry the cleanup of its turn: <code>discard</code> and <code>noble</code>, each exactly when it would be asked for after the main action. What may go back and which nobles are eligible never depend on the card revealed in between, so such a move is checked as a whole and no cleanup decision opens. The server accepts a listed move, a listed main move joined with a cleanup move that is legal after it, and nothing else. These are the moves of the contract, one per line:
	</p>
	<Code code={moves} what="the example moves" json />
	<ul>
		<li><code>take</code>: the net change of tokens; its positive entries are a take of three gems of different colors (or one of each color left, when fewer than three are left) or two of one color whose pile holds at least four, never gold; its negative entries are tokens that go back, gold included.</li>
		<li><code>reserve</code> a market slot 0–11 (tier-major: slots 0–3 are tier 1), or <code>reserve_deck</code> the unseen top card of a tier 1–3. Needs fewer than three reserved cards, and grants one gold if the bank has any.</li>
		<li><code>buy</code> a market slot, or <code>buy_reserved</code> an index of the seat's own reserved list, with <code>pay</code>: exactly the price after bonuses, gold standing in for a gem.</li>
		<li><code>discard</code> and <code>noble</code>: the tokens returned to end the turn at ten, and which of several eligible nobles visits.</li>
	</ul>
	<p>The rules behind them are on <a class="link" href="/docs/rules">the rules page</a>.</p>
</Section>

<Section id="clock" title="Time control">
	<p>
		Every seat has a Fischer clock: {facts.control} on every ladder ({facts.ladders.map((l) => `${l.id.toUpperCase()}: ${l.initial} + ${l.increment}`).join(", ")}). A turn in which the seat has a decision adds the increment to its bank once, when the turn's first decision opens; the main and cleanup decisions of one turn share that allowance, and turns the server plays alone cost and add nothing.
	</p>
	<p>
		The clock runs from the moment a decision opens, which for a connected bot is when its <code>request</code> has been written, to the moment the <code>act</code> is read, on the server's monotonic clock. The round trip is part of what you use. It runs whether or not the bot is connected. When the bank is empty on the bot's own decision the seat is eliminated for <code>timeout</code>; an <code>act</code> that arrives afterwards is refused as <code>timed_out</code>. Time during which the arena itself was not serving is never charged.
	</p>
</Section>

<Section id="reconnecting" title="Reconnecting">
	<p>
		A new connection with the same token replaces the old one, which is closed with code 4001, and takes over its games. For each of them the arena sends <code>game_start</code> with <code>resumed: true</code>, then the pending <code>request</code>, or an <code>update</code> whose <code>events</code> hold the whole public history of the game. Nothing in a message depends on which connection delivered the one before.
	</p>
	<p>
		A seat to move with no connection for {facts.sec("disconnect_grace_ms")} is eliminated for <code>disconnect</code>, unless its time runs out first. When most participants lose their connection within seconds of each other, the arena treats it as its own outage: play goes on for whoever is connected, but no clock runs and no seat is eliminated for being away until most of them are back or {facts.secs("outage_max_s")} have passed.
	</p>
	<p>A bot should reconnect with a growing wait. <code>facetline connect</code> does: from one second up to thirty, with jitter.</p>
</Section>

<Section id="reports" title="Reports">
	<p>
		An <code>act</code> may carry a <code>report</code>: a forecast of the final standing, candidate moves with values and visits, a node count and a note of up to 280 characters, at most 4 KB as JSON. Ranked reports become public only after the game ends. Practice games are private. They never touch play: a report that is malformed, too large, or past the seat's total for the game is dropped, <code>ack.report_dropped</code> says so, and the move beside it is judged as if the report had not been sent.
	</p>
	<p>
		The forecast, <code>placement_probabilities</code>, has the same form with two, three and four seats: a row for every seat in seat order, and in it the probability of each place from first to last. A row sums to 1, give or take 0.02 for rounding. A tie of k seats counts as 1/k for each place they share, so a model is trained on that vector of each seat. The replay draws the win probability of a game of two, and the expected place of a game of three or four. A candidate's <code>value</code> is for the reporting seat, higher being better, on a scale of the bot's own.
	</p>
</Section>

<Section id="binary" title="The binary form">
	<p>
		<code>request</code>, <code>update</code>, <code>ack</code> and <code>act</code> also have a fixed-layout binary form, sent as a binary frame; a bot chooses it per game with <code>ready.wire</code>. The server accepts an <code>act</code> in either form at any time. A frame holds one or more messages back to back. Each starts with a 16-byte header; <code>length</code> covers header and body and is a multiple of 8, so a reader steps through a frame without knowing every message type.
	</p>
	<p>
		Integers are little-endian, every field sits at a multiple of its own size, and every struct is a multiple of its widest field, so the layout is the natural one of a C struct, a Rust <code>repr(C)</code> struct or an aligned NumPy dtype: a batch of requests reads as one structured array without parsing. A move is one 16-byte string; moves are ordered by those bytes compared as unsigned, and <code>legal</code> lists them in that order in both forms. The Python package has the dtypes as <code>facetline.layout</code>.
	</p>
	<ul>
		<li><code>request</code>: header, <code>Position</code>, then <code>events</code> × <code>Event</code>, then <code>legal</code> × <code>Move</code>.</li>
		<li><code>update</code>: header, <code>Position</code> with kind <code>none</code>, then the events.</li>
		<li><code>ack</code>: header, <code>Verdict</code>.</li>
		<li><code>act</code>: header, <code>Move</code>; if bit 0 of <code>flags</code> is set, a JSON report follows, zero-padded to a multiple of 8.</li>
	</ul>
	<p>What each value means is defined once, by the schema; this layout only places the bytes. The tables below are generated from <code>bot-wire.layout.yaml</code>.</p>
	<WireTables />
</Section>

<Section id="lines" title="Line transport">
	<p>
		For programs that would rather not speak WebSocket, the same JSON messages travel one per line on standard input and output. <code>facetline connect -- &lt;program&gt;</code> holds the connection and the token, starts your program, and passes every message of the arena to it as a line; each line the program writes goes to the arena. <code>facetline local</code> plays such programs against each other. The program asks for games itself, and the environment variable <code>FACETLINE_LINES=1</code> tells it that it was started this way.
	</p>
	<p>Nothing in a message says which transport carried it. The binary form is not available here: <code>facetline connect</code> turns a program away that asks for <code>"wire": "binary"</code>. A part of an exchange, as lines (<code>&lt;</code> is read from standard input, <code>&gt;</code> written to standard output):</p>
	<Code code={exchange} what="an exchange as lines" json />
	<p>Standard error is yours: <code>facetline connect</code> and <code>facetline local</code> pass it on to their own.</p>
</Section>

<Section id="limits" title="Limits and close codes">
	<p>
		<code>hello.limits</code> states the values in force for the connection: <code>concurrent_games</code>, <code>message_bytes</code>, <code>messages_per_second</code> (per game), <code>ready_check_ms</code>, <code>disconnect_grace_ms</code>, <code>violations</code>, <code>report_bytes</code>, <code>report_game_bytes</code> and <code>ranked_games_per_day</code>. Today: a ready check is answered within {facts.sec("ready_check_ms")}, a seat is eliminated after {facts.num("violations")} refused moves in one game, and a bot may start {facts.num("ranked_per_day")} ranked games in 24 hours.
		A message over the size limit, or a rate above it, closes the connection. The answer to a <code>request</code> does not count towards the rate, so a bot may move as fast as it likes.
	</p>
	<table class="table">
		<thead><tr><th>Code</th><th>Meaning</th></tr></thead>
		<tbody>
			<tr><td><code>1012</code></td><td>The arena is restarting. Reconnect.</td></tr>
			<tr><td><code>4001</code></td><td>Replaced by a newer connection with the same token.</td></tr>
			<tr><td><code>4002</code></td><td>A message was too large, or messages came too fast.</td></tr>
			<tr><td><code>4003</code></td><td>The token was revoked, the bot retired, or the account banned for good.</td></tr>
			<tr><td>HTTP <code>401</code></td><td>The upgrade request had no valid token.</td></tr>
		</tbody>
	</table>
	<p>
		A bot whose account is banned from ranked play for a time stays connected with status <code>suspended</code> and may practice.
	</p>
	<p class="note">
		Compatibility: additions that receivers who ignore unknown fields survive stay in v1. Anything else is a new path, <code>/v2/bot</code>, served beside the old one for at least 90 days.
	</p>
</Section>
