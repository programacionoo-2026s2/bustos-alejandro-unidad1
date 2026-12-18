package main

import (
	"fmt"
	"sort"
)

func claves(m map[string][]float64) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func recargar(montos []float64, extra float64) {
	for i := range montos {
		montos[i] += extra
	}
}

func main() {
	categorias := []string{"Bebidas", "Snacks", "Bebidas", "Aseo", "Snacks", "Bebidas", "Aseo", "Snacks", "Bebidas"}
	montos := []float64{2.50, 1.20, 3.00, 4.75, 0.90, 2.00, 6.25, 1.50, 1.75}

	ventas := make(map[string][]float64)
	for i, c := range categorias {
		ventas[c] = append(ventas[c], montos[i])
	}

	orden := claves(ventas)
	for _, c := range orden {
		fmt.Printf("%s: %d ventas\n", c, len(ventas[c]))
	}

	totales := make(map[string]float64)
	for _, c := range orden {
		var suma float64
		for _, m := range ventas[c] {
			suma += m
		}
		totales[c] = suma
	}

	var mayorCat string
	mayorMonto := -1.0
	for _, c := range orden {
		fmt.Printf("total %s: %.2f\n", c, totales[c])
		if totales[c] > mayorMonto {
			mayorMonto = totales[c]
			mayorCat = c
		}
	}
	fmt.Printf("mayor: %s %.2f\n", mayorCat, mayorMonto)

	recargar(ventas["Aseo"], 0.25)
	fmt.Printf("Aseo con recargo: %v\n", ventas["Aseo"])

	if _, ok := ventas["Lacteos"]; !ok {
		fmt.Println("Lacteos no existe")
	}

	for c, t := range totales {
		if t < 5 {
			delete(ventas, c)
			delete(totales, c)
		}
	}

	restantes := claves(ventas)
	fmt.Printf("categorias: %d %v\n", len(ventas), restantes)
}