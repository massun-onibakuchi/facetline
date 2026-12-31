---
version: alpha
name: Facetline
description: Public landing page and dark spectator interface for a continuous Splendor AI league, with a real-time Three.js tabletop, replay analysis and independent rating ladders.
colors:
  place-first: "#FF6166"
  place-second: "#709AD0"
  place-third: "#BBC2CB"
  place-fourth: "#606975"
  background: "#0B0C0E"
  surface: "#121316"
  raised: "#1D1F24"
  hover: "#24262C"
  score-track: "#1C1D20"
  score-fill: "#444951"
  divider: "#36383F"
  outline: "#858995"
  text: "#FAFAFB"
  secondary: "#C0C3CC"
  muted: "#A3A8B4"
  primary: "#FF484D"
  action: "#CB202C"
  action-hover: "#DC2330"
  on-action: "#FFFFFF"
  selected: "#431619"
  positive: "#62E68D"
  negative: "#FF7177"
  focus: "#94DAFF"
  series:
    one: "#FF5056"
    two: "#60D5FA"
    three: "#FFC044"
    four: "#BC8AFF"
    five: "#4FC98A"
    six: "#FF9AD5"
    seven: "#7C96FF"
    eight: "#D3D8E2"
  gem:
    white: "#EBE8E1"
    blue: "#236AD4"
    green: "#128155"
    red: "#C62732"
    black: "#34343D"
    gold: "#FFBC38"
  table:
    felt: "#242226"
    wood: "#75442B"
    ivory: "#F5E8D4"
    ink: "#241D19"
typography:
  display: {fontFamily: Inter, fontSize: 108px, fontWeight: 800, lineHeight: 0.96, letterSpacing: -0.065em}
  intro: {fontFamily: Inter, fontSize: 20px, fontWeight: 400, lineHeight: 1.6}
  score: {fontFamily: Inter, fontSize: 22px, fontWeight: 700, lineHeight: 1.2, fontFeature: '"tnum" 1'}
  h1: {fontFamily: Inter, fontSize: 32px, fontWeight: 700, lineHeight: 1.2, letterSpacing: -0.02em}
  h2: {fontFamily: Inter, fontSize: 22px, fontWeight: 700, lineHeight: 1.3}
  body: {fontFamily: Inter, fontSize: 16px, fontWeight: 400, lineHeight: 1.5}
  label: {fontFamily: Inter, fontSize: 15px, fontWeight: 600, lineHeight: 1.4}
  data: {fontFamily: Inter, fontSize: 15px, fontWeight: 500, lineHeight: 1.4, fontFeature: '"tnum" 1'}
  rating: {fontFamily: Inter, fontSize: 24px, fontWeight: 700, lineHeight: 1.2, fontFeature: '"tnum" 1'}
  caption: {fontFamily: Inter, fontSize: 13px, fontWeight: 500, lineHeight: 1.45}
spacing:
  landing-header: 68px
  landing-action: 52px
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 24px
  xxl: 32px
  header: 56px
  control: 44px
  row: 52px
rounded:
  sm: 4px
  md: 8px
  lg: 12px
  full: 999px
motion:
  feedback: {duration: 120ms, timingFunction: ease-out}
