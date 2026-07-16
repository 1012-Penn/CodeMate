package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/codemate/codemate/internal/llm"
)

var (
	selectTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#58A6FF")).
				MarginBottom(1)

	selectItemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	selectSelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#3FB950")).
				Bold(true).
				PaddingLeft(1).
				SetString("▸ ")

	selectUnselectedStyle = lipgloss.NewStyle().
				PaddingLeft(3)
)

func (m *Model) handleSelectingKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 使用简单的上下键选择，不用 bubbles/list
	switch msg.Type {
	case tea.KeyUp, tea.KeyShiftTab:
		if m.selectedIndex > 0 {
			m.selectedIndex--
		}
	case tea.KeyDown, tea.KeyTab:
		if m.selectedIndex < len(m.providers)-1 {
			m.selectedIndex++
		}
	case tea.KeyEnter:
		// 选定 provider
		cfg := m.providers[m.selectedIndex]
		p, err := llm.New(cfg)
		if err != nil {
			return m, func() tea.Msg {
				return errMsg{err: fmt.Errorf("创建 provider 失败: %w", err)}
			}
		}
		m.provider = p
		m.state = stateIdle
		return m, tea.Println(
			renderBannerLine(fmt.Sprintf("已选择: %s (%s)", cfg.Name, cfg.Model)),
		)
	}

	return m, nil
}

func (m *Model) renderSelectingView() string {
	var b strings.Builder
	b.WriteString(selectTitleStyle.Render("选择 LLM 供应商"))
	b.WriteString("\n\n")

	for i, p := range m.providers {
		line := fmt.Sprintf("%s  %s  (%s)", p.Name, p.Model, p.Protocol)
		if i == m.selectedIndex {
			b.WriteString(selectSelectedStyle.String() + selectItemStyle.Render(line) + "\n")
		} else {
			b.WriteString(selectUnselectedStyle.Render("  " + line) + "\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#484F58")).
		Render("↑/↓ 选择 · Enter 确认"),
	)

	return b.String()
}
