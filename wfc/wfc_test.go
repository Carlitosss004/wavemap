package wfc

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

const stripes = "abab\nabab\nabab\n"

var island = func() string {
	b, err := os.ReadFile("../samples/island.txt")
	if err != nil {
		panic(err)
	}
	return string(b)
}()

func mustLearn(t *testing.T, s string, n int, sym bool) *Rules {
	t.Helper()
	r, err := Learn(s, n, sym)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestLearnErrors(t *testing.T) {
	if _, err := Learn("", 2, false); err == nil {
		t.Error("empty sample should fail")
	}
	if _, err := Learn("ab\nabc\n", 2, false); err == nil {
		t.Error("ragged sample should fail")
	}
	if _, err := Learn("ab\nab\n", 3, false); err == nil {
		t.Error("sample smaller than N should fail")
	}
	if _, err := Learn("ab\nab\n", 0, false); err == nil {
		t.Error("N=0 should fail")
	}
}

func TestLearnPatternsAndWeights(t *testing.T) {
	r := mustLearn(t, stripes, 2, false)
	if len(r.Patterns) != 2 { // "abab" columns: ab/ab and ba/ba
		t.Fatalf("patterns = %d, want 2", len(r.Patterns))
	}
	if r.Weights[0]+r.Weights[1] != 6 {
		t.Errorf("weights = %v", r.Weights)
	}
}

func TestSymmetryAddsPatterns(t *testing.T) {
	plain := mustLearn(t, "ab\ncc\n", 2, false)
	sym := mustLearn(t, "ab\ncc\n", 2, true)
	if len(sym.Patterns) <= len(plain.Patterns) {
		t.Errorf("symmetry should add patterns: %d vs %d", len(sym.Patterns), len(plain.Patterns))
	}
}

func TestGenerateValidAndDeterministic(t *testing.T) {
	r := mustLearn(t, island, 3, false)
	o := Options{Width: 30, Height: 20, Seed: 3, Pins: map[[2]int]rune{{15, 10}: 'f'}}
	r1, err := Generate(r, o)
	if err != nil {
		t.Fatal(err)
	}
	if r1.Grid[10][15] != 'f' {
		t.Error("pin not honoured")
	}
	if err := r.Validate(r1.Grid, false); err != nil {
		t.Fatal(err)
	}
	r2, _ := Generate(r, o)
	if ASCII(r1.Grid) != ASCII(r2.Grid) {
		t.Error("same seed produced different maps")
	}
}

func TestManySeedsAndWrap(t *testing.T) {
	r := mustLearn(t, island, 3, true)
	for seed := int64(0); seed < 6; seed++ {
		for _, wrap := range []bool{false, true} {
			res, err := Generate(r, Options{Width: 24, Height: 16, Seed: seed, Wrap: wrap, MaxAttempts: 2000})
			if err != nil {
				t.Fatalf("seed %d wrap %v: %v", seed, wrap, err)
			}
			if err := r.Validate(res.Grid, wrap); err != nil {
				t.Fatalf("seed %d wrap %v: %v", seed, wrap, err)
			}
		}
	}
}

func TestImpossibleTorus(t *testing.T) {
	r := mustLearn(t, "abab\nabab\n", 2, false) // stripes of period 2
	_, err := Generate(r, Options{Width: 5, Height: 3, Wrap: true, MaxAttempts: 5})
	if !errors.Is(err, ErrContradiction) {
		t.Errorf("odd torus should be impossible, got %v", err)
	}
}

func TestOptionErrors(t *testing.T) {
	r := mustLearn(t, island, 3, false)
	if _, err := Generate(r, Options{Width: 2, Height: 2}); err == nil {
		t.Error("map smaller than N")
	}
	if _, err := Generate(r, Options{Width: 9, Height: 9, Pins: map[[2]int]rune{{99, 0}: '~'}}); err == nil {
		t.Error("out-of-range pin")
	}
	if _, err := Generate(r, Options{Width: 9, Height: 9, Pins: map[[2]int]rune{{0, 0}: 'z'}}); err == nil {
		t.Error("unknown glyph pin")
	}
}

func TestPNG(t *testing.T) {
	var buf bytes.Buffer
	if err := WritePNG(&buf, [][]rune{[]rune("~:"), []rune(",f")}, 4); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(buf.String(), "\x89PNG") {
		t.Error("not a PNG")
	}
}
