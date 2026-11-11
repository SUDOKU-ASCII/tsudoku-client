package gui

import (
	"math/bits"
	"math/rand/v2"
)

// puzzle is the overview's sudoku, solved a cell a second as if by hand:
// the cell with the fewest candidates first, now and then a wrong digit,
// put right the second after. Solved, it rests a moment, and the next
// begins.
type puzzle struct {
	n     int      // which puzzle, from 1
	cells [81]int8 // as filled, 0 empty
	sol   [81]int8
	clue  [81]bool
	last  int // the cell filled last, or -1
	wrong int // the cell holding a wrong digit, or -1
	rest  int // seconds rested, solved
}

// next sets a new puzzle.
func (z *puzzle) next() {
	sol := generate()
	*z = puzzle{n: z.n + 1, sol: sol, last: -1, wrong: -1}
	z.cells = sol
	clues := 81
	for _, i := range rand.Perm(81) { // take away what leaves one solution
		if clues <= 24 {
			break
		}
		d := z.cells[i]
		z.cells[i] = 0
		if b := z.cells; solve(&b, 2) != 1 {
			z.cells[i] = d
			continue
		}
		clues--
	}
	for i, d := range z.cells {
		z.clue[i] = d != 0
	}
}

// step is a second of solving.
func (z *puzzle) step() {
	if z.n == 0 {
		z.next()
	}
	if z.wrong >= 0 {
		z.cells[z.wrong], z.last, z.wrong = z.sol[z.wrong], z.wrong, -1
		return
	}
	var b board
	b.load(&z.cells)
	best, bestN, trial, trialN := -1, 10, -1, 10
	for i, d := range z.cells {
		if d != 0 {
			continue
		}
		n := bits.OnesCount16(b.free(i))
		if n < bestN || n == bestN && rand.IntN(2) == 0 {
			best, bestN = i, n
		}
		if n > 1 && n < trialN {
			trial, trialN = i, n
		}
	}
	if best < 0 { // solved
		z.last = -1
		if z.rest++; z.rest > 3 {
			z.next()
		}
		return
	}
	if trial >= 0 && rand.IntN(9) == 0 { // a slip: another candidate
		m := b.free(trial) &^ (1 << z.sol[trial])
		for k := rand.IntN(bits.OnesCount16(m)); k > 0; k-- {
			m &= m - 1
		}
		z.cells[trial], z.last, z.wrong = int8(bits.TrailingZeros16(m)), trial, trial
		return
	}
	z.cells[best], z.last = z.sol[best], best
}

// filled is the cells filled, clues and all.
func (z *puzzle) filled() int {
	n := 0
	for _, d := range z.cells {
		if d != 0 {
			n++
		}
	}
	return n
}

// board is the digits taken in each row, column and box, as bits 1 to 9.
type board struct{ row, col, box [9]uint16 }

func boxOf(i int) int { return i/27*3 + i%9/3 }

func (b *board) load(cells *[81]int8) {
	*b = board{}
	for i, d := range cells {
		if d != 0 {
			b.set(i, d)
		}
	}
}

func (b *board) set(i int, d int8) {
	m := uint16(1) << d
	b.row[i/9] |= m
	b.col[i%9] |= m
	b.box[boxOf(i)] |= m
}

func (b *board) unset(i int, d int8) {
	m := ^(uint16(1) << d)
	b.row[i/9] &= m
	b.col[i%9] &= m
	b.box[boxOf(i)] &= m
}

// free is the digits cell i may take.
func (b *board) free(i int) uint16 {
	return 0x3fe &^ (b.row[i/9] | b.col[i%9] | b.box[boxOf(i)])
}

// solve counts the solutions of cells, up to limit, leaving cells as the
// last it found if it found limit.
func solve(cells *[81]int8, limit int) int {
	var b board
	b.load(cells)
	return b.search(cells, limit, nil)
}

// search fills the cell with the fewest candidates, trying them in order,
// or as shuffle has them.
func (b *board) search(cells *[81]int8, limit int, shuffle *rand.Rand) int {
	best, bestN := -1, 10
	for i, d := range cells {
		if d == 0 {
			if n := bits.OnesCount16(b.free(i)); n < bestN {
				best, bestN = i, n
				if n <= 1 {
					break
				}
			}
		}
	}
	if best < 0 {
		return 1
	}
	var ds [9]int8
	n := 0
	for m := b.free(best); m != 0; m &= m - 1 {
		ds[n] = int8(bits.TrailingZeros16(m))
		n++
	}
	if shuffle != nil {
		shuffle.Shuffle(n, func(i, j int) { ds[i], ds[j] = ds[j], ds[i] })
	}
	found := 0
	for _, d := range ds[:n] {
		cells[best] = d
		b.set(best, d)
		found += b.search(cells, limit-found, shuffle)
		b.unset(best, d)
		if found >= limit {
			return found
		}
		cells[best] = 0
	}
	return found
}

// generate returns a solved grid, at random.
func generate() [81]int8 {
	var cells [81]int8
	var b board
	b.search(&cells, 1, rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	return cells
}
