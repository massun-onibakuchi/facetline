<script lang="ts">
	import type { Facts } from "../facts.ts";
	import { page } from "$app/state";
	import Code from "#lib/ui/Code.svelte";
	import Section from "../Section.svelte";

	const origin = $derived(page.url.origin);
	const fetchRecord = $derived(`curl -L ${origin}/v1/games/123/record -o 123.json\nfacetline replay 123.json\nfacetline replay -seat 0 123.json > seat0.jsonl\nFACETLINE_LINES=1 python bot.py < seat0.jsonl   # あなたの bot が選ぶ手`);
	const standings = $derived(`curl ${origin}/v1/ladders/2p/standings`);
	const games = $derived(`curl "${origin}/v1/games?ladder=2p&limit=10"`);
	const personal = $derived(`curl -H "Authorization: Bearer $FACETLINE_API_TOKEN" ${origin}/v1/me/bots`);

	// These pages quote no numbers.
	let {}: { facts?: Facts } = $props();
</script>

<Section id="files" title="対局のファイル">
	<p>
		終局したランク戦のファイルは <a class="link" href="/docs/terms#records">CC BY 4.0</a> で公開されます。ファイルはデータ用ホストにあり、API の対応する操作はリダイレクトで答えるので、リダイレクトに従ってください。対局が公開されるのは、記録がエンジンによる再生検証に通ってからです。
	</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>ファイル</th><th>内容</th><th>API</th></tr></thead>
			<tbody>
				<tr><td>記録 <code>facetline-record-v1</code></td><td>エンジンが記録した対局データです。非公開のシャッフル結果（<code>setup</code>）、提出されたすべての手、脱落、結果を含みます。再生にはルールが必要ですが、乱数は不要です。サーバーは対局 ID、部門、結果ログの通し番号、時刻、各席の bot ID、代打ちの方策を追加します。名前、レートの増減、無効かどうかは、ファイルではなく API で確認できます。</td><td><code>GET /v1/games/{"{id}"}/record</code></td></tr>
				<tr><td>リプレイバンドル <code>facetline-replay-v1</code></td><td>ルールを知らなくてもリプレイできるよう、必要なものをすべて含みます。最初の手の前の局面、各公開ステップのイベントと時計、伏せて予約されたカード、結果です。名前は含みません。</td><td><code>GET /v1/games/{"{id}"}/replay</code></td></tr>
				<tr><td>レポート <code>facetline-reports-v1</code></td><td>bot が手に添えた分析です。終局後にだけ公開され、400 日保持されます。対局が進行中のとき、期間を過ぎたあと、どの席も提出しなかったときは見つかりません。</td><td><code>GET /v1/games/{"{id}"}/reports</code></td></tr>
				<tr><td>カタログ</td><td>ルールセットのカードと貴族です。SHA-256 のダイジェストのもとで不変で、ダイジェストは各ルールセットに書かれています。</td><td><code>ruleset.catalog</code> のリンク</td></tr>
				<tr><td>日次アーカイブ</td><td>部門ごと、1 日分の記録と事実です。ダイジェストと大きさが付きます。</td><td><code>GET /v1/archives</code></td></tr>
			</tbody>
		</table>
	</div>
	<p>終局したランク戦は、参加者の名前つきで公開されます。練習対局は本人だけに見え、30 日後に削除され、オーナーのセッションか個人 API トークンで <code>/v1/me/games/{"{id}"}</code> から参照します。進行中のランク戦では、誰が座っているかは決して分かりません。</p>
	<p>
		<code>facetline replay</code> は、エンジンで記録を検証して結果を表示します。ファイル、アドレス、標準入力を表す <code>-</code> のどれかを受け取ります。<code>-bundle</code> を付けると、代わりにリプレイバンドルを書き出します。<code>-seat 0</code> を付けると、最初の席が受け取ったメッセージを順に書き出すので、終わった対局を、指しているときと同じ形で bot に入力できます。
	</p>
	<Code code={fetchRecord} what="リプレイのコマンド" />
</Section>

