package atcoder

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/antchfx/htmlquery"
)

// SubmissionStatus は提出 1 件のジャッジ状態 (要件 083)。
type SubmissionStatus struct {
	Label    string        // "WJ" / "5/12" / "AC" など
	Done     bool          // 確定したか
	Score    string        // 得点 (取れれば)
	Time     string        // 実行時間 (確定後、例 "23 ms")
	Memory   string        // メモリ (確定後、例 "3888 KB")
	Interval time.Duration // 次のポーリングまでの目安 (下限 MinPollInterval)
}

// MinPollInterval はポーリング間隔の下限 (rate limit 配慮)。
const MinPollInterval = 1500 * time.Millisecond

// ErrNoSubmission は対象の問題に自分の提出が無いことを表す。
var ErrNoSubmission = errors.New("この問題への提出はまだありません")

// statusJSON は /submissions/me/status/json の応答。
type statusJSON struct {
	Result map[string]struct {
		HTML  string `json:"Html"`
		Score string `json:"Score"`
	} `json:"Result"`
	Interval int `json:"Interval"`
}

var (
	labelRe    = regexp.MustCompile(`(?s)<span[^>]*>\s*([^<]*?)\s*</span>`)
	progressRe = regexp.MustCompile(`^\d+\s*/\s*\d+`)
)

// judging は label が判定中 (WJ / WR / Judging / "x/y ...") かを返す。
func judging(label string) bool {
	l := strings.TrimSpace(label)
	if l == "" || progressRe.MatchString(l) {
		return true
	}
	switch strings.ToUpper(l) {
	case "WJ", "WR", "JUDGING":
		return true
	}
	return false
}

// Status は提出 id の状態を 1 回取得する。判定中なら状態 JSON の label を、確定していれば
// 提出詳細ページから結果・実行時間・メモリ・得点を返す。
func (s *Session) Status(contest, id string) (*SubmissionStatus, error) {
	q := url.Values{"reload": {"true"}, "sids[]": {id}}
	u := baseURL + "/contests/" + url.PathEscape(contest) + "/submissions/me/status/json?" + q.Encode()
	resp, body, err := s.do(http.MethodGet, u, nil, "")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("提出状態を取得できませんでした (HTTP %d)", resp.StatusCode)
	}
	var sj statusJSON
	if err := json.Unmarshal(body, &sj); err != nil {
		return nil, fmt.Errorf("提出状態の応答を解釈できません: %w", err)
	}
	interval := time.Duration(sj.Interval) * time.Millisecond
	if interval < MinPollInterval {
		interval = MinPollInterval
	}
	if r, ok := sj.Result[id]; ok {
		label := ""
		if m := labelRe.FindStringSubmatch(r.HTML); m != nil {
			label = strings.TrimSpace(m[1])
		}
		if judging(label) {
			if label == "" {
				label = "WJ"
			}
			return &SubmissionStatus{Label: label, Score: r.Score, Interval: interval}, nil
		}
	}
	// 確定 (または JSON に載らない) → 詳細ページで結果を確かめる。
	st, err := s.submissionDetail(contest, id)
	if err != nil {
		return nil, err
	}
	st.Interval = interval
	return st, nil
}

// submissionDetail は提出詳細ページの表から結果・実行時間・メモリ・得点を取る。
func (s *Session) submissionDetail(contest, id string) (*SubmissionStatus, error) {
	u := baseURL + "/contests/" + url.PathEscape(contest) + "/submissions/" + url.PathEscape(id)
	resp, body, err := s.do(http.MethodGet, u, nil, "")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("提出詳細を取得できませんでした (HTTP %d)", resp.StatusCode)
	}
	doc, err := htmlquery.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	st := &SubmissionStatus{}
	for _, th := range htmlquery.Find(doc, `//table//tr/th`) {
		td := htmlquery.FindOne(th, `following-sibling::td[1]`)
		if td == nil {
			continue
		}
		v := strings.Join(strings.Fields(htmlquery.InnerText(td)), " ")
		switch strings.TrimSpace(htmlquery.InnerText(th)) {
		case "結果", "Status":
			st.Label = v
		case "実行時間", "Exec Time":
			st.Time = v
		case "メモリ", "Memory":
			st.Memory = v
		case "得点", "Score":
			st.Score = v
		}
	}
	if st.Label == "" {
		return nil, errors.New("提出詳細から結果を読み取れませんでした")
	}
	st.Done = !judging(st.Label)
	return st, nil
}

// LatestSubmissionID は task screen name への自分の最新の提出 ID を返す。無ければ ErrNoSubmission。
func (s *Session) LatestSubmissionID(contest, taskScreenName string) (string, error) {
	q := url.Values{"f.Task": {taskScreenName}}
	u := baseURL + "/contests/" + url.PathEscape(contest) + "/submissions/me?" + q.Encode()
	resp, body, err := s.do(http.MethodGet, u, nil, "")
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("提出一覧を取得できませんでした (HTTP %d)", resp.StatusCode)
	}
	re := regexp.MustCompile(`/contests/` + regexp.QuoteMeta(contest) + `/submissions/(\d+)`)
	m := re.FindSubmatch(body)
	if m == nil {
		return "", ErrNoSubmission
	}
	return string(m[1]), nil
}

// SubmissionURL は提出詳細ページの URL。
func SubmissionURL(contest, id string) string {
	return baseURL + "/contests/" + contest + "/submissions/" + id
}
