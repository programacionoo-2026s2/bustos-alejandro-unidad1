package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "uso: calc <a> <+|-|x|/> <b>")
		os.Exit(2)
	}
}