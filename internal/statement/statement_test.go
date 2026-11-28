package statement

import (
	"os"
	"strings"
	"testing"

	"github.com/antchfx/htmlquery"
)

func TestToMarkdown(t *testing.T) {
	f, err := os.Open("testdata/abc460_c.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := htmlquery.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	got := ToMarkdown(doc, "https://atcoder.jp/contests/abc460/tasks/abc460_c")
	want := "# C - Range Sum\n\n" +
		"実行時間制限: 2 sec / メモリ制限: 1024 MiB  \nhttps://atcoder.jp/contests/abc460/tasks/abc460_c\n\n" +
		"配点 : $300$ 点\n\n" +
		"## 問題文\n\n" +
		"長さ $N$ の整数列 $A=(A_1,A_2,…,A_N)$ が与えられます。  \n$Q$ 個のクエリに答えてください。**答えは非常に大きくなる**ことがあります。\n\n" +
		"- タイプ `1`: $Σ_{i=l}^{r} A_i$ を出力する。\n" +
		"- タイプ `2`:\n" +
		"  - 入れ子の項目\n\n" +
		"## 制約\n\n" +
		"- $1 ≤ N ≤ 2 × 10^5$\n" +
		"- $0 ≤ A_i < 998244353$\n" +
		"- $A_i ≠ A_j (i ≠ j)$\n" +
		"- 入力はすべて整数\n\n" +
		"## 入力\n\n" +
		"入力は以下の形式で標準入力から与えられる。\n\n" +
		"```\nN Q\nA_1 A_2 … A_N\n```\n\n" +
		"## 出力\n\n" +
		"答えを出力せよ。\n\n" +
		"| x | y |\n| --- | --- |\n| 1 | a\\|b |\n\n" +
		"## 入力例 1\n\n" +
		"```\n3 1\n1 2 3\n```\n"
	if got != want {
		t.Errorf("ToMarkdown mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
	if strings.Contains(got, "English text") {
		t.Error("lang-en should not be rendered when lang-ja exists")
	}
}

func TestToMarkdownFallbackEnglishAndEmpty(t *testing.T) {
	doc, _ := htmlquery.Parse(strings.NewReader(`<html><body><span class="lang-en"><h3>Problem Statement</h3><p>Hi <var>N</var>.</p></span></body></html>`))
	got := ToMarkdown(doc, "")
	if !strings.Contains(got, "## Problem Statement\n\nHi $N$.") {
		t.Errorf("english fallback: got %q", got)
	}
	doc, _ = htmlquery.Parse(strings.NewReader(`<html><body><p>nothing</p></body></html>`))
	if got := ToMarkdown(doc, ""); got != "" {
		t.Errorf("no statement: got %q, want empty", got)
	}
}

func TestTexToText(t *testing.T) {
	cases := map[string]string{
		`1 \le N \le 10^5`:  "1 ≤ N ≤ 10^5",
		`\mathrm{Yes}`:      "Yes",
		`\left( a \right)`:  "( a )",
		`\unknown x`:        `\unknown x`,
		`\{1,2\}`:           "{1,2}",
		`A \bmod 998244353`: "A mod 998244353",
	}
	for in, want := range cases {
		if got := texToText(in); got != want {
			t.Errorf("texToText(%q) = %q, want %q", in, got, want)
		}
	}
}
