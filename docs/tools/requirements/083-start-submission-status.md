# start の提出結果確認 (`:submit` 後の自動追跡 / `:status`) 要件定義

## 概要

`:submit` ([要件 082](082-start-real-submit.md)) で提出した後、**ジャッジ結果を chat 内で追跡**する。提出直後から結果をポーリングし、chat の 1 行をその場で更新していく (`#98765 WJ` → `#98765 5/12` → `#98765 AC  23 ms  3888 KiB  100 点`)。新コマンド `:status` は、現在の問題への**自分の最新の提出**を同じように確認する (ブラウザで提出した分も対象)。

## 背景・目的

- 提出しただけでは結果が分からず、結局ブラウザで提出一覧を開く必要がある。
- AtCoder Problems の API は約 5 分遅延で本番中に使えない ([knowledge](../../knowledge/atcoder-auth-state.md))。自分の提出一覧が使う状態 JSON を、ログインセッションで直接見る。

## スコープ

| 項目 | 当面のスコープ | 将来 |
|---|---|---|
| 自動追跡 | `:submit` の後、ブラウザで提出された新しい提出を検知したら開始 (要件 082 改訂) | 上ペインへの常時表示 |
| `:status` | 現在の問題 (task screen name) の最新の自分の提出を追跡 | `:status <id>` / 一覧 |
| 表示 | chat の 1 行をその場で更新。確定したら実行時間・メモリ・得点を付ける | 失敗テストケースの一覧 |

## 取得方法

| 用途 | リクエスト |
|---|---|
| 状態 (判定中・確定とも) | `GET /contests/<contest>/submissions/me/status/json?reload=true&sids[]=<id>` (提出一覧ページの自動更新と同じ JSON)。`Result.<id>.Html` の label、確定後は続く td の実行時間・メモリ、`Score` の得点、`Interval` ms |
| 最新の提出 (`:status`) | `GET /contests/<contest>/submissions/me?f.Task=<screen>` の先頭の提出 ID |

判定中とみなす label: `WJ` / `WR` / `Judging` / `x/y` で始まるもの。それ以外 (`AC` `WA` `TLE` `MLE` `RE` `CE` `OLE` `IE` `QLE` 等) は確定。JSON に提出 ID が無いとき (提出直後など) は判定待ち (WJ) として扱い、ポーリングを続ける (10 分で打ち切り)。

> **提出詳細ページ (`/contests/<contest>/submissions/<id>`) は使わない。** AtCoder はこのページへの非ブラウザのアクセスを CloudFront で 403 にする (当初はここから実行時間・メモリを取っていて `:status` が 403 で失敗した)。状態 JSON に確定後の実行時間・メモリが含まれるので、それだけで足りる。User-Agent を偽装して回避することはしない。

## 動作仕様

| 観点 | 仕様 |
|---|---|
| ポーリング間隔 | JSON の `Interval` と 1.5 秒の大きい方 (rate limit 配慮) |
| 打ち切り | 10 分経っても確定しなければ「判定待ちを打ち切りました」+ URL |
| 連続失敗 | 3 回続けて取得に失敗したら err 行で打ち切り |
| 表示 | 判定ラベルだけを色付けする: 確定は背景色付きバッジ (AC 緑 / WA 赤 / その他 TLE・MLE・RE・CE 等は橙。AtCoder の配色に合わせる)、判定中 (`WJ` / `x/y`) は黄色の文字。行の残り (`#id`・時間・メモリ・得点) は通常の文字色 (判定中は info の色)。幅に収まらなければ色無しで折り返す |
| 問題移動 | ナビで別問題へ移ったら、旧 chat の追跡は捨てる (結果は移動先に出さない) |
| 同時追跡 | 提出ごとに独立 (`:status` を連打しても互いに干渉しない) |

## 影響範囲

| ファイル | 変更内容 |
|---|---|
| 新規 `internal/atcoder/status.go` | `SubmissionStatus` / `(*Session).Status` / `(*Session).LatestSubmissionID` |
| `cmd/atcoder/submission.go` (旧 `realsubmit.go`) | `chatStatusFunc` / `chatLatestFunc` |
| `cmd/atcoder/start.go` | `ChatHeader.SubmissionStatus` / `LatestSubmission` を注入 |
| 新規 `internal/ui/chat_status.go` | 追跡 (tick → 非同期取得 → 行の更新)、`:status` |

### API 素描

```go
package atcoder

type SubmissionStatus struct {
	Label    string        // "WJ" / "5/12" / "AC" ...
	Done     bool
	Score    string
	Time     string        // "23 ms" (確定後)
	Memory   string        // "3888 KiB" (確定後)
	Interval time.Duration // 次のポーリングまでの目安
}

func (s *Session) Status(contest, id string) (*SubmissionStatus, error)
func (s *Session) LatestSubmissionID(contest, taskScreenName string) (string, error)
```

## エラーハンドリング

| 状況 | 動作 |
|---|---|
| 未ログイン | `:status` は err 行 (login 案内) |
| 提出が無い | `:status` は「この問題への提出はまだありません」 |
| 取得失敗 | 3 回まで黙って再試行、超えたら err 行で打ち切り |
