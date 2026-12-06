# wavemap

A Wave Function Collapse map generator in Go (standard library only). Give it a small text map; it learns which local patterns occur and synthesises arbitrarily large new maps in which **every** NxN window is one that appeared in your sample.

## Why it is interesting

WFC is constraint solving disguised as procedural generation. This is the *overlapping model*: patterns are extracted from the sample, adjacency is derived from overlapping strips, and generation is repeated "observe the lowest-entropy cell, collapse it, propagate constraints" until every cell is decided. Candidate sets are multi-word bitsets, so any number of patterns works.

## Install and run

```
go build -o wavemap ./cmd/wavemap
./wavemap -w 48 -h 12 -seed 4 -sym
```

Flags: `-sample file` (default: built-in island), `-w/-h` size, `-seed`, `-n` pattern size (default 3), `-sym` add rotations/mirrors, `-wrap` toroidal map, `-pin "x,y,glyph;..."` fixed cells, `-attempts` restart limit, `-png out.png -scale 8` image output.

Real output of the command above (stderr reports patterns learned and restarts needed):

```
:,,,:~~~:,,,ffff,:~~:,,,^^,,,::~~~~~~~~~~:,,ffff
~::::~~~::,,,ff,,:~~:,,^^^^,,::~~~:::~~~~:,,ffff
~~~~~~~~~::,,,,,:~~~:,,^^^^,,:~~~~:,,::~~:,,,ff,
~~~~~~~~~~::,,,,:~~~:,,,^^,,,:~~~:,,,,:~~~:,,,,,
~~~:::~~~~~::,,::~~~::,,,,,,:~~~~:,,,,:~~~:::,,,
~~~:,,::~~~~:::~~~~~~~:::::::~~~~::,,::~~~~~~:::
~~:,,,,:~~~~~~~~~~~~~~~~~~~~~~~~~~~::~~~~~~~~~~~
~~:,,,,:~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
~~::,,:~~~~~~~~~~~~~:::~~~~~~~~~~~~~~~~~~~~~~~~~
~~~::::~~~~~~~~~~~~::,,::~~~:::~~~~~~~~~~~~~~~~~
~~~~::~~~~~~~~~~~~::,,,,:~~~:,,::::~~~~~~::~~~~~
~~~~~~~~~~~~~~~~~~::,,,,:~~:,,,,,,::~~:::,,::::~
patterns=382 attempts=1 seed=4
```

Any rectangular text file works as a sample (up to any number of distinct glyphs).

## Tests

```
go test ./...
```

Tests cover parsing errors, pattern/weight learning, symmetry, determinism per seed, pins, wrapping, impossible tori (contradiction handling) and that every output window is a learned pattern.

## Design

- `wfc/sample.go`: sample parsing, pattern extraction, overlap adjacency, output validation.
- `wfc/solver.go`: entropy-driven collapse, stack-based arc-consistency propagation, restart on contradiction (bounded by `-attempts`).
- `wfc/render.go`: ASCII and PNG output.
- `cmd/wavemap`: CLI.

Restarts rather than backtracking keep the solver simple; larger `-n` gives more faithful structure but needs more attempts.

## License

MIT


---
<sub>Part of my daily project series, built autonomously with Ponos and Claude Code.</sub>
