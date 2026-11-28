package atcoder

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// 提出ページ・問題ページは 200 で Turnstile ウィジェットを埋め込んでいる。これをチャレンジと
// 誤判定しない (誤判定すると読み取りまで止まる)。本物のチャレンジ (403 + cf_chl_ 等) は拾う。
func TestIsChallenge(t *testing.T) {
	widget := []byte(`<script src="https://challenges.cloudflare.com/turnstile/v0/api.js"></script>
<div class="cf-challenge" data-sitekey="x"></div>`)
	req := &http.Request{URL: &url.URL{Host: "atcoder.jp"}}
	cases := []struct {
		name   string
		status int
		header http.Header
		body   []byte
		want   bool
	}{
		{"200 widget", 200, http.Header{"Server": {"nginx"}}, widget, false},
		{"200 plain", 200, http.Header{}, []byte("<html></html>"), false},
		{"403 cf_chl", 403, http.Header{}, []byte(`window._cf_chl_opt={}`), true},
		{"503 cloudflare", 503, http.Header{"Server": {"cloudflare"}}, nil, true},
		{"mitigated", 200, http.Header{"Cf-Mitigated": {"challenge"}}, nil, true},
		{"403 plain", 403, http.Header{"Server": {"CloudFront"}}, []byte("denied"), false},
	}
	for _, c := range cases {
		resp := &http.Response{StatusCode: c.status, Header: c.header, Request: req}
		if got := isChallenge(resp, c.body); got != c.want {
			t.Errorf("%s: isChallenge = %v, want %v", c.name, got, c.want)
		}
	}
}

// セッション切れ (login へリダイレクト) は ErrLoginRequired になる。
func TestGetExpiredSession(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	resetCache()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			w.Write([]byte("login"))
			return
		}
		http.Redirect(w, r, "/login?continue=x", http.StatusFound)
	}))
	defer srv.Close()
	old := baseURL
	baseURL = srv.URL
	defer func() { baseURL = old }()
	s := &Session{RevelSession: "stale"}
	if _, err := s.LatestSubmissionID("abc460", "abc460_a"); !errors.Is(err, ErrLoginRequired) {
		t.Fatalf("err = %v, want ErrLoginRequired", err)
	}
}
