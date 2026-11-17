// Command tsudoku-client is the desktop client of tsudoku.
package main

import (
	"log"

	"github.com/SUDOKU-ASCII/tsudoku-client/gui"
)

func main() {
	if err := gui.Run(); err != nil {
		log.Fatal(err)
	}
}
