// Command cx-tetris is cx with the tcell library of github.com/0magnet/cx-tcell,
// the cx the CX Tetris runs on.
package main

import (
	cxtcell "github.com/0magnet/cx-tcell"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
)

func main() { cx.MainWithLibraries(cxtcell.Library()) }
