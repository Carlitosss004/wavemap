package wfc

import (
	"hash/fnv"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
)

// ASCII joins a grid into newline-separated text.
func ASCII(g [][]rune) string {
	var b strings.Builder
	for _, row := range g {
		b.WriteString(string(row))
		b.WriteByte('\n')
	}
	return b.String()
}

var knownColors = map[rune]color.RGBA{
	'~': {30, 90, 170, 255},
	':': {240, 220, 150, 255},
	',': {120, 190, 80, 255},
	'f': {30, 110, 50, 255},
	'^': {130, 130, 140, 255},
}

// TileColor returns a stable colour for a glyph.
func TileColor(g rune) color.RGBA {
	if c, ok := knownColors[g]; ok {
		return c
	}
	h := fnv.New32a()
	h.Write([]byte(string(g)))
	v := h.Sum32()
	return color.RGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), 255}
}

// WritePNG draws each cell as a scale x scale square.
func WritePNG(w io.Writer, g [][]rune, scale int) error {
	if scale < 1 {
		scale = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, len(g[0])*scale, len(g)*scale))
	for y, row := range g {
		for x, c := range row {
			col := TileColor(c)
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetRGBA(x*scale+dx, y*scale+dy, col)
				}
			}
		}
	}
	return png.Encode(w, img)
}
