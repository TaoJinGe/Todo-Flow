[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.61/docs/releases/v0.2.61/README.ja.md)

# Todo Flow v0.2.61

Abrir una tarea ya no cuenta para el orden por uso; solo cuentan **crear / completar / editar / eliminar**.

## Correcciones

- **Solo mirar una tarea llevaba su columna al principio**: el orden por uso contaba «abrir el detalle» como uso, así que al navegar por el tablero esa columna sumaba cada vez y saltaba a la izquierda tras unos clics.
  - **abrir el detalle ya no cuenta nunca**;
  - solo cuentan las acciones que cambian datos: **crear, completar/descompletar, editar, eliminar**;
  - la regla de orden no cambia: más usada primero, de izquierda a derecha; los empates mantienen el orden manual.
- El conteo vive ahora en un único lugar (`composables/useListUsage.ts`) en vez de `BoardView`, así las ediciones y borrados hechos en otros sitios también cuentan desde la capa de datos.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.61-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.61-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-0.2.61-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.61/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.61-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.61-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.60 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Solo cambia el disparador del conteo; datos y protocolo siguen igual. Los contadores históricos se conservan (puedes desactivar el orden con «Ordenar por uso»).
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Abrir el detalle no cuenta: `localStorage["tf.listUsage"]` es idéntico antes y después de abrir una tarjeta (`changedByView: false`).
- Completar sí cuenta: al pulsar la casilla esa columna subió de 4 a 5; después del test se restauraron estado y contadores.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: atribución exacta de columna al editar/eliminar con agrupación por sección o etiqueta (se cuenta por lista, exacto en agrupación por lista); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.61)
