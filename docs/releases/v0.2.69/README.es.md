[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.69/docs/releases/v0.2.69/README.ja.md)

# Todo Flow v0.2.69

La búsqueda es más precisa y reabrir la ventana principal queda más limpio: ahora tiene filtros multiopción de **tableros / tareas / contenido** y localiza resultados mientras escribes; al volver a mostrarse la ventana principal, el tablero vuelve al extremo izquierdo y a la parte superior y limpia la búsqueda, y este restablecimiento se puede desactivar.

## Novedades y mejoras

- **Tres botones de filtro** a la derecha del buscador: «Tableros» (títulos de columna de tablero/sección), «Tareas» (títulos de tarea) y «Contenido» (notas de la tarea). Se pueden marcar varios a la vez; con al menos uno marcado, escribir busca en tiempo real y salta automáticamente al primer resultado, sin pulsar Enter.
- **Orden por prioridad**: con varios filtros marcados, el orden es **títulos de columna del tablero → títulos de tarea → contenido de tarea**. Anterior/siguiente, volver al primero y el contador funcionan sobre los resultados filtrados; una coincidencia de columna desplaza hasta la columna y resalta el texto coincidente en su título.
- **Clic fuera del área de búsqueda para limpiar**: pulsar en un espacio vacío, cualquier tarjeta de tarea, la barra lateral o cualquier otra parte de la interfaz limpia al instante el buscador, desmarca los tres filtros y quita el resaltado de búsqueda.
- **Restablecer el tablero al volver a mostrarlo**: nuevo ajuste «Restablecer el tablero al volver a mostrarlo» en Ajustes → Comportamiento de la ventana, **activado por defecto**. Cada vez que la ventana principal vuelve a mostrarse tras ocultarse (atajo global, clic en la bandeja, cualquier entrada), el tablero se desplaza al extremo izquierdo, cada columna vuelve arriba y se limpian la búsqueda, los filtros y el resaltado. Desactívalo para conservar la posición de desplazamiento y la búsqueda anteriores.

## Notas de actualización

- Al actualizar desde v0.2.63–v0.2.68 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas: se reutiliza la carpeta de instalación existente; v0.2.69 no añade nuevas migraciones de datos.
- **Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado)**: el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones.

> **Copia de seguridad antes de actualizar (si quieres conservar los datos de etiquetas antiguas)**: en v0.2.62 o anterior, abre Ajustes → Datos, pulsa «Crear copia ahora», pulsa «Verificar» para esa copia en la lista y guarda otra copia del archivo `.db` generado (en otra carpeta o en la nube).
>
> **Restaurar una copia de seguridad no recupera etiquetas utilizables**: v0.2.69 aún no ofrece interfaz de etiquetas ni agrupación por etiquetas; aunque restaures una copia anterior a la actualización, las etiquetas antiguas no se podrán usar en la aplicación. Esta nota no promete ninguna ruta de degradación ni de recuperación. Consulta [la nota de copia de seguridad previa a la actualización de v0.2.63](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).

- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.69-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.69-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-0.2.69-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.69/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.69-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.69-windows-amd64-setup.exe /S`.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Pruebas unitarias: 8 casos de `boardSearch` cubren prioridad tablero→tarea→contenido, filtros multiopción, una tarea con título y contenido coincidentes en capas separadas, eliminación de marcadores de subtareas y división de resaltados; `npx vitest run` pasa 76 pruebas.
- Ejecución CDP: al escribir «导入» sin filtros solo aparece «Selecciona primero un ámbito»; con solo «Tableros» el contador es `1/2` y se resalta el título de columna «导入清单»; al añadir «Tareas» queda `1/4`, siguiente va al segundo título de columna y luego a un resaltado de título de tarea; al marcar todos los filtros el contador vuelve a `1/4` y al primer resultado; un pointerdown sobre una tarjeta limpia `input.value`, los tres filtros y todos los `.search-mark`.
- Prueba de restablecimiento: con `scrollLeft=150.4`, una columna `scrollTop=200`, consulta «导入» y Tableros+Tareas marcados, un evento `app:visibility(false→true)` dejó `scrollLeft=0`, todos los `scrollTop=0`, búsqueda vacía, filtros sin marcar y sin resaltado; con `window.resetBoardOnShow=false` ese mismo paso conservó todo el estado de desplazamiento y búsqueda. La opción «Restablecer el tablero al volver a mostrarlo» y su descripción se ven en Ajustes de ventana.
- `gofmt`, `go vet ./...`, `go test ./...`, `vue-tsc --noEmit` y el build de producción pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: el restablecimiento tras cada gesto real de arrastre con ratón / Shift+rueda / panel táctil (la lógica se verificó fijando `scrollLeft`/`scrollTop` reales por CDP); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.69)
