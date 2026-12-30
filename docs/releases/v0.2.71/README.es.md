[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.71/docs/releases/v0.2.71/README.ja.md)

# Todo Flow v0.2.71

Elimina el breve destello del tablero antiguo al volver a mostrar la ventana principal: ahora el tablero se restablece y se pinta mientras la ventana sigue visible; el frontend lo confirma y solo entonces el backend oculta la ventana. El primer fotograma al reabrir ya es el estado restablecido.

## Corrección

- **Causa raíz: WebView2 no vuelve a pintar mientras la ventana está oculta.** En v0.2.70 el DOM limpiaba el desplazamiento/búsqueda al ocultar, pero el último fotograma presentado seguía mostrando la posición antigua; al mostrar, WebView presentaba ese fotograma antes de actualizar, por lo que aún quedaba un destello o sensación de carga.
- **Corrección: restablecer y pintar antes de ocultar**:
  1. `HideWindow` ya no llama primero a `Window.Hide()`; emite `app:before-hide`.
  2. `useAppBootstrap` lo recibe y llama a `ui.requestBoardReset()`; BoardView lleva de inmediato el tablero al extremo izquierdo y la parte superior de cada columna y limpia búsqueda/filtros/resaltado.
  3. El frontend espera `nextTick` + dos fotogramas `requestAnimationFrame` (para que el fotograma restablecido se pinte) y envía `app:hide-ready`.
  4. `ConfirmHide()` oculta solo tras esa confirmación; a los 200ms sin confirmación se oculta por fallback.
- Con `window.resetBoardOnShow` desactivado, la ventana se oculta de inmediato y conserva su estado; minimizar a la bandeja usa la misma ruta `hideWindow(false)`. Valores por defecto, interruptor y otras funciones no cambian.

## Notas de actualización

- Al actualizar desde v0.2.63–v0.2.70 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas: se reutiliza la carpeta de instalación existente; v0.2.71 no añade nuevas migraciones de datos.
- **Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado)**: el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones.

> **Copia de seguridad antes de actualizar (si quieres conservar los datos de etiquetas antiguas)**: en v0.2.62 o anterior, abre Ajustes → Datos, pulsa «Crear copia ahora», pulsa «Verificar» para esa copia en la lista y guarda otra copia del archivo `.db` generado (en otra carpeta o en la nube).
>
> **Restaurar una copia de seguridad no recupera etiquetas utilizables**: v0.2.71 aún no ofrece interfaz de etiquetas ni agrupación por etiquetas; aunque restaures una copia anterior a la actualización, las etiquetas antiguas no se podrán usar en la aplicación. Esta nota no promete ninguna ruta de degradación ni de recuperación. Consulta [la nota de copia de seguridad previa a la actualización de v0.2.63](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).

- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.71-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.71-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-0.2.71-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.71/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.71-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.71-windows-amd64-setup.exe /S`.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- `HideWindow()`/`ShowWindow()` reales (llamadas enlazadas por CDP, no eventos de visibilidad simulados) con registro `requestAnimationFrame`: antes de ocultar aún se veía el estado antiguo (`scrollLeft≈5.6`, primer `scrollTop=200`, consulta «导入», 1 resaltado); después, con `document.hidden=false`, apareció un fotograma restablecido (`scrollLeft=0`, todos los `scrollTop=0`, búsqueda vacía, sin filtros ni resaltado); mientras estaba oculto no hubo fotogramas; el primer fotograma rAF tras `ShowWindow()` ya estaba restablecido.
- El mismo flujo con `window.resetBoardOnShow=false`: sin evento de restablecimiento, se conservaron `scrollTop=200`, la consulta, el filtro y el resaltado al ocultar y mostrar.
- `go vet ./...`, `go test ./...`, `gofmt -l`, `vue-tsc --noEmit`, `npx vitest run` (76 pruebas), `npm run build`, `go test ./tools/releasecheck` pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: la apariencia a simple vista sin DevTools/CDP (rAF confirma que el último fotograma antes de ocultar ya estaba restablecido); una ventana real de candidatos del IME; un reinicio real; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.71)
