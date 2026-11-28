package atcoder

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const detailAC = `<html><table class="table">
<tr><th>提出日時</th><td>2026-11-28</td></tr>
<tr><th>結果</th><td id="judge-status" class="text-center"><span class='label label-success' title="正解">AC</span></td></tr>
<tr><th>得点</th><td class="text-center">300</td></tr>
<tr><th>実行時間</th><td class="text-center">23 ms</td></tr>
<tr><th>メモリ</th><td class="text-center">3888 KB</td></tr>
</table></html>`

// statusServer は状態 JSON を呼ばれるたびに jsons から順に返し、詳細ページと提出一覧を配る。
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
			w.Write([]byte(detailAC))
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
		`{"Result":{"98765":{"Html":"<td><span class='label label-success'>AC</span></td><td>23 ms</td>","Score":"300"}},"Interval":2200}`,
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
	if err != nil || !st.Done || st.Label != "AC" || st.Time != "23 ms" || st.Memory != "3888 KB" || st.Score != "300" {
		t.Fatalf("3rd: %+v %v", st, err)
	}
}

// JSON に提出 ID が載らない場合も詳細ページで確定結果を取る。
func TestStatusMissingInJSON(t *testing.T) {
	statusServer(t, []string{`{"Result":{},"Interval":0}`}, "")
	st, err := (&Session{RevelSession: "x"}).Status("abc460", "98765")
	if err != nil || !st.Done || st.Label != "AC" {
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
	statusServer(t, []string{`{}`}, `<table></table>`)
	if _, err := (&Session{RevelSession: "x"}).LatestSubmissionID("abc460", "abc460_c"); !errors.Is(err, ErrNoSubmission) {
		t.Fatalf("err = %v", err)
	}
}
