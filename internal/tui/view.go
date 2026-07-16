package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// 调色板
const (
	colorUser      = "#58A6FF"
	colorAssistant = "#E6EDF3"
	colorThinking  = "#8B949E"
	colorError     = "#F85149"
	colorAccent    = "#3FB950"
	colorSubtle    = "#484F58"
	colorBorder    = "#30363D"
	colorStatusBg  = "#161B22"
)

var (
	userBlockStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorUser)).
			Bold(true).
			SetString("● ")

	assistantStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorAssistant))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorError)).
			SetString("● ")

	timeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorThinking)).
			Italic(true)

	thinkingIndicatorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(colorThinking)).
				SetString("● ")

	statusNameStyle = lipgloss.NewStyle().
			Background(lipgloss.Color(colorStatusBg)).
			Foreground(lipgloss.Color(colorAccent)).
			Padding(0, 1)

	statusModelStyle = lipgloss.NewStyle().
			Background(lipgloss.Color(colorStatusBg)).
			Foreground(lipgloss.Color(colorSubtle)).
			Padding(0, 1)

	timerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorThinking)).
			Italic(true)
)

// ========== 已完成的块（通过 tea.Println 提交到 scrollback） ==========

// renderUserBlock 渲染用户输入块
func renderUserBlock(text string) string {
	return userBlockStyle.String() + text
}

// renderAssistantBlock 渲染助手回复块（markdown 定型后）
func renderAssistantBlock(markdownRendered string) string {
	return assistantStyle.Render(markdownRendered)
}

// renderError 渲染错误块
func renderError(msg string) string {
	return errorStyle.String() + errorStyle.Foreground(lipgloss.Color(colorError)).Render(msg)
}

// renderTimeInfo 渲染耗时信息
func renderTimeInfo(duration string) string {
	return "\n" + timeStyle.Render("完成 ("+duration+")") + "\n"
}

// renderBannerLine 渲染一行提示信息（用于选择确认等）
func renderBannerLine(text string) string {
	return fmt.Sprintf("\033[2m%s\033[0m", text)
}

// ========== 动态区渲染（View 重绘） ==========

func (m *Model) renderChatView() string {
	if m.width == 0 {
		m.width = 80
	}

	var b strings.Builder

	// 正在流式的回复（仅 streaming 态）
	if m.state == stateStreaming {
		// 首行指示
		b.WriteString(thinkingIndicatorStyle.String())
		b.WriteString(timerStyle.Render(fmt.Sprintf("Imagining… (%d%%)", 0)) + "\n")

		// 已收到的内容
		if m.streamingContent != "" {
			b.WriteString(assistantStyle.Render(m.streamingContent))
			b.WriteString("\n")
		}

		// 计时
		secs := int(time.Since(m.turnStart).Seconds())
		b.WriteString(timerStyle.Render(fmt.Sprintf("Imagining… (%ds)", secs)) + "\n")
	}

	// 输入框
	b.WriteString(m.textarea.View())
	b.WriteString("\n")

	// 状态栏
	b.WriteString(m.renderStatusBar())

	return b.String()
}

func (m *Model) renderStatusBar() string {
	if m.provider == nil {
		return ""
	}

	name := m.provider.Name()
	model := m.provider.Model()
	left := statusNameStyle.Render(" " + name + " ")
	right := statusModelStyle.Render(" " + model + " ")

	spaces := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if spaces < 1 {
		spaces = 1
	}

	filler := lipgloss.NewStyle().
		Background(lipgloss.Color(colorStatusBg)).
		Render(strings.Repeat(" ", spaces))

	return lipgloss.JoinHorizontal(lipgloss.Top, left, filler, right)
}
