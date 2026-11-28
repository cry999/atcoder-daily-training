# 問題文の glamour 描画 要件定義

## 概要

問題文ビューア (chat `:problem`、[要件 080](080-problem-view-run-sample.md)) と `atcoder problem` の端末表示を、自前の簡易装飾 (見出しの太字・コードの減光) から **Charm の Markdown レンダラ [glamour](https://github.com/charmbracelet/glamour)** による描画に置き換え、見出し・リスト・コードブロック・表・強調を色付きで読みやすくする。

## 背景・目的

- 要件 079 / 080 のビューアは Markdown を素のまま出しており、`##` や `$...$`、フェンス記号がそのまま見えて読みにくかった。
- 既存の TUI は bubbletea / lipgloss (Charm) で組んでおり、同じ系列の glamour は lipgloss v1 系で互換。

## 決めたこと

| 観点 | 仕様 |
|---|---|
| ライブラリ | `github.com/charmbracelet/glamour` v1.0.0 (lipgloss v1 系) |
| 折り返し | glamour の語単位の折り返しは使わない (`WithWordWrap(0)`)。空白の無い日本語の段落を折り返せないため、描画後に ANSI を保ったまま表示幅で hard wrap し、続きの行は字下げ・箇条書き記号の分だけ下げる |
| 数式 | `$...$` をインラインコードに変換してから描画する (変数が目立ち、`C[i][j]` や `*` が Markdown として解釈されない)。`statement.md` 自体は `$...$` のまま |
| スタイル | `$GLAMOUR_STYLE` (dark / light / dracula / tokyo-night / notty / JSON のパス) を優先。未設定なら chat は `dark` (TUI 実行中は端末への背景色問い合わせを避ける)、`atcoder problem` は `auto` |
| 入力例の検出 | 描画後の行から ANSI を除き、行全体が `## 入力例 N` / `Sample Input N` の見出しである行を拾う (本文中の「入力例 1 では」は拾わない) |
| 失敗時 | glamour の描画に失敗したら素の Markdown を折り返して表示する |
| `atcoder problem` | 端末では描画済みの本文をページャの stdin に流す (幅は端末幅、最大 100)。パイプ先・`--no-pager` は従来どおり素の Markdown |

## 影響範囲

| ファイル | 変更内容 |
|---|---|
| `go.mod` / `go.sum` | glamour と依存 (goldmark・chroma 等) を追加。バイナリが約 13MB → 23MB に増える |
| 新規 `internal/ui/markdown.go` | `RenderMarkdown(md, width, style) ([]string, error)` / `MarkdownStyle(fallback)` |
| `internal/ui/problemview.go` | 行の組み立てを glamour 描画に置き換え |
| `cmd/atcoder/problem.go` | 端末表示を glamour 描画 + ページャ (stdin) に |

## トレードオフ

- バイナリサイズが約 +9.6MB (chroma のレキサ群が大半)。問題文の可読性を優先して受け入れる。
- 英語の長い単語は hard wrap で語の途中で折れることがある (問題文は日本語優先なので許容)。
