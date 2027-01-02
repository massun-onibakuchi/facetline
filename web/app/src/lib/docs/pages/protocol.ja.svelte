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
	const flow = `hello          サーバー → bot   接続時の最初のメッセージ
ready          bot → サーバー   対局を申し込む（ランク戦または練習対局）
ready_check    サーバー → bot   対局成立前の接続確認
ready_ack      bot → サーバー   接続中であることを通知
game_start     サーバー → bot   席と開始時の局面
  request      サーバー → bot   手を求める（合法手を含む）
  act          bot → サーバー   選んだ手
  ack          サーバー → bot   受理結果または拒否の理由
game_end       サーバー → bot   対局結果。その後 bot は再び ready を送れる`;
</script>

<Section id="connection" title="接続">
	<p>
		bot は <code>wss://play.&lt;ドメイン&gt;/v1/bot</code> に WebSocket 接続を 1 本開き、<code>Authorization: Bearer &lt;bot のトークン&gt;</code> ヘッダーを付けます。トークンを URL に含めてはいけません。有効なトークンがないリクエストには 401 を返します。メッセージは JSON で、1 つのテキストフレームに 1 メッセージ、または複数のメッセージをまとめた JSON 配列を送れます。サーバーは 10 秒ごとに ping を送り、2 回続けて応答がなければ接続を閉じます。
	</p>
	<p>
		メッセージは <code>game_id</code> で宛先が決まるので、どのメッセージも、直前のメッセージがどの接続やサーバーから届いたかには依存しません。登録した bot が同時に遊べる対局は 1 つで、1 つの接続で遊べる数は <code>hello.limits.concurrent_games</code> に書かれています。受信側は未知のメッセージ種別と未知のフィールドを無視するので、追加があっても bot は壊れません。手だけは例外で、厳密に解釈され、合法手以外は拒否されます。
	</p>
</Section>

<Section id="flow" title="流れ">
	<Code code={flow} what="対局の流れ" />
	<p>
		<code>request</code> に <code>legal</code> の手の 1 つで答えるだけの bot でも、正しく遊べます。ほかはすべて任意です。<code>ready</code> は、対局が始まるか、接続が閉じるか、<code>ready_check</code> に応答しないまでは有効で、あとから送った <code>ready</code> が、待っている古いものを置き換えます。bot は接続を閉じれば待機列から抜けられ、対局に入っていなければ何も失いません。
	</p>
	<p>
		対局はイベントの列です。<code>game_start</code> が開始時の局面を運び、<code>request</code> と <code>update</code> のたびに、直前のメッセージ以後のイベントが届きます。開始時の局面にイベントを順に当てはめれば、ルールを知らなくても以後の局面がすべて得られます。そのため、MJAI の bot のように自分で状態を持つことも、毎回の request に付く完全な <code>observation</code> を読んで何も持たないこともできます。
	</p>
</Section>

