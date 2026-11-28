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
)

// SubmissionStatus は提出 1 件のジャッジ状態 (要件 083)。
type SubmissionStatus struct {
	Label    string        // "WJ" / "5/12" / "AC" など
	Done     bool          // 確定したか
	Score    string        // 得点 (取れれば)
	Time     string        // 実行時間 (確定後、例 "23 ms")
	Memory   string        // メモリ (確定後、例 "3888 KiB")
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

// Status は提出 id の状態を 1 回取得する。状態 JSON (提出一覧ページの自動更新と同じ) だけを見る:
// 判定中は label、確定後は label に続く td から実行時間・メモリ、Score から得点を取る。
// 提出詳細ページ (/submissions/<id>) は AtCoder が CloudFront で bot 判定し 403 を返すので使わない。
func (s *Session) Status(contest, id string) (*SubmissionStatus, error) {
	q := url.Values{"reload": {"true"}, "sids[]": {id}}
	u := baseURL + "/contests/" + url.PathEscape(contest) + "/submissions/me/status/json?" + q.Encode()
	resp, body, err := s.get(u)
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
	r, ok := sj.Result[id]
	if !ok {
		// 提出直後でまだ一覧に載っていない等。判定待ちとして扱い、呼び出し側のポーリング
		// (10 分で打ち切り) に任せる。取得失敗扱いにすると数秒で追跡を諦めてしまう。
		return &SubmissionStatus{Label: "WJ", Interval: interval}, nil
	}
	label := ""
	if m := labelRe.FindStringSubmatch(r.HTML); m != nil {
		label = strings.TrimSpace(m[1])
	}
	st := &SubmissionStatus{Label: label, Score: r.Score, Interval: interval, Done: !judging(label)}
	if !st.Done {
		if st.Label == "" {
			st.Label = "WJ"
		}
		return st, nil
	}
	// 確定後は label の td に続いて「実行時間」「メモリ」の td が並ぶ (CE などでは無いこともある)。
	var cells []string
	for _, m := range textCellRe.FindAllStringSubmatch(r.HTML, -1) {
		if v := strings.TrimSpace(m[1]); v != "" {
			cells = append(cells, v)
		}
	}
	if len(cells) > 0 {
		st.Time = cells[0]
	}
	if len(cells) > 1 {
		st.Memory = cells[1]
	}
	return st, nil
}

// textCellRe は中身がテキストだけの td (状態 JSON の実行時間・メモリ)。
var textCellRe = regexp.MustCompile(`<td[^>]*>([^<]*)</td>`)

// LatestSubmissionID は task screen name への自分の最新の提出 ID を返す。無ければ ErrNoSubmission。
func (s *Session) LatestSubmissionID(contest, taskScreenName string) (string, error) {
	q := url.Values{"f.Task": {taskScreenName}}
	u := baseURL + "/contests/" + url.PathEscape(contest) + "/submissions/me?" + q.Encode()
	resp, body, err := s.get(u)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("提出一覧を取得できませんでした (HTTP %d)", resp.StatusCode)
	}
	re := regexp.MustCompile(`/contests/` + regexp.QuoteMeta(contest) + `/submissions/(\d+)`)
	m := re.FindSubmatch(body)
	if m == nil {
		// 「提出なし」は提出一覧ページ (問題の絞り込み select がある) と確認できたときだけ。
		// メンテナンス表示など別のページを「提出なし」と取ると、:submit の基準が空になり
		// 既存の提出を新しい提出と誤検知する。
		if !strings.Contains(string(body), `name="f.Task"`) {
			return "", errors.New("提出一覧ページを読めませんでした")
		}
		return "", ErrNoSubmission
	}
	return string(m[1]), nil
}

// SubmissionURL は提出詳細ページの URL。
func SubmissionURL(contest, id string) string {
	return baseURL + "/contests/" + contest + "/submissions/" + id
}
