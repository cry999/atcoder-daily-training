package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// 提出の判定ラベルの色 (要件 083)。確定結果は背景色付きのバッジ、判定中は黄色の文字にする。
// AtCoder の表示に合わせ、AC は緑・WA は赤・それ以外の確定結果 (TLE / MLE / RE / CE …) は橙。
var (
	judgeBadgeBase  = lipgloss.NewStyle().Foreground(lipgloss.Color(mochaBase)).Bold(true).Padding(0, 1)
	judgeACStyle    = judgeBadgeBase.Background(lipgloss.Color(mochaGreen))
	judgeWAStyle    = judgeBadgeBase.Background(lipgloss.Color(mochaRed))
	judgeOtherStyle = judgeBadgeBase.Background(lipgloss.Color(mochaPeach))
	judgingStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color(mochaYellow)).Bold(true)
	judgeTextStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color(mochaText))
)

// judgeStyle は判定ラベルの描画スタイルを返す。
func judgeStyle(label string, done bool) lipgloss.Style {
	switch {
	case !done:
		return judgingStyle
	case label == "AC":
		return judgeACStyle
	case label == "WA":
		return judgeWAStyle
	default:
		return judgeOtherStyle
	}
}

// renderStatusLine は判定追跡行 ("#98765 AC  23 ms  3888 KiB  300 点") を、判定ラベルだけ
// 色付けして描く。ラベルが本文に見つからない・幅に収まらないときは ok=false (呼び出し側が
// info と同じ折り返し描画に落とす)。
func renderStatusLine(msg chatLine, width int) (string, bool) {
	if msg.judge == "" {
		return "", false
	}
	i := strings.Index(msg.text, " "+msg.judge)
	if i < 0 {
		return "", false
	}
	head := msg.text[:i+1]
	tail := msg.text[i+1+len(msg.judge):]
	badge := judgeStyle(msg.judge, msg.judgeDone).Render(msg.judge)
	if lipgloss.Width(head)+lipgloss.Width(badge)+lipgloss.Width(tail) > width {
		return "", false
	}
	rest := judgeTextStyle
	if !msg.judgeDone {
		rest = infoStyle
	}
	return rest.Render(head) + badge + rest.Render(tail), true
}
