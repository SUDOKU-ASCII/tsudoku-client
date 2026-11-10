// Command tsudoku-desktop is the desktop client of tsudoku.
package main

import (
	"log"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/gui"
)

func main() {
	if err := gui.Run(); err != nil {
		log.Fatal(err)
	}
}
