# 08-taller3: Tienda con Agregar y Buscar

## Respuestas

1. **De UML a Go.** Se agregó el puntero `*` en `*Producto` y el segundo valor de retorno `error`. El puntero permite devolver la referencia al producto real dentro de la tienda (para modificar su stock con `Vender`), y `error` permite informar de forma explícita con `ErrNoEncontrado` cuando el código buscado no existe.

2. **Puntero al elemento.** `t.Productos[1].Stock` cambió a `10` porque `Buscar` devuelve `&t.Productos[i]`, que apunta directamente al elemento original guardado en el slice. Si `Buscar` usara `for _, p := range` y devolviera `&p`, apuntaría a una copia temporal del bucle y `t.Productos[1].Stock` habría seguido en `15`.

3. **Valor o puntero.** `Agregar` usa receptor por puntero `(t *Tienda)` porque `append` puede devolver una nueva cabecera de slice (con nueva longitud y capacidad). Si usara receptor por valor, `t.Productos = append(...)` solo modificaría una copia de `Tienda` y el slice original quedaría vacío.