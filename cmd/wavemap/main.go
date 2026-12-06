// Command wavemap generates maps with Wave Function Collapse.
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Carlitosss004/wavemap/wfc"
)

//go:embed island.txt
var builtin string

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "wavemap:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		sampleFile = flag.String("sample", "", "text map to learn from (default: built-in island)")
		w          = flag.Int("w", 60, "output width")
		h          = flag.Int("h", 24, "output height")
		seed       = flag.Int64("seed", 1, "random seed")
		wrap       = flag.Bool("wrap", false, "periodic boundaries")
		attempts   = flag.Int("attempts", 100, "max restarts after contradictions")
		pngOut     = flag.String("png", "", "also write a PNG to this path")
		scale      = flag.Int("scale", 8, "PNG pixels per cell")
		n          = flag.Int("n", 3, "pattern size (overlap window)")
		sym        = flag.Bool("sym", false, "learn rotated and mirrored patterns too")
		pin        = flag.String("pin", "", "fixed cells as x,y,glyph;x,y,glyph (e.g. 0,0,~)")
	)
	flag.Parse()
	sample := builtin
	if *sampleFile != "" {
		b, err := os.ReadFile(*sampleFile)
		if err != nil {
			return err
		}
		sample = string(b)
	}
	rules, err := wfc.Learn(sample, *n, *sym)
	if err != nil {
		return err
	}
	pins, err := parsePins(*pin)
	if err != nil {
		return err
	}
	res, err := wfc.Generate(rules, wfc.Options{Width: *w, Height: *h, Seed: *seed, Wrap: *wrap, MaxAttempts: *attempts, Pins: pins})
	if err != nil {
		return err
	}
	if err := rules.Validate(res.Grid, *wrap); err != nil {
		return fmt.Errorf("internal error: %w", err)
	}
	fmt.Print(wfc.ASCII(res.Grid))
	fmt.Fprintf(os.Stderr, "patterns=%d attempts=%d seed=%d\n", len(rules.Patterns), res.Attempts, *seed)
	if *pngOut != "" {
		f, err := os.Create(*pngOut)
		if err != nil {
			return err
		}
		defer f.Close()
		return wfc.WritePNG(f, res.Grid, *scale)
	}
	return nil
}

func parsePins(s string) (map[[2]int]rune, error) {
	if s == "" {
		return nil, nil
	}
	pins := map[[2]int]rune{}
	for _, part := range strings.Split(s, ";") {
		f := strings.SplitN(part, ",", 3)
		if len(f) != 3 || len([]rune(f[2])) != 1 {
			return nil, fmt.Errorf("bad pin %q, want x,y,glyph", part)
		}
		x, e1 := strconv.Atoi(f[0])
		y, e2 := strconv.Atoi(f[1])
		if e1 != nil || e2 != nil {
			return nil, fmt.Errorf("bad pin coordinates in %q", part)
		}
		pins[[2]int{x, y}] = []rune(f[2])[0]
	}
	return pins, nil
}
