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