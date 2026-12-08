package ui

import (
	"encoding/xml"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSVGExportFromKeyboard(t *testing.T) {
	t.Chdir(t.TempDir())
	m, err := InitialModel()
	if err != nil {
		t.Fatal(err)
	}

	press := func(key tea.KeyMsg) {
		t.Helper()
		next, _ := m.Update(key)
		m = *next.(*model)
	}
	startExport := func(filename string) {
		t.Helper()
		press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
		if m.export.format == "PNG" {
			press(tea.KeyMsg{Type: tea.KeyTab})
		}
		if !m.export.active || m.export.format != "SVG" {
			t.Fatalf("expected SVG export mode, got format %q", m.export.format)
		}
		press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(filename)})
		press(tea.KeyMsg{Type: tea.KeyEnter})
	}
	readSVG := func() string {
		t.Helper()
		data, err := os.ReadFile("logo.svg")
		if err != nil {
			t.Fatal(err)
		}
		var document struct {
			XMLName xml.Name `xml:"svg"`
		}
		if err := xml.Unmarshal(data, &document); err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	startExport("logo")
	original := readSVG()

	m.textInput.textRows = []string{"BIT"}
	m.updateCurrentTextFromRows()
	m.renderText()

	startExport("logo")
	if !m.export.showOverwritePrompt || m.export.selectedButton != 1 {
		t.Fatal("expected overwrite prompt with No selected")
	}
	press(tea.KeyMsg{Type: tea.KeyEnter})
	if readSVG() != original {
		t.Fatal("declining overwrite changed the existing SVG")
	}

	startExport("logo")
	if !m.export.showOverwritePrompt {
		t.Fatal("expected overwrite prompt")
	}
	press(tea.KeyMsg{Type: tea.KeyLeft})
	press(tea.KeyMsg{Type: tea.KeyEnter})
	replacement := readSVG()
	if replacement == original {
		t.Fatal("confirming overwrite did not replace the SVG")
	}

	m.textInput.textRows = []string{" ", " "}
	m.updateCurrentTextFromRows()
	m.renderText()

	startExport("blank")
	if !strings.Contains(m.export.confirmationText, "no content to export") {
		t.Fatalf("expected a generation error, got %q", m.export.confirmationText)
	}
	if _, err := os.Stat("blank.svg"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected no SVG for whitespace input, got %v", err)
	}

	startExport("logo")
	if m.export.showOverwritePrompt || readSVG() != replacement {
		t.Fatal("blank input must leave an existing SVG intact without an overwrite prompt")
	}
}