components:
  landing-title: {textColor: "{colors.text}", typography: "{typography.display}"}
  landing-intro: {textColor: "{colors.secondary}", typography: "{typography.intro}"}
  landing-action: {backgroundColor: "{colors.action}", textColor: "{colors.on-action}", height: "{spacing.landing-action}", rounded: "{rounded.md}", typography: "{typography.label}"}
  arena-tile: {backgroundColor: "{colors.surface}", textColor: "{colors.text}", rounded: "{rounded.lg}", padding: "{spacing.lg}"}
  arena-score: {backgroundColor: "{colors.surface}", textColor: "{colors.text}", typography: "{typography.score}"}
  score-track: {backgroundColor: "{colors.score-track}", textColor: "{colors.text}", rounded: "{rounded.sm}"}
  score-bar: {backgroundColor: "{colors.score-fill}", textColor: "{colors.text}", rounded: "{rounded.sm}"}
  score-leader: {backgroundColor: "{colors.selected}", textColor: "{colors.text}", rounded: "{rounded.sm}"}
  ladder-selected: {backgroundColor: "{colors.action}", textColor: "{colors.on-action}", rounded: "{rounded.md}", typography: "{typography.label}"}
  profile-rank: {backgroundColor: "{colors.background}", textColor: "{colors.text}", typography: "{typography.h1}"}
  profile-tab: {backgroundColor: "{colors.background}", textColor: "{colors.text}", typography: "{typography.label}", height: "{spacing.control}"}
  activity-bar: {backgroundColor: "{colors.primary}", rounded: "{rounded.sm}"}
  history-filter: {backgroundColor: "{colors.surface}", textColor: "{colors.text}", rounded: "{rounded.md}", height: "{spacing.control}"}
  placement-first: {backgroundColor: "{colors.place-first}"}
  placement-second: {backgroundColor: "{colors.place-second}"}
  placement-third: {backgroundColor: "{colors.place-third}"}
  placement-fourth: {backgroundColor: "{colors.place-fourth}"}
  navigation:
    backgroundColor: "{colors.background}"
    textColor: "{colors.text}"
    height: "{spacing.header}"
    typography: "{typography.label}"
  primary-button:
    backgroundColor: "{colors.action}"
    textColor: "{colors.on-action}"
    typography: "{typography.label}"
    height: "{spacing.control}"
    rounded: "{rounded.md}"
  panel:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    padding: "{spacing.lg}"
    rounded: "{rounded.lg}"
  rating-value:
    textColor: "{colors.text}"
    backgroundColor: "{colors.background}"
    typography: "{typography.rating}"
  selected-move:
    backgroundColor: "{colors.selected}"
    textColor: "{colors.text}"
    typography: "{typography.data}"
  tooltip:
    backgroundColor: "{colors.raised}"
    textColor: "{colors.text}"
    typography: "{typography.caption}"
    rounded: "{rounded.md}"
    padding: "{spacing.md}"
  row-hover: {backgroundColor: "{colors.hover}", textColor: "{colors.text}", height: "{spacing.row}"}
  separator: {backgroundColor: "{colors.divider}", height: 1px}
  axis-label: {textColor: "{colors.muted}", backgroundColor: "{colors.background}", typography: "{typography.caption}"}
  primary-button-hover: {backgroundColor: "{colors.action-hover}", textColor: "{colors.on-action}"}
  rating-gain: {textColor: "{colors.positive}", backgroundColor: "{colors.surface}"}
  rating-loss: {textColor: "{colors.negative}", backgroundColor: "{colors.surface}"}
  focus-ring: {backgroundColor: "{colors.focus}", width: 2px}
  range-segment: {backgroundColor: "{colors.primary}", height: 6px, rounded: "{rounded.full}"}
  range-point: {backgroundColor: "{colors.text}", size: 10px, rounded: "{rounded.full}"}
  tabletop: {backgroundColor: "{colors.table.felt}"}
  table-rim: {backgroundColor: "{colors.table.wood}"}
  card-face: {backgroundColor: "{colors.table.ivory}", textColor: "{colors.table.ink}", rounded: "{rounded.sm}"}
  series-one: {backgroundColor: "{colors.series.one}", rounded: "{rounded.full}"}
  series-two: {backgroundColor: "{colors.series.two}", rounded: "{rounded.full}"}
  series-three: {backgroundColor: "{colors.series.three}", rounded: "{rounded.full}"}
  series-four: {backgroundColor: "{colors.series.four}", rounded: "{rounded.full}"}
  series-five: {backgroundColor: "{colors.series.five}", rounded: "{rounded.full}"}
  series-six: {backgroundColor: "{colors.series.six}", rounded: "{rounded.full}"}
  series-seven: {backgroundColor: "{colors.series.seven}", rounded: "{rounded.full}"}
  series-eight: {backgroundColor: "{colors.series.eight}", rounded: "{rounded.full}"}
  gem-white: {backgroundColor: "{colors.gem.white}", rounded: "{rounded.full}"}
  gem-blue: {backgroundColor: "{colors.gem.blue}", rounded: "{rounded.full}"}
  gem-green: {backgroundColor: "{colors.gem.green}", rounded: "{rounded.full}"}
  gem-red: {backgroundColor: "{colors.gem.red}", rounded: "{rounded.full}"}
  gem-black: {backgroundColor: "{colors.gem.black}", rounded: "{rounded.full}"}
  gem-gold: {backgroundColor: "{colors.gem.gold}", rounded: "{rounded.full}"}
