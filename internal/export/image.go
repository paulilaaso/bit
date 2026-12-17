// ABOUTME: Picks the image exporter (PNG or SVG) for a file path by its extension.
// ABOUTME: Used by the CLI -output flag with the same options as the interactive export.

package export

import (
	"fmt"
	"path/filepath"
	"strings"
)

// GenerateImageForPath renders lines as a PNG or SVG, chosen by the path's
// extension, using the same terminal aspect ratio as the interactive export.
func GenerateImageForPath(lines []string, path string) ([]byte, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return GeneratePNG(lines, TerminalAspectRatioPNGOptions())
	case ".svg":
		svg, err := GenerateSVG(lines, TerminalAspectRatioSVGOptions())
		if err != nil {
			return nil, err
		}
		return []byte(svg), nil
	default:
		return nil, fmt.Errorf("unsupported output file %q: use a .png or .svg extension", path)
	}
}
