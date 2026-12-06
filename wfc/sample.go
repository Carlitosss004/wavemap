// Package wfc implements an overlapping-model Wave Function Collapse
// generator whose NxN patterns are learned from an example text map.
package wfc

import (
	"errors"
	"fmt"
	"strings"
)

// Directions: up, right, down, left.
const (
	Up = iota
	Right
	Down
	Left
	numDirs
)

var dx = [numDirs]int{0, 1, 0, -1}
var dy = [numDirs]int{-1, 0, 1, 0}

func opposite(d int) int { return (d + 2) % numDirs }

// Rules holds the learned patterns, their frequencies and adjacency sets.
type Rules struct {
	N        int
	Patterns [][]rune            // pattern index -> N*N glyphs, row-major
	Weights  []float64           // pattern index -> occurrences in the sample
	Allowed  [numDirs][][]uint64 // Allowed[d][p] = bitset of patterns allowed in direction d of p
	Glyphs   []rune              // distinct glyphs, sorted by first appearance
	words    int                 // uint64 words per bitset
	seen     map[string]int
}

// Learn parses a rectangular text map and extracts all NxN patterns
// (optionally with rotations and mirror images) plus overlap adjacency.
func Learn(sample string, n int, symmetry bool) (*Rules, error) {
	if n < 1 {
		return nil, fmt.Errorf("pattern size must be >= 1, got %d", n)
	}
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(sample, "\r\n", "\n"), "\n"), "\n")
	var grid [][]rune
	for i, l := range lines {
		r := []rune(l)
		if len(r) == 0 {
			return nil, fmt.Errorf("sample line %d is empty", i+1)
		}
		if len(grid) > 0 && len(r) != len(grid[0]) {
			return nil, fmt.Errorf("sample line %d has width %d, expected %d", i+1, len(r), len(grid[0]))
		}
		grid = append(grid, r)
	}
	if len(grid) < n || len(grid[0]) < n {
		return nil, fmt.Errorf("sample is smaller than the %dx%d pattern size", n, n)
	}
	r := &Rules{N: n, seen: map[string]int{}}
	glyphSeen := map[rune]bool{}
	for _, row := range grid {
		for _, c := range row {
			if !glyphSeen[c] {
				glyphSeen[c] = true
				r.Glyphs = append(r.Glyphs, c)
			}
		}
	}
	for y := 0; y+n <= len(grid); y++ {
		for x := 0; x+n <= len(grid[0]); x++ {
			p := make([]rune, 0, n*n)
			for j := 0; j < n; j++ {
				p = append(p, grid[y+j][x:x+n]...)
			}
			variants := [][]rune{p}
			if symmetry {
				variants = symmetries(p, n)
			}
			for _, v := range variants {
				r.add(v)
			}
		}
	}
	r.buildAdjacency()
	return r, nil
}

func (r *Rules) add(p []rune) {
	k := string(p)
	if i, ok := r.seen[k]; ok {
		r.Weights[i]++
		return
	}
	r.seen[k] = len(r.Patterns)
	r.Patterns = append(r.Patterns, p)
	r.Weights = append(r.Weights, 1)
}

func rotate(p []rune, n int) []rune {
	o := make([]rune, len(p))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			o[y*n+x] = p[(n-1-x)*n+y]
		}
	}
	return o
}

func reflect(p []rune, n int) []rune {
	o := make([]rune, len(p))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			o[y*n+x] = p[y*n+n-1-x]
		}
	}
	return o
}

func symmetries(p []rune, n int) [][]rune {
	var out [][]rune
	for i := 0; i < 4; i++ {
		out = append(out, p, reflect(p, n))
		p = rotate(p, n)
	}
	return out
}

// compatible reports whether b can sit one step in direction d from a, i.e.
// the overlapping (N-1)-wide strips agree.
func (r *Rules) compatible(a, b []rune, d int) bool {
	n := r.N
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			bx, by := x-dx[d], y-dy[d]
			if bx < 0 || bx >= n || by < 0 || by >= n {
				continue
			}
			if a[y*n+x] != b[by*n+bx] {
				return false
			}
		}
	}
	return true
}

func (r *Rules) buildAdjacency() {
	p := len(r.Patterns)
	r.words = (p + 63) / 64
	for d := 0; d < numDirs; d++ {
		r.Allowed[d] = make([][]uint64, p)
		for a := range r.Patterns {
			set := make([]uint64, r.words)
			for b := range r.Patterns {
				if r.compatible(r.Patterns[a], r.Patterns[b], d) {
					set[b/64] |= 1 << uint(b%64)
				}
			}
			r.Allowed[d][a] = set
		}
	}
}

// Validate checks that every NxN window of g is a learned pattern (the
// defining property of an overlapping-model output).
func (r *Rules) Validate(g [][]rune, wrap bool) error {
	h, w := len(g), len(g[0])
	n := r.N
	ymax, xmax := h-n+1, w-n+1
	if wrap {
		ymax, xmax = h, w
	}
	if ymax < 1 || xmax < 1 {
		return errors.New("map smaller than pattern size")
	}
	buf := make([]rune, n*n)
	for y := 0; y < ymax; y++ {
		for x := 0; x < xmax; x++ {
			for j := 0; j < n; j++ {
				for i := 0; i < n; i++ {
					buf[j*n+i] = g[(y+j)%h][(x+i)%w]
				}
			}
			if _, ok := r.seen[string(buf)]; !ok {
				return fmt.Errorf("window at (%d,%d) is not a learned pattern", x, y)
			}
		}
	}
	return nil
}

// HasGlyph reports whether the sample contains the glyph.
func (r *Rules) HasGlyph(g rune) bool {
	for _, c := range r.Glyphs {
		if c == g {
			return true
		}
	}
	return false
}
