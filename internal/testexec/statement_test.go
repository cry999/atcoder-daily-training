package testexec

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cry999/atcoder-daily-training/internal/cachepath"
)

// statementServer は問題ページを配る httptest サーバ。up が false なら 500 を返す (オフライン相当)。
func statementServer(t *testing.T, up *bool, hits *int) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir()) // 本物のログインセッションを読まない
	page, err := os.ReadFile("testdata/problem_abc457_a.html")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*hits++
		if !*up {
			http.Error(w, "down", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	}))
	old := baseURL
	baseURL = srv.URL
	t.Cleanup(func() { baseURL = old; srv.Close() })
}

// writeCached は旧形式 (版の記録なし) の statement.md を置く。
func writeCached(t *testing.T, contest, task, body string) string {
	t.Helper()
	dir := cachepath.Task(contest, task)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, StatementFileName)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// 旧形式のキャッシュは取り直して新しい表記にし、版を記録する。2 回目は取りに行かない。
func TestEnsureStatementUpgradesStaleCache(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	up, hits := true, 0
	statementServer(t, &up, &hits)
	p := writeCached(t, "abc999", "abc999_a", "$A_i$ を出力\n")
	if StatementFresh("abc999", "abc999_a") {
		t.Fatal("cache without a format record must be stale")
	}

	got, err := EnsureStatement(nil, "abc999", "abc999_a", false)
	if err != nil || got != p {
		t.Fatalf("EnsureStatement = %q, %v", got, err)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), "## 問題文") || hits != 1 || !StatementFresh("abc999", "abc999_a") {
		t.Fatalf("hits=%d body=%q", hits, b)
	}
	if _, err := EnsureStatement(nil, "abc999", "abc999_a", false); err != nil || hits != 1 {
		t.Fatalf("fresh cache must not refetch: hits=%d err=%v", hits, err)
	}
}

// 取り直せない (オフライン等) ときは古いキャッシュをそのまま使う。refresh 指定ならエラー。
func TestEnsureStatementStaleFallback(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	up, hits := false, 0
	statementServer(t, &up, &hits)
	p := writeCached(t, "abc999", "abc999_a", "$A_i$ を出力\n")

	got, err := EnsureStatement(nil, "abc999", "abc999_a", false)
	if err != nil || got != p {
		t.Fatalf("stale fallback: %q, %v", got, err)
	}
	if hits == 0 {
		t.Fatal("stale cache must trigger a refetch attempt")
	}
	if b, _ := os.ReadFile(p); string(b) != "$A_i$ を出力\n" {
		t.Fatalf("stale cache must be kept: %q", b)
	}
	if _, err := EnsureStatement(nil, "abc999", "abc999_a", true); err == nil {
		t.Fatal("refresh must report the fetch error")
	}
}