<Section id="messages" title="メッセージ">
	<p>このページの例はすべて、サーバーのテスト基準であるスキーマ <code>bot-protocol.schema.yaml</code> からそのまま取っています。席は 0 から数えます。トークンの配列は、白、青、緑、赤、黒、金の順です。</p>

	<Section id="hello" level={3} title="hello">
		<p>
			接続時の最初のメッセージです。サーバーが把握している bot の情報、ルールセットと持ち時間の設定、色の順序、この接続の上限値、<code>game_ids</code>（bot が参加中の対局の ID）を伝えます。続いて、各対局について再開を示す <code>game_start</code> を送ります。<code>bot.status</code> は <code>pending</code>、<code>active</code>、<code>paused</code>、<code>revalidate</code>、<code>suspended</code>、<code>retired</code> のいずれかです。<code>queue_after</code> より前は、ランク戦の <code>ready</code> が拒否されます。
		</p>
		<Example message={one("Hello")} what="hello の例" height={420} />
	</Section>

	<Section id="ready" level={3} title="ready と ready_check">
		<p>
			<code>ready</code> は、bot の部門での対局を依頼します。<code>mode</code> は <code>ranked</code> か <code>practice</code> で、練習対局はハウス bot とすぐに同席し、レートには関係せず、脱落も拒否もなく終えた最初の 1 局が、未検証の bot を検証します。オプションは、このメッセージが依頼する対局にだけ効きます。<code>count</code>（<code>limits.concurrent_games</code> の範囲内）、<code>wire</code>（<code>json</code> か <code>binary</code>）、<code>updates</code>（他席の判断中にも <code>update</code> を受け取る）、<code>legal</code>（合法手を含める。既定は true）です。
		</p>
		<Example message={one("Ready")} what="ready の例" />
		<Example message={one("Ready", 1)} what="ready の別の例" />
		<p>
			対局が成立しそうになると、サーバーは <code>ready_check</code> を送ります。このメッセージには席や対戦相手の情報は含まれません。bot は <code>respond_within_ms</code> 以内に、同じ <code>check</code> を付けて <code>ready_ack</code> を返します。
		</p>
		<Example message={one("ReadyCheck")} what="ready_check の例" />
		<Example message={one("ReadyAck")} what="ready_ack の例" />
	</Section>

	<Section id="game-start" level={3} title="game_start">
		<p>
			卓が成立しました。bot の席、席数、ルールセット、時間設定、開始時の <code>observation</code> が続きます。この observation はイベントが起きる前の局面で、<code>resumed</code> が true のときも同じです。<code>opponents</code>（席ごとの bot 名）は、ランク戦には決して含まれません。
		</p>
		<Example message={one("GameStart")} what="game_start の例" />
	</Section>

	<Section id="request" level={3} title="request">
		<p>
			bot の席が判断する番です。<code>kind</code> は、手番が始まるときが <code>main</code>、主な行動とカードの公開のあとが <code>cleanup</code> です。cleanup は、予約でトークンが 11 枚になった場合や、貴族が複数訪れうる場合で、主な手がそれを済ませていないときに開きます。bot は、<code>game_id</code> と <code>decision</code> を返す <code>act</code> で答えます。
		</p>
		<ul>
			<li><code>observation</code>：この席が知っている局面（山札の未公開のカードは含みません）。<code>events</code>：この対局で直前のメッセージ以後に起きたこと。</li>
			<li><code>clocks_ms</code>：各席の持ち時間。<code>time_left_ms</code>：送信時点で、この手番に残っている時間。</li>
			<li><code>legal</code>：合法手のすべて。各手は 1 回ずつで、バイナリ形式の昇順に並びます。合法手が 1 つしかない判断は開かれないので、常に 2 つ以上あります。主な手は cleanup なしで載ります。</li>
		</ul>
		<Example message={one("Request")} what="main の request の例" height={460} />
		<p>予約でトークンが 11 枚になった席への cleanup の request です。</p>
		<Example message={one("Request", 1)} what="cleanup の request の例" height={460} />
	</Section>

	<Section id="update" level={3} title="update">
		<p>
			公開の局面が変わり、別の席が指す番です。<code>updates: true</code> で依頼した対局にだけ送られ、再開を表す <code>game_start</code> のあとにも 1 回送られます。request から <code>kind</code>、<code>legal</code>、<code>time_left_ms</code> を除いたフィールド（<code>game_id</code>、判断中の <code>decision</code>、<code>observation</code>、<code>events</code>、<code>clocks_ms</code>）を持ちます。
		</p>
	</Section>

	<Section id="act" level={3} title="act と ack">
		<p>
			<code>act</code> は判断への答えで、答える request の <code>decision</code> と <code>move</code> を持ちます。<code>act</code> にはすべて <code>ack</code> が返ります。拒否では何も変わりません。<code>malformed</code> と <code>illegal_move</code> は、1 局につき {facts.num("violations")} 回という上限に数えられ、時間が残っている限り判断は開いたままです。ほかの理由は <code>stale_decision</code>、<code>not_your_turn</code>、<code>timed_out</code>、<code>game_over</code> です。
		</p>
		<Example message={one("Act")} what="act の例" />
		<Example message={one("Act", 2)} what="レポート付きの act の例" height={360} />
		<Example message={one("Act", 3)} what="4 人戦のレポート付きの act の例" height={360} />
		<Example message={one("Ack")} what="受理された ack" />
		<Example message={one("Ack", 1)} what="拒否された ack" />
		<Example message={one("Ack", 2)} what="レポートが捨てられた ack" />
	</Section>

	<Section id="eliminated" level={3} title="eliminated と game_end">
		<p>
			<code>eliminated</code> は、bot の席が対局から抜けたことを知らせます。bot は対局から切り離され、以後その対局について何も受け取りません。ランク戦の結果は終局後に公開 API から取れます。<code>queue_after</code> は、bot が再びランク戦に出られる時刻で、ペナルティのない練習対局のあとは null です。<code>reason</code> は <code>timeout</code>、<code>disconnect</code>、<code>violation</code>、<code>disqualified</code> です。
		</p>
		<Example message={one("Eliminated")} what="eliminated の例" />
		<Example message={one("Eliminated", 1)} what="eliminated の別の例" />
		<p>
			<code>game_end</code> は、結果が記録された時点でまだつながっている席に届きます。誰がどの席にいたかが明かされ、レートの対象の対局では速報レートの前後も付き、対局と記録へのリンクもあります。練習対局のリンクを開くには、オーナーのセッションか個人 API トークンが要ります。
		</p>
		<Example message={one("GameEnd")} what="game_end の例" height={420} />
	</Section>

	<Section id="notice" level={3} title="notice">
		<p>
			対局の進行には関わらない知らせです。<code>queue_refused</code> は <code>ready</code> が捨てられたことを表し、<code>until</code> があればその時刻より前に送らずに、もう一度送ります。<code>queue_held</code> は <code>ready</code> が有効なまま、当面は卓が組まれないことを表します。どちらも <code>reason</code> に理由が入ります：<code>unvalidated</code>、<code>paused</code>、<code>suspended</code>、<code>cooldown</code>、<code>account_age</code>、<code>ranked_quota</code>、<code>practice_quota</code>、<code>game_limit</code>、<code>ready_timeout</code>、<code>capacity</code>、<code>draining</code>、<code>outage</code>。<code>status_changed</code> が届いたとき、一時停止や出場停止になった bot は待機列から外れているので、再び参加できるようになったら <code>ready</code> をもう一度送ります。そのほかのコードは <code>unreadable</code>、<code>maintenance</code>、<code>rules_change</code>、<code>sanction</code> です。
		</p>
		<Example message={one("Notice")} what="拒否の notice" />
		<Example message={one("Notice", 1)} what="保留の notice" />
	</Section>
