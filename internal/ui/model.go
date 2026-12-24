package ui

import (
	"fmt"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/blazze-dev/termglow/internal/parser"
)

type phase struct {
	name string
	lines int
}

// The stream can advance faster than the display. Only render at frame rate.
type Model struct {
	sync.Mutex
	theme Theme
	command string
	start time.Time
	width, height, frame int
	lines, errors, warnings, percent int
	recent []parser.Line
	phases []phase
	done <-chan struct{}
}

func New(theme Theme, command string, done <-chan struct{}) *Model {
	return &Model{
		theme: theme, command: parser.Clean(command), done: done,
		start: time.Now(), width: 76, height: 24, percent: -1,
	}
}

func (m *Model) Add(text string) {
	l := parser.Parse(text)
	m.Lock()
	defer m.Unlock()
	m.lines++
	if l.Error {
		m.errors++
	}
	if l.Warning {
		m.warnings++
	}
	if l.Step {
		if len(m.phases) == 6 {
			m.phases = m.phases[1:]
		}
		m.phases = append(m.phases, phase{name: l.Text})
		m.percent = -1
	}
	if len(m.phases) > 0 {
		m.phases[len(m.phases)-1].lines++
	}
	if l.Percent >= 0 {
		m.percent = l.Percent
	}
	if len(m.recent) == 10 {
		m.recent = m.recent[1:]
	}
	m.recent = append(m.recent, l)
}

type tick struct{}

func (m *Model) Init() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(time.Time) tea.Msg { return tick{} })
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = min(88, max(16, v.Width-1)), v.Height
	case tick:
		select {
		case <-m.done:
			return m, tea.Quit
		default:
			m.frame++
			return m, m.Init()
		}
	}
	return m, nil
}

func (m *Model) counters(d time.Duration) string {
	return fmt.Sprintf("%s  ·  lines %d  ·  errors %d  ·  warnings %d",
		d.Round(time.Millisecond), m.lines, m.errors, m.warnings)
}

func (m *Model) panel(rows []string) string {
	return m.theme.Frame.Width(m.width-2).Render(strings.Join(rows, "\n"))
}

func (m *Model) View() string {
	m.Lock()
	defer m.Unlock()
	t := m.theme
	w := m.width - 4
	spin := t.Spinner[m.frame%len(t.Spinner)]
	title := t.Accent.Render(spin+" termglow") + "  " + m.command
	rows := []string{ansi.Truncate(title, w, "…")}
	if m.percent >= 0 {
		n := w - 6
		k := n * m.percent / 100
		rows = append(rows, t.Accent.Render(strings.Repeat("━", k))+
			t.Quiet.Render(strings.Repeat("─", n-k))+fmt.Sprintf("  %3d%%", m.percent))
	}
	rows = append(rows, m.counters(time.Since(m.start).Truncate(100*time.Millisecond)),
		t.Quiet.Render("─ recent output "+strings.Repeat("─", max(0, w-16))))
	show := min(len(m.recent), max(0, m.height-len(rows)-4))
	for _, l := range m.recent[len(m.recent)-show:] {
		style := t.Quiet
		switch {
		case l.Error:
			style = t.Bad
		case l.Warning:
			style = t.Warn
		case l.Pass:
			style = t.Good
		}
		rows = append(rows, style.Render(ansi.Truncate(l.Text, w, "…")))
	}
	return m.panel(rows)
}

// Summary is called after both the renderer and the stream have stopped.
func (m *Model) Summary(code int, duration time.Duration) string {
	status := m.theme.Good.Render("✓ complete")
	if code != 0 {
		status = m.theme.Bad.Render("✗ failed")
	}
	rows := []string{fmt.Sprintf("%s  ·  exit %d  ·  %s", status, code, m.command), m.counters(duration)}
	if len(m.phases) > 1 {
		rows = append(rows, m.theme.Quiet.Render("Output lines by step"))
		peak := 1
		for _, p := range m.phases {
			peak = max(peak, p.lines)
		}
		for _, p := range m.phases {
			bar := strings.Repeat("#", max(1, p.lines*14/peak))
			rows = append(rows, fmt.Sprintf("%-14s %4d  %s", bar, p.lines,
				ansi.Truncate(p.name, max(4, m.width-25), "…")))
		}
	}
	return m.panel(rows)
}