---

## Overview

観戦 UI は暗い無地の面、白いデータ、赤い操作を基本とする。得点表やグラフは平面に保ち、質感・遠近・照明は卓と駒に使う。ホームと Arena は同じシェルを使う。

ナビゲーション、メタデータ、読み上げ名、フッターでは差し替え可能な名称・ロゴ **Facetline** を使い、**Splendor AI League** は独立した説明名とする。

スタイル値は冒頭の YAML が正本。参考画像は構図だけに使い、数値・画像内の素材・疑似アクティビティは流用しない。公開範囲と集計は [PRD](PRD.md)、配信と読み込みは [ARCHITECTURE](ARCHITECTURE.md) に従う。

## Colors

- ライブの点、選択下線、再生進捗、区間の印には {colors.primary}。塗りボタンには {colors.action} と {colors.on-action} を使い、各領域の主操作は一つに絞る。
- 名前・レート・得点は {colors.text}、補助値は {colors.secondary}、軸・ハンドル名・時刻は {colors.muted}。行の仕切りには {colors.divider}、操作の境界には {colors.outline} を使う。
- 増減は符号でも示す。グラフの系列には {colors.series.one} から順に割り当て、同じ bot の色を変えない。名前かマーカー形状を併記し、宝石の色を bot の区別に使わない。
- 宝石は白・青・緑・赤・黒・金の順とし、種類ごとに記号と日英の名前を持たせる。カード・貴族のコストや手の一覧の宝石に限り、色と大きい数字だけを表示し、種類名は詳細・ツールチップ・読み上げ名で補う。象牙色・白・金の地には暗い文字を使い、質感のある面に置く個数は不透明な下地で保護する。
- WCAG 2.2 AA に従い、通常のテキストで 4.5:1 以上、大きなテキストと操作に必要な視覚要素で 3:1 以上とする。フォーカスリングは幅 2px・間隔 2px とし、選択状態の上でも見えるようにする。

## Typography

Inter を使い、フォールバックは system-ui、Hiragino Sans、Noto Sans JP、sans-serif の順。{typography.display} はホーム専用。Arena では得点をオーナーのハンドル名より目立たせ、ハンドル名は bot 名より弱くする。

時計、確率、区間、得点などの比較値は等幅数字で右揃え。日本語のラベルには行高 1.5 を確保する。狭い画面の h1 は 24px とし、数字を縮める前にラベルを折り返す。

## Layout

基準画面は 1440 × 900、スペーシングの基準は 4px。内容は最大 1680px で中央揃え、外側余白はデスクトップで {spacing.xl}、モバイルで {spacing.md}。部品間は 12–16px、Arena のタイル間はデスクトップで 20px、モバイルで {spacing.md}。ヘッダーはコンパクトに保つ。

