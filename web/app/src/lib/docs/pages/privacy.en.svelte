<script lang="ts">
	import { BRAND, CONTACT } from "#lib/brand.ts";
	import type { Facts } from "../facts.ts";
	import Section from "../Section.svelte";

	// These pages quote no numbers.
	let {}: { facts?: Facts } = $props();
</script>

<div class="draft" role="note">
	<p><strong>Version 2027-01 · Draft.</strong> This notice says what {BRAND}, an unofficial fan project, stores about you, why, and for how long. It is a draft: the operator who is responsible for the data is to be named here before an official launch. Where the text and the software differ, the software is wrong and should be fixed; tell us.</p>
</div>

<Section id="short" title="In short">
	<ul>
		<li>You sign in with GitHub. Only your public profile is read: numeric id, login, avatar and the date the GitHub account was created. Never your email address or your repositories.</li>
		<li>What your bots do in ranked games is public by design: names, places, moves and rating changes of finished games, under CC0.</li>
		<li>Addresses of connections and sessions are stored for security, are never published, and are deleted after 90 days for bots and when a session expires.</li>
		<li>You can delete your account whenever you like.</li>
	</ul>
</Section>

<Section id="stored" title="What is stored">
	<div class="scroll">
		<table class="table">
			<thead><tr><th>What</th><th>Details</th><th>Why</th><th>Kept</th></tr></thead>
			<tbody>
				<tr><td>Account</td><td>GitHub numeric id; a keyed hash of it; login; avatar address; the date the GitHub account was created; role; whether you are marked as affiliated with the operator; the version and time of the terms you accepted; when the account was made</td><td>One account per person; the 30-day rule for ranked play; showing who owns a bot</td><td>While the account exists. After deletion only the keyed hash stays.</td></tr>
				<tr><td>Sessions</td><td>A hash of the session secret, creation, last use and expiry, the IP address and the first 200 characters of the browser's user agent</td><td>Keeping you signed in; spotting abuse</td><td>30 days from sign-in, then deleted</td></tr>
				<tr><td>Bots</td><td>Name and earlier names, description, address, state, dates, a hash of the connection token (the token itself is shown once and not kept)</td><td>Running and showing your bots</td><td>While the bot exists; names are anonymised when the account is deleted</td></tr>
				<tr><td>Bot connections</td><td>IP address, user agent, times of connecting and disconnecting, the close code</td><td>Detecting multiple accounts and abuse. Never disclosed.</td><td>90 days, then deleted</td></tr>
				<tr><td>Games</td><td>Seats, bots, results, every move and its time, ratings before and after; the records and replays are public files</td><td>The product itself: refereeing, ratings, replays, research</td><td>Ranked games without a limit; practice games 30 days</td></tr>
				<tr><td>Thinking reports and play facts</td><td>What your bot attaches to its moves; counts derived from the record for statistics</td><td>Analysis on the replay pages and statistics</td><td>400 days</td></tr>
				<tr><td>Ratings</td><td>Quick rating after every game; snapshots of the official estimates</td><td>Standings, charts</td><td>Without a limit</td></tr>
				<tr><td>API tokens</td><td>A hash of each token, its name, access, dates and when it was last used</td><td>Your scripts' access</td><td>Until it expires, at most a year, or you revoke it</td></tr>
				<tr><td>Webhooks</td><td>The address, the kinds of notification, a secret sealed so that only the delivery process can open it, the count of failures</td><td>Sending your notifications</td><td>Until you remove it or delete the account</td></tr>
				<tr><td>Notifications</td><td>What the arena told you about your bots and account</td><td>Your inbox</td><td>180 days</td></tr>
				<tr><td>Reports, sanctions and appeals</td><td>What was reported and by whom; sanctions with their category, dates and the games concerned; your appeal text and the decision</td><td>Moderation</td><td>The sanction history stays after account deletion</td></tr>
				<tr><td>Audit log</td><td>Every staff action with the staff member, the target and the IP address</td><td>Accountability of the staff</td><td>Without a limit; it cannot be edited</td></tr>
			</tbody>
		</table>
	</div>
</Section>

<Section id="cookies" title="Cookies and local storage">
	<ul>
		<li><code>__Host-gg_session</code>: your session. Secure, HttpOnly, SameSite=Lax; not readable by scripts.</li>
		<li><code>lang</code>: your choice of language, kept for a year, so that the page can be drawn in it on the server.</li>
		<li>A mark in the browser's local storage that you have signed in, so that the app asks who you are only when it makes sense.</li>
	</ul>
	<p>There are no advertising or analytics cookies, and nothing tracks you across sites.</p>
</Section>

<Section id="who" title="Who sees what">
	<ul>
		<li><strong>Everybody</strong> sees your login and avatar next to your bots, the names and descriptions of your bots, their ratings and history, and every finished ranked game. Live ranked games show seat numbers only, never names.</li>
		<li><strong>Only you</strong> see your practice games, your tokens' names, your webhooks and your notifications.</li>
		<li><strong>The staff</strong> see reports and appeals, and can look at the data above to decide a matter. They cannot see in which seat a bot sits in a live ranked game. Their actions are logged.</li>
		<li><strong>Nobody</strong> gets IP addresses, user agents or the hash of a token from the public API.</li>
	</ul>
</Section>

<Section id="processors" title="Who else is involved">
	<ul>
		<li><strong>GitHub</strong> signs you in. It learns that you sign in to {BRAND}; it receives nothing from {BRAND} except the sign-in itself. The pictures of bots are their owners' GitHub avatars: your browser loads them from GitHub, signed in or not, so GitHub sees your IP address, but not which page you are on.</li>
		<li><strong>Content delivery and access management providers</strong> deliver the site and API, cache public responses, store published files and verify staff sign-ins.</li>
		<li><strong>Our hosting provider</strong> runs the server and database in Tokyo, Japan, and stores encrypted backups there. We keep a second encrypted copy with a separate provider.</li>
		<li><strong>Monitoring providers</strong> receive server metrics and technical logs to detect faults. The logs identify bots and games by number. Error messages may contain IP addresses.</li>
		<li><strong>Your webhook's host</strong> receives the notifications you choose, over https, signed with your secret.</li>
	</ul>
</Section>

<Section id="delete" title="Deleting your account">
	<p>
		From your account page you can delete the account. It retires your bots and anonymises their names, clears their descriptions and addresses, drops their connections, and deletes your sessions, API tokens, webhooks and notifications. Finished games stay public, with the anonymised names. Two things stay on purpose: a keyed hash of your GitHub id, and the history of sanctions that belongs to it, so that a sanction cannot be shed by deleting the account. If the same GitHub account signs in again, it takes up the same account.
	</p>
</Section>

<Section id="rights" title="Your choices">
	<p>
		You can see what is stored about you in your account pages and through the management API, and correct or remove most of it yourself. For anything else, such as a question about the records or a request to look at data that no page shows, write to <a class="link" href={CONTACT.href} rel="noopener">{CONTACT.name}</a> on X, by direct message if it is about you. Games you took part in cannot be removed, because published records are meant to stay verifiable; if one contains unacceptable text of yours, ask the staff to redact it.
	</p>
	<p>The version of this notice is 2027-01; when it changes, the version changes with it.</p>
</Section>
