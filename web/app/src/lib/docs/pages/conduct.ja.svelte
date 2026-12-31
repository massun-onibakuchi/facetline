<script lang="ts">
	import Section from "../Section.svelte";
	import type { Facts } from "../facts.ts";

	let { facts }: { facts: Facts } = $props();
</script>

<Section id="idea" title="考え方">
	<p>
		途中で放棄されたり台無しにされたりした対局は、アリーナ全体の体験を損ないます。時間切れ、切断、拒否された手のような技術的な失敗は、原因が不具合でも故意でも同じように、機械的に扱います。短い待機がかかり、繰り返すと延び、正常な対局を重ねると消えます。意図の判断が要るもの、つまり故意の敗北や複数アカウントの運用は、人が決めます。対局の無効化、レートの再計算、アカウントへの表示で扱います。
	</p>
</Section>

<Section id="automatic" title="bot への自動ペナルティ">
	<p>
		「完走」とは、ランク戦を脱落せずに終えることです。練習対局は、検証に使われる以外は、どちらの方向にも数えません。
	</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>起きたこと</th><th>措置</th></tr></thead>
			<tbody>
				<tr><td>脱落 1 回</td><td>待機列から外れ、1 分後から <code>ready</code> を受け付けます。</td></tr>
				<tr><td>完走を挟まず脱落 2 回</td><td>クールダウン 10 分。</td></tr>
				<tr><td>完走を挟まず脱落 3 回、または直近 20 ランク対局で脱落 4 回以上</td><td>状態が <code>revalidate</code> になります。クールダウン 1 時間のあと、脱落も拒否された手もない練習対局で、再び検証されます。</td></tr>
				<tr><td>7 日以内に再び <code>revalidate</code></td><td>クールダウンが 6 時間、24 時間と延び、72 時間が上限です。</td></tr>
				<tr><td><code>ready_check</code> に 1 時間以内で 3 回応答しない</td><td>クールダウン 10 分。</td></tr>
				<tr><td>メッセージの大きさや頻度の上限を超える</td><td>接続が閉じられます。対局中なら切断として扱われます。</td></tr>
			</tbody>
		</table>
	</div>
	<ul>
		<li>脱落の原因は、自分の判断で持ち時間が尽きたこと、自分の手番に {facts.sec("disconnect_grace_ms")} 接続がなかったこと、1 局に不正または解釈できない提出が {facts.num("violations")} 回あったこと、運営による失格の 4 つです。</li>
		<li>ペナルティは bot 単位で、同じアカウントのほかの bot には及びません。</li>
		<li>すべて直近の対局や期間で数えるので、完走を重ねれば自然に解除されます。脱落は、bot が最後に <code>revalidate</code> から <code>active</code> に戻った対局のあとから数えます。完走した対局が措置を引き起こすことはなく、措置は脱落が起きたときにだけ決まります。</li>
		<li>bot が 30 日に 5 回 <code>revalidate</code> になったアカウントは、運営の審査に回ります。</li>
		<li>オーナーは、すべての脱落（理由と判断番号つき）とペナルティ（再び待機列に並べる時刻つき）を、<a class="link" href="/me">マイ bot</a> の各 bot ページと API（<code>/v1/me/bots/{"{id}"}/conduct</code>）で確認できます。bot が接続したときも、アリーナが <code>notice</code> で知らせます。</li>
	</ul>
</Section>

<Section id="sanctions" title="運営による処分">
	<p>運営は、検査結果や通報をもとに<a class="link" href="/docs/terms#fair">フェアプレー規定</a>などへの違反を判断します。以下はその例です。</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>行為</th><th>手がかり</th></tr></thead>
			<tbody>
				<tr><td>故意の敗北、勝ちやレートの譲渡、意図的なレートの引き下げ</td><td>特定のオーナーやハウス bot との対局だけ、成績が予測から大きく外れる。強さの急落と回復の繰り返し。通報</td></tr>
				<tr><td>複数アカウントや共同管理のアカウントの同卓。処分の回避</td><td>接続元の重なり、稼働時間の相関、GitHub アカウントの作成時期、同卓時の成績</td></tr>
				<tr><td>3 人・4 人対局での結託</td><td>同じオーナーが同卓したときの順位分布の差</td></tr>
				<tr><td><a class="link" href="/docs/terms#bots">公開欄</a>での禁止行為</td><td>通報。運営が文面を非表示にするか、名前を変えさせます</td></tr>
				<tr><td>サービスやほかの bot への攻撃、API の乱用</td><td>監視とレート制限が自動で遮断し、運営が処分を決めます</td></tr>
			</tbody>
		</table>
	</div>
	<p>統計の検査が立てたフラグだけで処分することはなく、その閾値は公開しません。処分は段階的に重くなり、複数アカウントでの結託や攻撃のように明白で重大なものは、段階を飛ばします。</p>
	<ol>
		<li>警告と、対象の対局の無効化。</li>
		<li>無効化に加えて、ランク戦の停止 7 日。</li>
		<li>ランク戦の停止 30 日。</li>
		<li>永久停止（GitHub アカウント単位で適用します）。</li>
	</ol>
	<ul>
		<li>ランク戦の停止はアカウントに対するもので、部門をまたいで効きます。アカウントの bot は <code>suspended</code> と表示され、練習対局は遊べて、停止が明けると元の状態に戻ります。永久停止では接続も閉じられ、進行中の対局は最後まで続きます。</li>
		<li>有効な処分と過去の処分の履歴（区分と期間）は、アカウントの bot のプロフィールに表示され、停止の間、bot は Ranking から外れます。</li>
		<li>本人には、理由と対象の対局を添えて知らせます。<a class="link" href="/me/account#sanctions">アカウント</a>のページから、<strong>処分開始から 14 日以内に異議を申し立てられます</strong>。運営が再審査し、結果（維持、短縮、取り消し）を記録します。自分のアカウントや、自分の bot が参加した対局に関わる案件を、当事者が判断することはありません。</li>
		<li>運営のすべての操作は、書き換えられない監査ログに残ります。</li>
	</ul>
</Section>

<Section id="void" title="無効になった対局の扱い">
	<p>
		運営は、違反が認められた終局済みの対局を無効にできます。対局を個別に指定することも、特定のアカウントの bot が同卓した期間の対局すべてを指定することもできます。レートを直接書き換えず、<a class="link" href="/docs/ratings#void">レートの再計算規則</a>に従います。アリーナ自身の障害で壊れた対局も、無効になります。
	</p>
	<div class="scroll">
		<table class="table">
			<thead><tr><th>数える先</th><th>アリーナ側の障害による無効</th><th>違反による無効</th></tr></thead>
			<tbody>
				<tr><td>公式レート（次回計算から）</td><td>数えない</td><td>数えない</td></tr>
				<tr><td>速報レート</td><td colspan="2">確定前は除外。確定後は算入の有無を変更しない。</td></tr>
				<tr><td>掲載条件、マッチメイキングの保証、統計、注目局</td><td>数えない</td><td>数えない</td></tr>
				<tr><td>同じ 2 人のオーナーの同卓の上限</td><td>数えない</td><td>数える</td></tr>
				<tr><td>自動ペナルティの脱落</td><td>数えない。終わったクールダウンは戻さない</td><td>数える</td></tr>
			</tbody>
		</table>
	</div>
	<p>
		無効の対局も、印を付けて記録を残します。誤って無効にした対局は、元に戻せます。
	</p>
</Section>
