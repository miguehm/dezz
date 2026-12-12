// Package ui implementa el TUI interactivo de dezz con Bubble Tea.
package ui

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/miguehm/dezz/internal/clipboard"
	"github.com/miguehm/dezz/internal/deezer"
)

// Searcher es la parte del cliente de Deezer que usa el TUI.
type Searcher interface {
	Search(ctx context.Context, query string, limit int) ([]deezer.Track, error)
}

// Options configura el modelo.
type Options struct {
	Client Searcher
	Query  string
	Limit  int
	Copy   func(string) (string, error)
	Open   func(string) error
}

type mode int

const (
	modeInput mode = iota
	modeLoading
	modeResults
	modeError
)

type searchMsg struct {
	tracks []deezer.Track
	err    error
}

type copiedMsg struct {
	url string
	err error
}

type openedMsg struct {
	err error
}

type confirmQuitMsg struct{}

// Model es el estado del TUI.
type Model struct {
	client Searcher
	limit  int
	copyFn func(string) (string, error)
	openFn func(string) error

	input textinput.Model
	mode  mode

	query  string
	tracks []deezer.Track
	cursor int
	offset int
	err    error

	width, height int

	copiedURL string
	notice    string
	noticeErr bool
}

// New crea el modelo. Si Query viene vacío arranca en el campo de búsqueda.
func New(opts Options) *Model {
	if opts.Limit <= 0 {
		opts.Limit = 25
	}
	if opts.Copy == nil {
		opts.Copy = clipboard.Copy
	}
	if opts.Open == nil {
		opts.Open = openURL
	}

	m := &Model{
		client: opts.Client,
		limit:  opts.Limit,
		copyFn: opts.Copy,
		openFn: opts.Open,
	}

	m.input = textinput.New()
	m.input.Placeholder = "Artista, canción o álbum…"
	m.input.Prompt = "🔎 "
	m.input.CharLimit = 200

	if q := strings.TrimSpace(opts.Query); q == "" {
		m.mode = modeInput
		m.input.Focus()
	} else {
		m.query = q
		m.input.SetValue(q)
		m.mode = modeLoading
	}

	return m
}

// CopiedURL devuelve el link copiado, o "" si no se copió nada.
func (m *Model) CopiedURL() string { return m.copiedURL }

// Init arranca la búsqueda o el cursor del input.
func (m *Model) Init() tea.Cmd {
	if m.mode == modeLoading {
		return m.searchCmd()
	}
	return textinput.Blink
}

func (m *Model) searchCmd() tea.Cmd {
	client := m.client
	query := m.query
	limit := m.limit
	return func() tea.Msg {
		tracks, err := client.Search(context.Background(), query, limit)
		return searchMsg{tracks: tracks, err: err}
	}
}

func (m *Model) copyCmd(url string) tea.Cmd {
	fn := m.copyFn
	return func() tea.Msg {
		_, err := fn(url)
		return copiedMsg{url: url, err: err}
	}
}

func (m *Model) openCmd(url string) tea.Cmd {
	fn := m.openFn
	return func() tea.Msg {
		return openedMsg{err: fn(url)}
	}
}