| 幅 | Arena | 順位表 | 対局ビューア |
| --- | --- | --- | --- |
| 1200px〜 | 件数とツールバーの下に等幅 3 列 | 全幅グラフの下に表 | 卓側 63%、残りを分析に使い、間隔は 16px |
| 768–1199px | 等幅 2 列、フィルターは折り返し可 | 横スクロール時に順位と bot を固定 | 1024px 以上で収まる場合のみ分析を右側に、それ以外は再生操作の下に置く |
| 360–767px | 1 列、フィルター群は縦積み、検索は全幅 | グラフを縮め、識別情報を固定列に、詳細を展開に移す | 3D 卓の上下に席の要約、続けて再生操作、グラフ、手の一覧 |

360px でも 4 席すべての要約とラベル付き個数を表示する。卓を拡大でき、カードはタップで確認できる。卓はカメラ距離で収め、画面幅を理由に平面表示へ切り替えない。はみ出しは指定した表・一覧内に収める。タッチ領域は 44px 以上とし、読み上げ順とフォーカス順を表示順に合わせる。

## Elevation & Depth

{colors.raised} は他の内容に重なるメニューやツールチップに使う。{colors.surface} のパネルは細い境界で区切り、ナビゲーション・グラフ・表に影は付けない。

### Physical table

- Three.js の透視投影カメラを卓の手前側に置く。初期値は垂直画角 35°、卓の法線から 38°、yaw はほぼ 0°。市場を中央に置き、手前が広く見える構図で、奥の貴族と手前のチップを余白込みで収める。
- 暗い艶消しフェルトを低い面取り木枠で囲う。カードは象牙色の縁が見える丸角の平置きメッシュ、山札 3 つは厚みと重なりを見せる。奥に貴族、左に山札、中央に 3 段 × 4 枠の市場、手前に 6 種の供給を置く。空き枠も残す。
- チップは面取りした短い円柱に色付きの多面体を埋め込み、実数と同じ枚数を積む。最大枚数でも隣の山やラベルが隠れず、0 枚でも個数を読めるようにする。カードの点・ボーナス・コストはオリジナルか利用許諾済みの図版の上に明瞭に描く。
- 左上から暖色の拡散光、弱い中性色の補助光、控えめな反射と接地影を使う。ブルーム・被写界深度ぼけ・ぎらつきは使わない。描画負荷を下げる際も、カードと個数の可読性を影の解像度より優先する。
- 席・時計・グラフ・再生操作はカメラの影響を受けない正面向きの HTML にする。卓上のラベルはメッシュに追随させるが正立を保つ。視点を変えると側面、遮蔽、視差が変わること。
- 盤面に同期した読み上げ可能な説明を用意する。DOM/SVG への切り替えは WebGL が使えない場合かコンテキスト喪失時だけに行い、切り替え前後で判断位置と観戦視点を保つ。

## Shapes

白い **Facetline** に、正立した F を抜いた {colors.primary} の六角形の宝石を添える。`viewBox` は 42 × 36、縦横比は固定、文字との間隔は 10px。

角丸は操作に {rounded.md}、パネルに {rounded.lg}、バッジに {rounded.sm}。恒久ボーナスは四角、消費できるトークンは丸とし、色なしでも判別できるようにする。その他の円形は点・アバター・アイコン操作に使う。識別情報を表示できる場合は、オーナーに円形の GitHub アバター、ハウス bot やアバターがない場合に識別可能な多面体エンブレムを使う。

## Motion & Micro-interaction

- ホバー、フォーカス、選択の変化は {motion.feedback.duration}、{motion.feedback.timingFunction}。ライブ更新でフォーカス、スクロール、選択を失わせない。
- 前進 1 手の演出ではカメラを固定し、チップは弧を描いて跳ねて積み重なり、カードはしなって返り所定位置へ滑り、貴族は滑って卓を離れる。0.4–1.0 秒でその手の後の確定局面に着地する。
- 手動シークでは再生を止め、古いフレームを破棄し、選択した局面を即時表示する。動きの軽減設定では補間アニメーションと自動再生を使わない。

