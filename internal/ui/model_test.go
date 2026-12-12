package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/miguehm/dezz/internal/deezer"
)

type fakeSearcher struct {
	tracks []deezer.Track
	err    error
	query  string
	limit  int
}

func (f *fakeSearcher) Search(_ context.Context, query string, limit int) ([]deezer.Track, error) {
	f.query = query
	f.limit = limit
	return f.tracks, f.err
}

func sampleTracks() []deezer.Track {
	return []deezer.Track{
		{Title: "One More Time", Duration: 320, Rank: 912345, Link: "https://www.deezer.com/track/1", Artist: deezer.Artist{Name: "Daft Punk"}, Album: deezer.Album{Title: "Discovery"}},
		{Title: "Get Lucky", Duration: 369, Rank: 850000, Link: "https://www.deezer.com/track/2", Artist: deezer.Artist{Name: "Daft Punk"}, Album: deezer.Album{Title: "Random Access Memories"}},
	}
}

func loadResults(t *testing.T, m *Model) {
	t.Helper()
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("Init devolvió nil")
	}
	m.Update(cmd())
	if m.mode != modeResults {
		t.Fatalf("mode = %v, quiero modeResults (err=%v)", m.mode, m.err)
	}
}

func TestStartsInInputWithoutQuery(t *testing.T) {
	m := New(Options{Client: &fakeSearcher{}})
	if m.mode != modeInput {
		t.Fatalf("mode = %v, quiero modeInput", m.mode)
	}
}

func TestSearchWithQuery(t *testing.T) {
	fs := &fakeSearcher{tracks: sampleTracks()}
	m := New(Options{Client: fs, Query: "  daft punk  ", Limit: 7})

	loadResults(t, m)

	if fs.query != "daft punk" {
		t.Errorf("query enviada = %q", fs.query)
	}
	if fs.limit != 7 {
		t.Errorf("limit enviado = %d", fs.limit)
	}
	if len(m.tracks) != 2 || m.cursor != 0 {
		t.Errorf("tracks=%d cursor=%d", len(m.tracks), m.cursor)
	}
}

func TestInputSubmitSearches(t *testing.T) {
	fs := &fakeSearcher{tracks: sampleTracks()}
	m := New(Options{Client: fs})

	m.input.SetValue("daft punk")
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter no devolvió comando de búsqueda")
	}
	if m.mode != modeLoading {
		t.Fatalf("mode = %v, quiero modeLoading", m.mode)
	}
	m.Update(cmd())
	if m.mode != modeResults {
		t.Fatalf("mode = %v, quiero modeResults", m.mode)
	}
}

func TestEmptyInputDoesNothing(t *testing.T) {
	m := New(Options{Client: &fakeSearcher{}})
	m.input.SetValue("   ")
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Fatal("Enter con input vacío no debería buscar")
	}
	if m.mode != modeInput {
		t.Fatalf("mode = %v, quiero modeInput", m.mode)
	}
}

func TestNavigationClamps(t *testing.T) {
	m := New(Options{Client: &fakeSearcher{tracks: sampleTracks()}, Query: "x"})
	loadResults(t, m)

	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Errorf("cursor subió por encima de 0: %d", m.cursor)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Errorf("cursor = %d, quiero 1", m.cursor)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Errorf("cursor pasó del final: %d", m.cursor)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyHome})
	if m.cursor != 0 {
		t.Errorf("home: cursor = %d", m.cursor)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if m.cursor != 1 {
		t.Errorf("end: cursor = %d", m.cursor)
	}
}

func TestCopySelectedAndQuit(t *testing.T) {
	var copied string
	m := New(Options{
		Client: &fakeSearcher{tracks: sampleTracks()},
		Query:  "x",
		Copy: func(s string) (string, error) {
			copied = s
			return "fake", nil
		},
	})
	loadResults(t, m)

	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter no devolvió comando de copia")
	}

	_, tick := m.Update(cmd())
	if copied != "https://www.deezer.com/track/2" {
		t.Errorf("copiado = %q", copied)
	}
	if m.copiedURL != copied {
		t.Errorf("copiedURL = %q", m.copiedURL)
	}
	if tick == nil {
		t.Fatal("tras copiar debería programarse el cierre")
	}

	_, quit := m.Update(confirmQuitMsg{})
	if quit == nil {
		t.Fatal("confirmQuitMsg debería devolver tea.Quit")
	}
}

func TestCopyErrorKeepsOpen(t *testing.T) {
	m := New(Options{
		Client: &fakeSearcher{tracks: sampleTracks()},
		Query:  "x",
		Copy: func(string) (string, error) {
			return "", errors.New("sin portapapeles")
		},
	})
	loadResults(t, m)

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(cmd())

	if m.copiedURL != "" {
		t.Errorf("no debería haber URL copiada")
	}
	if !m.noticeErr || !strings.Contains(m.notice, "sin portapapeles") {
		t.Errorf("notice = %q (err=%v)", m.notice, m.noticeErr)
	}
	if m.mode != modeResults {
		t.Errorf("mode = %v, debería seguir en resultados", m.mode)
	}
}

func TestSearchErrorMessage(t *testing.T) {
	m := New(Options{Client: &fakeSearcher{err: errors.New("red caída")}, Query: "x"})
	cmd := m.Init()
	m.Update(cmd())
	if m.mode != modeError {
		t.Fatalf("mode = %v, quiero modeError", m.mode)
	}
	if !strings.Contains(m.View(), "red caída") {
		t.Errorf("View no muestra el error:\n%s", m.View())
	}
}

func TestSlashReopensInput(t *testing.T) {
	m := New(Options{Client: &fakeSearcher{tracks: sampleTracks()}, Query: "daft punk"})
	loadResults(t, m)

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if m.mode != modeInput {
		t.Fatalf("mode = %v, quiero modeInput", m.mode)
	}
	if m.input.Value() != "daft punk" {
		t.Errorf("input = %q, debería conservar la búsqueda", m.input.Value())
	}
	if cmd == nil {
		t.Error("slash debería reactivar el cursor/blink")
	}
}

func TestViewRendersTracks(t *testing.T) {
	m := New(Options{Client: &fakeSearcher{tracks: sampleTracks()}, Query: "daft punk"})
	loadResults(t, m)
	m.width, m.height = 100, 30

	view := m.View()
	for _, want := range []string{"One More Time", "Daft Punk", "Discovery", "5m 20s", "912,345", "resultado(s)"} {
		if !strings.Contains(view, want) {
			t.Errorf("View no contiene %q:\n%s", want, view)
		}
	}
}

func TestFormatHelpers(t *testing.T) {
	if got := formatDuration(320); got != "5m 20s" {
		t.Errorf("formatDuration(320) = %q", got)
	}
	if got := formatDuration(0); got != "–" {
		t.Errorf("formatDuration(0) = %q", got)
	}
	if got := groupThousands(912345); got != "912,345" {
		t.Errorf("groupThousands = %q", got)
	}
	if got := groupThousands(1000); got != "1,000" {
		t.Errorf("groupThousands(1000) = %q", got)
	}
	if got := truncate("hola mundo", 5); got != "hola…" {
		t.Errorf("truncate = %q", got)
	}
}
