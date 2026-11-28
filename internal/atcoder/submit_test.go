package atcoder

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/antchfx/htmlquery"
)

const submitPage = `<html><body><form action="/contests/abc460/submit" method="POST">
<select name="data.TaskScreenName"><option value="abc460_a">A</option></select>
<div id="select-lang-abc460_a"><select name="data.LanguageId">
<option></option>
<option value="6082">Python (CPython 3.13.7)</option>
<option value="6083">Python (PyPy 3.11-v7.3.20)</option>
<option value="6010">Cython (0.29.34)</option>
</select></div>
<div id="select-lang-abc460_b"><select name="data.LanguageId">
<option value="6082">Python (CPython 3.13.7)</option>
</select></div>
<input type="hidden" name="csrf_token" value="tok+en/="/>
</form></body></html>`

// fakeAtCoder は提出ページと POST の受け口を持つ httptest サーバ。POST の form と cookie を記録する。
func fakeAtCoder(t *testing.T, reject bool) (*httptest.Server, *http.Request) {
	t.Helper()
	var got http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/contests/abc460/submit":
			w.Write([]byte(submitPage))
		case r.Method == http.MethodPost && r.URL.Path == "/contests/abc460/submit":
			r.ParseForm()
			got = *r
			if reject {
				w.Write([]byte(`<html><div class="alert alert-danger"><button>×</button> ソースコードが短すぎます</div></html>`))
				return
			}
			http.Redirect(w, r, "/contests/abc460/submissions/me", http.StatusFound)
		case r.URL.Path == "/contests/abc460/submissions/me":
			w.Write([]byte(`<table><tr><td><a href="/contests/abc460/submissions/98765">詳細</a></td></tr>
<tr><td><a href="/contests/abc460/submissions/11111">詳細</a></td></tr></table>`))
		default:
			http.NotFound(w, r)
		}
	}))
	old := baseURL
	baseURL = srv.URL
	t.Cleanup(func() { baseURL = old; srv.Close() })
	return srv, &got
}

func TestFetchSubmitFormAndSubmit(t *testing.T) {
	_, got := fakeAtCoder(t, false)
	s := &Session{RevelSession: "secret"}
	f, err := s.FetchSubmitForm("abc460")
	if err != nil {
		t.Fatal(err)
	}
	if f.CSRF != "tok+en/=" {
		t.Fatalf("csrf = %q", f.CSRF)
	}
	if len(f.Languages) != 3 {
		t.Fatalf("languages = %+v, want 3 deduped", f.Languages)
	}
	lang, err := PickLanguage(f.Languages, "cpython")
	if err != nil || lang.ID != "6082" {
		t.Fatalf("PickLanguage = %+v, %v", lang, err)
	}
	sub, err := s.Submit("abc460", "abc460_a", lang, "print(1)\n", f.CSRF)
	if err != nil {
		t.Fatal(err)
	}
	if sub.ID != "98765" || !strings.HasSuffix(sub.URL, "/contests/abc460/submissions/98765") {
		t.Fatalf("submission = %+v", sub)
	}
	for k, want := range map[string]string{
		"data.TaskScreenName": "abc460_a", "data.LanguageId": "6082",
		"sourceCode": "print(1)\n", "csrf_token": "tok+en/=",
	} {
		if v := got.PostForm.Get(k); v != want {
			t.Errorf("POST %s = %q, want %q", k, v, want)
		}
	}
	if c, err := got.Cookie("REVEL_SESSION"); err != nil || c.Value != "secret" {
		t.Errorf("POST cookie = %v, %v", c, err)
	}
}

func TestSubmitRejected(t *testing.T) {
	fakeAtCoder(t, true)
	s := &Session{RevelSession: "secret"}
	_, err := s.Submit("abc460", "abc460_a", Language{ID: "6082"}, "x", "tok")
	if !errors.Is(err, ErrSubmitRejected) || !strings.Contains(err.Error(), "ソースコードが短すぎます") {
		t.Fatalf("err = %v", err)
	}
}

func TestSubmitExpiredSession(t *testing.T) {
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
	if _, err := s.FetchSubmitForm("abc460"); !errors.Is(err, ErrLoginRequired) {
		t.Fatalf("err = %v, want ErrLoginRequired", err)
	}
}

func TestPickLanguage(t *testing.T) {
	langs := []Language{{"1", "Python (CPython 3.13.7)"}, {"2", "Python (PyPy 3.11-v7.3.20)"}, {"3", "C++ 23 (gcc 12.2)"}}
	if l, err := PickLanguage(langs, "PyPy"); err != nil || l.ID != "2" {
		t.Fatalf("PyPy: %+v %v", l, err)
	}
	if _, err := PickLanguage(langs, "Python"); err == nil || !strings.Contains(err.Error(), "複数") {
		t.Fatalf("ambiguous: %v", err)
	}
	if _, err := PickLanguage(langs, "Rust"); err == nil {
		t.Fatal("missing language should error")
	}
	if l, err := PickLanguage(langs, "c++ 23 (gcc 12.2)"); err != nil || l.ID != "3" {
		t.Fatalf("exact: %+v %v", l, err)
	}
}

func TestFetchSubmitForm404(t *testing.T) {
	fakeAtCoder(t, false)
	s := &Session{RevelSession: "x"}
	if _, err := s.FetchSubmitForm("nope"); err == nil {
		t.Fatal("404 submit page should error")
	}
}

// 提出期間外などで csrf_token が無いページは提出フォームとして扱わない。
func TestParseSubmitFormNoCSRF(t *testing.T) {
	doc, _ := htmlquery.Parse(strings.NewReader(`<html><select name="data.LanguageId"><option value="1">X</option></select></html>`))
	if _, err := parseSubmitForm(doc); err == nil || !strings.Contains(err.Error(), "csrf_token") {
		t.Fatalf("err = %v", err)
	}
}
