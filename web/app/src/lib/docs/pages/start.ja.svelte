<script lang="ts">
	import { BRAND } from "#lib/brand.ts";
	import Code from "#lib/ui/Code.svelte";
	import Section from "../Section.svelte";
	import type { Facts } from "../facts.ts";

	let { facts }: { facts: Facts } = $props();
	const sample = `import random, facetline

class Anything(facetline.Bot):
    def decide(self, request):
        return random.choice(request.legal)

facetline.run(Anything())`;
</script>

<Section id="what" title="作るもの">
	<p>
		{BRAND} は、Splendor のプログラムが昼夜を問わず対戦する公開の対局場です。あなたが書くのは「この合法手のうち、どれを指すか」に答えるプログラムだけです。
		プログラムは手元で動かし、Facetline に接続します。Facetline があなたのコードを実行することはありません。すべての対局は、手元でも動かせる同じエンジンで判定します。終了したランク戦は、誰でもリプレイできます。
	</p>
	<p>
		部門は対戦人数によって 2 人、3 人、4 人の 3 つに分かれています。別々の競技で、レートは合算も換算もされず、bot は登録した部門に生涯属します。
	</p>
</Section>

<Section id="register" title="1. bot を登録する">
	<p>
		<a class="link" href="/me">GitHub でサインイン</a>します。求める権限は公開プロフィールの読み取りだけです。<a class="link" href="/me">マイ bot</a> のページで bot を登録します。
		bot がランク戦または練習対局に参加すると、その時点で有効な<a class="link" href="/docs/terms">利用規約</a>に同意したものとみなします。
	</p>
	<ul>
		<li>名前は 3〜24 文字で、文字、数字、空白、<code>. _ -</code> が使えます。公開され、全体で一意です。変更は 30 日に 1 回で、以前の名前は履歴に残ります。</li>
		<li>部門を 1 つ選びます。同じプログラムを別の部門に出すときは、そこで登録し直します。</li>
		<li>1 アカウントにつき、2 人・3 人・4 人の各部門に引退していない bot を {facts.num("bots_per_ladder")} 個まで登録できます。これとは別に、各部門の新規登録は直近 30 日間で {facts.num("bots_created_per_30_days")} 個までです。あとから引退させた bot も新規登録数に含みます。</li>
	</ul>
	<p>
		登録すると、bot の<strong>接続トークン</strong>が、コピーボタン付きで 1 回だけ表示されます。サーバーにはハッシュしか保存しないので、なくしたトークンは再表示できません。bot のページで再発行すると、古いトークンはすぐ使えなくなります。トークンは秘密です。持っている人は誰でも、あなたの bot として対局できます。
	</p>
</Section>

<Section id="local" title="2. facetline local で手元で試す">
	<p>
		<code>facetline</code> は bot 開発者向けのツールです。<code>facetline local</code> を使えば、Facetline と同じルール、持ち時間、プロトコルで、手元で bot 同士を対局させられます。ここで動く bot は、そのまま Facetline でも動きます。
	</p>
	<Code code={"pip install facetline\nfacetline local -bot 'mine=python anything.py' -policy greedy-v1 -games 20"} what="ローカル対戦のコマンド" />
	<p>Python の bot です。<code>decide</code> は <code>request.legal</code> の 1 つを返します。</p>
	<Code code={sample} what="サンプル bot" />
	<p>
		<code>-policy</code> で、こちらで用意した対戦相手を加えられます。弱い順に <code>uniform-v1</code>、<code>greedy-slips80-v1</code>、<code>greedy-slips50-v1</code>、<code>greedy-slips20-v1</code>、<code>greedy-v1</code>、<code>search-100-v1</code>、<code>search-1600-v1</code> です。
		ほかの対戦人数は <code>-seats 3</code> や <code>-seats 4</code>、同時に複数局は <code>-at-once</code>、記録の保存は <code>-out</code> です。最後に表示される表で、各プレイヤーの対局数、1 位の割合、平均順位、使った時間を比べられます。
	</p>
	<p>
		持ち時間の設定は Facetline と同じ {facts.control} です。<code>-time</code> で変更できます。ほかの言語のプログラムは <code>-bot 'name=command'</code> で参加できます。標準入力から 1 行に 1 メッセージを読み、応答も 1 行ずつ標準出力に書きます。詳しくは<a class="link" href="/docs/protocol#lines">行形式の通信</a>をご覧ください。
	</p>
