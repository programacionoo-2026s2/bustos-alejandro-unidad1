package main

import "fmt"

type Direccion struct {
	Ciudad string
	Sector string
}

type Socio struct {
	ID       int
	Nombre   string
	Dir      Direccion
	Cuota    float64
	Activo   bool
}

func suspenderCopia(s Socio) {
	s.Activo = false
}

func suspender(s *Socio) {
	s.Activo = false
}

func main() {
	socios := []Socio{
		{ID: 1, Nombre: "Lucia", Dir: Direccion{Ciudad: "Guayaquil", Sector: "Centro"}, Cuota: 20.00, Activo: true},
		{ID: 2, Nombre: "Mateo", Dir: Direccion{Ciudad: "Samborondon", Sector: "Norte"}, Cuota: 25.50, Activo: true},
		{ID: 3, Nombre: "Elena", Dir: Direccion{Ciudad: "Guayaquil", Sector: "Sur"}, Cuota: 18.00, Activo: true},
	}

	suspenderCopia(socios[0])
	fmt.Printf("tras copia: %v\n", socios[0].Activo)

	suspender(&socios[0])
	fmt.Printf("tras puntero: %v\n", socios[0].Activo)

	for _, s := range socios {
		s.Cuota += 2.00
	}
	fmt.Printf("cuota de Mateo: %.2f\n", socios[1].Cuota)

	for i := range socios {
		socios[i].Cuota += 2.00
	}
	fmt.Printf("cuota de Mateo: %.2f\n", socios[1].Cuota)

	porID := make(map[int]Socio)
	for _, s := range socios {
		porID[s.ID] = s
	}

	m := porID[2]
	m.Activo = false
	porID[2] = m
	fmt.Printf("socio 2 activo: %v\n", porID[2].Activo)

	fmt.Printf("%s %s\n", porID[3].Dir.Ciudad, porID[3].Dir.Sector)

	var vacio Socio
	fmt.Printf("%+v\n", vacio)
}