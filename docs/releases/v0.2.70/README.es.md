[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.70/docs/releases/v0.2.70/README.ja.md)

# Todo Flow v0.2.70

Corrige dos problemas de búsqueda de v0.2.69: las coincidencias en el contenido ya no abren automáticamente el detalle de la tarea; localizan y resaltan la tarjeta de tarea. La búsqueda ya no salta mientras hay una composición activa del método de entrada y localiza solo tras 600ms sin escribir. El restablecimiento del tablero ahora ocurre **mientras la ventana está oculta**, así que al reabrir ya se ve el estado restablecido sin un parpadeo visible.

## Correcciones

- **Las coincidencias en contenido ya no abren el detalle automáticamente**: en v0.2.69 una coincidencia de contenido llamaba a `tasks.select()` y abría el detalle. Ahora tanto la localización en vivo como anterior/siguiente solo desplazan hasta la tarjeta de tarea y le añaden un marco amarillo `.card.search-hit`; **haces clic tú mismo en la tarjeta** para abrir el detalle y leer el contenido.
- **Sin saltos por cada carácter ni durante el IME**: mientras hay una composición del método de entrada (`compositionstart` → `compositionend`) no se busca ni se mueve nada; al terminar la composición o la última entrada espera 600ms antes de localizar el primer resultado. Enter sigue localizando de inmediato; hacer clic fuera del área de búsqueda cancela el temporizador pendiente y limpia la búsqueda.
- **El restablecimiento del tablero se completa estando oculto**: el restablecimiento de `window.resetBoardOnShow` (Ajustes → Comportamiento de la ventana → «Restablecer el tablero al volver a mostrarlo», activado por defecto) ahora se ejecuta cuando `ui.windowHidden` pasa de false a true (justo al ocultarse la ventana principal): limpia la búsqueda, filtros y resaltado, lleva el desplazamiento horizontal al extremo izquierdo y todas las columnas arriba. Al reabrir ya se ve el estado restablecido, sin parpadeo posterior. Desactivar la opción sigue conservando el desplazamiento y la búsqueda anteriores.

## Notas de actualización

- Al actualizar desde v0.2.63–v0.2.69 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas: se reutiliza la carpeta de instalación existente; v0.2.70 no añade nuevas migraciones de datos.
- **Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado)**: el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones.

> **Copia de seguridad antes de actualizar (si quieres conservar los datos de etiquetas antiguas)**: en v0.2.62 o anterior, abre Ajustes → Datos, pulsa «Crear copia ahora», pulsa «Verificar» para esa copia en la lista y guarda otra copia del archivo `.db` generado (en otra carpeta o en la nube).
>
> **Restaurar una copia de seguridad no recupera etiquetas utilizables**: v0.2.70 aún no ofrece interfaz de etiquetas ni agrupación por etiquetas; aunque restaures una copia anterior a la actualización, las etiquetas antiguas no se podrán usar en la aplicación. Esta nota no promete ninguna ruta de degradación ni de recuperación. Consulta [la nota de copia de seguridad previa a la actualización de v0.2.63](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).

- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.70-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.70-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-0.2.70-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.70/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.70-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.70-windows-amd64-setup.exe /S`.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- CDP (ventana visible): al escribir «导入» con solo Tareas no hay resaltado/tarjeta de coincidencia a 100ms, y a 800ms aparecen `1/2` y la tarjeta; tras `compositionstart`, escribir `CSV` no muestra consulta/resaltado/posición ni a 100ms ni a 800ms; a 100ms de `compositionend` aún no está localizado, y a 800ms es `1/1` con `.card.search-hit` = «导入验收 001» y el detalle sigue cerrado; pointerdown+clic manual abre el detalle y limpia la búsqueda; Enter localiza en 80ms; hacer clic fuera mantiene la búsqueda limpia tras 700ms (temporizador cancelado).
- Restablecimiento al ocultar: con `scrollLeft` 150.4, primera columna `scrollTop` 200, consulta «导入» y Tableros+Tareas marcados (`1/4`, resaltado), **solo** al emitir `app:visibility(false)` ya se lee `scrollLeft=0`, todos los `scrollTop=0`, input vacío, sin filtros ni resaltado; al emitir también true el estado permanece restablecido. Con `window.resetBoardOnShow=false`, el mismo escenario conserva todo el estado de desplazamiento y búsqueda tras ocultar y mostrar.
- `go vet ./...`, `go test ./...`, `gofmt -l`, `vue-tsc --noEmit`, `npx vitest run` (76 pruebas), `npm run build`, `go test ./tools/releasecheck` pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: una ventana real de candidatos del IME (se sintetizaron eventos de composición); restablecer tras gestos reales de arrastre de ratón/táctil/Shift+rueda; un reinicio real; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.70)
