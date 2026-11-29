# start の提出 + 判定追跡 (`:submit`) 要件定義

> **改訂 (2026-11-28):** 当初は `atcoder login` のセッションで **AtCoder へ直接 POST** する実提出として実装した。しかし提出フォームが **Cloudflare Turnstile (人間確認) で保護**されており (`<div class="cf-challenge" data-sitekey=…>` が提出フォーム内にある。送信には人がブラウザで通した検証トークンが要る)、CLI からは提出できないと分かった。Turnstile の突破は AtCoder のアクセス制限の回避になるので作らない。そこで `:submit` を「**ブラウザで提出してもらい、その提出の判定を chat で追跡する**」に作り直した。以下は改訂後の仕様。直接 POST の実装 (`FetchSubmitForm` / `PickLanguage` / `Submit`) と config `submit_language` は削除した。

## 概要

`start` の chat の `:submit` は、Ctrl+S と同じ提出準備 (サンプル確認 → 解答をクリップボードへコピー + 提出ページをブラウザで開く) を行い、**ブラウザで提出されるのを待って、その提出の判定を chat で自動追跡**する ([要件 083](083-start-submission-status.md) の追跡に繋ぐ)。提出そのもの (言語選択・送信・人間確認) はブラウザで行う。

[ADR 0006](../decisions/0006-fold-submit-into-test.md) が将来案として残した「案 A: 実提出 POST への格上げ」は、Turnstile のため実現できない (追記 3 / 4)。

## 背景・目的

- Ctrl+S はコピー + ブラウザ起動までで、提出後は自分でブラウザの提出一覧を見に行く必要があった。`:status` (要件 083) で追跡はできるが、提出のたびに打つ手間がある。
- `:submit` 1 回で「提出準備 → (ブラウザで提出) → 判定が chat に出る」まで繋ぎ、本番中の往復を減らす。

## スコープ

| 項目 | 当面のスコープ (この要件) | 将来 |
|---|---|---|
| 入口 | `start` の chat の `:submit` | — |
| 提出準備 | Ctrl+S と同じ (提出前チェック + コピー + ブラウザ。要件 043 / 044 / 049 / 063) | — |
| 提出 | ブラウザで人が行う (CLI からは POST しない) | — |
| 提出の検知 | 提出準備の前に控えた「最新の自分の提出」から id が変わったら新しい提出とみなす | — |
| 結果 | 新しい提出の判定を 1 行で追跡 (要件 083 と同じ表示) | — |
| Ctrl+S | 従来どおり提出準備のみ (追跡しない)。変更しない | — |

## chat 仕様

`:submit` の流れ:

1. `Submit` / `LatestSubmission` / `SubmissionStatus` のどれかが無い画面では「この画面では使えません。Ctrl+S で提出準備できます」。
2. **非同期に**: 提出前チェック (要件 044 / 049 と同じサンプル実行) と、提出準備の前の最新の自分の提出 id (基準。無ければ空) の取得を行う。
3. チェックでリスク (全通過でない・DEBUG 出力) があれば err 行で示し「このまま提出準備しますか? [y/N]」。`y` / `Y` 以外は中止。クリーンなら確認なしで進む (提出の確認はブラウザ側で行うため)。
4. 提出準備 (コピー + ブラウザ) を行い、「ブラウザで提出してください。新しい提出が現れたら判定を追跡します」と出して待機に入る。
5. 3 秒ごとに最新の自分の提出を問い合わせ、基準と違う id が現れたら「新しい提出: <url>」を出して判定の追跡 (要件 083) を始める。

提出一覧の task screen name は meta.toml の url override を尊重する (Ctrl+S の `effectiveScreenName` と同じ。例: abc107 D → `arc101_b`)。

## 動作仕様

| 観点 | 仕様 |
|---|---|
| 二重起動 | 準備中・確認待ちは `:submit` を受け付けない (「提出準備中です」)。待機中に打ち直すと前の待機を捨てて基準を取り直す |
| 待機の打ち切り | 10 分で打ち切り、`:status` で確認できることを案内する |
| 問い合わせの失敗 | 3 回続けて失敗したら待機をやめる (err 行)。1 回の失敗では続ける |
| 基準が取れない | 未ログイン・期限切れ等。提出準備だけ行い「結果の追跡はできません: …」 |
| 準備中の解答保存 | 解答が保存されて子が再起動した (epoch 変化) ら、古いチェック結果では進めず中止する |
| 問題移動 | 待機は token で管理し、作り直された chat は旧 chat の待機結果を捨てる |
| 解答非破壊 | 解答ファイルは読むだけ |

## 影響範囲

| ファイル | 変更内容 |
|---|---|
| `internal/ui/chat_submitwatch.go` | `:submit` (非同期準備 → 必要なら y/N → 提出準備 → 提出待ちのポーリング → 追跡へ) |
| `internal/ui/chat_status.go` | `LatestSubmissionFunc` は提出なしを `id == ""` (エラーではない) で返す |
| `cmd/atcoder/submission.go` | `chatLatestFunc` が `ErrNoSubmission` を `""` に写す。直接提出の `chatRealSubmitFunc` は削除 |
| `cmd/atcoder/start.go` | `ChatHeader.RealSubmit` を削除 (既存の Submit / SubmitCheck / LatestSubmission / SubmissionStatus を使う) |
| `internal/atcoder/client.go` | 提出結果系の GET (`get`) のみ。`submit.go` (POST) は削除 |
| `internal/atcoder/request.go` | `isChallenge` は 200 のページに埋め込まれた Turnstile ウィジェットをチャレンジと誤判定しない |
| `internal/config` | `submit_language` キーを削除 |

## エラーハンドリング

| 状況 | 動作 |
|---|---|
| 未ログイン / 期限切れ | 提出準備は行い、err 行「結果の追跡はできません: …」(login を案内) |
| 提出準備の失敗 (コピー不可等) | err 行。待機しない |
| 最新提出の問い合わせが続けて失敗 | err 行 (`:status` を案内) |
| 10 分で提出が現れない | info 行 (`:status` を案内) |

## 非機能要件

- AtCoder の人間確認 (Turnstile) は突破しない。提出は必ずブラウザで人が行う。
- 待機中の問い合わせは 3 秒間隔・最長 10 分 (約 200 回) に抑える。
- テストは実 AtCoder に触れない。cookie は表示・ログに出さない。

> 追記: `start` の Ctrl+S も `:submit` と同じ動きにした ([要件 085](085-start-ctrl-s-track.md))。
