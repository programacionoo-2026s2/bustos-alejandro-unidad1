# Bitácora de Desarrollo - Unidad 1 (IFT 365)

Registro cronológico de avances, dificultades técnicas y soluciones aplicadas en el repositorio `bustos-alejandro-unidad1`.

---

## 01-taller1 · Configuración inicial y variables (`estudiante.go`)
- **Actividad:** Inicialización del primer módulo en Go (`go mod init`), declaración de variables con datos personales e impresión formateada en consola.
- **Resultado:** Ejecución correcta del programa base y sincronización inicial con el repositorio remoto en GitHub.

## 02-taller1 · Función `init()` y alcance de variables (`ejercicio1.go`)
- **Actividad:** Implementación de bloques `init()` previos a `main()` para inicializar estado y verificar el orden de ejecución en Go.
- **Error encontrado y solución:** La primera versión no respetaba la estructura esperada para la inicialización de variables. Se corrigió el orden de declaración y asignación dentro de `init()` antes de realizar el commit de actualización.

## 03-taller1 y 04-taller1 · Tipos de datos, cadenas y control de flujo
- **Actividad:** Resolución de ejercicios prácticos en Go sobre manejo de cadenas, conteo de runas con `unicode/utf8`, división de palabras con `strings.Fields` y estructuras condicionales.
- **Resultado:** Programas probados en consola y documentados en sus respectivos archivos `README.md`.

## 03-tarea1 · Ámbito de variables y sombreado (`suma.go`)
- **Actividad:** Análisis de variable shadowing y verificación estática con herramientas de diagnóstico de Go.
- **Error encontrado y solución:** Al intentar revisar el sombreado de variables en PowerShell, se escribió `shadow` como un comando independiente tras `go vet`, generando un error de cmdlet no reconocido[cite: 1]. Además, al copiar los comandos de Git se incluyeron comillas invertidas extra que bloquearon la terminal[cite: 1]. Se solucionó cancelando la entrada con `Ctrl + C` y ejecutando `git add .`, `git commit` y `git push` sin caracteres adicionales.

## 03-tarea2 · Permisos estilo UNIX con `iota` y operadores de bits (`permisos.go`)
- **Actividad:** Definición del tipo `Permiso uint8` y constantes desplazadas con `1 << iota` ordenadas según `chmod` (`Ejecutar = 1`, `Escribir = 2`, `Leer = 4`), implementando la función `describir` con `&` y modificando permisos mediante `|=` y `&^=`.
- **Error encontrado y solución:** Al pegar comandos desde bloques de código en la terminal de VS Code se copió el encabezado `bash` junto con comillas invertidas, provocando errores de sintaxis en PowerShell[cite: 3]. Se resolvió limpiando la línea de comandos y ejecutando únicamente los comandos puros de Git.

## 03-tarea3 · Conversor de unidades de almacenamiento (`main.go`)
- **Actividad:** Construcción incremental en 4 commits de una herramienta CLI que convierte entre `B`, `KB`, `MB` y `GB` (múltiplos de 1024), valida argumentos con `os.Args` y `strconv.ParseFloat`, normaliza unidades con `strings.ToUpper` y reporta errores por `os.Stderr` usando constantes de salida (`ErrUso = 1`, `ErrValor = 2`, `ErrUnidad = 3`).
- **Errores encontrados y soluciones:**
  1. **Código pegado en consola:** Durante la creación inicial de `main.go`, se pegó el código fuente de Go directamente en PowerShell en lugar del editor de archivos, generando un `ParserError`[cite: 5]. Se corrigió creando y editando `main.go` desde el Explorador de VS Code.
  2. **Ejecutable en Windows:** Al compilar con `go build -o convertir .`, Windows no reconocía el binario sin extensión al invocarlo desde PowerShell. Se solucionó compilando con `go build -o convertir.exe .` para ejecutar los 8 casos de prueba, verificar `$LASTEXITCODE` y eliminar posteriormente el `.exe` antes de subir los cambios al repositorio.
  ## 03-tarea4 · Modularización con paquetes e `internal/`
