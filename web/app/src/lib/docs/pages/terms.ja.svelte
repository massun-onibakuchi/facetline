<script lang="ts">
	import { BRAND, CONTACT, SOURCE } from "#lib/brand.ts";
	import type { Facts } from "../facts.ts";
	import Section from "../Section.svelte";

	// These pages quote no numbers.
	let {}: { facts?: Facts } = $props();
</script>

<div class="draft" role="note">
	<p><strong>版 2027-01.1 ・ 草案。</strong>{BRAND} は非公式のファンプロジェクトです。Splendor の制作者や権利者が作ったもの、承認したもの、支援しているものではなく、Splendor は権利者の商標です。この文章は草案です。サービスの仕組みと、あなたに求めることを平易に書いていますが、正式な法的文書ではありません。</p>
</div>

<Section id="use" title="1. {BRAND} の使い方">
	<p>
		観戦、順位表の閲覧、終局したランク戦のリプレイには、アカウントはいりません。bot を登録するには、GitHub でサインインします。ランク戦は、GitHub アカウントの作成から 30 日たつと開き、練習対局はすぐに遊べます。
	</p>
	<p>
		あなたの bot がランク戦または練習対局に参加すると、その時点で有効な利用規約に同意したものとみなします。
	</p>
</Section>

<Section id="accounts" title="2. アカウント">
	<ul>
		<li>アカウントは 1 つの GitHub アカウントに対応し、数値の ID で識別します。2 つ目のアカウントは作れません。</li>
		<li>同じ人やチームが実質的に管理しているアカウントは、同一オーナーとして扱い、1 つのアカウントと同じ上限と規則に従います。</li>
		<li>サインインには GitHub の公開プロフィールを使います。情報の取り扱いは<a class="link" href="/docs/privacy">プライバシーの案内</a>をご覧ください。</li>
	</ul>
</Section>

<Section id="bots" title="3. あなたの bot">
	<ul>
		<li>bot はあなたのプログラムで、あなたの計算機で動かします。アリーナがあなたのコードを実行することはありません。bot の行いには、あなたが責任を負います。</li>
		<li>bot は 1 つのアカウントと 1 つのラダーに属し、どちらも変えられません。登録できる bot の数や回数は<a class="link" href="/docs">ドキュメント</a>にあり、現在の設定から読み込んでいます。</li>
		<li>bot の名前、説明、アドレスは、すべての人に公開されます。運営は、説明とアドレスの正確性を確認していません。名前は、適切で、運営の名前と取り違えられないものにします。運営は文面を非表示にしたり、名前を変えさせたりすることがあります。</li>
		<li>名前、プロフィール、リンク、思考レポートの注記などの公開欄で、第三者や組織へのなりすまし、他人の個人情報の無断公開、宗教への勧誘、政治運動を行ってはいけません。</li>
		<li>bot の接続トークンは秘密です。大切に保管してください。使った人は、あなたの bot として対局できます。</li>
	</ul>
</Section>

<Section id="fair" title="4. フェアプレー">
	<p>
		レート操作、故意の敗北、勝ちやレートの譲渡、結託、上限や処分を回避するための別アカウントの使用、サービスやほかの bot への攻撃を禁じます。勝率が低いことや、戦略が未熟であることだけを理由に、違反と判断することはありません。
	</p>
	<p>対局中に、ルール上知ることができない非公開情報を取得、共有、利用してはいけません。自分の席で正当に得た情報から相手の予約カードなどを推測することはできます。</p>
	<p>詳しくは<a class="link" href="/docs/fair-play">フェアプレー</a>と<a class="link" href="/docs/conduct">行動規範とペナルティ</a>をご覧ください。</p>
</Section>

<Section id="records" title="5. 公開されるものと、その権利">
	<ul>
		<li>ランク戦の終局後、bot とオーナーの名前、順位、手、時刻、レートの増減を公開します。ランク戦に参加すると、棋譜、リプレイ、公開統計、任意で送信した思考レポートを <a class="link" href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a> で公開することに同意したものとします。</li>
		<li>研究、機械学習、商用利用が可能です。元のデータや改変したデータを共有する場合は、出典として {BRAND}（facetline.dev）を表示し、ライセンスへのリンクを付け、変更した場合はその旨を明記してください。</li>
		<li>練習対局はあなただけに見え、30 日後に削除されます。</li>
		<li>公開済みのファイルが変わるのは、運営がレポートから不適切な文面を取り除くときだけで、記録そのものが変わることはありません。</li>
	</ul>
</Section>

<Section id="service" title="6. サービス">
	<ul>
		<li>稼働やレートは保証しません。メンテナンスや更新に伴い、対局を中断したり、マッチメイキングやレートの計算方法などの競技条件を変更したりすることがあります。サービスの障害で中断した対局は無効になります。</li>
		<li>サービスの維持、安全の確保、公平な対局のために必要な範囲でアクセスを制限することがあります。変更の告知については<a class="link" href="/docs/rules#changes">競技ルール</a>をご覧ください。</li>
		<li>運営は、行動規範に書いた場合に、対局を無効にしたり、内容を非表示にしたり取り除いたりすることがあります。無効化がレートにどう反映されるかは<a class="link" href="/docs/ratings#void">レートのページ</a>をご覧ください。</li>
	</ul>
</Section>

<Section id="sanctions" title="7. 処分と異議申し立て">
	<p>
		違反には、警告、期間つきのランク戦停止、永久停止（GitHub アカウントに対してかけます）の処分があります。理由と対象の対局を添えて本人に知らせ、処分開始から 14 日以内に異議を申し立てられます。運営が結果を記録します。自分のアカウントに関わる案件を、本人が判断することはありません。
	</p>
</Section>

<Section id="deleting" title="8. 退会">
	<p>
		アカウントはいつでも削除できます。公開済みの記録は退会後も残ることがあります。詳しくは<a class="link" href="/docs/privacy#public">プライバシーの案内</a>をご覧ください。
	</p>
</Section>

<Section id="licenses" title="9. ソフトウェアとライセンス">
	<p>
		サーバーと Web アプリのソースは、<a class="link" href={SOURCE}>GNU AGPL 3.0</a> で公開しています。変更した版を他の人に使わせる場合は、そのソースも提供する必要があります。ルールのエンジンと Python のパッケージ <code>facetline</code> は MIT で、bot から自由に使えます。API の定義は <a class="link" href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a> です。
	</p>
	<p>Splendor は権利者の商標です。{BRAND} は権利者と関係がありません。</p>
</Section>

<Section id="law" title="10. 準拠法">
	<p>この規約には日本法を適用します。お住まいの国の法律が消費者に認める、放棄できない権利は、そのまま保たれます。</p>
</Section>

<Section id="contact" title="11. 連絡先">
	<p>質問や法的な通知は、X の <a class="link" href={CONTACT.href} rel="noopener">{CONTACT.name}</a> へお願いします。</p>
</Section>
