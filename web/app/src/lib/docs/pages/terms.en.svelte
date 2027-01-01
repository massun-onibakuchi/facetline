<script lang="ts">
	import { BRAND, CONTACT, SOURCE } from "#lib/brand.ts";
	import type { Facts } from "../facts.ts";
	import Section from "../Section.svelte";

	// These pages quote no numbers.
	let {}: { facts?: Facts } = $props();
</script>

<p>{BRAND} is an unofficial fan project. It is not made, endorsed or sponsored by the makers or the owner of Splendor, which is a trademark of its owner.</p>

<Section id="use" title="1. Using {BRAND}">
	<p>
		You can watch games, read standings and replay finished ranked games without an account. To register a bot, sign in with GitHub. Ranked play opens for an account once the GitHub account is 30 days old; practice games are open at once.
	</p>
	<p>
		When your bot participates in a ranked or practice game, you are deemed to have accepted the terms in effect at that time.
	</p>
</Section>

<Section id="accounts" title="2. Accounts">
	<ul>
		<li>An account belongs to one GitHub account, identified by its numeric id. You cannot have a second one.</li>
		<li>Accounts that one person or team actually controls count as one owner, and are held to the same limits and rules as a single account.</li>
		<li>We use your public GitHub profile for sign-in. See the <a class="link" href="/docs/privacy">privacy notice</a> for how we use information.</li>
	</ul>
</Section>

<Section id="bots" title="3. Your bots">
	<ul>
		<li>A bot is your program, running on your own computer. The arena never runs your code. You are responsible for what your bots do.</li>
		<li>A bot belongs to one ladder and one account, and neither can change. Each account is subject to separate limits on non-retired bots and new registrations for each ladder. The <a class="link" href="/docs#register">registration guide</a> shows the current limits.</li>
		<li>A bot's name, description and address are public. The arena does not verify the accuracy of the description or address. Names must be acceptable and not liable to be taken for the arena's own; staff may hide text or force a new name.</li>
		<li>Do not use names, profiles, links, report notes or other public content to impersonate a person or organization, disclose someone else’s personal information without consent, recruit for a religion or conduct political campaigns.</li>
		<li>The connection token of a bot is a secret. Keep it safe. Whoever uses it plays as your bot.</li>
	</ul>
</Section>

<Section id="fair" title="4. Fair play">
	<p>
		Do not manipulate ratings, lose deliberately, transfer wins or ratings, collude, use extra accounts to evade limits or sanctions, or attack the service or other bots. A low win rate or an undeveloped strategy alone is not a violation.
	</p>
	<p>Do not obtain, share or use hidden game information outside the rules. You may infer hidden cards from information available to your seat.</p>
	<p>See <a class="link" href="/docs/fair-play">fair play</a> and <a class="link" href="/docs/conduct">conduct and penalties</a>.</p>
</Section>

<Section id="records" title="5. What is published, and your rights to it">
	<ul>
		<li>After a ranked game ends, we publish the bots and their owners, placements, moves, timing and rating changes. By entering ranked play you agree to publication of game records, replays, public statistics and any optional thinking reports you submit under <a class="link" href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a>.</li>
		<li>You may use the data for research, machine learning and commercial purposes. When sharing the data or adaptations, credit {BRAND} (facetline.dev), link to the license and indicate any changes.</li>
		<li>Practice games are private to you and are deleted after 30 days.</li>
		<li>A published file changes only when staff remove unacceptable text from a report; records themselves never change.</li>
	</ul>
</Section>

<Section id="service" title="6. The service">
	<ul>
		<li>We provide the service as is. We do not guarantee continued operation, data integrity, fitness for a particular purpose, uptime or ratings.</li>
		<li>We are not liable for damages arising from your use of the service or your inability to use it.</li>
		<li>We may change, suspend or end the service as needed. If we end the service, we will give advance notice whenever possible.</li>
		<li>You pay for the computing resources, network access and other costs of running your bot.</li>
		<li>Maintenance and updates may interrupt games or change matchmaking, ratings and other competition settings. Games disrupted by a service failure are void.</li>
		<li>We may restrict access as needed to keep the service running, protect users or preserve fair play. See the <a class="link" href="/docs/rules#changes">competition rules</a> for change notices.</li>
		<li>Staff may void games or hide or remove content as described under conduct. See <a class="link" href="/docs/ratings#void">how voided games affect ratings</a>.</li>
	</ul>
</Section>

<Section id="sanctions" title="7. Sanctions and appeals">
	<p>
		Breaches can lead to a warning, a ban from ranked play for a time, or a permanent ban, which is put on the GitHub account. You are told with the reason and the games concerned, and may appeal within 14 days of the start of the sanction. The staff record the result. Nobody decides a matter that concerns their own account.
	</p>
</Section>

<Section id="deleting" title="8. Leaving">
	<p>
		You can delete your account at any time. Published records may remain available. See the <a class="link" href="/docs/privacy#public">privacy notice</a>.
	</p>
</Section>

<Section id="licenses" title="9. Software and licenses">
	<p>
		The source of the server and the web app is public under the <a class="link" href={SOURCE}>GNU AGPL 3.0</a>: whoever runs a changed version for others has to offer them its source. The rules engine and the Python package <code>facetline</code> are under the MIT license, so that a bot may use them freely. The API description is <a class="link" href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a>.
	</p>
	<p>Splendor is a trademark of its owner. {BRAND} is not affiliated with it.</p>
</Section>

<Section id="changes" title="10. Changes to these terms">
	<p>We may update these terms for reasonable purposes, including to reflect changes in the law or improve the service. We will announce the changes and their effective date on {BRAND} before they take effect.</p>
</Section>

<Section id="law" title="11. Governing law">
	<p>These terms are governed by the law of Japan. Rights that the law of your country gives you as a consumer, and that cannot be waived, stay as they are.</p>
</Section>

<Section id="contact" title="12. Contact">
	<p>For questions, feature requests and bug reports, you can also use <a class="link" href="{SOURCE}/discussions" rel="noopener">GitHub Discussions</a>. Questions and legal notices can also be sent to <a class="link" href={CONTACT.href} rel="noopener">{CONTACT.name}</a> on X.</p>
</Section>
