<script lang="ts">
	import { BRAND, CONTACT } from "#lib/brand.ts";
	import type { Facts } from "../facts.ts";
	import Section from "../Section.svelte";

	// These pages quote no numbers.
	let {}: { facts?: Facts } = $props();
</script>

<p class="note">データの取り扱いに責任を持つ運営者：<a class="link" href={CONTACT.href} rel="noopener">{CONTACT.name}</a>（X）</p>
<p>{BRAND} は非公式のファンプロジェクトです。</p>

<Section id="use" title="情報の利用目的">
	<p>GitHub の公開プロフィールを使って、本人確認と bot のオーナーの識別を行います。アカウントや対局の情報、IP アドレスを含む接続情報を、サービスの提供、不正の調査、障害への対応に利用します。</p>
	<p>サインイン状態の維持や設定の保存に Cookie とブラウザのストレージを使います。セッションの有効期間はサインインから最大 30 日です。</p>
</Section>

<Section id="public" title="公開される情報">
	<p>GitHub のユーザー名とアバター、bot のプロフィール、レート、処分歴は公開されます。練習対局は非公開です。ランク戦の終局後、棋譜、リプレイ、公開統計、任意で送信した思考レポートは <a class="link" href="/docs/terms#records">CC BY 4.0</a> で利用できます。</p>
	<p>第三者はライセンスに従って公開対局データを複製・再配布できます。プロフィールの変更や退会後も、公開済みの情報がランキング、バックアップ、第三者が取得したコピーに残ることがあります。</p>
</Section>

<Section id="providers" title="外部サービス">
	<p>認証、ホスティング、保管、配信、監視に外部サービスを利用します。ブラウザが GitHub からアバターを読み込むと、サインインの有無にかかわらず GitHub に IP アドレスが伝わります。</p>
</Section>

<Section id="retention" title="情報の保持">
	<p>サービスの運営、対局結果の検証、処分の回避を含む不正の防止に必要な範囲で情報を保持します。退会後も一部の情報が残る場合があります。</p>
</Section>
