package main

import "fmt"

type Autor struct {
	Nombre string
	Pais   string
}

type Libro struct {
	Titulo  string
	Paginas int
	Precio  float64
	Autor   Autor
}

func main() {
	l1 := Libro{Titulo: "Cuentos de la luna", Paginas: 180, Precio: 12.5}
	fmt.Printf("%+v\n", l1)

	l2 := Libro{"Atlas del mar", 320, 25, Autor{"Rosa Vega", "Peru"}}
	fmt.Printf("%+v\n", l2)
}