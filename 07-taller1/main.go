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

func aplicarDescuentoCopia(l Libro, pct float64) {
	l.Precio -= l.Precio * pct / 100
}

func aplicarDescuento(l *Libro, pct float64) {
	l.Precio -= l.Precio * pct / 100
}

func main() {
	l1 := Libro{Titulo: "Cuentos de la luna", Paginas: 180, Precio: 12.5}
	fmt.Printf("%+v\n", l1)

	l2 := Libro{"Atlas del mar", 320, 25, Autor{"Rosa Vega", "Peru"}}
	fmt.Printf("%+v\n", l2)

	l1.Precio = 10
	fmt.Println(l1.Titulo, l1.Precio)

	aplicarDescuentoCopia(l2, 20)
	fmt.Println("copia:", l2.Precio)

	aplicarDescuento(&l2, 20)
	fmt.Println("puntero:", l2.Precio)

	l1.Autor = Autor{Nombre: "Ana Mora", Pais: "Chile"}
	fmt.Printf("%s de %s (%s)\n", l1.Titulo, l1.Autor.Nombre, l1.Autor.Pais)
	fmt.Printf("%s de %s (%s)\n", l2.Titulo, l2.Autor.Nombre, l2.Autor.Pais)
}