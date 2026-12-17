// ABOUTME: Tests for choosing the image exporter from an output path.
// ABOUTME: Verifies PNG and SVG output and that other extensions are refused.

package export

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
)

func TestGenerateImageForPath_PNG(t *testing.T) {
	data, err := GenerateImageForPath([]string{"\x1b[38;2;255;0;0m██\x1b[0m"}, "logo.PNG")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("output is not a valid PNG: %v", err)
	}
	opts := TerminalAspectRatioPNGOptions()
	if got := img.Bounds().Dx(); got != 2*opts.CellWidth {
		t.Errorf("width = %d, want %d", got, 2*opts.CellWidth)
	}
	if got := img.Bounds().Dy(); got != opts.CellHeight {
		t.Errorf("height = %d, want %d", got, opts.CellHeight)
	}
}

func TestGenerateImageForPath_SVG(t *testing.T) {
	data, err := GenerateImageForPath([]string{"██"}, "out/logo.svg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(string(data), "<svg") {
		t.Errorf("expected SVG output, got %q", string(data[:min(len(data), 20)]))
	}
}

func TestGenerateImageForPath_UnsupportedExtension(t *testing.T) {
	for _, path := range []string{"logo.txt", "logo", "logo.jpg"} {
		if _, err := GenerateImageForPath([]string{"██"}, path); err == nil {
			t.Errorf("expected error for %q, got nil", path)
		}
	}
}

func TestGenerateImageForPath_EmptyInput(t *testing.T) {
	if _, err := GenerateImageForPath(nil, "logo.png"); err == nil {
		t.Error("expected error for empty input, got nil")
	}
}
