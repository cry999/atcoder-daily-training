package atcoder

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"time"
)

// baseURL は提出結果系リクエスト (要件 083) のオリジン。テストが httptest サーバへ差し替える。
var baseURL = "https://atcoder.jp"

// httpClient は提出結果の取得で使う cookie jar 付きクライアントを返す (Session ごとに 1 つ)。
// ポーリングの間は同じ jar を使い回し、応答で更新された cookie を引き継ぐ。
func (s *Session) httpClient() (*http.Client, error) {
	s.clientMu.Lock()
	defer s.clientMu.Unlock()
	if s.client != nil {
		return s.client, nil
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	jar.SetCookies(u, []*http.Cookie{{Name: "REVEL_SESSION", Value: s.RevelSession, Path: "/"}})
	s.client = &http.Client{Jar: jar, Timeout: 30 * time.Second}
	return s.client, nil
}

// get はセッション付きで GET し、本文を読み切って返す。Cloudflare チャレンジとログイン切れは
// エラーにする。提出 (POST) は持たない — 提出フォームは Turnstile で保護されており、
// CLI からは提出できない (ブラウザに委ねる。要件 082)。
func (s *Session) get(rawURL string) (*http.Response, []byte, error) {
	c, err := s.httpClient()
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", "ja,en-US;q=0.9,en;q=0.8")
	resp, err := c.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, nil, err
	}
	if isChallenge(resp, b) {
		return nil, nil, fmt.Errorf("%w: Cloudflare のチャレンジに当たりました。しばらくしてからブラウザで確認してください", ErrChallenge)
	}
	if err := CheckLoginRedirect(resp); err != nil {
		return nil, nil, err
	}
	return resp, b, nil
}
