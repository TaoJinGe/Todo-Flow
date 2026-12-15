[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.60/docs/releases/v0.2.60/README.ja.md)

# Todo Flow v0.2.60

La búsqueda ahora resalta **solo el resultado en el que estás**; «volver al primero» pasa al extremo derecho con etiqueta de texto.

## Correcciones

- **Se resaltaban todas las coincidencias y no se sabía cuál era la actual**: la v0.2.59 pasaba la palabra a todas las tarjetas, así que todas las que la contenían se volvían amarillas.
  - ahora solo la tarjeta del **resultado actual** recibe la palabra;
  - el resaltado se mueve con `‹` / `›` o `«` (verificado: buscar «验收» resalta solo el «验收» de `导入验收 001`; al pulsar siguiente pasa a la otra tarea).

## Mejoras

- **« 第一条» al extremo derecho**: el orden es `campo → 1/2 → ‹ → › → « 第一条`.
- **El botón lleva texto**: ya no es solo un icono; muestra «第一条 / 第一條 / First / Primero / 最初» según el idioma, con tooltip completo.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.60-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.60-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-0.2.60-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.60/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.60-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.60-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.59 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Solo cambian el alcance del resaltado y la posición/etiqueta del botón; datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Un solo resaltado: buscar «验收» (2 resultados) deja exactamente 1 `.search-mark` en la tarjeta `8f09b17d…`; al pulsar siguiente pasa a `2b9368b9…`, sigue habiendo 1.
- Posición del botón: el orden de hijos de la barra es `box → counter → icon(‹) → icon(›) → first-btn`, etiqueta «« 第一条».
- `vue-tsc`, build de producción, `gofmt`, `go vet`, `go test ./app/...` y 67 pruebas de vitest pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: resaltado en el cuerpo de la tarea (sigue sin implementarse; solo abre el detalle); salto de botones en ventanas estrechas; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.60)
