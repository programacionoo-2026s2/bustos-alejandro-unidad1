# 07-taller1: Structs, punteros y structs anidados

## Descripción
Programa en Go que modela el catálogo de una librería usando dos structs: `Autor` (`Nombre` y `Pais`) y `Libro` (`Titulo`, `Paginas`, `Precio` y el campo anidado `Autor`). Crea dos libros (uno por nombres de campo y otro de forma posicional), modifica un campo directo, compara el efecto de aplicar un descuento recibiendo una copia (`Libro`) frente a un puntero (`*Libro`), y finalmente asigna el autor faltante e imprime ambos registros.

## Cómo ejecutar
Desde la carpeta `07-taller1`, ejecutar:

    go run .

Qué imprime cada línea:
1. `l1` con `%+v` creado por nombres de campo sin autor (`Autor` queda con cadenas vacías `""`, su valor cero).
2. `l2` con `%+v` creado de forma posicional con todos sus campos y autor completo.
3. Título y nuevo precio de `l1` tras ejecutar `l1.Precio = 10`.
4. Precio de `l2` después de llamar a `aplicarDescuentoCopia(l2, 20)` (se mantiene en `25`).
5. Precio de `l2` después de llamar a `aplicarDescuento(&l2, 20)` (baja a `20`).
6. Datos de `l1` accediendo al struct anidado (`l1.Autor.Nombre` y `l1.Autor.Pais`) luego de asignarle autora.
7. Datos de `l2` accediendo al struct anidado (`l2.Autor.Nombre` y `l2.Autor.Pais`).

## Pruebas realizadas

Salida obtenida con `go run .`:

    {Titulo:Cuentos de la luna Paginas:180 Precio:12.5 Autor:{Nombre: Pais:}}
    {Titulo:Atlas del mar Paginas:320 Precio:25 Autor:{Nombre:Rosa Vega Pais:Peru}}
    Cuentos de la luna 10
    copia: 25
    puntero: 20
    Cuentos de la luna de Ana Mora (Chile)
    Atlas del mar de Rosa Vega (Peru)

Prueba de error (paso 10, quitando `&` en `aplicarDescuento(l2, 20)` y ejecutando `go build`):

    # taller1
    .\main.go:38:19: cannot use l2 (variable of type Libro) as *Libro value in argument to aplicarDescuento

## Preguntas

### a) ¿Por qué después de `aplicarDescuentoCopia(l2, 20)` el precio sigue en `25` y después de `aplicarDescuento(&l2, 20)` baja a `20`?
En `func aplicarDescuentoCopia(l Libro, pct float64)`, el parámetro `l` es un struct por valor, así que Go le entrega a la función una copia independiente de `l2`. Cuando se ejecuta `l.Precio -= l.Precio * pct / 100`, solo baja el precio de esa copia temporal y se descarta al terminar la función; por eso `l2.Precio` sigue valiendo `25`. En cambio, `func aplicarDescuento(l *Libro, pct float64)` recibe un puntero (`*Libro`) y al llamarla con `&l2` le paso la dirección de memoria del libro original. Dentro de la función Go desreferencia `l.Precio` automáticamente y modifica directamente el dato real de `l2`, dejando su precio en `20`.

### b) ¿Qué mensaje te da Go si llamas `aplicarDescuento(l2, 20)` sin el `&`, y qué te dice ese mensaje sobre lo que espera la función?
Go no compila y muestra: `cannot use l2 (variable of type Libro) as *Libro value in argument to aplicarDescuento`. Ese mensaje indica que Go es estrictamente tipado: la función fue declarada esperando un puntero de tipo `*Libro` (una dirección de memoria), no un valor `Libro` completo, y Go no convierte automáticamente un valor en puntero al pasarlo como argumento. Para cumplir con la firma de la función hay que anteponer `&` en `aplicarDescuento(&l2, 20)`.