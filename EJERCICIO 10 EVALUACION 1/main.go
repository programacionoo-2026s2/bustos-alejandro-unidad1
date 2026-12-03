package main

import (
	"errors"
	"fmt"
)

func promedio(nums ...float64) (float64, error) {
	if len(nums) == 0 {
		return 0, errors.New("Sin datos")
	}
	suma := 0.0
	for _, n := range nums {
		suma += n
	}
	return suma / float64(len(nums)), nil
}

func main() {
	p, err := promedio(8, 9, 5, 7)
	if err == nil {
		fmt.Printf("%.2f\n", p)
	}
	_, err = promedio()
	if err != nil {
		fmt.Println(err)
	}
}
