package atcoder

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// ErrLoginRequired はログインが必要なページ (開催中コンテストの問題など) へ、未認証
// または期限切れのセッションで到達した (/login へリダイレクトされた) ことを表す (要件 078)。
var ErrLoginRequired = errors.New("login required")

// authHost は cookie を付けてよいホスト。meta set --url で任意 URL を override できる
// ため、AtCoder 以外へ秘匿 cookie を送らないよう限定する。テストは httptest のホストへ
// 差し替える。
var authHost = "atcoder.jp"

// authScheme は cookie を付けてよいスキーム (平文 http へは載せない)。テストで差し替える。
var authScheme = "https"

var (
	cachedOnce    sync.Once
	cachedSession *Session
)

// loadCached は保存済みセッションをプロセス内で 1 回だけ読む。未ログイン・読込失敗は nil
// (匿名 fetch にフォールバックし、従来挙動を保つ)。
func loadCached() *Session {
	cachedOnce.Do(func() {
		if s, err := Load(); err == nil && s.RevelSession != "" {
			cachedSession = s
		}
	})
	return cachedSession
}

// resetCache はテスト用にセッションキャッシュを捨てる。
func resetCache() {
	cachedOnce = sync.Once{}
	cachedSession = nil
}

// HasSession は保存済みセッションがあるか (fetch に cookie を載せる状態か) を返す。
func HasSession() bool { return loadCached() != nil }

// Authorize は保存済みセッションがあり、req が https://atcoder.jp 宛なら REVEL_SESSION
// cookie を付ける (要件 078)。セッションが無ければ何もしない (匿名 GET のまま)。
// リダイレクト先 (同一ホスト) へは net/http が元リクエストの Cookie ヘッダを引き継ぐ。
func Authorize(req *http.Request) {
	if req == nil || req.URL == nil {
		return
	}
	if req.URL.Scheme != authScheme || req.URL.Host != authHost {
		return
	}
	s := loadCached()
	if s == nil {
		return
	}
	req.AddCookie(&http.Cookie{Name: "REVEL_SESSION", Value: s.RevelSession})
}

// CheckLoginRedirect は resp の最終 URL が /login (未認証で要ログインページを開いた) なら、
// セッションの有無に応じた案内付きの ErrLoginRequired を返す。それ以外は nil。
func CheckLoginRedirect(resp *http.Response) error {
	if resp == nil || resp.Request == nil || resp.Request.URL == nil {
		return nil
	}
	if !strings.HasPrefix(resp.Request.URL.Path, "/login") {
		return nil
	}
	if HasSession() {
		return fmt.Errorf("%w: セッションが無効か期限切れです。`atcoder login` で REVEL_SESSION を取り込み直してください", ErrLoginRequired)
	}
	return fmt.Errorf("%w: このページはログインが必要です (開催中のコンテスト等)。`atcoder login` でブラウザの REVEL_SESSION を取り込んでください", ErrLoginRequired)
}
