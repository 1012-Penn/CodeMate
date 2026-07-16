package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"

	"github.com/codemate/codemate/internal/config"
	"github.com/codemate/codemate/internal/conversation"
	"github.com/codemate/codemate/internal/llm"
	"github.com/codemate/codemate/internal/prompt"
)

// sessionState 表示 TUI 的当前状态
type sessionState int

const (
	stateSelecting sessionState = iota // 多 provider 选择
	stateIdle                          // 等待用户输入
	stateStreaming                     // 等待/接收模型流
)

// Model 是 Bubble Tea 的主模型
type Model struct {
	state     sessionState
	textarea  textarea.Model
	spinner   spinner.Model
	providers []config.ProviderConfig
	provider  llm.Provider
	conv      *conversation.Conversation
	events    <-chan llm.StreamEvent
	curReply  strings.Builder
	turnStart time.Time
	elapsed   time.Duration
	renderer  *glamour.TermRenderer
	width     int
	height    int
	version   string
	cwd       string
	err       error

	// streaming 时显示的当前累积文本
	streamingContent string
	selectedIndex    int // 多 provider 选择时的当前索引
}

// streamMsg 封装 llm.StreamEvent
type streamMsg llm.StreamEvent

// errMsg 封装错误
type errMsg struct{ err error }

// New 创建 TUI Model
func New(providers []config.ProviderConfig, version, cwd string) (*Model, error) {
	ta := textarea.New()
	ta.Placeholder = "Send a message..."
	ta.Prompt = "❯ "
	ta.ShowLineNumbers = false
	ta.CharLimit = 0
	ta.Focus()

	s := spinner.New()
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B949E"))
	s.Spinner = spinner.Dot

	r, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(80),
	)
	if err != nil {
		return nil, fmt.Errorf("创建 markdown 渲染器失败: %w", err)
	}

	m := &Model{
		state:     stateSelecting,
		textarea:  ta,
		spinner:   s,
		providers: providers,
		conv:      conversation.New(),
		renderer:  r,
		version:   version,
		cwd:       cwd,
	}

	// 单 provider 直进
	if len(providers) == 1 {
		p, err := llm.New(providers[0])
		if err != nil {
			return nil, fmt.Errorf("创建 provider 失败: %w", err)
		}
		m.provider = p
		m.state = stateIdle
	}

	return m, nil
}

// Init 初始化 Bubble Tea 程序
func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		tea.Println(prompt.RenderBanner(m.version, m.cwd)),
	)
}

// Update 处理消息
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.textarea.SetWidth(m.width)
		// 更新 glamour 宽度
		m.renderer, _ = glamour.NewTermRenderer(
			glamour.WithAutoStyle(),
			glamour.WithWordWrap(m.width-4),
		)
		return m, nil

	case tea.KeyMsg:
		return m.handleKeyMsg(msg)

	case streamMsg:
		return m.handleStreamMsg(msg)

	case errMsg:
		m.err = msg.err
		if m.state == stateStreaming {
			m.state = stateIdle
			// 通过 tea.Println 提交错误到 scrollback
			return m, tea.Println(renderError(msg.err.Error()))
		}
		return m, nil

	case spinner.TickMsg:
		if m.state == stateStreaming {
			m.elapsed = time.Since(m.turnStart)
			m.spinner, _ = m.spinner.Update(msg)
			return m, m.spinner.Tick
		}
		return m, nil
	}

	return m, tea.Batch(cmds...)
}

// View 渲染当前界面
func (m *Model) View() string {
	switch m.state {
	case stateSelecting:
		return m.renderSelectingView()
	case stateIdle, stateStreaming:
		return m.renderChatView()
	default:
		return ""
	}
}

// Run 启动 TUI 程序
func (m *Model) Run() error {
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}

// ========== 消息处理 ==========

func (m *Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 全局键：Ctrl+C 退出
	if msg.Type == tea.KeyCtrlC {
		return m, tea.Quit
	}

	switch m.state {
	case stateSelecting:
		return m.handleSelectingKey(msg)

	case stateIdle:
		return m.handleIdleKey(msg)

	case stateStreaming:
		// streaming 期间只响应 Ctrl+C
		return m, nil

	default:
		return m, nil
	}
}

func (m *Model) handleStreamMsg(msg streamMsg) (tea.Model, tea.Cmd) {
	evt := llm.StreamEvent(msg)

	switch {
	case evt.Err != nil:
		m.state = stateIdle
		return m, tea.Println(renderError(fmt.Sprintf("请求失败: %v", evt.Err)))

	case evt.Done:
		m.state = stateIdle
		reply := m.curReply.String()
		m.conv.AddAssistant(reply)

		// 用 glamour 渲染整段 markdown
		rendered, err := m.renderer.Render(reply)
		if err != nil {
			rendered = reply
		}

		// 耗时
		totalTime := time.Since(m.turnStart)
		timeStr := formatDuration(totalTime)

		// 提交到 scrollback
		m.streamingContent = ""
		m.curReply.Reset()
		return m, tea.Println(
			renderAssistantBlock(rendered),
			renderTimeInfo(timeStr),
		)

	default:
		// 文本增量
		m.curReply.WriteString(evt.Text)
		m.streamingContent = m.curReply.String()
		m.elapsed = time.Since(m.turnStart)
		return m, waitForEvent(m.events)
	}
}

func (m *Model) handleIdleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	// Enter 提交
	case msg.Type == tea.KeyEnter && !msg.Alt:
		return m.submitMessage()

	// /exit 退出
	case msg.Type == tea.KeyRunes && string(msg.Runes) == "/":
		// 交给 textarea 处理，在 submitMessage 中识别命令
		fallthrough

	default:
		var cmd tea.Cmd
		m.textarea, cmd = m.textarea.Update(msg)
		return m, cmd
	}
}

func (m *Model) submitMessage() (tea.Model, tea.Cmd) {
	input := strings.TrimSpace(m.textarea.Value())
	if input == "" {
		return m, nil
	}

	// 识别命令
	if strings.HasPrefix(input, "/exit") {
		return m, tea.Quit
	}

	// 添加用户消息
	m.conv.AddUser(input)

	// 提交用户输入到 scrollback
	userBlock := renderUserBlock(input)

	// 启动流
	ctx := context.Background()
	msgs := m.conv.GetMessages()
	m.events = m.provider.Stream(ctx, msgs)
	m.turnStart = time.Now()
	m.elapsed = 0
	m.curReply.Reset()
	m.streamingContent = ""
	m.textarea.Reset()
	m.state = stateStreaming

	return m, tea.Batch(
		tea.Println(userBlock),
		waitForEvent(m.events),
		m.spinner.Tick,
	)
}

// waitForEvent 从 eventCh 读取一个事件并返回 streamMsg
func waitForEvent(eventCh <-chan llm.StreamEvent) tea.Cmd {
	return func() tea.Msg {
		evt, ok := <-eventCh
		if !ok {
			return streamMsg{Text: "", Done: true}
		}
		return streamMsg(evt)
	}
}

// ========== 格式化工具 ==========

func formatDuration(d time.Duration) string {
	secs := int(d.Seconds())
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	mins := secs / 60
	secs = secs % 60
	return fmt.Sprintf("%dm%ds", mins, secs)
}
