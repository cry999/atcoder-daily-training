# 086 :record edit 完了時の自動 commit

## 概要

chat の `:record edit` で記録を保存したとき、その記録が**完了状態**であれば、解答ファイル 1 本を
記録内容入りの commit message で `git commit` する。config `record.autocommit` (既定 `false`) で
有効化するオプトイン機能。

## 背景・目的

これまでは 1 日の演習を `atcoder commit` (件名固定 `exercise: YYYY-MM-DD`) でまとめて commit
していた。solve-stat に実装時間・AC・5 軸スコアを記録するようになった (要件 061/064/066) ので、
**1 問 = 1 commit** にして件名に結果を載せれば `git log --oneline` がそのまま解答ログになる。
`:record edit` で最終的な記録を確定したタイミングが「1 問解き終えた」区切りなので、そこで commit する。

## スコープ

| 項目 | 当面のスコープ | 将来の拡張余地 |
|---|---|---|
| 発火経路 | chat の `:record edit` の保存 (Enter) のみ | `:record ac …` / `:record stop` / CLI `record` / `record edit` |
| 有効化 | config `record.autocommit = true` (既定 `false`) | フラグでの一時切替 |
| commit 対象 | 記録した解答ファイル 1 本 (pathspec commit) | — |
| 確認 | 無し (有効時は即 commit) | — |

## 完了状態の定義

次のすべてを満たすとき「完了」とする:

- `solved_at` が記録済み (計測停止済み)
- `ac` / `editorial` が記録済み (true/false どちらでも可)
- 5 軸 (`knowledge`/`translation`/`complexity`/`impl`/`verify`) がすべて 0–3 で記録済み

`duration_ms` / `target_ms` は任意 (無ければ件名から時間を省く)。

## commit 仕様

1. 保存 (`solvestat.OverwriteFile`) 後、`record.autocommit` が true かつ完了状態なら以下を行う。
2. `git add -- <path>`
3. `git diff --cached --quiet -- <path>` で差分が無ければ commit せず `(commit する変更がありません)` を info 行で出す。
4. `git commit -m <件名> -m <本文> -- <path>` (pathspec 付きなので他の staged 変更は index に残る)。
5. 成功したら `commit しました: <short hash> <件名>` を info 行で積む。

git の stdout/stderr は TUI を乱さないよう捕捉し、失敗時は捕捉した出力の末尾行を err 行に載せる。
**commit 失敗は記録保存の失敗にはしない** (記録はディスクに保存済み)。

### メッセージ

件名: `exercise: <task_id> <AC|noAC> <実装時間> (目標 <目標>, <±差>)`

- `task_id` は `<contest>_<letter>` (例 `abc410_g`)。
- 実装時間が無ければ時間部分を省く。目標が無ければ括弧部分を省く。

本文:

```
contest:   abc410
task:      abc410_g
file:      exercise/2026/12/18/abc410_g.py
ac:        true
editorial: false
time:      1h3m / 目標 50m (+13m, 超過)
score:     k=3 t=3 c=3 i=3 v=3
started:   2026-12-18T10:22:06+09:00
solved:    2026-12-18T11:25:06+09:00
```

例: `exercise: abc410_g AC 1h3m (目標 50m, +13m)`

## 影響範囲

| ファイル | 変更 |
|---|---|
| `internal/config/config.go` | `RecordConfig{AutoCommit bool}` (`[record] autocommit`) を追加 |
| `internal/config/keys.go` | `record.autocommit` (bool) を登録 (config get/set/補完) |
| `internal/solvestat/solvestat.go` | `(Stat) Complete() bool` |
| `cmd/atcoder/recordcommit.go` (新規) | `recordCommitMessage(rt, st) (subject, body)` / `recordAutoCommit(rt, st) []string` |
| `cmd/atcoder/chatrecord.go` | `chatRecordEditSaveFunc` が保存後に `recordAutoCommit` を呼び行を追記 |
| docs | `usage/record.md` / `usage/config.md` / `todo.md` |

UI (`internal/ui`) は変更しない (保存フックが返す行に commit 結果を足すだけ)。

## エラーハンドリング

| 状況 | 動作 |
|---|---|
| `record.autocommit` が false / 未設定 | 何もしない (従来どおり) |
| 完了状態でない | 何もしない |
| git repo 外・`git` 不在・add/commit 失敗 | err 相当の行 `(auto commit に失敗しました: …)` を info 行で積む。記録は保存済み |
| 差分なし | `(commit する変更がありません)` |
| config 読込失敗 | autocommit 無効として扱う |

## 非機能要件

- 解答ファイル以外を commit しない (pathspec commit)。
- 既定 off なので既存ユーザの挙動は変わらない。

## 関連ドキュメント

- [061 solve-record-stats](061-solve-record-stats.md) / [064 chat-record](064-chat-record.md) / [066 record-edit](066-record-edit.md)
- 利用手引: [`usage/record.md`](../usage/record.md) / [`usage/config.md`](../usage/config.md) / [`usage/commit.md`](../usage/commit.md)
