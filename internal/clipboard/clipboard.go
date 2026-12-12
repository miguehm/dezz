// Package clipboard copia texto al portapapeles del sistema, con soporte
// prioritario para Termux y alternativas para escritorios Linux/macOS.
package clipboard

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type tool struct {
	name string
	args []string
}

// El orden importa: en Termux se usa la API nativa primero.
var tools = []tool{
	{name: "termux-clipboard-set"},
	{name: "wl-copy"},
	{name: "xclip", args: []string{"-selection", "clipboard"}},
	{name: "xsel", args: []string{"--clipboard", "--input"}},
	{name: "pbcopy"},
}

// Copy escribe text en el portapapeles y devuelve el nombre de la herramienta usada.
func Copy(text string) (string, error) {
	return copyWith(text, exec.LookPath, run)
}

type lookPathFunc func(string) (string, error)
type runFunc func(name string, args []string, stdin string) error

func copyWith(text string, look lookPathFunc, runner runFunc) (string, error) {
	var available, problems []string

	for _, t := range tools {
		path, err := look(t.name)
		if err != nil {
			continue
		}
		available = append(available, t.name)
		if err := runner(path, t.args, text); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", t.name, err))
			continue
		}
		return t.name, nil
	}

	if len(available) == 0 {
		return "", fmt.Errorf("no se encontró ninguna herramienta de portapapeles; en Termux instala: pkg install termux-api")
	}
	return "", fmt.Errorf("no se pudo copiar: %s", strings.Join(problems, "; "))
}

func run(name string, args []string, stdin string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(stdin)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("%v: %s", err, msg)
		}
		return err
	}
	return nil
}
