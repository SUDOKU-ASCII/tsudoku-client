// tsudoku-core carries the desktop client's traffic. The client starts it,
// with root if it is to run a TUN; it is not meant to be run by hand.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/core"
)

func main() {
	control := flag.String("control", "", "the client's control address")
	tokenFile := flag.String("token-file", "", "the file holding the control token, removed once read")
	flag.Parse()
	if *control == "" || *tokenFile == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := core.Run(*control, *tokenFile); err != nil {
		fmt.Fprintln(os.Stderr, "tsudoku-core:", err)
		os.Exit(1)
	}
}
