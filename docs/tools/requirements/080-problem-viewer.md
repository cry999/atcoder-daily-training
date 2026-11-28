# chat `:problem` の内蔵ビューア 要件定義

## 概要

chat の `:problem` ([要件 079](079-problem-statement-markdown.md)) を、外部ページャではなく **chat 内の全画面ビューア**で開く。ページャに端末を明け渡さず、子プロセスを裏で動かしたまま問題文を読み、閉じるとそのまま chat に戻れる。本文は glamour で描画する ([要件 081](081-problem-glamour-render.md))。

> 当初は「入力例を選んで Enter で `:test NN` として実行する」機能も含めていたが、不要と判断して削除した。サンプルの実行は従来どおり `:test` を使う。

## スコープ

| 項目 | 当面のスコープ | 将来の拡張余地 |
|---|---|---|
| 表示 | chat ヘッダの下に全画面表示。glamour で描画し幅で折り返す | — |
| 操作 | スクロールと閉じるだけ | 見出しへのジャンプ |
| CLI | `atcoder problem` は従来どおりページャ | — |

## キー操作

| キー | 動作 |
|---|---|
| `j` / `↓`, `k` / `↑` | 1 行スクロール |
| `d` / `u` | 半画面スクロール |
| `f` / `b` (`space` / `PgDn` / `PgUp`) | 1 画面スクロール |
| `g` / `G` | 先頭 / 末尾 |
| `q` / `Esc` | ビューアを閉じて chat に戻る |

その他のキーは無視する (子へは送らない)。

## 動作仕様

| 観点 | 仕様 |
|---|---|
| 取得 | 本文の用意は非同期 (`statement.md` が無ければ fetch)。失敗は err 行 1 本で chat は継続 |
| 子プロセス | ビューア表示中も子は裏で生かしたまま (`:record edit` と同じ) |
| 幅の変化 | 端末幅が変わったら描画し直す |

## 影響範囲

| ファイル | 変更内容 |
|---|---|
| 新規 `internal/ui/problemview.go` | ビューアの状態・描画・スクロール |
| `internal/ui/chat_problem.go` | `ProblemPlan` (本文行 / Err) でビューアを開く |
| `internal/ui/chat.go` / `chat_casebuilder.go` | `modeProblem` の追加、キーの振り分け、`View` |
| `cmd/atcoder/problem.go` | `chatProblemFunc` は本文行を返す |
