# 04-taller2: Calculadora CLI con control de flujo (`switch`)

## Descripción
Programa en Go que funciona como calculadora de línea de comandos para realizar sumas (`+`), restas (`-`), multiplicaciones (`x` o `*`) y divisiones (`/`). Valida la cantidad de argumentos, la conversión numérica de los operandos, los operadores permitidos y la división entre cero, enviando mensajes claros por `stderr` y retornando códigos de salida específicos.

## Cómo ejecutar
Compilar y ejecutar desde la carpeta `04-taller2`:

    go build -o calc.exe .
    .\calc.exe <a> <operador> <b>

Significado de los códigos de salida:
- `0`: operación realizada con éxito.
- `1`: error de ejecución (operando no numérico, operador no soportado o división por cero).
- `2`: uso incorrecto (cantidad de argumentos distinta de 3).

## Pruebas realizadas

| # | Comando | Salida obtenida | Código de salida |
| :- | :--- | :--- | :-: |
| 1 | `.\calc.exe 12.5 x 4` | `12.5 x 4 = 50` | `0` |
| 2 | `.\calc.exe 7 - 10` | `7 - 10 = -3` | `0` |
| 3 | `.\calc.exe 9 / 2` | `9 / 2 = 4.5` | `0` |
| 4 | `.\calc.exe 2 "*" 3` | `2 * 3 = 6` | `0` |
| 5 | `.\calc.exe 9 / 0` | `error: división por cero` | `1` |
| 6 | `.\calc.exe 3 % 2` | `operador no soportado: "%"` | `1` |
| 7 | `.\calc.exe a + 1` | `los operandos deben ser números` | `1` |
| 8 | `.\calc.exe 5 +` | `uso: calc <a> <+|-|x|/> <b>` | `2` |

## Preguntas

### a) ¿Por qué conviene aceptar `x` además de `*` como operador? Explica qué hace la terminal con un `*` sin comillas y qué ocurrió en la tuya.
En terminales como Bash, Zsh o Git Bash, escribir `*` sin comillas activa la expansión de comodines (*globbing*), haciendo que la shell reemplace el asterisco por todos los nombres de archivos de la carpeta antes de pasar `os.Args` al programa, lo que altera `len(os.Args)` y dispara el error de uso (`os.Exit(2)`). En mi terminal (PowerShell en Windows), el `*` sin comillas se pasa literal sin expandirse, pero incluir `case "x", "*":` en `main.go` garantiza compatibilidad directa en cualquier terminal sin obligar al usuario a usar comillas.

### b) ¿Por qué se comprueba `b == 0` antes de dividir? ¿Qué crees que imprimiría tu programa si quitaras esa comprobación y ejecutaras `calc 9 / 0`?
Se comprueba `if b == 0` antes de ejecutar `r = a / b` porque la división entre cero no tiene un resultado numérico válido y debe notificarse como error con código `1`. Como `a` y `b` son variables de tipo `float64` (aritmética de punto flotante IEEE 754), Go no detiene el programa con un `panic` al dividir un flotante entre `0`, sino que produce el valor especial `+Inf` (infinito positivo); si quitara esa validación y ejecutara `calc 9 / 0`, imprimiría `9 / 0 = +Inf` y terminaría con código `0`.