package atcoder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

// baseURL は提出系リクエストのオリジン。テストが httptest サーバへ差し替える。
var baseURL = "https://atcoder.jp"

// Language は提出フォームの言語 1 件 (data.LanguageId の option)。
type Language struct {
	ID   string // option の value (数値 ID)
	Name string // 表示名 (例 "Python (CPython 3.13.7)")
}

// SubmitForm は提出ページから取った csrf_token と言語一覧。
type SubmitForm struct {
	CSRF      string // 秘匿。表示・ログに出さない
	Languages []Language
}

// Submission は受理された提出。ID は取れなかったとき空。
type Submission struct {
	ID  string
	URL string
}

// ErrSubmitRejected は提出がフォームに差し戻された (エラー表示付きで提出ページに戻った) ことを表す。
var ErrSubmitRejected = errors.New("提出が受け付けられませんでした")

// httpClient は提出系で使う cookie jar 付きクライアントを返す (Session ごとに 1 つ)。GET と POST で
// 同じ jar を使い、応答で更新された cookie を引き継ぐ。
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

func (s *Session) do(method, rawURL string, body io.Reader, contentType string) (*http.Response, []byte, error) {
	c, err := s.httpClient()
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", "ja,en-US;q=0.9,en;q=0.8")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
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
		return nil, nil, fmt.Errorf("%w: Cloudflare のチャレンジに当たりました。ブラウザから提出してください", ErrChallenge)
	}
	if err := CheckLoginRedirect(resp); err != nil {
		return nil, nil, err
	}
	return resp, b, nil
}

// FetchSubmitForm は提出ページ (/contests/<contest>/submit) を取得し、csrf_token と言語一覧を返す。
func (s *Session) FetchSubmitForm(contest string) (*SubmitForm, error) {
	u := baseURL + "/contests/" + url.PathEscape(contest) + "/submit"
	resp, body, err := s.do(http.MethodGet, u, nil, "")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("提出ページを取得できませんでした (HTTP %d)", resp.StatusCode)
	}
	doc, err := htmlquery.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	return parseSubmitForm(doc)
}

// parseSubmitForm は提出ページの DOM から csrf_token と言語一覧を取る。言語 select は
// task ごとに同じものが並ぶことがあるので ID で重複を除く。
func parseSubmitForm(doc *html.Node) (*SubmitForm, error) {
	f := &SubmitForm{}
	if in := htmlquery.FindOne(doc, `//input[@name="csrf_token"]`); in != nil {
		f.CSRF = htmlquery.SelectAttr(in, "value")
	}
	if f.CSRF == "" {
		return nil, errors.New("提出ページに csrf_token が見つかりません (提出できないコンテスト・期間の可能性)")
	}
	seen := map[string]bool{}
	for _, o := range htmlquery.Find(doc, `//select[@name="data.LanguageId"]/option`) {
		id := strings.TrimSpace(htmlquery.SelectAttr(o, "value"))
		name := strings.TrimSpace(htmlquery.InnerText(o))
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		f.Languages = append(f.Languages, Language{ID: id, Name: name})
	}
	if len(f.Languages) == 0 {
		return nil, errors.New("提出ページに言語の一覧が見つかりません")
	}
	return f, nil
}

// PickLanguage は want (大文字小文字を無視した部分一致) に合う言語を 1 つ選ぶ。完全一致を
// 優先し、部分一致が複数なら曖昧としてエラー (候補を列挙) にする。
func PickLanguage(langs []Language, want string) (Language, error) {
	w := strings.ToLower(strings.TrimSpace(want))
	if w == "" {
		return Language{}, errors.New("提出言語が指定されていません")
	}
	var hits []Language
	for _, l := range langs {
		n := strings.ToLower(l.Name)
		if n == w {
			return l, nil
		}
		if strings.Contains(n, w) {
			hits = append(hits, l)
		}
	}
	switch len(hits) {
	case 1:
		return hits[0], nil
	case 0:
		return Language{}, fmt.Errorf("提出言語 %q が見つかりません (`atcoder config set submit_language <名前の一部>` で指定)", want)
	}
	names := make([]string, len(hits))
	for i, h := range hits {
		names[i] = h.Name
	}
	return Language{}, fmt.Errorf("提出言語 %q が複数に当たります: %s (`atcoder config set submit_language` で絞ってください)", want, strings.Join(names, " / "))
}

// Submit は解答を提出する。1 回の呼び出しで POST は 1 回だけ (リトライしない)。成功すると
// AtCoder は /contests/<contest>/submissions/me へリダイレクトするので、その一覧の先頭の
// 提出 ID を返す。提出ページに戻った場合はページのエラー文言付きで ErrSubmitRejected。
func (s *Session) Submit(contest, taskScreenName string, lang Language, source, csrf string) (*Submission, error) {
	form := url.Values{
		"data.TaskScreenName": {taskScreenName},
		"data.LanguageId":     {lang.ID},
		"sourceCode":          {source},
		"csrf_token":          {csrf},
	}
	u := baseURL + "/contests/" + url.PathEscape(contest) + "/submit"
	resp, body, err := s.do(http.MethodPost, u, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return nil, err
	}
	final := ""
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.Path
	}
	if resp.StatusCode != http.StatusOK || !strings.HasSuffix(final, "/submissions/me") {
		msg := ""
		if doc, perr := htmlquery.Parse(strings.NewReader(string(body))); perr == nil {
			if a := htmlquery.FindOne(doc, `//div[contains(@class,"alert-danger")]`); a != nil {
				msg = strings.Join(strings.Fields(htmlquery.InnerText(a)), " ")
				msg = strings.TrimSpace(strings.TrimPrefix(msg, "×"))
			}
		}
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d / %s", resp.StatusCode, final)
		}
		return nil, fmt.Errorf("%w: %s", ErrSubmitRejected, msg)
	}
	sub := &Submission{URL: baseURL + "/contests/" + contest + "/submissions/me"}
	re := regexp.MustCompile(`/contests/` + regexp.QuoteMeta(contest) + `/submissions/(\d+)`)
	if m := re.FindSubmatch(body); m != nil {
		sub.ID = string(m[1])
		sub.URL = baseURL + "/contests/" + contest + "/submissions/" + sub.ID
	}
	return sub, nil
}