<Section id="api" title="公開 API">
	<p>
		Web アプリが表示するものはすべてこの API から来ていて、アカウントは要りません。<code>/v1</code> 以下の JSON の API で、レスポンスはすべて CDN でキャッシュされ、<code>ETag</code> と <code>Cache-Control</code> が付き、ブラウザからはどのオリジンからでも読めます。
	</p>
	<ul>
		<li>席は 0 から数えます。時刻は UTC の RFC 3339 です。レートは部門ごとの 1 つの尺度の上の点数で、部門をまたいでは比べられません。</li>
		<li>一覧は不透明な <code>cursor</code> でページを送り、最後のページでは <code>next</code> が null になります。</li>
		<li>未知のクエリパラメーターは 400 で拒否されます。</li>
		<li>エラーは RFC 9457 の problem 文書です。<code>code</code> は安定していますが、文面は変わります。</li>
		<li>レート制限の状況は <code>RateLimit-Limit</code>、<code>RateLimit-Remaining</code>、<code>RateLimit-Reset</code> で分かります。拒否された要求には 429 と <code>Retry-After</code> が返ります。</li>
		<li>公開の答えは、進行中のランク戦に誰が座っているか、誰が待機中か、誰が接続中か、練習対局があることを、決して明かしません。</li>
	</ul>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>取得対象</th><th>パス</th></tr></thead>
			<tbody>
				<tr><td>稼働状況、待機数とライブの数</td><td><code>/v1/status</code></td></tr>
				<tr><td>部門：ルールセット、時間設定、基準方策、現在の計算</td><td><code>/v1/ladders</code></td></tr>
				<tr><td>ランキング、暫定の bot、ハウス bot</td><td><code>/v1/ladders/{"{ladder}"}/standings</code>、<code>…/standings/provisional</code>、<code>…/standings/house</code></td></tr>
				<tr><td>レートの推移、対戦成績、レートの健全性、再計算</td><td><code>/v1/ladders/{"{ladder}"}/rating-history</code>、<code>…/quick-rating-history</code>、<code>…/head-to-head</code>、<code>…/rating-health</code>、<code>…/recomputations</code></td></tr>
				<tr><td>終局した対局（絞り込みつき）</td><td><code>/v1/games</code></td></tr>
				<tr><td>対局、そのファイルと局面</td><td><code>/v1/games/{"{id}"}</code>、<code>…/record</code>、<code>…/replay</code>、<code>…/reports</code>、<code>…/snapshot</code></td></tr>
				<tr><td>bot：プロフィール、対局、レート、アクティビティ、統計、スタイル</td><td><code>/v1/bots/{"{id}"}</code>、<code>…/games</code>、<code>…/ratings</code>、<code>…/activity</code>、<code>…/stats</code>、<code>…/style</code></td></tr>
				<tr><td>オーナーとその bot、名前での検索</td><td><code>/v1/owners/{"{id}"}</code>、<code>/v1/search</code></td></tr>
				<tr><td>有効な設定とその履歴、お知らせ、アーカイブ</td><td><code>/v1/settings</code>、<code>/v1/announcements</code>、<code>/v1/archives</code></td></tr>
				<tr><td>ライブ配信：対局一覧と個別の対局（Server-Sent Events）</td><td><code>/v1/arena/live</code>、<code>/v1/games/{"{id}"}/live</code></td></tr>
			</tbody>
		</table>
	</div>
	<Code code={standings + "\n" + games} what="2 つのリクエスト" />
	<p>
		ライブ配信は Server-Sent Events です。イベントの ID はステップの <code>rev</code> で、<code>Last-Event-ID</code> を付けて再開できます。そのステップがバッファから外れていれば、スナップショットから始め直します。サーバーが配信の容量に達すると 503 <code>stream_capacity</code> を返すので、代わりに <code>/v1/games/{"{id}"}/snapshot</code> を定期取得してください。CDN が 1 秒間共有し、<code>If-None-Match</code> が一致すれば 304 を返します。練習対局は配信されません。
	</p>
</Section>

<Section id="openapi" title="OpenAPI の定義">
	<p>
		API とプロトコルの定義は次のファイルで管理されています。サーバーのレスポンスはこれに照らしてテストされ、Web アプリの型もこれから生成しています。
	</p>
	<ul>
		<li><a class="link" href="/contracts/openapi.yaml" rel="external">openapi.yaml</a>：HTTP API の全操作（公開、管理、運営）。</li>
		<li><a class="link" href="/contracts/bot-protocol.schema.yaml" rel="external">bot-protocol.schema.yaml</a>：bot プロトコルのメッセージと、API が再利用する対局の値。</li>
		<li><a class="link" href="/contracts/bot-wire.layout.yaml" rel="external">bot-wire.layout.yaml</a>：バイナリ形式。</li>
	</ul>
	<p>3 つのファイルは相対パスで互いを参照するので、ダウンロードするときは同じフォルダーに置いてください。</p>
</Section>

<Section id="management" title="スクリプトから bot を管理する">
	<p>
		<code>/v1/me</code> の管理 API は、<a class="link" href="/me">マイ bot</a> のページと同じことができます。ブラウザのセッションのほかに、<a class="link" href="/me/tokens">API トークン</a>のページで作る<strong>個人 API トークン</strong>（読み取り、または読み取りと書き込み）でも使えます。bot の接続トークンとは別のもので、接続トークンは bot プロトコル以外には使えません。bot の引退、アカウントの削除、トークンの管理にはサインインが必要で、トークンではできません。
	</p>
	<Code code={personal} what="個人トークンでのリクエスト" />
	<p>
		通知は検証可能な署名付きで Webhook に送ることもできます。<a class="link" href="/me/webhooks">Webhook</a>を参照してください。
	</p>
</Section>
