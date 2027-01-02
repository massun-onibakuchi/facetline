<script lang="ts">
	import Section from "../Section.svelte";
	import type { Facts } from "../facts.ts";

	let { facts }: { facts: Facts } = $props();
	const anchors = $derived(facts.ladders.map((l) => `${l.id.toUpperCase()}：${l.anchor}`).join("、"));
</script>

<Section id="two" title="2 つのレートと 1 つの尺度">
	<p>
		bot は部門ごとに 2 つの数値を持ちます。どちらも、<a class="link" href="/docs/ratings#void">算入対象</a>となるランク戦の<em>順位</em>だけを入力にして、同じ尤度、同じ尺度、同じ原点で計算します。得点、手数、時計の使い方、自己申告の情報は入力に使いません。2 つが食い違うときは、公式レートを正として引用してください。
	</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th></th><th>速報レート</th><th>公式レート</th></tr></thead>
			<tbody>
				<tr><td>更新</td><td>有効なランク対局が結果ログに載るたび</td><td>1 時間ごと、少なくとも 1 日 1 回</td></tr>
				<tr><td>入力</td><td>有効なランク対局すべてを、結果ログの順に</td><td>直近 {facts.days("rating_official.window_days")}の有効なランク対局を、まとめて</td></tr>
				<tr><td>モデル</td><td>Plackett–Luce のベイズ逐次更新（Weng–Lin）。bot ごとに平均と不確かさを持つ</td><td>Plackett–Luce の同時推定。bot の強さを日ごとに持ち、隣り合う日を事前分布でつなぐ</td></tr>
				<tr><td>用途</td><td>マッチメイキング、対局ごとの増減表示、未掲載の bot の値</td><td>ランキングと、bot の強さについてのあらゆる言及</td></tr>
				<tr><td>表示</td><td>±2σ。暫定の間は「?」</td><td>95% 区間と、順位が取りうる範囲</td></tr>
			</tbody>
		</table>
	</div>
	<p>
		固定するのは尺度の原点だけです。各部門で、規則ベースのハウス方策が 1 つ <strong>1500</strong> に固定され（{anchors}）、ほかのすべての bot は、ハウス方策も含めて同じ対局から推定します。400 点の差があると、上位の bot が下位の bot より上の順位で終える確率はおよそ 0.91 です（2 人対局では Elo と同じ読み方）。部門をまたいだレートの比較、合算、換算はしません。原点から遠いレートは、そのときに対局している bot に左右されるので、同じ時期の中では比べられても、何年もまたいでは比べられません。
	</p>
	<p>
		同順位は 2 つのレートで同じに扱います。同じ順位の席の因子を掛け合わせる方式で、2 人対局では半分勝ち、半分負けと同じです。
	</p>
</Section>

<Section id="quick" title="速報レート">
	<p>
		新しい bot は、平均 1500、不確かさ σ が {facts.num("rating_quick.sigma_0")} から始まります。σ が {facts.num("rating_quick.provisional")} を上回る間は<strong>暫定</strong>で、「?」が付きます。抜けるまでに 20〜30 局ほどかかります。対局ごとの更新の前に、σ² に一定の量（τ²、τ = {facts.num("rating_quick.tau")}）を足すので、同じトークンのまま更新される bot にもレートが追随します。有効なランク対局が {facts.days("rating_quick.idle_days")}ない bot は、休止の長さに応じて σ が最初の値に戻ります。表示する区間は、平均 ± 2σ です。
	</p>
	<p>
		対局ごとの増減は、対局のページに出ます。現在の計算結果なので、再計算のあとは、<code>game_end</code> で知らせた値と変わることがあります。
	</p>
</Section>

<Section id="official" title="公式レート">
	<p>
		公式レートは、直近 {facts.days("rating_official.window_days")}の有効なランク対局を、一度にまとめて当てはめます。bot は、対局のあった日ごとに強さを持ちます。隣り合う日は、1 日あたり {facts.num("rating_official.daily_drift")} 点のばらつきを持つ事前分布でつなぎ、bot の最も古い日には、1500 を中心にした弱い事前分布（幅 {facts.num("rating_official.prior")}）を置きます。そのため、bot やその相手が更新されても、過去の対局の評価が動くのは数日分だけで、相手が強くなったことであとから自分のレートを押し上げることはできません。
	</p>
	<p>
		95% 区間と、掲載された bot の中で取りうる順位の範囲は、対局を復元抽出して推定をやり直すブートストラップ {facts.num("rating_official.bootstrap")} 回で求めます。乱数の種は推定時刻から決めるので、同じ入力からは同じ結果になります。区間は、ハウス方策を原点とした値の不確かさで、原点から bot までの対局のつながりが長いほど広がります。bot どうしの優劣を比べるときは、順位の範囲を見てください。
	</p>
	<p>
		推定結果はスナップショットとして保存され、グラフは保存したものを描くだけです。期間を切り替えても、再計算はしません。
	</p>
