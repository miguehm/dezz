package clipboard

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func noTool(string) (string, error) { return "", exec.ErrNotFound }

func TestCopyWithTermuxFirst(t *testing.T) {
	var ran []string
	var gotStdin string

	look := func(name string) (string, error) {
		switch name {
		case "termux-clipboard-set", "xclip":
			return "/bin/" + name, nil
		}
		return "", exec.ErrNotFound
	}
	runner := func(name string, args []string, stdin string) error {
		ran = append(ran, name)
		gotStdin = stdin
		return nil
	}

	used, err := copyWith("https://www.deezer.com/track/1", look, runner)
	if err != nil {
		t.Fatalf("copyWith devolvió error: %v", err)
	}
	if used != "termux-clipboard-set" {
		t.Errorf("herramienta = %q, quiero termux-clipboard-set", used)
	}
	if gotStdin != "https://www.deezer.com/track/1" {
		t.Errorf("stdin = %q", gotStdin)
	}
	if len(ran) != 1 || ran[0] != "/bin/termux-clipboard-set" {
		t.Errorf("comandos ejecutados = %v", ran)
	}
}

func TestCopyFallsBackWhenFirstFails(t *testing.T) {
	var ran []string

	look := func(name string) (string, error) {
		switch name {
		case "termux-clipboard-set", "xclip":
			return "/bin/" + name, nil
		}
		return "", exec.ErrNotFound
	}
	runner := func(name string, args []string, stdin string) error {
		ran = append(ran, name)
		if strings.HasSuffix(name, "termux-clipboard-set") {
			return errors.New("Termux:API app is not installed")
		}
		return nil
	}

	used, err := copyWith("texto", look, runner)
	if err != nil {
		t.Fatalf("copyWith devolvió error: %v", err)
	}
	if used != "xclip" {
		t.Errorf("herramienta = %q, quiero xclip", used)
	}
	if len(ran) != 2 || !strings.HasSuffix(ran[0], "termux-clipboard-set") || !strings.HasSuffix(ran[1], "xclip") {
		t.Errorf("orden de fallback = %v", ran)
	}
}

func TestCopyNoTools(t *testing.T) {
	_, err := copyWith("texto", noTool, func(string, []string, string) error { return nil })
	if err == nil {
		t.Fatal("esperaba error cuando no hay herramientas")
	}
	if !strings.Contains(err.Error(), "termux-api") {
		t.Errorf("el error debería sugerir termux-api: %v", err)
	}
}

func TestCopyAllFail(t *testing.T) {
	look := func(name string) (string, error) { return "/bin/" + name, nil }
	runner := func(string, []string, string) error { return errors.New("nope") }

	_, err := copyWith("texto", look, runner)
	if err == nil {
		t.Fatal("esperaba error")
	}
	if !strings.Contains(err.Error(), "no se pudo copiar") {
		t.Errorf("error inesperado: %v", err)
	}
}
