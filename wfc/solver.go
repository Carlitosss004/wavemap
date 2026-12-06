package wfc

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"math/rand"
)

// ErrContradiction is returned when no attempt produced a consistent map.
var ErrContradiction = errors.New("wfc: contradiction on every attempt")

// Options configure a generation run.
type Options struct {
	Width, Height int
	Seed          int64
	Wrap          bool            // periodic (toroidal) boundaries
	MaxAttempts   int             // restarts after contradictions (default 100)
	Pins          map[[2]int]rune // fixed output cells, keyed by {x, y}
}

// Result is a generated map.
type Result struct {
	Grid     [][]rune
	Attempts int
}

type solver struct {
	r      *Rules
	o      Options
	gw, gh int // pattern grid size
	rng    *rand.Rand
	cells  [][]uint64 // per-cell candidate bitset
	counts []int      // per-cell candidate count
	stack  []int
}

// Generate produces a Width x Height map in which every NxN window is a
// pattern of the sample.
func Generate(r *Rules, o Options) (*Result, error) {
	if o.MaxAttempts <= 0 {
		o.MaxAttempts = 100
	}
	if o.Width < r.N || o.Height < r.N {
		return nil, fmt.Errorf("size %dx%d is smaller than pattern size %d", o.Width, o.Height, r.N)
	}
	for p, g := range o.Pins {
		if p[0] < 0 || p[0] >= o.Width || p[1] < 0 || p[1] >= o.Height {
			return nil, fmt.Errorf("pin %v outside the map", p)
		}
		if !r.HasGlyph(g) {
			return nil, fmt.Errorf("pin glyph %q is not in the sample", g)
		}
	}
	s := &solver{r: r, o: o, gw: o.Width - r.N + 1, gh: o.Height - r.N + 1, rng: rand.New(rand.NewSource(o.Seed))}
	if o.Wrap {
		s.gw, s.gh = o.Width, o.Height
	}
	for a := 1; a <= o.MaxAttempts; a++ {
		if s.attempt() {
			return &Result{Grid: s.render(), Attempts: a}, nil
		}
	}
	return nil, ErrContradiction
}

func (s *solver) attempt() bool {
	n := s.gw * s.gh
	p := len(s.r.Patterns)
	s.cells = make([][]uint64, n)
	s.counts = make([]int, n)
	for i := range s.cells {
		set := make([]uint64, s.r.words)
		for b := 0; b < p; b++ {
			set[b/64] |= 1 << uint(b%64)
		}
		s.cells[i], s.counts[i] = set, p
	}
	s.stack = s.stack[:0]
	if !s.applyPins() || !s.propagate() {
		return false
	}
	for {
		i := s.pickCell()
		if i < 0 {
			return true
		}
		s.collapse(i)
		s.stack = append(s.stack, i)
		if !s.propagate() {
			return false
		}
	}
}

// applyPins restricts every pattern position covering a pinned cell to the
// patterns that show the pinned glyph at that offset.
func (s *solver) applyPins() bool {
	n := s.r.N
	for pin, g := range s.o.Pins {
		for oy := 0; oy < n; oy++ {
			for ox := 0; ox < n; ox++ {
				px, py := pin[0]-ox, pin[1]-oy
				if s.o.Wrap {
					px, py = (px+s.gw)%s.gw, (py+s.gh)%s.gh
				} else if px < 0 || py < 0 || px >= s.gw || py >= s.gh {
					continue
				}
				i := py*s.gw + px
				changed := false
				for b := range s.r.Patterns {
					if s.has(i, b) && s.r.Patterns[b][oy*n+ox] != g {
						s.cells[i][b/64] &^= 1 << uint(b%64)
						s.counts[i]--
						changed = true
					}
				}
				if s.counts[i] == 0 {
					return false
				}
				if changed {
					s.stack = append(s.stack, i)
				}
			}
		}
	}
	return true
}

func (s *solver) has(i, b int) bool { return s.cells[i][b/64]>>uint(b%64)&1 == 1 }

// pickCell returns the undecided cell with minimal weighted entropy (plus a
// little noise to break ties), or -1 when every cell is collapsed.
func (s *solver) pickCell() int {
	best, bestE := -1, math.MaxFloat64
	for i, c := range s.counts {
		if c <= 1 {
			continue
		}
		e := s.entropy(i) + s.rng.Float64()*1e-6
		if e < bestE {
			best, bestE = i, e
		}
	}
	return best
}

func (s *solver) entropy(i int) float64 {
	var sum, sumLog float64
	s.each(s.cells[i], func(b int) {
		w := s.r.Weights[b]
		sum += w
		sumLog += w * math.Log(w)
	})
	return math.Log(sum) - sumLog/sum
}

func (s *solver) each(set []uint64, f func(int)) {
	for wi, w := range set {
		for ; w != 0; w &= w - 1 {
			f(wi*64 + bits.TrailingZeros64(w))
		}
	}
}

func (s *solver) collapse(i int) {
	var total float64
	s.each(s.cells[i], func(b int) { total += s.r.Weights[b] })
	x := s.rng.Float64() * total
	chosen := -1
	s.each(s.cells[i], func(b int) {
		if x >= 0 {
			chosen = b
			x -= s.r.Weights[b]
		}
	})
	for k := range s.cells[i] {
		s.cells[i][k] = 0
	}
	s.cells[i][chosen/64] = 1 << uint(chosen%64)
	s.counts[i] = 1
}

// propagate enforces arc consistency from the cells on the stack. It reports
// false on contradiction (a cell with no remaining candidates).
func (s *solver) propagate() bool {
	w, h := s.gw, s.gh
	allowed := make([]uint64, s.r.words)
	for len(s.stack) > 0 {
		i := s.stack[len(s.stack)-1]
		s.stack = s.stack[:len(s.stack)-1]
		x, y := i%w, i/w
		for d := 0; d < numDirs; d++ {
			nx, ny := x+dx[d], y+dy[d]
			if s.o.Wrap {
				nx, ny = (nx+w)%w, (ny+h)%h
			} else if nx < 0 || nx >= w || ny < 0 || ny >= h {
				continue
			}
			for k := range allowed {
				allowed[k] = 0
			}
			s.each(s.cells[i], func(b int) {
				for k, v := range s.r.Allowed[d][b] {
					allowed[k] |= v
				}
			})
			j := ny*w + nx
			cnt, changed := 0, false
			for k := range allowed {
				nv := s.cells[j][k] & allowed[k]
				if nv != s.cells[j][k] {
					changed = true
				}
				s.cells[j][k] = nv
				cnt += bits.OnesCount64(nv)
			}
			if cnt == 0 {
				return false
			}
			s.counts[j] = cnt
			if changed {
				s.stack = append(s.stack, j)
			}
		}
	}
	return true
}

func (s *solver) render() [][]rune {
	n := s.r.N
	g := make([][]rune, s.o.Height)
	for y := range g {
		g[y] = make([]rune, s.o.Width)
	}
	for i, set := range s.cells {
		var pat []rune
		s.each(set, func(b int) { pat = s.r.Patterns[b] })
		px, py := i%s.gw, i/s.gw
		for oy := 0; oy < n; oy++ {
			for ox := 0; ox < n; ox++ {
				g[(py+oy)%s.o.Height][(px+ox)%s.o.Width] = pat[oy*n+ox]
			}
		}
	}
	return g
}
