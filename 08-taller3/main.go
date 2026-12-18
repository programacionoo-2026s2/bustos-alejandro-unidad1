package main

import (
	"errors"
	"fmt"
)

var ErrNoEncontrado = errors.New("producto no encontrado")
var ErrStockInsuficiente = errors.New("stock insuficiente")

type Producto struct {
	Codigo string
	Nombre string
	Precio float64
	Stock  int
}

func (p *Producto) Vender(n int) error {
	if n > p.Stock {
		return ErrStockInsuficiente
	}
	p.Stock -= n
	return nil
}

type Tienda struct {
	Nombre    string
	Productos []Producto
}

func (t *Tienda) Agregar(p Producto) {
	t.Productos = append(t.Productos, p)
}

func (t *Tienda) Buscar(codigo string) (*Producto, error) {
	for i := range t.Productos {
		if t.Productos[i].Codigo == codigo {
			return &t.Productos[i], nil
		}
	}
	return nil, ErrNoEncontrado
}

func main() {
	t := Tienda{Nombre: "Papeleria Sol"}
	t.Agregar(Producto{"P01", "Cuaderno", 2.5, 40})
	t.Agregar(Producto{"P04", "Tijera", 3.8, 15})
	fmt.Println(len(t.Productos))

	p, _ := t.Buscar("P04")
	fmt.Println(p.Vender(5), p.Stock)
	fmt.Println(t.Productos[1].Stock)

	_, err := t.Buscar("P99")
	fmt.Println(errors.Is(err, ErrNoEncontrado))
}