// Update implementa tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.Width = max(10, m.width-8)
		m.clampScroll()
		return m, nil

	case searchMsg:
		if msg.err != nil {
			m.mode = modeError
			m.err = msg.err
			return m, nil
		}
		m.tracks = msg.tracks
		m.cursor = 0
		m.offset = 0
		m.err = nil
		m.notice = ""
		m.mode = modeResults
		m.clampScroll()
		return m, nil

	case copiedMsg:
		if msg.err != nil {
			m.notice = "No se pudo copiar: " + msg.err.Error()
			m.noticeErr = true
			return m, nil
		}
		m.copiedURL = msg.url
		m.notice = "✓ Link copiado al portapapeles"
		m.noticeErr = false
		return m, tea.Tick(900*time.Millisecond, func(time.Time) tea.Msg {
			return confirmQuitMsg{}
		})

	case confirmQuitMsg:
		return m, tea.Quit

	case openedMsg:
		if msg.err != nil {
			m.notice = "No se pudo abrir: " + msg.err.Error()
			m.noticeErr = true
		} else {
			m.notice = "Abriendo en el navegador…"
			m.noticeErr = false
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	if m.mode == modeInput {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch m.mode {
	case modeInput:
		switch key {
		case "enter":
			q := strings.TrimSpace(m.input.Value())
			if q == "" {
				return m, nil
			}
			m.query = q
			m.mode = modeLoading
			m.input.Blur()
			m.notice = ""
			return m, m.searchCmd()
		case "esc", "ctrl+c":
			return m, tea.Quit
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd

	case modeLoading:
		if key == "q" || key == "esc" || key == "ctrl+c" {
			return m, tea.Quit
		}
		return m, nil

	case modeError:
		switch key {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "r":
			m.mode = modeLoading
			return m, m.searchCmd()
		case "/":
			return m.beginInput()
		}
		return m, nil

	case modeResults:
		switch key {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			m.clampScroll()
		case "down", "j":
			if m.cursor < len(m.tracks)-1 {
				m.cursor++
			}
			m.clampScroll()
		case "pgup":
			m.cursor = max(0, m.cursor-m.visibleRows())
			m.clampScroll()
		case "pgdown":
			if n := len(m.tracks); n > 0 {
				m.cursor = min(n-1, m.cursor+m.visibleRows())
			}
			m.clampScroll()
		case "home":
			m.cursor = 0
			m.clampScroll()
		case "end":
			if n := len(m.tracks); n > 0 {
				m.cursor = n - 1
			}
			m.clampScroll()
		case "enter", "c":
			if len(m.tracks) > 0 {
				m.notice = ""
				return m, m.copyCmd(m.tracks[m.cursor].Link)
			}
		case "o":
			if len(m.tracks) > 0 {
				return m, m.openCmd(m.tracks[m.cursor].Link)
			}
		case "/":
			return m.beginInput()
		case "r":
			m.mode = modeLoading
			return m, m.searchCmd()
		}
		return m, nil
	}

	return m, nil
}

func (m *Model) beginInput() (tea.Model, tea.Cmd) {
	m.mode = modeInput
	m.input.SetValue(m.query)
	m.input.CursorEnd()
	m.input.Focus()
	m.notice = ""
	return m, textinput.Blink
}

func (m *Model) clampScroll() {
	vis := m.visibleRows()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+vis {
		m.offset = m.cursor - vis + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
	if maxOff := max(0, len(m.tracks)-vis); m.offset > maxOff {
		m.offset = maxOff
	}
}

func (m *Model) visibleRows() int {
	h := m.height
	if h <= 0 {
		h = 24
	}
	rows := (h - 6) / 3
	if rows < 1 {
		rows = 1
	}
	return rows
}

// View implementa tea.Model.
func (m *Model) View() string {
	w := m.width
	if w <= 0 {
		w = 80
	}

	var b strings.Builder
	b.WriteString(m.viewHeader(w))
	b.WriteString("\n\n")

	switch m.mode {
	case modeInput:
		b.WriteString(m.input.View())
		b.WriteString("\n\n")
		b.WriteString(styleDim.Render(" enter buscar · esc salir"))

	case modeLoading:
		b.WriteString(styleDim.Render("  Buscando en Deezer…"))

	case modeError:
		b.WriteString(styleErr.Render("  ⚠ " + truncate(m.err.Error(), w-4)))
		b.WriteString("\n\n")
		b.WriteString(styleDim.Render(" r reintentar · / nueva búsqueda · q salir"))

	case modeResults:
		if len(m.tracks) == 0 {
			b.WriteString(styleDim.Render("  Sin resultados."))
		} else {
			vis := m.visibleRows()
			end := min(len(m.tracks), m.offset+vis)
			rows := make([]string, 0, end-m.offset)
			for i := m.offset; i < end; i++ {
				rows = append(rows, m.itemView(i, w))
			}
			b.WriteString(strings.Join(rows, "\n\n"))
		}

		if m.notice != "" {
			b.WriteString("\n\n")
			style := styleOK
			if m.noticeErr {
				style = styleErr
			}
			b.WriteString(style.Render(" " + m.notice))
			if m.copiedURL != "" && !m.noticeErr {
				b.WriteString("\n")
				b.WriteString(styleDim.Render("   " + m.copiedURL))
			}
		}

		b.WriteString("\n\n")
		b.WriteString(styleDim.Render(" ↑/↓ mover · enter/c copiar link · o abrir · / buscar · q salir"))
	}

	return b.String()
}

func (m *Model) viewHeader(w int) string {
	left := " dezz"
	if m.query != "" {
		left += fmt.Sprintf(" · %q", m.query)
	}

	right := ""
	if m.mode == modeResults {
		right = fmt.Sprintf("%d resultado(s) ", len(m.tracks))
	}

	left = truncate(left, max(1, w-lipgloss.Width(right)))
	gap := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}

	line := styleAccent.Render(left) + strings.Repeat(" ", gap) + styleDim.Render(right)
	rule := styleDim.Render(strings.Repeat("─", max(1, w)))
	return line + "\n" + rule
}

func (m *Model) itemView(i, w int) string {
	t := m.tracks[i]
	selected := i == m.cursor

	marker := "  "
	if selected {
		marker = "▸ "
	}

	title := truncate(t.Title, max(1, w-8))
	if selected {
		title = styleSel.Render(title)
	} else {
		title = styleTitle.Render(title)
	}

	meta := fmt.Sprintf("%s · %s · %s · rank %s",
		t.Artist.Name, t.Album.Title, formatDuration(t.Duration), groupThousands(t.Rank))
	meta = styleDim.Render(truncate(meta, max(1, w-6)))

	return marker + "🎵 " + title + "\n" + "    " + meta
}

var (
	styleAccent = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	styleSel    = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	styleTitle  = lipgloss.NewStyle().Bold(true)
	styleDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	styleErr    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	styleOK     = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
)

func formatDuration(seconds int) string {
	if seconds <= 0 {
		return "–"
	}
	return fmt.Sprintf("%dm %02ds", seconds/60, seconds%60)
}

func groupThousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}

	var out []byte
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}

	if neg {
		return "-" + string(out)
	}
	return string(out)
}

func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}

	runes := []rune(s)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		if lipgloss.Width(string(runes)+"…") <= w {
			return string(runes) + "…"
		}
	}
	return "…"
}

// openURL abre el link con el primer abridor disponible, sin bloquear el TUI.
func openURL(url string) error {
	candidates := [][]string{
		{"termux-open", url},
		{"xdg-open", url},
		{"open", url},
	}

	for _, args := range candidates {
		if _, err := exec.LookPath(args[0]); err != nil {
			continue
		}
		cmd := exec.Command(args[0], args[1:]...)
		if err := cmd.Start(); err != nil {
			return err
		}
		return cmd.Process.Release()
	}

	return fmt.Errorf("no se encontró termux-open ni xdg-open")
}
