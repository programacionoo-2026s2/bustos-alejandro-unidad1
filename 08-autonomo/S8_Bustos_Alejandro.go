package main

import (
	"errors"
	"fmt"
)

var (
	ErrNoDisponible = errors.New("libro no disponible")
	ErrNoEncontrado = errors.New("libro no encontrado")
)

type Libro struct {
	Titulo     string
	Anio       int
	Disponible bool
}

type Biblioteca struct {
	Nombre string
	Libros []Libro
}

func (l *Libro) Prestar() error {
	if !l.Disponible {
		return ErrNoDisponible
	}
	l.Disponible = false
	return nil
}

func (l *Libro) Devolver() {
	l.Disponible = true
}

func (l Libro) String() string {
	estado := "prestado"
	if l.Disponible {
		estado = "disponible"
	}
	return fmt.Sprintf("%s (%d) - %s", l.Titulo, l.Anio, estado)
}

func (b *Biblioteca) Agregar(l Libro) {
	b.Libros = append(b.Libros, l)
}

func (b *Biblioteca) Buscar(titulo string) (*Libro, error) {
	for i := range b.Libros {
		if b.Libros[i].Titulo == titulo {
			return &b.Libros[i], nil
		}
	}
	return nil, ErrNoEncontrado
}

func (b *Biblioteca) Disponibles() []Libro {
	var res []Libro
	for _, l := range b.Libros {
		if l.Disponible {
			res = append(res, l)
		}
	}
	return res
}

func main() {
	bib := Biblioteca{Nombre: "Biblioteca UIDE"}
	bib.Agregar(Libro{Titulo: "Atlas del mar", Anio: 2015, Disponible: true})
	bib.Agregar(Libro{Titulo: "Cuentos de la luna", Anio: 2019, Disponible: true})
	bib.Agregar(Libro{Titulo: "Poemas del rio", Anio: 2021, Disponible: true})

	for _, l := range bib.Libros {
		fmt.Println(l.String())
	}

	libro, err := bib.Buscar("Atlas del mar")
	if err == nil {
		fmt.Println(libro.Prestar())
		fmt.Println(libro.Prestar())
	}

	fmt.Println("disponibles:", len(bib.Disponibles()))

	_, err = bib.Buscar("Mapas")
	if errors.Is(err, ErrNoEncontrado) {
		fmt.Println("error:", err)
	}

	if libro != nil {
		libro.Devolver()
	}

	fmt.Println(bib.Libros[0].String())
	fmt.Println("disponibles:", len(bib.Disponibles()))
}