# start の実提出 (`:submit`) 要件定義

## 概要

`atcoder login` ([要件 062](062-atcoder-login-revel-session.md)) で取り込んだセッションを使い、`start` の chat から **AtCoder へ実際に提出 (POST)** できるようにする。新コマンド `:submit` は、提出前チェック (サンプル実行) と提出フォームの取得をしてから、**提出先・言語・サイズを示して必ず y/N 確認**を取り、承認されたら提出して提出 URL を表示する。

[ADR 0006](../decisions/0006-fold-submit-into-test.md) が将来案として残した「案 A: 実提出 POST への格上げ」を、既存の Ctrl+S (提出準備) を置き換えずに **別コマンドとして**実現する。

## 背景・目的

- 現状の Ctrl+S は「クリップボードへコピー + 提出ページをブラウザで開く」だけで、ブラウザへの切り替え・貼り付け・言語選択・送信の手間が残る。本番中の往復を減らしたい。
- 認証は cookie 取り込みで安定して使えるようになり ([要件 078](078-fetch-with-session.md) で問題取得にも使用)、提出ページ自体は Turnstile 保護されていない ([knowledge](../../knowledge/atcoder-auth-state.md))。

## スコープ

| 項目 | 当面のスコープ (この要件) | 将来 |
|---|---|---|
| 入口 | `start` の chat の `:submit` | `test --submit --post` 等の CLI |
| 提出物 | Ctrl+S と同じ中身 (solve-stat 除去 + `[DEBUG]` print コメントアウト。要件 043 / 049 / 063) | — |
| 言語 | 提出フォームの言語一覧から config `submit_language` (部分一致、既定 `CPython`) で選ぶ | 拡張子ごとの既定 |
| 確認 | 常に y/N 確認 (クリーンでも省略しない) | — |
| 結果 | 提出 ID と提出 URL を表示 | verdict の確認 → [要件 083](083-start-submission-status.md) で実装 |
| Ctrl+S | 従来どおり提出準備 (コピー + ブラウザ)。変更しない | — |

## CLI / chat 仕様

`:submit` の流れ:

1. 保存済みセッションを読む。無ければ「`atcoder login` が必要です」の err 行で終了 (ネットワーク無し)。
2. **非同期に**: 提出される中身を組み、提出前チェック (要件 044 / 049 と同じサンプル実行) を行い、`GET /contests/<contest>/submit` で `csrf_token` と言語一覧を取り、`submit_language` で言語を決める。
3. チェックで見つかったリスク (全通過でない・DEBUG 出力) を err 行で示し、続けて確認行を出す:
   ```
   提出: abc460_c / Python (CPython 3.13.7) / 1234 bytes (DEBUG 2 行コメントアウト)
   AtCoder に提出しますか? [y/N]
   ```
4. 次の打鍵が `y` / `Y` なら `POST /contests/<contest>/submit` (`data.TaskScreenName` / `data.LanguageId` / `sourceCode` / `csrf_token`)。それ以外は「提出を中止しました」。
5. 成功 (`/submissions/me` へリダイレクト) なら `提出しました: #<id> <url>` を出す。

提出先の task screen name は meta.toml の url override を尊重する (Ctrl+S の `effectiveScreenName` と同じ。例: abc107 D → `arc101_b`)。

## 動作仕様

| 観点 | 仕様 |
|---|---|
| 二重提出防止 | 準備中・確認待ち・送信中は `:submit` を受け付けない (「提出処理中です」) |
| 確認 | 常に y/N。既定は N (Enter や他キーは中止) |
| 送信回数 | 1 回の承認で POST 1 回。自動リトライしない |
| セッション | GET と POST は同じ cookie jar を使う (応答で更新された cookie を引き継ぐ) |
| 解答非破壊 | 解答ファイルは読むだけ |

## 影響範囲

| ファイル | 変更内容 |
|---|---|
| 新規 `internal/atcoder/submit.go` | `FetchSubmitForm` / `PickLanguage` / `Submit` |
| 新規 `cmd/atcoder/realsubmit.go` | `chatRealSubmitFunc` (中身構築・チェック・フォーム取得・計画の組み立て) |
| `cmd/atcoder/start.go` | `ChatHeader.RealSubmit` を注入 |
| `internal/config` | `submit_language` キー |
| `internal/ui` | `:submit` (非同期準備 → 確認 → 非同期送信)、補完・`:cheat` |

### API 素描

```go
package atcoder

type Language struct{ ID, Name string }
type SubmitForm struct {
	CSRF      string
	Languages []Language
}
type Submission struct{ ID, URL string }

func (s *Session) FetchSubmitForm(contest string) (*SubmitForm, error)
func PickLanguage(langs []Language, want string) (Language, error)
func (s *Session) Submit(contest, taskScreenName string, lang Language, source, csrf string) (*Submission, error)
```

## エラーハンドリング

| 状況 | 動作 |
|---|---|
| 未ログイン | err 行「`atcoder login` が必要です」 |
| セッション期限切れ (/login へリダイレクト) | err 行 (再 login 案内) |
| Cloudflare チャレンジ | err 行 (ブラウザで提出するよう案内) |
| 言語が見つからない / 曖昧 | err 行 (候補を列挙し `submit_language` の設定を案内) |
| 提出がフォームに差し戻された | err 行 (ページのエラー文言) |

## 非機能要件

- テストは httptest で完結させ、実 AtCoder へは提出しない。
- cookie と csrf_token は表示・ログに出さない。
