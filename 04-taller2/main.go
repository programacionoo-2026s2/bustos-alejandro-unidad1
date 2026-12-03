package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "uso: calc <a> <+|-|x|/> <b>")
		os.Exit(2)
	}

	a, errA := strconv.ParseFloat(os.Args[1], 64)
	b, errB := strconv.ParseFloat(os.Args[3], 64)
	if errA != nil || errB != nil {
		fmt.Fprintln(os.Stderr, "los operandos deben ser números")
		os.Exit(1)
	}

	var r float64
	switch op := os.Args[2]; op {
	case "+":
		r = a + b
	case "-":
		r = a - b
	case "x", "*":
		r = a * b
	case "/":
		if b == 0 {
			fmt.Fprintln(os.Stderr, "error: división por cero")
			os.Exit(1)
		}
		r = a / b
	default:
		fmt.Fprintf(os.Stderr, "operador no soportado: %q\n", op)
		os.Exit(1)
	}

	fmt.Printf("%g %s %g = %g\n", a, os.Args[2], b, r)
}