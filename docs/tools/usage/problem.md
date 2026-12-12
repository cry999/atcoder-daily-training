# `atcoder problem` 利用手引

問題文を簡易 Markdown に変換してターミナルで表示する ([要件 079](../requirements/079-problem-statement-markdown.md))。ブラウザに切り替えずに問題文・制約・入出力形式・サンプルを読める。`start` / `test --interactive` の chat では `:problem` で同じ内容を chat 内のビューアで開ける ([要件 080](../requirements/080-problem-viewer.md)。キー操作は [test.md](test.md) の command モード表)。

## コマンド

```
atcoder problem <contest> --task <task> [--refresh] [--no-pager]
atcoder problem <task URL>              [--refresh] [--no-pager]
```

| フラグ | 説明 |
|---|---|
| `--task <task>` | task ID または短縮 letter (`d` → `<contest>_d`)。task URL を渡すときは不要 |
| `--refresh` | キャッシュの `statement.md` を使わず問題ページを取得し直す |
| `--no-pager` | ページャを使わず stdout にそのまま出す |

## 動作

1. キャッシュ `$XDG_CACHE_HOME/atcoder-tools/<contest>/<task>/statement.md` があればそれを使う (今の表記で書き出したものに限る。古い表記のキャッシュは取り直す)。`test` / `start` / `meta fetch` がサンプルを取得するときに同じ HTML から書き出しているので、通常は追加のネットワークアクセスは無い。
2. 無ければ問題ページを 1 回取得して変換・保存する (`meta.toml` の url override と、404 時のタスク一覧解決 ([要件 065](../requirements/065-task-url-from-tasklist.md)) も効く)。取得進捗は stderr に出す。
3. stdout が端末なら [glamour](https://github.com/charmbracelet/glamour) で色付きに描画してからページャで開く ([要件 081](../requirements/081-problem-glamour-render.md)): `$PAGER` を使い、未設定なら `less -R`。ページャが無い・起動できないときは描画結果を stdout に直接出す。パイプ先と `--no-pager` では素の Markdown を出す。

配色は `$GLAMOUR_STYLE` で変えられる (`dark` / `light` / `dracula` / `tokyo-night` / `notty` / スタイル JSON のパス)。未設定なら `atcoder problem` は端末の背景から自動選択、chat の `:problem` は `dark`。明るい背景の端末では `export GLAMOUR_STYLE=light` を推奨。

`atcoder login` 済みなら、開催中のコンテストの問題も取得できる ([要件 078](../requirements/078-fetch-with-session.md))。

## 変換の内容

| HTML | Markdown |
|---|---|
| 問題名 / 実行時間制限・メモリ制限 / URL | 先頭の `# 見出し` と 2 行 |
| `<h3>` (問題文・制約・入力…) | `## 見出し` |
| `<var>` (数式) | `$...$`。`\le` → `≤`、`\times` → `×`、`\ldots` → `…` など頻出の TeX コマンドは記号に置換し、添字・べき乗・分数などは**コード風**にする: `A_i` → `A[i]`、`C_{S_i,S_j}` → `C[S[i],S[j]]`、`10^{-6}` → `10^(-6)`、`\frac{a+b}{2}` → `(a+b)/2`、`\sqrt{k}` → `√k`、`\sum_{i=1}^{N}` → `Σ[i=1..N]` ([要件 084](../requirements/084-problem-tex-code-style.md))。表記を変える前にキャッシュした問題は、次に表示するときに自動で取り直す (オフラインなら古い表記のまま) |
| `<pre>` (入力形式・サンプル) | フェンスコードブロック |
| `<ul>` / `<ol>` / `<table>` / `<strong>` / `<code>` / `<img>` | リスト / 表 / `**強調**` / `` `code` `` / `![alt](src)` |

日本語の問題文を優先し、無ければ英語を使う。

AtCoder が LLM 対策で問題文に挟むダミー URL (`https://atcoder.jp/r/...`。「LLM向けの情報はこちら」等の行) は、その行ごと取り除く。リンク先にはツールからは一切アクセスしない。除去を入れる前にキャッシュした問題は、次に表示するときに自動で取り直す。

## 例

```
$ atcoder problem abc457 --task a --no-pager
# A - Sum Two

実行時間制限: 2 sec / メモリ制限: 1024 MiB
https://atcoder.jp/contests/abc457/tasks/abc457_a

## 問題文

2 つの整数 $A, B$ が与えられます。$A + B$ を出力してください。

## 制約

- $1 ≤ A ≤ 100$
...

```

## exit code

| code | 意味 |
|---|---|
| `0` | 表示できた |
| `1` | 取得失敗 (要ログイン・404・ネットワーク)、問題文を抽出できない、I/O 失敗 |
| `2` | 引数誤り (contest / `--task` の不足、解釈できない URL、未知フラグ) |

## 関連

- chat の `:problem`: [test.md](test.md) の command モード表
- 認証: [login.md](login.md)
