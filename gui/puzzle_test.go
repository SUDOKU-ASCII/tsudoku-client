package gui

import (
	"testing"
	"time"
)

// TestPuzzle solves puzzles as the overview does: each has one solution,
// with few clues, and is solved, slips put right, in about a minute.
func TestPuzzle(t *testing.T) {
	var z puzzle
	start := time.Now()
	z.next()
	if d := time.Since(start); d > 200*time.Millisecond {
		t.Errorf("a puzzle took %v", d)
	}
	b := z.cells
	if solve(&b, 2) != 1 || solve(&b, 1) != 1 || b != z.sol {
		t.Fatal("not one solution, or not the one kept")
	}
	if c := z.filled(); c > 30 {
		t.Errorf("%d clues", c)
	}
	steps := 0
	for z.n == 1 {
		z.step()
		steps++
		if z.wrong < 0 {
			for i, d := range z.cells {
				if d != 0 && d != z.sol[i] {
					t.Fatalf("cell %d: %d, not %d", i, d, z.sol[i])
				}
			}
		}
		if steps > 200 {
			t.Fatal("not solved")
		}
	}
	if steps < 81-30 {
		t.Fatalf("solved in %d steps", steps)
	}
}
