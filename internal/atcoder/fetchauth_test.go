package atcoder

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// withSession は XDG_DATA_HOME を一時 dir にし、cookie があれば session.toml を保存する。
func withSession(t *testing.T, cookie string) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	resetCache()
	t.Cleanup(resetCache)
	if cookie != "" {
		if err := Save(&Session{RevelSession: cookie, Username: "u", LoggedInAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAuthorizeAddsCookieOnlyForAtCoder(t *testing.T) {
	withSession(t, "secret")
	cases := []struct {
		url  string
		want bool
	}{
		{"https://atcoder.jp/contests/abc460/tasks/abc460_a", true},
		{"http://atcoder.jp/contests/abc460/tasks/abc460_a", false},
		{"https://evil.example.com/contests/abc460/tasks/abc460_a", false},
		{"https://atcoder.jp.evil.example.com/", false},
	}
	for _, c := range cases {
		req, _ := http.NewRequest("GET", c.url, nil)
		Authorize(req)
		_, err := req.Cookie("REVEL_SESSION")
		if got := err == nil; got != c.want {
			t.Errorf("Authorize(%s): cookie attached = %v, want %v", c.url, got, c.want)
		}
	}
}

func TestAuthorizeNoSession(t *testing.T) {
	withSession(t, "")
	req, _ := http.NewRequest("GET", "https://atcoder.jp/", nil)
	Authorize(req)
	if _, err := req.Cookie("REVEL_SESSION"); err == nil {
		t.Fatal("cookie attached without session")
	}
}

// TestAuthorizeReachesServer は差し替えたホストで cookie が実際にサーバへ届くことを固定する。
func TestAuthorizeReachesServer(t *testing.T) {
	withSession(t, "secret")
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("REVEL_SESSION"); err == nil {
			got = c.Value
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	oldHost, oldScheme := authHost, authScheme
	authHost, authScheme = u.Host, u.Scheme
	defer func() { authHost, authScheme = oldHost, oldScheme }()

	req, _ := http.NewRequest("GET", srv.URL+"/contests/x/tasks/x_a", nil)
	Authorize(req)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got != "secret" {
		t.Fatalf("server saw REVEL_SESSION=%q, want secret", got)
	}
}

func TestCheckLoginRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			w.Write([]byte("login page"))
			return
		}
		http.Redirect(w, r, "/login?continue=x", http.StatusFound)
	}))
	defer srv.Close()

	for _, cookie := range []string{"", "stale"} {
		withSession(t, cookie)
		resp, err := http.Get(srv.URL + "/contests/abc460/tasks/abc460_a")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		err = CheckLoginRedirect(resp)
		if !errors.Is(err, ErrLoginRequired) {
			t.Fatalf("session=%q: CheckLoginRedirect = %v, want ErrLoginRequired", cookie, err)
		}
	}

	ok := &http.Response{Request: &http.Request{URL: &url.URL{Path: "/contests/abc460/tasks/abc460_a"}}}
	if err := CheckLoginRedirect(ok); err != nil {
		t.Fatalf("non-login URL: got %v, want nil", err)
	}
}