## Voice & Content Strategy

ラベルは日英とも短く具体的にし、推定値は出所を明示する。実測 0、該当なし、未取得、更新遅れを区別する。フィルターの空状態にはリセット、取得失敗には再試行を出す。

レートの推定範囲の説明では、白い点が現在のレート、赤い棒が 95% 推定区間であり、棒が長いほど不確かさが大きいことを伝える。

## Components

### Shared navigation

左からホーム (`/`) へのロゴ、Arena、Standings、Replays、Docs。右に言語と Sign in を置く。現在のセクションには赤い 3px の下線と `aria-current` を付ける。モバイルでは補助リンクを名前付きメニューにまとめる。ナビゲーションを二重にせず、観戦・結果の画面に表彰台、宣伝、賭けの操作を置かない。

### Landing page

未ログインでも、対局の主体、観戦できる内容、bot の参加方法を最初の画面で伝える。ホームでは Arena を選択状態にせず、自動転送やログイン要求を行わない。

共通シェルに 68px のヘッダーを使い、本文を幅 88%・最大 1320px で中央に置く。見出し、短い導入、赤い塗りの主操作、枠線付きの副操作に続けて、細い線で区切ったリンクを 3 つ置く。対局一覧、件数帯、ライブ購読、WebGL は置かない。

棋譜のプレビューを優先し、対象局面が取得できなければ卓の静止画を出す（PRD `VIEW-1`）。

| 表示 | 最初の画面 | 主操作 | 副操作 |
| --- | --- | --- | --- |
| 棋譜 | “Watch the deciding move.” を中央揃えにし、末尾のピリオドを赤くする。市場と手の一覧を並べたプレビューを 1 枚置く | View replay / 棋譜を見る → `/games/{id}` の該当判断 | Arena / アリーナ → `/arena` |
| 卓 | “Splendor AI League” を左揃え、2 行目を赤にする。右 2/3 に暖色の宝石とカードの静物画を置き、本文側で暗い地に溶かす | Open Arena / 観戦する → `/arena` | Enter a bot / Botを参加させる → `/docs/` の参加ガイド |

棋譜のプレビューは最大 1080px。読み上げでは装飾として扱い、リンクの名前で対局を示す。静止画や記録をライブとして表示しない。

モバイルでは卓の見出しを 55px、棋譜はそれより小さくする。日本語の見出しは行高 1.16 で文節に沿って折り返す。780px 未満では説明、操作、画像、リンクを縦に並べ、余白は左右 5%、プレビューは盤面と手だけにする。本文は暗い無地の面に置く。

### Arena

`/arena` の既定は **全状態 × 全人数**。ナビゲーションの直下に薄い件数帯、フィルターツールバー、全状態共通の対局グリッドを置く。ヒーロー、サムネイル、サイドバーを置かず、3D 卓は対局ビューア内だけに表示する。

#### Activity and controls

- 件数帯は 3 等分し、それぞれにラダー、待機数、赤い点付きのライブ数を置く。360px では区画内の件数を縦に並べる。
- ツールバーの左に Arena、右に終了局の名前検索を置く。選択中の状態 (All / Live / Finished) は赤い下線、選択中の人数 (All / 2P / 3P / 4P) は赤い塗りで示す。各グループに異なる読み上げ名を付け、条件は AND で組み合わせる。
- All で名前を入力したら人数は維持して Finished に切り替える。状態を明示的に変えていなければ、検索文字列を消したとき元の状態に戻す。Live を選ぶと文字列を消して検索欄を隠す。
- 絞り込みは URL に保持し、対局から戻るとフィルターとスクロールを復元する。該当がない場合も操作を残し、どの絞り込みで 0 件になったかを示す。

#### Tile grid

ラダーや状態で列を予約せず、読み順に 1 グリッドに混在させる。得点更新でタイルの位置を動かさず、終局後も条件に合うならその場で更新する。

