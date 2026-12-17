# 08-autonomo: Biblioteca UIDE
Programa en Go que gestiona el registro, busqueda, prestamo y devolucion de libros usando structs, slices, punteros y errores centinela.
Ejecucion: desde `08-autonomo`, correr `go run .`.
Salida: imprime los tres libros disponibles, `<nil>`, `libro no disponible`, `disponibles: 2`, `error: libro no encontrado`, `Atlas del mar (2015) - disponible` y `disponibles: 3`.
Decisiones de receptor: `Prestar`, `Devolver` y `Agregar` usan puntero (`*Libro`, `*Biblioteca`) porque modifican el estado original o el slice.
`Buscar` y `Disponibles` usan `*Biblioteca` para evitar copiar el slice de libros y devolver `&b.Libros[i]` directo al elemento real.
`String` usa receptor por valor (`Libro`) porque solo lee campos y permite formatear tanto valores como punteros.
Los errores `ErrNoDisponible` y `ErrNoEncontrado` se comparan con `errors.Is`.