- **Avance 1 (Monolito):** Creación de `03-tarea4`, inicialización del módulo `tarea4` y prueba de referencia en `main.go`. Resultados obtenidos en los 8 casos: `2.00 MB` (0), `1024.00 MB` (0), `1.46 KB` (0), `512.00 KB` (0), error de valor (2), error negativo (2), unidad `TB` inválida (3) y argumentos incompletos (1).
- **Avance 2 (Paquete interno):** Creación de `internal/almacenamiento/almacenamiento.go` con las constantes exportadas (`B`, `KB`, `MB`, `GB`), funciones exportadas (`Bytes`, `Convertir`) y la función privada `redondear`. Verificado con `go doc ./internal/almacenamiento`.
- **Avance 3 (Refactorización de `main.go`):** Se importó `"tarea4/internal/almacenamiento"` en `main.go`, delegando la validación de unidades a `almacenamiento.Bytes` y el cálculo a `almacenamiento.Convertir`.
- **Error encontrado y solución:** Al probar el experimento de visibilidad invocando `almacenamiento.redondear(valor)` desde `main.go`, el compilador arrojó `undefined: almacenamiento.redondear` debido a que el identificador empieza con minúscula y no está exportado. Se resolvió restaurando la llamada pública `almacenamiento.Convertir(valor, bytesOrigen, bytesDestino)`.
## 03-tarea5 · Analizador de bytes, runas y subtítulos accesibles
- **Desarrollo:** Creación de `03-tarea5` con módulo `tarea5` y programa `main.go` que recorre cadenas UTF-8 con `range`, clasifica caracteres con `unicode` y `unicode/utf8`, cuenta palabras mediante la bandera `enPalabra` y valida el límite de 42 runas con constantes de salida (`ErrUso = 1`, `ErrVacio = 2`, `ErrLimite = 3`).
- **Error encontrado y solución:** Al ejecutar el caso sin comillas (`analizar hola mundo`), PowerShell dividió el texto en argumentos separados (`len(os.Args) == 3`) devolviendo el código `1` (`ErrUso`), comprobando la necesidad de encerrar el texto entre comillas. Además, para evitar el bloqueo de Control de aplicaciones de Windows sobre ejecutables locales en carpetas de usuario, se compiló temporalmente en `C:\ProgramData\analizar.exe` para verificar los 8 casos y revisar `$LASTEXITCODE`.

## 05-taller1 · Función variádica, resultados con nombre y error centinela
- **Avance 1:** Creación de `05-taller1`, inicialización del módulo `taller1`, declaración de `ErrSinDatos` y firma de `estadisticas` manejando `len(nums) == 0`.
- **Avance 2 y aprendizaje:** Implementación del cálculo con `min`, `max` y conversión `float64(len(nums))`, llamada con slice mediante el operador `notas...` y comprobación con `errors.Is(err, ErrSinDatos)`. Se verificó que nombrar las variables de retorno como `menor` y `mayor` evita tapar las funciones integradas `min` y `max` de Go.
## EJERCICIO 10 EVALUACION 1 · Función variádica `promedio` y manejo de `error`
- Implementación de `promedio(nums ...float64)` retornando `(float64, error)` con `errors.New("Sin datos")` cuando `len(nums) == 0`, y salida formateada a dos decimales con `%.2f`.
## 04-taller2 · Calculadora CLI con `switch` y manejo de errores
- Validación de cantidad de argumentos (`len(os.Args) != 4`) con salida en `os.Stderr` y código `os.Exit(2)`.
- Implementación completa con `strconv.ParseFloat`, `switch op := os.Args[2]; op`, validación `b == 0` antes de dividir y pruebas de los 8 casos de salida (`0`, `1` y `2`).
## 07-taller1 · Structs, punteros y anidación
- Definición de los structs `Autor` y `Libro` (con `Autor` anidado) y creación de `l1` por nombres de campo (mostrando valor cero vacío en `Autor`) y `l2` de forma posicional.
## 08-TAREA1G1 · Diagrama de clases VET-NEXUS (G1 Atención clínica)
- Modelado en PlantUML (`bustos-alejandro-G1.puml`) de `Tutor`, `Mascota`, `Cita` y `AtencionEvent`, las interfaces `AtencionRepository` y `SyncTransport` con sus realizaciones (`RepositorioLocal`, `TransporteSyncHTTP`), enumeraciones `EstadoOperacion` y `EstadoCita`, composición `Cita *-- AtencionEvent`, omisión de ID ajenos como atributos y las tres justificaciones en comentarios.

## 08-TAREA1-G2 · Diagrama de clases VET-NEXUS (G2 Inventario seguro)
- Modelado en PlantUML (`bustos-alejandro-G2.puml`) de `Articulo`, `Lote`, `Reserva`, `Movimiento`, `Outbox` y `EventoOutbox`, la interfaz `LotPolicy` cumplida por `PoliticaFIFO` y `PoliticaFEFO` (`..|>`), enumeraciones `EstadoOperacion` y `TipoMovimiento`, composición `Outbox *-- EventoOutbox`, `Reserva.CitaID` mantenido como atributo externo de G1, omisión de ID ajenos y del slice `Eventos`, y las tres justificaciones en comentarios.
## 08-autonomo · Sistema de préstamos Biblioteca UIDE
- Implementación en `S8_Bustos_Alejandro.go` de `Libro`, `Biblioteca`, errores centinela `ErrNoDisponible` y `ErrNoEncontrado` (verificados con `errors.Is`), receptores por puntero/valor y búsqueda por índice devolviendo `&b.Libros[i]`.
## 06-tarea1U2 · Ventas por categoría
- Implementación en `ventas.go` con `claves`, `recargar`, cálculo de totales, consulta comma-ok para `Lacteos`, eliminación con `delete` para totales `< 5` y `README.md` de 4 líneas.