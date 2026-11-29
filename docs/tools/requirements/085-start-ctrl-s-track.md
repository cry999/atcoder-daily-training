# start の Ctrl+S を :submit と揃える 要件定義

## 概要

`start` の chat の `Ctrl+S` を `:submit` と同じ動きにする。提出準備 (サンプル確認 → 解答をクリップボードへコピー + 提出ページをブラウザで開く) のあと、ブラウザでの提出を待って判定を追跡する ([要件 082](082-start-real-submit.md) / [083](083-start-submission-status.md))。

## 背景・目的

- これまで `Ctrl+S` は提出準備だけ、`:submit` は提出準備 + 判定追跡と、同じ「提出」の操作で挙動が分かれていた。
- 実際の流れはどちらもブラウザで提出するので、キー 1 つで追跡まで済む方が使いやすい。

## スコープ

| 対象 | 動作 |
|---|---|
| `start` の chat (追跡フック `LatestSubmission` / `SubmissionStatus` が注入されている) | `Ctrl+S` = `:submit` (提出準備 → 提出待ち → 判定追跡)。y/N 確認・準備中の再入拒否・待機中の打ち直し (基準を引き継ぐ) も同じ |
| `test --interactive` の chat (追跡フックなし) | 従来どおり提出準備のみ |

## 動作仕様

| 状況 | 動作 |
|---|---|
| 追跡フックあり | `Ctrl+S` は `:submit` と共通の入口 (`startSubmitWatch`) を呼ぶ。モードは変えない (`:submit` は command モードから戻ってから同じ入口を呼ぶ) |
| 追跡フックなし | 従来の `submitPrep` (非同期の提出前チェック → コピー + ブラウザ) |
| 未ログインなどで最新提出が取れない | `:submit` と同じく提出準備だけ行い「結果の追跡はできません」と出す |
| 入力欄の案内 | 追跡フックありなら `Ctrl+S で提出 (判定を追跡)`、なしなら `Ctrl+S で提出準備` |

## 影響範囲

| ファイル | 変更 |
|---|---|
| `internal/ui/chat_submitwatch.go` | `canSubmitWatch` / `startSubmitWatch` を切り出し、`execSubmitWatch` はそれを呼ぶ |
| `internal/ui/chat.go` | `Ctrl+S` を追跡フックの有無で振り分け。入力欄の案内文 |
| `internal/ui/chat_submitwatch_test.go` | `Ctrl+S` で追跡まで進むこと・準備中の再入拒否 |
| `docs/tools/usage/start.md` ほか | `Ctrl+S` の説明を更新 |

## 関連ドキュメント

- [要件 082](082-start-real-submit.md) — `:submit` (ブラウザ提出 + 追跡)
- [要件 083](083-start-submission-status.md) — 判定追跡と `:status`
- [要件 044](044-submit-precheck-confirm.md) — 提出前チェック
