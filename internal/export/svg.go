// ABOUTME: SVG generator that converts ANSI-colored text to scalable vector graphics.
// ABOUTME: Merges adjacent same-paint cells into horizontal runs, one path per paint.

package export

import (
	"fmt"
	"sort"
	"strings"
)

// SVGOptions contains configuration for SVG generation
type SVGOptions struct {
	CellWidth  int // ViewBox units per character cell width
	CellHeight int // ViewBox units per character cell height
}

// DefaultSVGOptions returns default SVG generation options (square cells)
func DefaultSVGOptions() SVGOptions {
	return SVGOptions{
		CellWidth:  CellSize,
		CellHeight: CellSize,
	}
}

// TerminalAspectRatioSVGOptions returns SVG options matching terminal character
// aspect ratio (~2:1 height:width), consistent with the PNG exporter.
func TerminalAspectRatioSVGOptions() SVGOptions {
	return SVGOptions{
		CellWidth:  16,
		CellHeight: 32,
	}
}

// svgSegment describes the painted rectangle of a single cell
type svgSegment struct {
	x, y     int // Top-left in viewbox units
	w, h     int // Dimensions in viewbox units
	colorHex string
}

// GenerateSVG creates an SVG document from rendered ANSI lines.
// Returns the SVG as a string or an error.
func GenerateSVG(lines []string, options SVGOptions) (string, error) {
	if len(lines) == 0 {
		return "", fmt.Errorf("no content to export")
	}

	if options.CellWidth == 0 {
		options.CellWidth = CellSize
	}
	if options.CellHeight == 0 {
		options.CellHeight = CellSize
	}

	// Calculate dimensions based on max line width
	maxWidth := 0
	for _, line := range lines {
		lineWidth := countVisibleChars(line)
		if lineWidth > maxWidth {
			maxWidth = lineWidth
		}
	}
	imgWidth := maxWidth * options.CellWidth
	imgHeight := len(lines) * options.CellHeight

	// Collect segments grouped by paint
	paints := make(map[string][]string)

	for lineIdx, line := range lines {
		segments := svgLineSegments(line, lineIdx, options)
		runs := mergeSvgRuns(segments)
		for _, run := range runs {
			key := run.colorHex
			paints[key] = append(paints[key], svgRunPath(run))
		}
	}

	if len(paints) == 0 {
		return "", fmt.Errorf("no content to export")
	}

	// Sort fill colors for deterministic output.
	keys := make([]string, 0, len(paints))
	for key := range paints {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" width=\"%d\" height=\"%d\">\n",
		imgWidth, imgHeight, imgWidth, imgHeight))

	for _, key := range keys {
		paths := paints[key]
		sb.WriteString(fmt.Sprintf("  <path fill=\"%s\" d=\"%s\"/>\n",
			key, strings.Join(paths, "")))
	}

	sb.WriteString("</svg>\n")
	return sb.String(), nil
}

// svgLineSegments walks a line of ANSI text and returns one segment per painted cell
func svgLineSegments(line string, lineIdx int, options SVGOptions) []svgSegment {
	var segments []svgSegment

	forEachPaintedCell(line, func(col int, r rune, rgb [3]uint8, g cellGeometry) {
		x := int((float64(col) + g.fracX) * float64(options.CellWidth))
		y := int(float64(lineIdx)*float64(options.CellHeight) + g.fracY*float64(options.CellHeight))
		w := int(g.fracW * float64(options.CellWidth))
		h := int(g.fracH * float64(options.CellHeight))
		paint := g.paintRGB(rgb)
		segments = append(segments, svgSegment{
			x:        x,
			y:        y,
			w:        w,
			h:        h,
			colorHex: fmt.Sprintf("#%02x%02x%02x", paint[0], paint[1], paint[2]),
		})
	})

	return segments
}

// mergeSvgRuns merges horizontally adjacent segments with identical geometry and paint
func mergeSvgRuns(segments []svgSegment) []svgSegment {
	var runs []svgSegment

	for _, seg := range segments {
		if n := len(runs); n > 0 {
			prev := &runs[n-1]
			if seg.y == prev.y && seg.h == prev.h &&
				seg.colorHex == prev.colorHex &&
				seg.x == prev.x+prev.w {
				prev.w += seg.w
				continue
			}
		}
		runs = append(runs, seg)
	}

	return runs
}

// svgRunPath returns the path data for a run's rectangle, relative to previous subpath
func svgRunPath(run svgSegment) string {
	return fmt.Sprintf("M%d %dh%dv%dh-%dz", run.x, run.y, run.w, run.h, run.w)
}
