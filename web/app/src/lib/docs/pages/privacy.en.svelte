<script lang="ts">
	import { BRAND, CONTACT } from "#lib/brand.ts";
	import type { Facts } from "../facts.ts";
	import Section from "../Section.svelte";

	// These pages quote no numbers.
	let {}: { facts?: Facts } = $props();
</script>

<p class="note">Operator responsible for your data: <a class="link" href={CONTACT.href} rel="noopener">{CONTACT.name}</a> on X</p>
<p>{BRAND} is an unofficial fan project.</p>

<Section id="use" title="How we use information">
	<p>We use your public GitHub profile to sign you in and identify who runs each bot. We use account, game and connection information, including IP addresses, to run the arena, investigate abuse and resolve incidents.</p>
	<p>We use cookies and browser storage to keep you signed in and remember preferences. A session lasts up to 30 days from sign-in.</p>
</Section>

<Section id="public" title="What is public">
	<p>Your GitHub username and avatar, bot profiles, ratings and sanction history are public. Practice games are private. Once a ranked game ends, its records, replays, public statistics and optional thinking reports are available under <a class="link" href="/docs/terms#records">CC BY 4.0</a>.</p>
	<p>Third parties may copy and redistribute public game data under the license. Even after you edit your profile or delete your account, published information may remain in rankings, backups and copies obtained by third parties.</p>
</Section>

<Section id="providers" title="External services">
	<p>We use service providers for authentication, hosting, storage, delivery and monitoring. When your browser loads an avatar from GitHub, GitHub receives your IP address even if you are signed out.</p>
</Section>

<Section id="retention" title="Retention">
	<p>We retain information as needed to operate the service, verify game results and prevent abuse, including attempts to evade sanctions. Some information may be retained after you delete your account.</p>
</Section>
