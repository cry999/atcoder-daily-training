package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// 判定ラベルは結果ごとに色が分かれる (AC 緑 / WA 赤 / その他 橙 / 判定中 黄)。
func TestJudgeStyle(t *testing.T) {
	cases := []struct {
		label string
		done  bool
		want  lipgloss.Style
	}{
		{"AC", true, judgeACStyle},
		{"WA", true, judgeWAStyle},
		{"TLE", true, judgeOtherStyle},
		{"RE", true, judgeOtherStyle},
		{"CE", true, judgeOtherStyle},
		{"WJ", false, judgingStyle},
		{"5/12", false, judgingStyle},
	}
	for _, c := range cases {
		got := judgeStyle(c.label, c.done)
		if got.GetBackground() != c.want.GetBackground() || got.GetForeground() != c.want.GetForeground() {
			t.Errorf("%s(done=%v): style mismatch", c.label, c.done)
		}
	}
	if judgeACStyle.GetBackground() == judgeWAStyle.GetBackground() || judgeWAStyle.GetBackground() == judgeOtherStyle.GetBackground() {
		t.Fatal("AC / WA / other must be distinguishable")
	}
}

// 追跡行はラベルだけをバッジにし、文字としては元の行と同じ内容を保つ。
func TestRenderStatusLine(t *testing.T) {
	l := chatLine{kind: kindStatus, text: "#98765 AC  23 ms  3888 KiB  300 点", judge: "AC", judgeDone: true}
	out := renderMsgBlock(l, 80)
	if got := ansi.Strip(out); got != "#98765  AC   23 ms  3888 KiB  300 点" {
		t.Fatalf("plain = %q", got) // バッジの左右に 1 桁ずつ余白
	}
	if !strings.Contains(out, judgeACStyle.Render("AC")) {
		t.Fatalf("AC badge missing: %q", out)
	}

	// 幅に収まらない・ラベル無しは info と同じ描き方に落とす (内容は失わない)。
	if got := ansi.Strip(renderMsgBlock(l, 10)); !strings.Contains(strings.ReplaceAll(got, "\n", ""), "#98765 AC") {
		t.Fatalf("narrow fallback = %q", got)
	}
	plain := chatLine{kind: kindStatus, text: "#1 判定待ち…"}
	if got := ansi.Strip(renderMsgBlock(plain, 80)); got != "#1 判定待ち…" {
		t.Fatalf("no-judge fallback = %q", got)
	}
}
