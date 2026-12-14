[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.46/docs/releases/v0.2.46/README.ja.md)

# Todo Flow v0.2.46

Hay un buscador nuevo en la parte superior del tablero: encuentra tareas por título o cuerpo, salta directamente a esa tarjeta en esa columna y recorre varias coincidencias.

## Novedades

- **Buscador superior** (zona vacía de arriba a la izquierda del tablero): al escribir se buscan **títulos** y **texto del cuerpo** (los marcadores internos `[[tf:id]]` se eliminan antes de comparar).
- **Salto automático**: al encontrar algo, el tablero se desplaza horizontalmente a esa columna y verticalmente a esa tarjeta, que queda resaltada 1,6 s; si la coincidencia está en el cuerpo, se abre el panel de detalles.
- **Varias coincidencias**: muestra `actual/total`; usa ‹ › o `Enter` / `Shift+Enter` para avanzar; `Esc` limpia.
- La búsqueda solo abarca las columnas visibles del tablero y nunca modifica datos.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.46-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-0.2.46-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.46-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-0.2.46-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.46/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.46-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.46-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.45 o anterior: instala encima; los datos no se tocan.
- Solo se añaden la interfaz de búsqueda y la lógica de coincidencia local; los datos y el protocolo no cambian.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Coincidencia en título: buscar «看板列任务» mostró `1/1` y la tarjeta recibió el resaltado `search-hit`.
- Coincidencia en cuerpo: a una tarea temporal se le puso el cuerpo «这是一段正文内容用于搜索验证»; buscar «正文内容» mostró `1/1`, resaltó la tarjeta y abrió el panel de detalles.
- Sin resultados: un término inexistente muestra `0/0` y no navega.
- La tarea temporal y su cuerpo se eliminaron y el buscador se vació.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: latencia de búsqueda con cientos de tareas; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.46)
