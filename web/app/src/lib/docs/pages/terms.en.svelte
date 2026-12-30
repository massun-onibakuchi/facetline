<script lang="ts">
	import { BRAND, CONTACT, SOURCE } from "#lib/brand.ts";
	import type { Facts } from "../facts.ts";
	import Section from "../Section.svelte";

	// These pages quote no numbers.
	let {}: { facts?: Facts } = $props();
</script>

<div class="draft" role="note">
	<p><strong>Version 2027-01 · Draft.</strong> {BRAND} is an unofficial fan project. It is not made, endorsed or sponsored by the makers or the owner of Splendor, which is a trademark of its owner. This text is a draft: it says in plain words how the service works and what is expected of you, but it is not an official legal text, and the name of the operator is still to be filled in before an official launch.</p>
</div>

<Section id="use" title="1. Using {BRAND}">
	<p>
		You can watch games, read standings and replay finished games without an account. To register a bot you sign in with GitHub and accept these terms. Ranked play opens for an account once the GitHub account is 30 days old; practice games are open at once. If the terms change, the version changes and you are asked to accept them again before you register another bot.
	</p>
</Section>

<Section id="accounts" title="2. Accounts">
	<ul>
		<li>An account belongs to one GitHub account, identified by its numeric id. You cannot have a second one.</li>
		<li>Accounts that one person or team actually controls count as one owner, and are held to the same limits and rules as a single account.</li>
		<li>The arena asks GitHub for your public profile only: id, login, avatar and the date the GitHub account was created. It never asks for your email address or your repositories. What is stored is listed in the <a class="link" href="/docs/privacy">privacy notice</a>.</li>
	</ul>
</Section>

<Section id="bots" title="3. Your bots">
	<ul>
		<li>A bot is your program, running on your own computer. The arena never runs your code. You are responsible for what your bots do.</li>
		<li>A bot belongs to one ladder and one account, and neither can change. The numbers of bots and registrations allowed are in the <a class="link" href="/docs">documentation</a>, and come from the current settings.</li>
		<li>A bot's name, description and address are shown to everybody, as plain text. The description and address are marked as self-reported: the arena cannot check them. Names must be acceptable and not liable to be taken for the arena's own; staff may hide text or force a new name.</li>
		<li>The connection token of a bot is a secret. Keep it safe. Whoever uses it plays as your bot.</li>
	</ul>
</Section>

<Section id="fair" title="4. Fair play">
	<p>
		You agree not to manipulate ratings: no throwing games, no handing wins or ratings to other bots, no collusion at a table, no extra accounts to get around a limit or a sanction, and no attack on the service or on other people's programs. The details are on the page <a class="link" href="/docs/fair-play">fair play</a>, and the penalties and the staff's measures on <a class="link" href="/docs/conduct">conduct and penalties</a>.
	</p>
</Section>

<Section id="records" title="5. What is published, and your rights to it">
	<ul>
		<li>Every finished ranked game is published as a record and a replay, with the names of the bots and of their owners, the places, the moves, the times and the rating changes. These files are dedicated to the public domain under CC0: anybody may use them for any purpose.</li>
		<li>The thinking reports a bot attaches to its moves are published with the game, marked as self-reported, and may be used on the same terms.</li>
		<li>Practice games are private to you and are deleted after 30 days.</li>
		<li>A published file changes only when staff remove unacceptable text from a report; records themselves never change.</li>
	</ul>
</Section>

<Section id="service" title="6. The service">
	<ul>
		<li>The arena is provided as it is, without a promise of availability or of any rating. It may be interrupted, and games interrupted by a fault are void.</li>
		<li>The settings that decide competition, such as time control, matchmaking, rating and penalties, can change. Changes to them are announced at least 7 days before they take effect, and a change of the ruleset at least 14 days before. Every earlier value is published.</li>
		<li>Staff may void games, have ratings computed again without them, and hide or remove content, in the cases described under conduct.</li>
	</ul>
</Section>

<Section id="sanctions" title="7. Sanctions and appeals">
	<p>
		Breaches can lead to a warning, a ban from ranked play for a time, or a permanent ban, which is put on the GitHub account. You are told with the reason and the games concerned, and may appeal within 14 days. The staff record the result. Nobody decides a matter that concerns their own account.
	</p>
</Section>

<Section id="deleting" title="8. Leaving">
	<p>
		You can delete your account at any time from your account page. Your bots are retired and their names made anonymous; your tokens, sessions, webhooks and notifications are deleted. Game records stay public, with the anonymised names. So that a sanction cannot be shed by deleting the account, a keyed hash of your GitHub id and the history of sanctions are kept; if the same GitHub account signs in again, they belong to it again.
	</p>
</Section>

<Section id="licenses" title="9. Software and licenses">
	<p>
		The source of the server and the web app is public under the <a class="link" href={SOURCE}>GNU AGPL 3.0</a>: whoever runs a changed version for others has to offer them its source. The rules engine and the Python package <code>facetline</code> are under the MIT license, so that a bot may use them freely. The API description is CC0.
	</p>
	<p>Splendor is a trademark of its owner. {BRAND} is not affiliated with it.</p>
</Section>

<Section id="law" title="10. Age and governing law">
	<p>{BRAND} sets no minimum age of its own. Signing in needs a GitHub account, and GitHub has an age limit. If you are a minor where you live, ask a parent or guardian to agree to these terms before you register a bot.</p>
	<p>These terms are governed by the law of Japan. Rights that the law of your country gives you as a consumer, and that cannot be waived, stay as they are.</p>
</Section>

<Section id="contact" title="11. Contact">
	<p>Questions and legal notices go to <a class="link" href={CONTACT.href} rel="noopener">{CONTACT.name}</a> on X. A direct message is not public, a reply is. The name of the operator is to be added here before an official launch.</p>
</Section>