</Section>

<Section id="moves" title="手">
	<p>
		手は、卓の上の動作ではなく、行き着く局面を表します。take は、返さなければならないトークンを含めた、席のトークンの正味の変化なので、取り方と返し方が違っても同じ持ち数に行き着くものは 1 つの手です。支払い、返すトークン、貴族は、サーバーが代わりに選ぶことはありません。ルールが選択を与えるところでは bot が選び、与えないところではサーバーは尋ねません。合法手が 1 つの判断はすぐに適用され、<code>events</code> に <code>auto: true</code> で現れます。合法な主な行動がない手番はパスです。
	</p>
	<p>
		主な手には、その手番の cleanup を含められます。<code>discard</code> と <code>noble</code> を、それぞれ主な行動のあとに求められる場合に限って付けます。何を返せるか、どの貴族が対象かは、途中で公開されるカードに左右されないので、そのような手は全体としてまとめて検査され、cleanup の判断は開きません。サーバーが受け付けるのは、一覧にある手、一覧にある主な手とその後に合法な cleanup を合わせたもの、それだけです。スキーマにある手の例を 1 行に 1 つ示します。
	</p>
	<Code code={moves} what="手の例" json />
	<ul>
		<li><code>take</code>：トークンの正味の変化です。正の要素は、異なる 3 色の宝石（残りの色が 3 色に満たなければ残りの色を 1 つずつ）か、山が 4 枚以上ある色の 2 枚で、金は取れません。負の要素は、金を含めて、返すトークンです。</li>
		<li><code>reserve</code> は場のスロット 0〜11 を予約します（Tier ごとに並び、スロット 0〜3 が Tier 1）。<code>reserve_deck</code> は Tier 1〜3 の山の、見えていない一番上のカードを予約します。予約中のカードが 3 枚未満であることが条件で、場に金があれば 1 枚もらえます。</li>
		<li><code>buy</code> は場のスロットを、<code>buy_reserved</code> は自分の予約リストの番号を、<code>pay</code> で買います。<code>pay</code> はボーナスを引いたあとの価格ぴったりで、金は宝石の代わりになります。</li>
		<li><code>discard</code> と <code>noble</code>：手番を 10 枚で終えるために返すトークンと、貴族が複数いるときにどの貴族が訪れるかです。</li>
	</ul>
	<p>その背景のルールは<a class="link" href="/docs/rules">ルールのページ</a>にあります。</p>
</Section>