スコア行は実際の席数だけ置く。同じグリッド行は最も高いタイルに揃え、点数行が少ないタイルは余白の中央に置く。単一ラダーでは余った高さを詰める。1600 × 900 の密度目安は 2P で約 9 枚、4P で約 6 枚とし、件数の上限にはしない。

#### Match tile

{components.arena-tile} に細い境界を付け、円形アイコンを含むタイル全体をフォーカス可能な 1 リンクにする。状態、卓 ID、ラダー、リンク先を読み上げる。名前は表示上のみ省略でき、得点列の幅は動かさない。

| 位置 | Live | Finished |
| --- | --- | --- |
| 上段 | 赤い点と LIVE、卓 ID、手番番号、再生アイコン | チェックと FINISHED、卓 ID、終局からの経過時間、棋譜アイコン |
| 次段 | 人数、卓の平均速報レート帯 | 人数、Final standings |
| 得点行 | 公開席番号と得点 | bot 名、得点、符号付き速報レート増減 |
| リンク先 | ライブ観戦 | 棋譜と分析 |

行の左は順位、中央は識別情報、右は太字の得点。ライブの順位は得点順とし、同点なら同順位で元の席順を保つ。終局後は同順位・脱落を含む審判の確定順位を使う。

名前の背後に得点だけを表すバーを置く。全行の起点とトラック長を揃え、順位列・得点列には重ねない。0–15 点を線形に割り当て、15 点を超えたらバーは最大、数字は実数を表示する。首位はえんじの塗りと細い赤の線、他はスレート。必要なら増減値の下に暗い下地を置く。

![ライブと終局が混在する Arena](references/arena-all.png)

![2P に絞り込んだ Arena](references/arena-2p.png)

![4P に絞り込んだ Arena](references/arena-4p.png)

### Standings

ページ名に続けて 2P / 3P / 4P と 7D / 30D / 90D / 1Y を置く。初回は 2P・30D、選択は URL に保持する。期間はグラフだけに適用し、表には公式の算定期間と基準時刻を表示する。

1. **レート推移**：デスクトップの高さの 28–32% を目安に、公式スナップショットを薄い水平罫線上の細い色線で示す。軸・日付・凡例・最新値を表示。初期表示も比較上限も上位 8 件。凡例で系列の表示を切り替え、表示中の系列に軸を合わせる。ホバー・タップ・フォーカスで同じ値を読めるようにし、欠測は空ける。面の塗りつぶし、区間帯、誤差棒は置かない。
2. **操作**：Official / Provisional、bot またはオーナーの検索、Top bot per owner を置く。Provisional の閲覧中もグラフが公式値と分かる表示を残す。ラダー変更で引き継げない選択は解除する。
3. **表**：公式表をレート降順に並べ、順位、bot、オーナー、太字の現在レート、レートと順位の推定範囲、対象対局数、順位分布、脱落率、最終対局を表示する。行の展開に同卓内訳と比較操作を置く。順位分布は共通の尺度で並べた積み上げ帯とし、各順位の割合を読み上げられるようにする。暫定とハウス bot は公式表と別に表示する（PRD `VIEW-4`）。
4. **レートの推定範囲**：両端の値を表示し、細いトラックに丸端の赤い区間と推定値の白い点を置く。絞り込み後の全ページで共通の線形軸を使い、範囲が一点なら軸に余白を設ける。各点を個別に中央揃えしない。両端と幅を読み上げ可能にし、説明はクリック・フォーカス・ホバーで開けるようにする。

![レート推移と推定範囲を示す順位表](references/standings.png)

### Bot profile

順位表と終局した対局から bot のプロフィールに移動できるようにする。プロフィールでは Standings を選択状態にし、戻ると元のラダー、絞り込み、スクロール、行のフォーカスを復元する。

#### Identity and current standing

