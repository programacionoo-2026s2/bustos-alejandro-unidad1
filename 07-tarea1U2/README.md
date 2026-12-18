# 07-tarea1U2: Socios del club deportivo
Modela socios con `Direccion` y `Socio`, prueba copia vs. puntero, recorridos `range`, reasignación en `map[int]Socio` y valor cero; ejecutar con `go run .`.
1. Copia y puntero: `suspenderCopia` recibe una copia por valor y no altera `socios[0].Activo` (`true`); `suspender` recibe `*Socio` y modifica el original (`false`).
2. Recorrido con range: `for _, s := range socios` opera sobre copias, por eso Mateo sigue en `25.50`; `for i := range socios` edita `socios[i].Cuota` y sube a `27.50`.
3. Struct en un map: `cannot assign to struct field porID[2].Activo in map` (no direccionable); copiar `m := porID[2]`, mutar `m.Activo = false` y reasignar `porID[2] = m` funciona.
4. Anidación y valor cero: `%+v` imprime `{ID:0 Nombre: Dir:{Ciudad: Sector:} Cuota:0 Activo:false}`; `Dir` va embebido por valor, así que muestra sus campos vacíos sin error.