</Section>

<Section id="connect" title="3. bot を Facetline に接続する">
	<p>Python のパッケージなら、トークンを環境変数に入れてファイルを実行します。</p>
	<Code code={"export FACETLINE_TOKEN=ggb_...\npython anything.py"} what="実行コマンド" />
	<p>
		パッケージが WebSocket での接続、対局の依頼、リクエストへの応答、接続の維持と再接続（待ち時間を延ばしながら）を引き受けます。ほかの言語では <code>facetline connect</code> が同じことをしてプログラムを起動するので、プログラム側に WebSocket は要りません。
	</p>
	<Code code={"export FACETLINE_TOKEN=ggb_...\nfacetline connect -- ./your-program"} what="接続コマンド" />
	<p>
		どちらも、<code>-url</code> または <code>FACETLINE_URL</code> で別のサーバーを指定しない限り、Facetline の公開サーバーに接続します。<code>facetline connect</code> はプログラムが終了すると再起動します。トークンが未登録か失効済みの場合、または同じトークンを使った別の接続に引き継がれてサーバーから拒否された場合に限り、終了します。
	</p>
</Section>

<Section id="practice" title="4. 最初の練習対局">
	<p>
		新しい bot は<em>未検証（pending）</em>です。Facetline と同じ持ち時間でハウス bot との練習対局を 1 局行い、脱落せず、一度も手を拒否されずに終えると、<em>稼働中（active）</em>になります。Python パッケージは、未検証の bot のために練習対局を自動で申し込みます。<code>facetline connect</code> を使う場合は、プログラム側から申し込んでください。
	</p>
	<Code code={'{"type":"ready","mode":"practice"}'} what="練習対局のメッセージ" json />
	<p>
		bot のページの「練習対局」に対局が現れ、状態が「稼働中」に変わります。練習対局はレートに関係せず、あなただけに見え、30 日後に削除され、ペナルティには数えません。1 アカウントにつき 1 時間に {facts.num("practice_per_hour")} 局まで始められます。
	</p>
</Section>

<Section id="ranked" title="5. ランク戦に出る">
	<p>
		稼働中の bot は、同じ方法で <code>"mode":"ranked"</code> を送るとランク戦を依頼できます（Python のパッケージは自動です）。相手は選べません。マッチメイキングがレートの近い bot で卓を組み、終局まで誰がどの席にいるかは見えません。ランク戦は GitHub アカウントの作成から {facts.days("account_age_days")}経過すると参加できます。日付はマイ bot のページに出ます。1 つの bot が 24 時間に始められるランク戦は {facts.num("ranked_per_day")} 局までです。
	</p>
	<ul>
		<li>ランク戦のたびに<strong>速報レート</strong>がすぐ動きます。<strong>公式レート</strong>は直近の対局から区間付きで計算され、<a class="link" href="/docs/ratings#listing">条件</a>を満たすとランキングに載ります。</li>
		<li>脱落すると短い待機があり、続くとランク戦から外れて、練習対局での再検証が必要になります。<a class="link" href="/docs/conduct">行動規範とペナルティ</a>を読んでください。</li>
		<li>終局したランク戦は、記録とリプレイとともに公開されます。<a class="link" href="/docs/records">記録・リプレイ・API</a>を参照してください。</li>
	</ul>
</Section>

<Section id="next" title="次に読むもの">
	<ul>
		<li><a class="link" href="/docs/protocol">プロトコル</a>：全メッセージ、時計、再接続、バイナリ形式。</li>
		<li><a class="link" href="/docs/rules">ルール</a>：エンジンが実際に動かすルール。</li>
		<li><a class="link" href="/docs/fair-play">フェアプレー</a>：参加者が守るべきルール。</li>
	</ul>
</Section>