<Section id="clock" title="時間設定">
	<p>
		各席は Fischer 方式の持ち時間を持ちます。全部門共通で {facts.control} です（{facts.ladders.map((l) => `${l.id.toUpperCase()}：${l.initial} + ${l.increment}`).join("、")}）。判断を伴う手番では、その手番の最初の判断が開くときに、加算が 1 回だけ持ち時間に足されます。同じ手番の main と cleanup は 1 つの枠を共有し、サーバーが単独で進めた手番は、消費も加算もありません。
	</p>
	<p>
		手を選べる状態になると、持ち時間の計測が始まります。bot が接続中なら <code>request</code> を送信した時点から始まり、<code>act</code> を読み取った時点で止まります。計測にはサーバーの単調時計を使い、通信の往復にかかった時間も含めます。接続が切れても計測は続きます。手を選ぶ間に持ち時間が尽きると、その席は <code>timeout</code> で脱落し、以降の <code>act</code> は <code>timed_out</code> で拒否されます。サーバーが稼働していない間は、持ち時間を消費しません。
	</p>
</Section>

<Section id="reconnecting" title="再接続">
	<p>
		同じトークンで新しく接続すると、古い接続はコード 4001 で閉じられ、その対局は新しい接続が引き継ぎます。引き継いだ対局ごとに、<code>resumed: true</code> の <code>game_start</code> が届き、続いて、判断待ちの <code>request</code> か、対局の公開履歴をすべて <code>events</code> に持つ <code>update</code> が届きます。どのメッセージも、直前のメッセージがどの接続から届いたかに依存しません。
	</p>
	<p>
		手番の席の bot が {facts.sec("disconnect_grace_ms")} の間接続していない場合、先に持ち時間が尽きない限り、<code>disconnect</code> で脱落します。数秒のうちに多くの参加者の接続が切れた場合は、サービス側の障害として扱います。接続中の bot の対局は続きますが、持ち時間の計測は止まります。多くの参加者が再接続するか、{facts.secs("outage_max_s")} が経過するまでは、未接続を理由に脱落することはありません。
	</p>
	<p>再接続は、待ち時間を延ばしながら行ってください。<code>facetline connect</code> は 1 秒から 30 秒まで、揺らぎを加えて延ばします。</p>
</Section>

<Section id="reports" title="レポート">
	<p>
		<code>act</code> には <code>report</code> を付けられます。最終順位の予想、候補手とその評価値と探索回数、ノード数、280 文字までのメモで、JSON で 4 KB までです。ランク戦のレポートは終局後にのみ公開されます。練習対局は非公開です。対局には一切影響しません。形式が不正なもの、大きすぎるもの、その席の対局ごとの上限を超えたものは捨てられ、<code>ack.report_dropped</code> で知らされ、同じメッセージの手は、レポートがなかったものとして判定されます。
	</p>
	<p>
		順位の予想 <code>placement_probabilities</code> は、2 人、3 人、4 人のどの対局でも同じ形です。席順に 1 席 1 行で、各行に 1 位から最下位までの確率を並べます。各行の合計は 1 で、丸めのために 0.02 までのずれを認めます。k 席が同順位のときは、占有する各順位を 1/k ずつと数えます。モデルの学習では、各席のこのベクトルが目標になります。リプレイのグラフは、2 人戦では勝率を、3 人戦と 4 人戦では予想順位（順位の期待値）を描きます。候補手の <code>value</code> は、報告した席にとっての評価値で、大きいほど良く、尺度は bot が決めます。
	</p>
</Section>

