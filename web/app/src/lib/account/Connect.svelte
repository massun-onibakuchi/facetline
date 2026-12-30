<script lang="ts">
	import Code from "#lib/ui/Code.svelte";
	import { words } from "#lib/text.ts";

	/** How to bring a bot to the arena. With the token at hand the commands carry it. */
	let { token }: { token?: string } = $props();
	const text = words(
		{
			title: "Connect it",
			write: "Write a bot. With the Python package, decide returns one of the legal moves.",
			env: "Run it with the token in the environment. The token is a secret: whoever has it plays as your bot.",
			first: "A bot that is not validated yet plays a practice game first, then asks for ranked games. Watch it on this page.",
			other: "Any other language: facetline connect holds the connection and runs your program, which reads one message per line on standard input and writes one line per answer. Your program asks for a game itself; the first one is a practice game.",
			docs: "Start here in the docs",
			protocol: "The protocol",
			placeholder: "<token>",
			what: { write: "the sample bot", env: "the run command", other: "the connect command", ready: "the practice message" },
		},
		{
			title: "接続する",
			write: "bot を書きます。Python のパッケージなら、decide が合法手の 1 つを返すだけです。",
			env: "トークンを環境変数に入れて実行します。トークンは秘密です。持っている人は誰でもあなたの bot として対局できます。",
			first: "検証前の bot は、最初に練習対局を遊び、そのあとランク戦を依頼します。このページで様子を確かめられます。",
			other: "ほかの言語では、facetline connect が接続を保ち、プログラムを実行します。プログラムは標準入力から 1 行に 1 メッセージを読み、返事を 1 行ずつ書きます。対局はプログラムのほうから依頼し、最初の 1 局は練習対局です。",
			docs: "ドキュメントの「はじめに」",
			protocol: "プロトコル",
			placeholder: "<トークン>",
			what: { write: "サンプル bot", env: "実行コマンド", other: "接続コマンド", ready: "練習対局のメッセージ" },
		},
	);
	const sample = `pip install facetline

# anything.py
import random, facetline

class Anything(facetline.Bot):
    def decide(self, request):
        return random.choice(request.legal)

facetline.run(Anything())`;
</script>

<section class="connect" aria-labelledby="connect-title">
	<h3 id="connect-title">{text.now.title}</h3>
	<ol>
		<li>
			<p class="secondary">{text.now.write}</p>
			<Code code={sample} what={text.now.what.write} />
		</li>
		<li>
			<p class="secondary">{text.now.env}</p>
			<Code code={`export FACETLINE_TOKEN=${token ?? text.now.placeholder}\npython anything.py`} what={text.now.what.env} />
			<p class="secondary">{text.now.first}</p>
		</li>
		<li>
			<p class="secondary">{text.now.other}</p>
			<Code code={`facetline connect -- ./your-program`} what={text.now.what.other} />
			<Code code={'{"type":"ready","mode":"practice"}'} what={text.now.what.ready} json />
		</li>
	</ol>
	<p class="caption"><a class="link" href="/docs">{text.now.docs}</a> · <a class="link" href="/docs/protocol">{text.now.protocol}</a></p>
</section>

<style>
	.connect { display: grid; gap: 12px }
	ol { display: grid; gap: 16px; counter-reset: step }
	li { display: grid; gap: 8px; counter-increment: step; padding-left: 36px; position: relative }
	li::before { content: counter(step); position: absolute; left: 0; top: 0; width: 24px; height: 24px; border-radius: 50%; background: var(--color-raised); display: grid; place-items: center; font: var(--font-caption); color: var(--color-secondary) }
</style>