</Section>

<Section id="listing" title="掲載の条件">
	<p>次のすべてを満たすと、bot は順位つきでランキングに載ります。満たさない bot は未掲載となり、順位は付きません。ただし、その対局は全員の推定にそのまま使われます。ランキングの「速報」では、掲載の有無に関わらず全 bot の速報レートと、未掲載の理由を確認できます。速報レートが暫定かどうかは、掲載の条件とは関係ありません。</p>
	<ol>
		<li>レートの期間内に有効なランク対局が {facts.num("rating_listing.games")} 局以上あり、そのうち直近 7 日に {facts.num("rating_listing.recent_games")} 局以上あること。</li>
		<li>その中に、ハウス bot と同卓した対局が {facts.num("rating_listing.house_games")} 局以上あること。マッチメイキングが保証するので、bot が特別なことをする必要はありません。</li>
		<li>その中に、ほかのオーナーの bot と同卓した対局が {facts.num("rating_listing.general_games")} 局以上あり、相手が {facts.num("rating_listing.general_owners")} 人以上の別のオーナーにわたること。部門で対局しているオーナーがそれより少ないときは、いるだけの数に緩みます。</li>
		<li>ハウス bot 相手の成績が、公式レートからの予測を大きく下回っていないこと。予測は {facts.share("rating_listing.house_cap")} で頭打ちにするので、ハウス bot よりずっと強い bot は、その割合で勝てば足ります。基準を下回る bot（正規化した差が {facts.num("rating_listing.house_z")} 未満）は運営の確認に回り、結論が出るまで掲載されません。</li>
		<li>状態が稼働中で、アカウントに有効な処分がないこと。</li>
	</ol>
	<p>
		ハウス bot に順位は付きません。席を埋め、尺度に原点を与え、条件 2 と 4 の照合の相手になるだけなので、公式レートと区間つきで別の一覧に載せます。順位の付いた bot が 8 つに満たない部門では、強さの目安として、順位なしでランキングにも表示します。
	</p>
</Section>

<Section id="matching" title="卓の組み方">
	<p>マッチメイカーは 1 秒ごとに、最も長く待っている bot を起点にして卓を探します。</p>
	<ul>
		<li>速報レートの近い bot を同席させます。許すレート差は、その bot の待ち時間に応じて広がります。
			{#each facts.bands() as band, i (i)}{i ? "、" : ""}{band.after}から{band.difference}{/each}。</li>
		<li>{facts.secs("match_house_after_s")}待っても、一般の bot で埋まらない席は、起点に最も近い方策のハウス bot が埋められます。ただし 1 卓に入るのは席数 − 1 までで、一般の bot が 1 つだけでも卓は成立します。</li>
		<li>どのレートも原点につながっているよう、直近 {facts.num("match_assurance_games")} 局にハウス bot との同卓がない bot は、次の卓にハウス bot が入り、ほかのオーナーの bot との同卓がない bot は、レート差に関わらず最も近い bot が入ります。</li>
		<li>同じオーナーの bot 同士が対局するのは、{facts.secs("match_house_after_s")}待ってもほかのオーナーの bot と組めないときだけです。その場合はハウス bot より先に組みます。3 人・4 人卓の残りの席にはハウス bot だけが入ります。この対局も、ほかの対局と同じようにレートに反映します。</li>
		<li>同じ 2 人のオーナーが 1 つの部門で 24 時間に同卓できるのは {facts.num("match_pair_cap_per_day")} 局までです。同じオーナーの bot 同士の対局も、オーナーごとに同じ局数までです。ハウス bot との同卓は数えません。</li>
		<li>ready_check には、相手やレートの情報は一切含まれません。相手を選ぶことも断ることもできず、終局までは相手の名前が分かりません。</li>
	</ul>
</Section>

<Section id="void" title="無効になった対局">
	<p>
		運営が無効にした対局は、統計、掲載の条件、公式レートから外れ、結果が確定する前なら速報レートからも外れます。その場合は、影響を受ける最も早い対局から結果ログを再生し直します。結果は {facts.days("quick_finality_days")}たつと確定し、確定後は無効化やその取り消しがあっても速報レートへの算入の有無は変わりません。再計算の結果は「その対局がなかった場合の値」で、失った点数と同じ額が戻るとは限りません。再計算は、日時、理由、対象の対局数とともに、API の <code>/v1/ladders/{"{ladder}"}/recomputations</code> で公開されます。
	</p>
	<p>
		ここに書いた数値は、現在有効なもので、<a class="link" href="/v1/settings" rel="external">/v1/settings</a> から読んでいます。そこには、以前の値と、変更ごとの告知も載っています。競技条件の設定の変更は、告知から 7 日以上あとにしか効力を持ちません。
	</p>
</Section>