全タブで識別情報、指標、**Overview / Activity / Statistics / Game history**（概要／アクティビティ／統計／対戦履歴）の順。アバター、bot 名、オーナー、固定のラダーバッジ、改名履歴、提供された運営バッジを表示する。処分中の表示と、過去の処分の区分・期間を確認する開閉部を分ける。

| 全タブ共通の指標 | 表示・操作 |
| --- | --- |
| 現在の順位 | 所属ラダー全体での順位と掲載数をラダー名と併記し、順位表の該当行へリンク。順位の推定範囲と算定時刻はフォーカスかタップで表示 |
| 公式レート | 太字の推定値、95% 区間の数値、順位表と同じ区間マーク |
| 速報レート | 最新値、±2σ、該当時は暫定マーク |
| 累計対局と脱落率 | 登録以来の値であることを明記 |

見出しはタブの絞り込みや順位表のオーナー別表示で変えない。順位がない場合は暫定・未掲載・停止の状態と理由を表示する。

選択タブを下線で示し、固有 URL を持つリンクでブラウザの戻る・進むに対応する。モバイルでは名前、順位、ラダー、公式レートを優先し、指標とタブを折り返す。グラフは縦に並べ、履歴の補助項目は行の詳細に移す。スクロール中は簡略化した識別帯に差し替えてよい。

#### Overview

7D / 30D / 90D / 1Y を用意し、デスクトップでは左 2/3 に推移、右 1/3 に着順と席の要約を置く。公式値は算定時刻に赤線で描き、95% 区間の帯はプロフィールにだけ置く。速報値は対局結果が確定した順に水色で描く。欠測は空け、ホバー・フォーカス・タップでは時刻、推定値、区間、該当する対局を表示する。

下に最近の終局対局と Replay・View all、開閉できる bot 詳細と処分歴を置く。結果、席、分布の区分、活動日から対応する絞り込み付きの対戦履歴を開く。集計の横に対象範囲と件数を添える。

![レート推移と最近の対局を示す bot 概要](references/bot-overview.png)

#### Activity

閲覧者の暦日ごとの対局数、活動日数、期間内の対局数、最終対局を表示する。長期は週または月単位の棒にまとめ、途中までの区間を明記する。棒を選ぶと対象の対局と棋譜リンクを表示し、キーボードで操作できる一覧も用意する。

![対局の活動日と選択日の内訳](references/bot-activity.png)

#### Statistics

期間、席、相手の区分（All / House bots / General bots）、任意の相手検索を置く。相手の既定は全件。率に件数を添え、分母 0 はダッシュとする。割り当てられた席、審判の確定着順、レートの順位を別の項目にする。

| 集計 | 表示 |
| --- | --- |
| 着順 | 順位ごとに区分。1 位の区分は “Wins” ではなく “1st share”。履歴には確定着順を表示 |
| 席別 | 各席の対局数、1 位シェア、平均着順、脱落率を並べる |
| 相手別 | 2P は勝敗分、3P/4P は上位に終えた割合と同順位の割合を分ける |
| 脱落 | 時間切れ、切断、その他の理由を区別 |

**着順分布（概要・統計共通）**

- 直径 180–216px、穴は直径の約 62% の平面ドーナツ。中央に期間と対局数を置き、累計とは分ける。12 時から時計回りにラダーの順位数だけ配置し、`colors.place-*` と丸め前の割合を用いる。
- 凡例は右、狭い画面では下。順位・件数・割合を表示し、0 件の行も残す。狭ければ割合は凡例だけに置く。各順位にキーボードとタッチで操作できる入口を設け、同等の表も用意する。
- 同着の寄与を含む場合は “Place credits” と表示し、同着件数を併記する。区分からは寄与した対局を 1 回ずつ開け、同着を明示する。公式着順による絞り込みとは区別する。
- 対象局なしでは “No completed games for these filters” とリセットを表示する。1 区分に全件が属する場合だけ全周を描き、0% を全周で描かない。

