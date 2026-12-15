[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.58/docs/releases/v0.2.58/README.ja.md)

# Todo Flow v0.2.58

El buscador se desplaza 8px más a la derecha para alinear su borde izquierdo con las **tarjetas y la fila de añadir tarea** de la columna.

## Correcciones

- **Seguía ~8px a la izquierda del contenido de la columna**: la versión anterior se alineaba con la caja exterior (`.column`), pero la columna tiene relleno interno (`col-head` 4px + `col-body` 8px), así que tarjetas, fila de añadir y título empiezan más a la derecha.
  - el desplazamiento pasó de `left: 10px` a `left: 18px`;
  - medido: borde del buscador = tarjeta = fila de añadir = **68px** (ventana de 1920).

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.58-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.58-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-0.2.58-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.58/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.58-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.58-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.57 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Solo cambia el desplazamiento de 8px del buscador; lógica y datos siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Medido: buscador 68px, tarjeta 68px, fila de añadir 68px, `aligned = true`.
- `vue-tsc`, build de producción, `gofmt`, `go vet`, `go test ./app/...` y 67 pruebas de vitest pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: el aspecto con otros anchos de columna o tamaños de fuente; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.58)
