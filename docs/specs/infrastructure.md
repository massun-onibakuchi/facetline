---
title: Infrastructure
description: Facetline の本番配置、Cloudflare の設定、デプロイ、監視、復旧、拡張と予算。
date: 2026-12-29
status: active
tags: [specs, infrastructure, operations]
---

# Infrastructure

[ARCHITECTURE.md](../../ARCHITECTURE.md) の各役割を本番でどこに置き、どう運用するかを定める。コンテナとその配分は [Compose](../../deploy/compose.yaml)、ホストの初期設定とバックアップの定時実行は [cloud-init](../../deploy/host/cloud-init.yaml)、秘密情報の入力は [環境変数の定義](../../deploy/example.env) が正本。

## 方針

- 公開時は AWS の東京リージョンを使う。直結の対局入口を Shield Standard で保護でき、SSH を公開せずに Systems Manager（SSM）で管理できるため。
- Cloudflare は観戦・API・ファイル配信の前段に置く。bot の通常経路には CDN、トンネル、ロードバランサーを挟まない。中継側の入れ替えで対局中の接続が切れるのを避けるため。

## 構成

対局ホストは東京の 1 AZ に 1 台置く。バックアップは同じリージョンの S3 と、AWS アカウントに依存しない R2 のバックアップ専用バケットに置く。対局ホストを通さず、ブラウザーには Workers からアプリを、公開ファイルは R2 から配る。

## ホスト名と経路

| ホスト名 | 行き先 | Cloudflare | 通るもの |
| --- | --- | --- | --- |
| `facetline.dev` | `/v1/` は Tunnel から `web` へ、それ以外は Workers へ | プロキシ | Web アプリ、REST、SSE |
| `data.facetline.dev` | R2 公開バケット | プロキシ | 公開ファイル |
| `play.facetline.dev` | Elastic IP から Caddy 経由で `arena` へ | **DNS のみ** | bot の WebSocket |

Cloudflare 側で次を設定する。

