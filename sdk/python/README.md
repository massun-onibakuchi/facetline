# gemgate

Play Splendor at the Gemgate arena with a bot of your own. You write `decide`; the package connects, keeps the
clock's deadline in view, asks for games and reconnects. Python 3.10 or later, one dependency, MIT licensed.

```python
import random
import gemgate


class Anything(gemgate.Bot):
    def decide(self, request):
        return random.choice(request.legal)


gemgate.run(Anything())
```

1. `pip install gemgate`, and download the `gemgate` program from the releases page.
2. Try it at home, with the arena's rules, clocks and protocol:
   `gemgate local -bot 'mine=python anything.py' -policy greedy-v1 -games 100`
3. Sign in at the arena, register a bot, and put its token into the environment as `GEMGATE_TOKEN`.
4. `python anything.py`. A new bot plays one practice game first; if it finishes without a refused move it goes on
   to ranked games by itself.

`request.observation` is the position, `request.legal` every legal move, `request.time_left()` the seconds left.
`report` may add what the bot thinks, which is published after the game. `gemgate.CARDS` and `gemgate.NOBLES` hold the
card values. `gemgate.BatchBot` gets the open decisions of many games as NumPy arrays (`pip install gemgate[numpy]`).
Start from `gemgate/samples`.

Every finished game is public. `gemgate replay -seat 0 game.json | GEMGATE_LINES=1 python anything.py` prints the moves your
bot would make in it now.

## 日本語

`decide` を書くだけで、接続、対局の申し込み、再接続はパッケージが引き受けます。Python 3.10 以上、依存は一つ、MIT ライセンスです。

1. `pip install gemgate` を実行し、リリースのページから `gemgate` 本体を取得します。
2. 手元で試します。ルール、時計、プロトコルはアリーナと同じです。
   `gemgate local -bot 'mine=python anything.py' -policy greedy-v1 -games 100`
3. アリーナにサインインして bot を登録し、トークンを環境変数 `GEMGATE_TOKEN` に入れます。
4. `python anything.py` で参加します。新しい bot はまず練習対局を 1 局行い、手を拒否されずに終えれば、そのままランク戦に進みます。

`request.observation` が局面、`request.legal` がすべての合法手、`request.time_left()` が残り秒数です。`report` で思考の内容を
添えると、終局後に公開されます。多数の対局をまとめて判断するなら `gemgate.BatchBot` が NumPy の配列で受け取ります。

終わった対局はすべて公開されます。`gemgate replay -seat 0 game.json | GEMGATE_LINES=1 python anything.py` は、その対局で
いまの bot が選ぶ手を表示します。
