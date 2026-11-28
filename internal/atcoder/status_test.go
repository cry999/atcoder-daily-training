package atcoder

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// statusServer は状態 JSON を呼ばれるたびに jsons から順に返し、提出一覧を配る。提出詳細ページは
// 実 AtCoder と同じく 403 を返し、Status がそこを踏んだらテストを失敗させる。
func statusServer(t *testing.T, jsons []string, list string) *int {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/contests/abc460/submissions/me/status/json":
			if r.URL.Query().Get("sids[]") != "98765" {
				t.Errorf("sids[] = %q", r.URL.Query().Get("sids[]"))
			}
			i := calls
			if i >= len(jsons) {
				i = len(jsons) - 1
			}
			calls++
			w.Write([]byte(jsons[i]))
		case "/contests/abc460/submissions/98765":
			// 実 AtCoder は提出詳細ページを CloudFront で 403 にする (bot 判定)。Status はここを踏まないこと。
			t.Errorf("Status must not fetch the submission detail page")
			http.Error(w, "Forbidden", http.StatusForbidden)
		case "/contests/abc460/submissions/me":
			if r.URL.Query().Get("f.Task") != "abc460_c" {
				t.Errorf("f.Task = %q", r.URL.Query().Get("f.Task"))
			}
			w.Write([]byte(list))
		default:
			http.NotFound(w, r)
		}
	}))
	old := baseURL
	baseURL = srv.URL
	t.Cleanup(func() { baseURL = old; srv.Close() })
	return &calls
}

func TestStatusJudgingThenDone(t *testing.T) {
	statusServer(t, []string{
		`{"Result":{"98765":{"Html":"<td class='text-center'><span class='label label-default' title=\"Waiting for Judge\">WJ</span></td>","Score":"0"}},"Interval":800}`,
		`{"Result":{"98765":{"Html":"<td><span class='label label-default'>5/12</span></td>","Score":"0"}},"Interval":2200}`,
		// 確定後の実応答の形 (label の後ろに実行時間・メモリの td が並び、Interval は無い)。
		`{"Result":{"98765":{"Html":"<td class='text-center'><span class='label label-success' data-toggle='tooltip' data-placement='top' title=\"正解\">AC</span></td><td class='text-right'>23 ms</td><td class='text-right'>3888 KiB</td>","Score":"300"}}}`,
	}, "")
	s := &Session{RevelSession: "x"}

	st, err := s.Status("abc460", "98765")
	if err != nil || st.Done || st.Label != "WJ" || st.Interval != MinPollInterval {
		t.Fatalf("1st: %+v %v (interval must be clamped to the minimum)", st, err)
	}
	st, err = s.Status("abc460", "98765")
	if err != nil || st.Done || st.Label != "5/12" || st.Interval != 2200*time.Millisecond {
		t.Fatalf("2nd: %+v %v", st, err)
	}
	st, err = s.Status("abc460", "98765")
	if err != nil || !st.Done || st.Label != "AC" || st.Time != "23 ms" || st.Memory != "3888 KiB" || st.Score != "300" {
		t.Fatalf("3rd: %+v %v", st, err)
	}
}

// JSON に提出 ID が載らない (提出直後など) 場合は判定待ち扱い (詳細ページへは行かない)。
func TestStatusMissingInJSON(t *testing.T) {
	statusServer(t, []string{`{"Result":{},"Interval":0}`}, "")
	st, err := (&Session{RevelSession: "x"}).Status("abc460", "98765")
	if err != nil || st.Done || st.Label != "WJ" {
		t.Fatalf("%+v %v", st, err)
	}
}

func TestJudging(t *testing.T) {
	for l, want := range map[string]bool{"WJ": true, "WR": true, "Judging": true, "3/12": true, "3/12 TLE": true, "": true,
		"AC": false, "WA": false, "TLE": false, "CE": false, "MLE": false, "RE": false} {
		if got := judging(l); got != want {
			t.Errorf("judging(%q) = %v, want %v", l, got, want)
		}
	}
}

func TestLatestSubmissionID(t *testing.T) {
	statusServer(t, []string{`{}`}, `<table><tr><td><a href="/contests/abc460/submissions/98765">詳細</a></td></tr><tr><td><a href="/contests/abc460/submissions/1">詳細</a></td></tr></table>`)
	id, err := (&Session{RevelSession: "x"}).LatestSubmissionID("abc460", "abc460_c")
	if err != nil || id != "98765" {
		t.Fatalf("%q %v", id, err)
	}
}

func TestLatestSubmissionNone(t *testing.T) {
	statusServer(t, []string{`{}`}, `<select id="select-task" name="f.Task"></select><table></table>`)
	if _, err := (&Session{RevelSession: "x"}).LatestSubmissionID("abc460", "abc460_c"); !errors.Is(err, ErrNoSubmission) {
		t.Fatalf("err = %v", err)
	}
}

// 提出一覧らしくないページ (メンテナンス表示など) は「提出なし」ではなくエラーにする。
func TestLatestSubmissionNotListPage(t *testing.T) {
	statusServer(t, []string{`{}`}, `<html>メンテナンス中です</html>`)
	_, err := (&Session{RevelSession: "x"}).LatestSubmissionID("abc460", "abc460_c")
	if err == nil || errors.Is(err, ErrNoSubmission) {
		t.Fatalf("err = %v, want a non-ErrNoSubmission error", err)
	}
}

// CE など実行時間・メモリの td が無い確定結果も、label と得点だけで確定扱いにする。
func TestStatusDoneWithoutCells(t *testing.T) {
	statusServer(t, []string{`{"Result":{"98765":{"Html":"<td class='text-center' colspan='3'><span class='label label-warning'>CE</span></td>","Score":"0"}}}`}, "")
	st, err := (&Session{RevelSession: "x"}).Status("abc460", "98765")
	if err != nil || !st.Done || st.Label != "CE" || st.Time != "" || st.Memory != "" || st.Score != "0" {
		t.Fatalf("%+v %v", st, err)
	}
}
