# 問題文の Markdown 変換・ターミナル表示 (`atcoder problem` / chat `:problem`) 要件定義

## 概要

問題ページの HTML を**簡易 Markdown に変換してキャッシュ**し、ターミナル上で読めるようにする。新サブコマンド `atcoder problem <contest> --task <x>` で表示し、`start` / `test --interactive` の chat では `:problem` でページャを開く。ブラウザに切り替えずに問題文・制約・入出力形式を確認できる。

## 背景・目的

- 本番中・練習中ともに、問題文を見るためにブラウザへ切り替える往復が多い (`:open` ([要件 073](073-chat-open-problem-page.md)) はブラウザを開くだけ)。
- サンプル取得のため問題ページの HTML は既に 1 回取得しているので、同じ HTML から問題文を抽出すれば追加のネットワークアクセス無しで手に入る。
- [要件 078](078-fetch-with-session.md) の認証 fetch と組み合わせると、開催中コンテストの問題文もターミナルで読める。

## スコープ

| 項目 | 当面のスコープ | 将来の拡張余地 |
|---|---|---|
| 変換 | 見出し・段落・リスト・`<pre>`・数式 (`<var>`)・強調・コード・表・画像リンクの簡易 Markdown 化 | 完全な KaTeX 解釈 |
| 数式 | `<var>` 内の TeX を `$...$` で囲み、頻出コマンド (`\le` `\times` `\ldots` 等) を Unicode 記号へ置換 | 添字・べき乗・分数のコード風表記 → [要件 084](084-problem-tex-code-style.md) で実装 |
| 言語 | 日本語 (`span.lang-ja`) を優先し、無ければ英語 | `--lang en` |
| 表示 | `atcoder problem` (TTY ならページャ) / chat `:problem` (ページャで前面表示) | 装飾付きレンダリング (色・太字) |
| 取得 | サンプル取得と同時に `statement.md` をキャッシュ。無ければ問題ページを 1 回 fetch | — |

## ディレクトリ構造

```
$XDG_CACHE_HOME/atcoder-tools/<contest>/<task>/
  meta.toml
  tests/
  gen.toml
  statement.md     # 新規。問題文の Markdown
```

`statement.md` の構成:

```markdown
# A - Sum Two

実行時間制限: 2 sec / メモリ制限: 1024 MB
https://atcoder.jp/contests/abc457/tasks/abc457_a

## 問題文

2 つの整数 $A, B$ が与えられます。...
```

## CLI 仕様

### `atcoder problem <contest> --task <task> [--refresh] [--no-pager]`

位置引数は `meta` と同じく task URL も受ける (`atcoder problem https://atcoder.jp/contests/abc457/tasks/abc457_a`)。

| フラグ | 説明 |
|---|---|
| `--task <task>` | task ID または短縮 letter (`d`)。task URL を渡すときは不要 |
| `--refresh` | キャッシュの `statement.md` を無視して問題ページを取得し直す |
| `--no-pager` | ページャを使わず stdout にそのまま出す |

処理:

1. ターゲットを解決する (contest + `--task`、または task URL)。
2. キャッシュの `statement.md` があり `--refresh` でなければそれを使う。無ければ問題ページを fetch (meta.toml の url override を尊重、要件 065 の 404 フォールバックも同じ) して変換・保存する。
3. stdout が TTY かつ `--no-pager` でなければページャ (`$PAGER`、未設定なら `less -R`) に流す。ページャが起動できなければ stdout に直接出す。非 TTY では常に stdout。

### chat `:problem`

> [要件 080](080-problem-viewer.md) でページャから chat 内蔵ビューアに置き換えた。

- `start` / `test --interactive` の command モードで `:problem` を実行すると、`statement.md` を用意 (未キャッシュなら非同期に fetch) し、ページャを前面起動する (Ctrl+E のエディタと同じく端末を一時的に明け渡す)。閉じると chat に戻る。
- 取得失敗はエラー行 1 本を出し、chat は継続する。
- `:cheat` と Tab 補完に `problem` を追加する。

## 動作仕様

| 観点 | 仕様 |
|---|---|
| キャッシュ | `test` / `start` / `meta fetch` がサンプルを取得したとき同じ HTML から `statement.md` も書く (ベストエフォート。失敗してもサンプル取得は成功) |
| 冪等性 | `problem` は既存キャッシュを読むだけ。`--refresh` 時のみ `statement.md` を上書き (サンプル・meta は触らない) |
| 認証 | 要件 078 の認証付き fetch をそのまま使う |
| 解答非破壊 | 解答ファイルには一切触れない |

## 影響範囲

| ファイル / パッケージ | 変更内容 |
|---|---|
| 新規 `internal/statement/` | `ToMarkdown(doc *html.Node, url string) string` — HTML → 簡易 Markdown の純粋変換 |
| `internal/testexec/fetch.go` | `problem.Statement` を追加し `fetchProblem` で変換 |
| 新規 `internal/testexec/statement.go` | `statement.md` の保存・`EnsureStatement(reporter, contest, task, refresh) (string, error)` |
| `internal/testexec/test.go` | `ensureTests` で `statement.md` を保存 |
| 新規 `cmd/atcoder/problem.go` | `cmdProblem` とページャ起動、chat 用フック `chatProblemFunc` |
| `cmd/atcoder/main.go` | `problem` を builtins / dispatch / usage に追加 |
| `cmd/atcoder/start.go` / `test.go` | `ChatHeader.Problem` を注入 |
| `internal/ui/chat*.go` | `:problem` コマンド (非同期準備 → `tea.ExecProcess`)、`:cheat`・補完 |
| `internal/complete/complete.go` | `problem` サブコマンドとフラグ |

### API 素描

```go
package statement

// ToMarkdown は AtCoder 問題ページの DOM から問題文を簡易 Markdown にする。
// lang-ja を優先し、無ければ lang-en、どちらも無ければ #task-statement / 全体を使う。
func ToMarkdown(doc *html.Node, url string) string
```

```go
package ui

// ProblemPlan は :problem の表示計画。Exec 非 nil ならページャを前面起動する。
type ProblemPlan struct {
	Exec  *exec.Cmd
	Lines []string // ページャが無いとき chat に積む本文
	Err   error
}
```

## エラーハンドリング

| 状況 | 動作 |
|---|---|
| contest / `--task` 不足、不正 URL、未知フラグ | exit 2 |
| fetch 失敗 (要ログイン・404・ネットワーク) | エラーを表示して exit 1 |
| 問題文が抽出できない (空) | `問題文を抽出できませんでした` で exit 1 |
| ページャ起動失敗 | stdout に直接出して exit 0 |

## 非機能要件

- 変換は純粋関数で、testdata の HTML によるユニットテストで固定する。
- 追加のネットワークアクセスは、`statement.md` が無いときの 1 回だけ。

## 関連ドキュメント

- [要件 078 認証付き fetch](078-fetch-with-session.md) / [要件 073 `:open`](073-chat-open-problem-page.md) / [要件 060 gen (生セクション抽出)](060-gen-random-input.md)