| 設定 | 内容 |
| --- | --- |
| Workers と Tunnel | Worker の `facetline.dev/*` より詳細な `facetline.dev/v1/*` を「Worker なし」の経路にし、API を Tunnel に渡す。API は Worker の要求数に数えない |
| キャッシュ | 公開 API の JSON も応答の `Cache-Control` に従って共有し、`/v1/me/`、`/v1/auth/`、`/v1/admin/` はキャッシュを迂回する。`data.` ではクエリをキャッシュキーに含めない |
| レート制限 | `/v1/` と公開ファイルの `/records/`、`/replays/`、`/reports/`、`/catalogs/`、`/archives/` に共通の 1 規則を置く。値は [ARCHITECTURE.md 10.3](../../ARCHITECTURE.md#103-量の上限) |
| Access | `/admin` と `/v1/admin` はどちらも本体と配下を同じ Access アプリケーションで保護し、その宛先を `web` に設定する |
| R2 | [ARCHITECTURE.md 6 章](../../ARCHITECTURE.md#6-データ) の保持期間は、公開バケットの `reports/` と非公開バケットの `practice/` にライフサイクル規則を置いて守る。CORS は GET のみを許し、公開バケットは全オリジン、非公開バケットは `https://facetline.dev` に限る |

`play.` への攻撃で直結を維持できなくなったときだけ、Cloudflare のプロキシに切り替える。既知の IP への攻撃を受け続けないよう Elastic IP を替え、新しい IP への入口を Cloudflare の送信元 IP 範囲に絞ってから DNS を切り替える。切り替え時は、Caddy がその範囲から届いた `CF-Connecting-IP` を使って接続元 IP を `arena` に渡す。bot の接続制限は、中継の IP ではなく実際の接続元 IP に適用する。

## 対局ホストの配分

EC2 `c7i.xlarge`（4 vCPU、8 GB、x86-64、GPU なし）と暗号化した gp3 100 GB を 1 本使う。ディスク使用率が 70% を超えたら、停止せずにボリュームとファイルシステムを拡張する。DB の増え方は [ARCHITECTURE.md 6 章](../../ARCHITECTURE.md#6-データ)。

## データの保全

ホスト喪失時の目標は、1 時間以内の対局再開と、DB の損失を通常 1–2 分に収めること。公開済みの記録は失わず、復元した DB に取り込む。バックアップの周期と保持数は [cloud-init](../../deploy/host/cloud-init.yaml) と [Compose](../../deploy/compose.yaml) を参照。

S3 からは少なくとも直近 14 日の時点復旧ができるようにする。AWS アカウントを失ったときは別事業者の R2 から復旧するため、その保管先へのアクセス手段と暗号鍵は AWS アカウントの外にも保管する。消したバックアップの版も 30 日は復旧できるようにし、ホストが持つバックアップ用資格情報では過去の版を消せないようにする。

公開前と、その後は四半期ごとに、次の手順を演習して所要時間を記録する。

1. [cloud-init](../../deploy/host/cloud-init.yaml) で代替ホストを立て、`deploy/` と秘密情報を配置する。DB の起動前に `docker compose run --rm --no-deps --user postgres postgres pgbackrest --stanza=facetline --repo=1 restore` で最後の WAL まで復元する。S3 が使えなければ `--repo=2` を選ぶ。その後 DB だけを起動し、`docker compose run --rm admin migrate` を実行する。
2. `arena` を止めたまま `docker compose run --rm admin import-records` を実行する。DB にない対局と、DB でまだ `live` の公開対局を R2 の記録から取り込む。復元した DB に bot の登録がなく取り込めない公開対局は、障害による無効として一覧を告知する。
3. 取り込みが終わってから `arena` を起動する。順序を逆にすると、公開済みでも DB では `live` の対局が起動時に無効になる。
4. 残りの役割を起動し、Elastic IP を付け替える。元の IP を使えない場合は `play.` の DNS を更新する。

運営の操作は監査ログのほかに運営のチャットにも通知し、DB が失った期間の操作をホストの外で確認できるようにする。

## デプロイ

- 公開タグから作られたイメージを使う（[リリースの定義](../../.github/workflows/release.yml)）。Web アプリは Workers にデプロイし、対局ホストの API とは独立して戻せる。対局ホストへの反映は自動では行わない。
- ホストでは SSM の遠隔実行で版を指定してイメージを取得し、[Compose](../../deploy/compose.yaml) の手順に従い、マイグレーションを適用してから対象の役割を入れ替える。DB の変更は追加を先に、削除を後に分け、一つ前の版のバイナリが動く状態を保つ。
- `web` と `jobs` は対局を止めずに入れ替えられる。`edge` を入れ替えるときは `arena` と一緒に行い、時計を止めてから bot の接続を切る。ルール契約が変わるときは、通常の再起動ではなく [ARCHITECTURE.md 5.5](../../ARCHITECTURE.md#55-再起動) の手順で進行中の対局の終了を待つ。
- 秘密情報は SSM Parameter Store に置き、反映時にホストの `deploy/.env` に書き出す。運営用 CLI も SSM 経由でホスト上から実行する。

## 監視

監視は対局ホストの外に置く。[収集の定義](../../deploy/monitor.alloy) に従って Grafana Cloud の東京リージョンへ送り、警報は運営の Slack へ送る。Prometheus の警報条件は [deploy/alerts.yaml](../../deploy/alerts.yaml) が正本。

- 外形監視は `/v1/status` と `play.` への接続から `hello` の受信までを確認し、2 回続けて失敗したら通知する。ホスト停止中も `/status` 自体は Workers から表示できるようにする。
- 追加の警報条件は、待ち時間の中央値がラダーごとに 20 秒超、完走率が 98% 未満、配信の遅れが 95 パーセンタイルで 1 秒超、ハウス bot の公式レートの標準誤差が 10 点超、ラダーの行ロックの待ちが 99 パーセンタイルで 500 ms 超、WAL の退避が繰り返し失敗、のいずれかとする。
- 週次で、一般の bot 同士の対局とハウス bot を含む対局の割合、および接続・同時対局・API の制限や DB の時間切れに達した回数を見る。

## セキュリティ

- セキュリティグループは Caddy の入口だけを開ける。SSH は開けず、管理は SSM Session Manager で行う。
- ホストのアプリ用 AWS 権限は、自ホストの秘密情報の読み取りだけに絞る。IMDS は v2 のみ、応答のホップ制限は 1 とし、コンテナから届かないようにする。
- バケットは暗号化する。バケットの設定時に、[環境変数の定義](../../deploy/example.env) に従って、用途と役割ごとに必要な操作だけを許す鍵を発行する。

## 拡張の段階

利用規模ではなく計測値に応じて、該当する役割だけを手動で増やす。適用順は固定しない。

| きっかけ | 変えること |
| --- | --- |
| 復旧演習が 1 時間に収まらない、DB のキャッシュヒット率が 99% を下回る、または DB の停止を自前で扱えなくなる | DB を同じ AZ のマネージド PostgreSQL（時点復旧つき）へ移す |
| サーバーが足す遅れの 99 パーセンタイルが 10 ms を超える、またはホストの CPU 負荷が [`HostBusy`](../../deploy/alerts.yaml) に達する | `housebots` と `jobs` を別のホストに移す |
| 同時観戦数が `web` 1 台の上限に近づく | `web` を複数台にし、トンネルの複製で分散する |
| 同時対局数が `arena` 1 台の上限に近づく | `arena` をラダーごとのホストに分け、`play.` の背後で振り分ける。マッチメイカーと結果ログの書き手はラダーごとに一つのままにする |

`arena` と `web` がともに複数になったら、内部配信の経路にメッセージブローカーを入れる。

## 費用

月の予算は **280 USD**。支出の通知と、超過が見込まれるときの縮退順は [ARCHITECTURE.md 10.4](../../ARCHITECTURE.md#104-費用の上限) に従う。

公開直後から設計規模まで、東京のオンデマンド価格と使用量から **月 184–270 USD** を見込む（2026-12 時点、税別。発注前に再計算する）。

| 項目 | 月額の概算（USD） |
| --- | --- |
| EC2、EBS、固定 IPv4 | 178 |
| AWS からの外向き通信 | 0–51 |
| S3 と R2 のバックアップ | 1–7 |
| R2 の公開・非公開ファイルの書き込みと保存 | 0–29 |
| Cloudflare | 5 |
| 監視 | 無料枠内 |

外向き通信は、設計規模で bot 向け月 50–150 GB、観戦の SSE 向け月 100–400 GB と見積もる。ハウス bot と R2 から配るファイルはこの見積もりに含めない。公開前の負荷試験で両方の転送量を測り直す。Workers は巡回で日次の無料枠を使い切っても Web アプリが止まらないよう、初めから有料プランを使う。

## ほかの基盤へ移すとき

対局ホストの移行では、同等の Linux ホストと固定 IPv4、S3 互換のバックアップ先、秘密ストアと遠隔実行の手段を用意する。移行先が arm64 の場合は、本番へ移す前に [ハウス bot の試験](../../server/internal/house/) で方策が同じ手を選ぶことを確かめる。

計画移行では旧ホストで新しい卓の成立を止め、進行中の対局が終わったら DB への書き込みを止めて WAL の退避を確認する。[復旧手順](#データの保全) で新しいホストへ引き継ぎ、`play.` を新しい固定 IP に向ける。公開ファイルの R2 バケットと Cloudflare 側の Tunnel の経路設定は変えない。
