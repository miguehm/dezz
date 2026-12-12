// dezz busca pistas en Deezer desde la terminal, con un TUI interactivo y
// copia del link al portapapeles (Termux primero).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/miguehm/dezz/internal/deezer"
	"github.com/miguehm/dezz/internal/ui"
)

func main() {
	limit := flag.Int("n", 25, "número de resultados a consultar")
	quiet := flag.Bool("quiet", false, "no imprimir la confirmación al salir")

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), `dezz — busca en Deezer y copia el link

Uso:
  dezz [opciones] [término de búsqueda]

Opciones:
`)
		flag.PrintDefaults()
		fmt.Fprint(flag.CommandLine.Output(), `
Ejemplos:
  dezz daft punk
  dezz -n 50 "random access memories"
  dezz            # abre el campo de búsqueda interactivo
`)
	}
	flag.Parse()

	query := strings.TrimSpace(strings.Join(flag.Args(), " "))
	client := deezer.New()

	// Sin TTY: modo plano para que funcione en pipes/scripts.
	if !isTerminal(os.Stdout) {
		if query == "" {
			fmt.Fprintln(os.Stderr, "dezz: falta el término de búsqueda")
			os.Exit(2)
		}
		runPlain(client, query, *limit)
		return
	}

	model := ui.New(ui.Options{
		Client: client,
		Query:  query,
		Limit:  *limit,
	})

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "dezz:", err)
		os.Exit(1)
	}

	// El buffer alterno ya restauró la pantalla anterior; añadimos solo una línea.
	if url := model.CopiedURL(); url != "" && !*quiet {
		fmt.Printf("✓ Copiado al portapapeles: %s\n", url)
	}
}

func runPlain(client *deezer.Client, query string, limit int) {
	tracks, err := client.Search(context.Background(), query, limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dezz:", err)
		os.Exit(1)
	}
	if len(tracks) == 0 {
		fmt.Println("Sin resultados.")
		return
	}

	for _, t := range tracks {
		fmt.Printf("🎵 Título   : %s\n", t.Title)
		fmt.Printf("👤 Artista  : %s\n", t.Artist.Name)
		fmt.Printf("💿 Álbum    : %s\n", t.Album.Title)
		fmt.Printf("⏱ Duración : %dm %02ds\n", t.Duration/60, t.Duration%60)
		fmt.Printf("⭐ Rank     : %d\n", t.Rank)
		fmt.Printf("🔗 Link     : %s\n", t.Link)
		fmt.Println(strings.Repeat("-", 50))
	}
}

// isTerminal evita depender de paquetes externos solo para detectar pipes.
func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
