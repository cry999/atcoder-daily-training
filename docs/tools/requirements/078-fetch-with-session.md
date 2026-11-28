# 問題ページ取得の認証対応 (コンテスト中の問題を `start` で扱う) 要件定義

## 概要

`atcoder login` ([要件 062](062-atcoder-login-revel-session.md)) で取り込んだ `REVEL_SESSION` セッションを、**問題ページ・タスク一覧・コンテストトップの取得 (fetch) に自動で載せる**。これにより、ログインしないと閲覧できない**開催中コンテストの問題**でも `atcoder start <contest> --task <x>` (および `test` / `gen` / `meta fetch` / `new <contest>` / `problem`) がそのままサンプル・制限時間・問題文を取得できるようになる。

## 背景・目的

- AtCoder は開催中コンテストの問題ページを**ログイン済みユーザにしか見せない** (未ログインは `/login?continue=...` へリダイレクトされる)。従来の fetch は cookie 無しの匿名 GET だけだったため、本番中に `start` すると「AtCoder から取得できませんでした」で止まり、本番対応 (abc-todo.md) の最大の穴になっていた。
- 要件 062 は「セッションを消費する機能は将来の別要件で `internal/atcoder` の公開 API を入口に接続する」と境界を引いた。本要件がその**最初の消費側**で、対象は読み取り (GET) のみ。実提出 POST は引き続き対象外。

## スコープ

| 項目 | 当面のスコープ (この要件) | 将来の拡張余地 |
|---|---|---|
| cookie の付与 | 保存済みセッションがあれば、`atcoder.jp` 宛の fetch 全経路に `REVEL_SESSION` を付ける | — |
| 対象経路 | `testexec` の問題ページ / タスク一覧、`contestmeta` のトップ / タスク一覧 | 実提出 POST・verdict 取得 (別要件) |
| 未認証の検出 | 最終 URL が `/login` → 「ログインが必要」エラーに変換し `atcoder login` を案内 | セッション期限の事前通知 |
| セッション無し | 従来どおり匿名 GET (挙動不変) | — |

### 境界

- `atcoder login` 自体の仕様 (取り込み・検証・保存) は要件 062 のまま変えない。
- cookie を付けるのは **ホストが `atcoder.jp` の https リクエストだけ**。`meta set --url` で任意 URL を override できるため、他ホストへ秘匿 cookie を漏らさない。
- 取得結果のキャッシュ方式・`--refresh` の意味は変えない (本番中に 1 回取れれば以降はキャッシュで動く)。

## CLI 仕様

新フラグ・新サブコマンドは無い。`atcoder login` 済みなら既存コマンドが自動で認証付き fetch になる。

```
$ atcoder login                       # 本番前にブラウザの cookie を取り込んでおく
logged in as cry999
$ atcoder start abc460 --task a       # 開催中でもサンプルが取れる
created: exercise/2026/11/28/abc460_a.py
```

未ログインで開催中の問題を取りに行った場合:

```
$ atcoder test abc460 --task a
error: AtCoder から取得できませんでした: このページはログインが必要です (開催中のコンテスト等)。`atcoder login` でブラウザの REVEL_SESSION を取り込んでください
# exit 1
```

セッションはあるが期限切れの場合は「セッションが無効か期限切れです。`atcoder login` で取り込み直してください」。

## 動作仕様

| 観点 | 仕様 |
|---|---|
| セッション読込 | プロセス内で最初の fetch 時に `session.toml` を 1 回だけ読む (`sync.Once`)。読込失敗・未ログインは匿名扱い (エラーにしない) |
| 付与条件 | `req.URL.Scheme == "https"` かつ `req.URL.Host == "atcoder.jp"` のときだけ cookie を付ける |
| 未認証判定 | 応答の最終 URL のパスが `/login` で始まる → `atcoder.ErrLoginRequired` を返す。HTML 解析には進まない |
| 案内文 | セッション無し → `atcoder login` を案内。セッション有り → 期限切れとして再 login を案内 |
| 秘匿性 | cookie 値はエラー・ログに出さない (要件 062 と同じ) |
| 既存非破壊 | 未ログイン環境では送るリクエストは従来と完全に同じ |

## 影響範囲

| ファイル / パッケージ | 変更内容 |
|---|---|
| `internal/atcoder/request.go` | `Authorize(req)` / `CheckLoginRedirect(resp)` / `ErrLoginRequired` を追加 |
| `internal/testexec/fetch.go` | `fetchProblem` / `fetchTaskIDs` が `atcoder.Authorize` を通し、`CheckLoginRedirect` で未認証を検出 |
| `internal/contestmeta/fetch.go` | `fetchDoc` も同様 |
| `docs/tools/usage/login.md` / `start.md` | 本番中の使い方を追記 |

### API 素描

```go
// Authorize は保存済みセッションがあり、req が https://atcoder.jp 宛なら REVEL_SESSION を付ける。
func Authorize(req *http.Request)

// ErrLoginRequired はログインが必要なページへ未認証で到達した (/login へリダイレクトされた) ことを表す。
var ErrLoginRequired error

// CheckLoginRedirect は resp の最終 URL が /login なら案内付きの ErrLoginRequired を返す。
func CheckLoginRedirect(resp *http.Response) error
```

## エラーハンドリング

| 状況 | 動作 |
|---|---|
| 未ログインで要ログインページ | `ErrLoginRequired` (login 案内) → 既存の「取得できませんでした」に包まれ exit 1 |
| セッション期限切れ | `ErrLoginRequired` (再 login 案内) → exit 1 |
| `session.toml` が壊れている | 匿名 fetch にフォールバック (従来挙動) |

## 非機能要件

- 追加のネットワークアクセスは無い (検証 GET 等はしない)。
- テストは `httptest` で完結させる (付与ホスト判定はテストから差し替え可能にする)。

## 関連ドキュメント

- [要件 062 login](062-atcoder-login-revel-session.md) / [ADR 0009](../decisions/0009-atcoder-login-revel-session-cookie.md)
- [要件 079 問題文の Markdown 表示](079-problem-statement-markdown.md) (本要件の認証 fetch を共用する)
