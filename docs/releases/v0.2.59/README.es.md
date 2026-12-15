[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.59/docs/releases/v0.2.59/README.ja.md)

# Todo Flow v0.2.59

Las coincidencias ahora **resaltan los caracteres encontrados** (fondo amarillo claro) en lugar de contornear la tarjeta entera, y la barra de búsqueda añade un botón **« volver al primer resultado**.

## Mejoras

- **Resaltar el texto real**: antes se contorneaba toda la tarjeta y no se veía qué caracteres coincidían. Ahora solo el **fragmento encontrado** va dentro de un `<mark>` con fondo amarillo claro:
  - se marcan las coincidencias en los títulos de las tarjetas (todas);
  - los enlaces, el cuerpo y el resto del texto no se tocan;
  - en tema oscuro se usa amarillo más brillante con texto oscuro.
- **`«` volver al primer resultado**: botón nuevo antes de `1/12 ‹ ›`; vuelve al primer resultado. Solo se habilita cuando hay resultados.
- Hacer clic fuera del buscador sigue **saliendo del estado de resaltado** (los fondos amarillos desaparecen) manteniendo la búsqueda.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.59-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.59-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-0.2.59-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.59/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.59-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.59-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.58 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Solo cambia la presentación del resaltado y se añade un botón; datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Resaltado de texto: buscar «看板» genera `<mark class="search-mark">看板</mark>` con fondo calculado `rgba(255, 214, 10, 0.42)`; la clase antigua `.card.search-hit` aparece **0** veces (eliminada).
- Varias coincidencias: buscar «验收» devuelve 2 resultados y se marca «验收» en los títulos.
- Clic para salir: hacer clic en una tarjeta deja `.search-mark` en 0.
- Botón `«`: contador `1/2` → siguiente `2/2` → «volver al primero» vuelve a `1/2`.
- `vue-tsc`, build de producción, `gofmt`, `go vet`, `go test ./app/...` y 67 pruebas de vitest pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: resaltado dentro del cuerpo de la tarea (esta versión solo marca títulos; las coincidencias de cuerpo abren el detalle); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.59)