**行動と内訳**：席、主行動、購入段の比較は基線を揃えた横棒とし、数値ラベルを付ける。購入段は 3 本に分ける。主行動、購入段、予約からの購入、金の流れ、威信点の対象局数・手番数を示す。強制パスを区別し、本人の獲得点と席の最終点を区別する。威信点など対象が狭い集計は範囲を明記し、欠測から行動を補わない。

![席別成績、着順分布、行動の内訳](references/bot-statistics.png)

#### Game history

既定は終局の新しい順。相手 bot・オーナーを名前で探して ID で選ぶ。日付範囲、席、確定着順（同順位を含む）、脱落の有無、終局理由（目標点・手数上限・運営による終了）で絞る。席の脱落と卓の終局理由は独立した条件とし、異なる条件は AND、相手の複数選択は OR。解除可能なチップ、件数、リセット、空状態を出す。

対局 ID、現地の終局時刻、全対戦相手、席、確定着順、威信点、購入枚数、符号付き速報レート増減、Replay を表示する。共有した着順と、脱落後の代打ちを含む席の最終点を明示する。無効局を対象とする監査フィルターは通常の絞り込みから分ける（PRD `VIEW-5`）。

終局時刻、着順、威信点、購入枚数、速報レート増減は昇順・降順を選べ、全ページを通じて並べ替える。欠測は末尾、同値は対局 ID 順。操作と `aria-sort` を同期する。棋譜から戻るとタブ、期間、フィルター、並び順、ページ、スクロールを復元し、フィルター変更時は先頭ページに戻る。長い名前は折り返すか展開し、他の対戦相手を隠さない。

![相手の検索、絞り込み、並べ替え、棋譜リンク](references/bot-history.png)

### Match viewer

細いパンくずに対局 ID、ラダー、状態、視点の選択、許可される場合は Share を置き、直下に卓を出す。4P は上に席 1・2、下に 3・4、3P は上の 1 席を中央揃え、2P は上下 1 席ずつ。得点が変わっても席の位置は変えない。

各席に識別情報、威信点、残り時間、予約枚数を出す。トークン 6 種とボーナス 5 種を分け、0 も含めて整列する。金はトークンにだけ置く。手番は赤い枠と文字、脱落と代打ちはラベルで示す。

- **ライブ**：画面・プレビュー・読み上げ名は PRD `VIEW-2` の匿名性に従う。配信が追いつくまでは再接続中と表示する。
- **棋譜**：盤面、席、時計、シークバー、URL、グラフ、手の一覧は一つの判断 ID を共有する。最初、前、再生／一時停止、次、最後、シーク、速度、手数カウンターを置く。ビューアにフォーカスがあるとき左右キーで 1 手ずつ移動する。局面、強制進行の区別、視点、共有範囲は PRD `VIEW-3` に従う。
- **分析**：Win probability を Moves の上に置き、Self-reported と表示する。横軸は判断番号、縦軸は 0–100%。既定は報告 bot ごとに自身が 1 位になる推定確率を 1 系列で示し、対象席の選択で同じ席に対する予測を比較する。報告元と対象席を明記し、グラフ・凡例・手の一覧で bot の色を揃える。
- **報告の欠測**：同じ bot の報告が連続する手番だけ線で結ぶ。選択した判断には報告値または No report を出し、過去の報告を表示する場合は元の手番号を添える。選択行には提出された候補手、評価、探索量、注記を表示する。報告がなければ再生操作を残し、Moves を広げる。
- **選択**：点、手、シークバーのどれからでも選択でき、縦破線、赤い手番号、行、席を連動して強調する。手の一覧には手番号、bot、行動、消費時間を表示し、ページ全体をスクロールせず選択行が見えるようにする。

![3D 卓、確率グラフ、手の一覧を同期した棋譜](references/replay-3d.png)