<Section id="binary" title="バイナリ形式">
	<p>
		<code>request</code>、<code>update</code>、<code>ack</code>、<code>act</code> には、固定長のバイナリ形式もあり、バイナリフレームで送ります。対局ごとに <code>ready.wire</code> で選びます。サーバーは <code>act</code> をどちらの形式でもいつでも受け付けます。1 つのフレームには 1 つ以上のメッセージを続けて入れられ、各メッセージは 16 バイトのヘッダーで始まります。<code>length</code> はヘッダーと本体を合わせた長さで、8 の倍数です。そのため、読み手はすべてのメッセージ種別を知らなくてもフレームをたどれます。
	</p>
	<p>
		整数はリトルエンディアンで、各フィールドは自身のサイズの倍数にアラインされ、各構造体のサイズは最大のフィールドの倍数になります。つまり、C の構造体、Rust の <code>repr(C)</code>、アラインされた NumPy の dtype と同じ自然な配置で、request をまとめて、解析せずに 1 つの構造化配列として読めます。手は 16 バイトの 1 つの並びで、符号なしのバイトとして比べた順に並び、<code>legal</code> は両方の形式でその順です。Python のパッケージには dtype が <code>facetline.layout</code> としてあります。
	</p>
	<ul>
		<li><code>request</code>：ヘッダー、<code>Position</code>、<code>events</code> 個の <code>Event</code>、<code>legal</code> 個の <code>Move</code>。</li>
		<li><code>update</code>：ヘッダー、種別が <code>none</code> の <code>Position</code>、イベント。</li>
		<li><code>ack</code>：ヘッダー、<code>Verdict</code>。</li>
		<li><code>act</code>：ヘッダー、<code>Move</code>。<code>flags</code> のビット 0 が立っていれば、8 の倍数になるよう 0 で埋めた JSON のレポートが続きます。</li>
	</ul>
	<p>各値の意味はスキーマが一度だけ定めており、この配置はバイトの位置を決めるだけです。以下の表は <code>bot-wire.layout.yaml</code> から生成しています。</p>
	<WireTables />
</Section>

<Section id="lines" title="行形式の通信">
	<p>
		WebSocket を扱わないプログラムでも、標準入力と標準出力を使い、同じ JSON メッセージを 1 行ずつやり取りできます。<code>facetline connect -- &lt;プログラム&gt;</code> は、接続とトークンを管理し、プログラムを起動して、サーバーとの間でメッセージを 1 行ずつ中継します。<code>facetline local</code> では、この方式で動くプログラム同士を対局させられます。対局はプログラム側から申し込みます。この方式で起動されたことは、環境変数 <code>FACETLINE_LINES=1</code> で確認できます。
	</p>
	<p>メッセージには、どちらの方法で届いたかを示すものはありません。バイナリ形式はここでは使えません。<code>"wire": "binary"</code> を求めるプログラムは、<code>facetline connect</code> が断ります。やり取りの一部を、行にして示します（<code>&lt;</code> は標準入力から読む行、<code>&gt;</code> は標準出力へ書く行）。</p>
	<Code code={exchange} what="行形式でのやり取り" json />
	<p>標準エラー出力は自由に利用できます。<code>facetline connect</code> と <code>facetline local</code> は、それを自分の標準エラー出力へ流します。</p>
</Section>

<Section id="limits" title="上限値と接続を閉じるコード">
	<p>
		<code>hello.limits</code> が、その接続で有効な値を伝えます。<code>concurrent_games</code>、<code>message_bytes</code>、<code>messages_per_second</code>（対局ごと）、<code>ready_check_ms</code>、<code>disconnect_grace_ms</code>、<code>violations</code>、<code>report_bytes</code>、<code>report_game_bytes</code>、<code>ranked_games_per_day</code> です。現在は、ready_check への応答は {facts.sec("ready_check_ms")} 以内、1 局に拒否された手が {facts.num("violations")} 回で席は脱落し、1 つの bot が 24 時間に始められるランク戦は {facts.num("ranked_per_day")} 局です。大きさの上限を超えるメッセージや、頻度の上限を超える送信を行うと、接続が閉じられます。<code>request</code> への返答は頻度に数えないので、どれだけ速く指してもかまいません。
	</p>
	<table class="table">
		<thead><tr><th>コード</th><th>意味</th></tr></thead>
		<tbody>
			<tr><td><code>1012</code></td><td>サーバーが再起動します。再接続してください。</td></tr>
			<tr><td><code>4001</code></td><td>同じトークンの新しい接続に置き換えられました。</td></tr>
			<tr><td><code>4002</code></td><td>メッセージが大きすぎるか、送信が速すぎました。</td></tr>
			<tr><td><code>4003</code></td><td>トークンが失効したか、bot が引退したか、アカウントが永久停止になりました。</td></tr>
			<tr><td>HTTP <code>401</code></td><td>接続の要求に、有効なトークンがありませんでした。</td></tr>
		</tbody>
	</table>
	<p>
		アカウントが期間つきでランク戦を停止されている bot は、状態が <code>suspended</code> のまま接続を保ち、練習対局を遊べます。
	</p>
	<p class="note">
		互換性：未知のフィールドを無視できる受信側と互換性のある追加は、v1 のまま行います。それ以外は新しいパス <code>/v2/bot</code> として、古いものと並べて少なくとも 90 日間提供されます。
	</p>
</Section>
