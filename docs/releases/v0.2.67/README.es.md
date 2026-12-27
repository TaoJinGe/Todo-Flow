[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.67/docs/releases/v0.2.67/README.ja.md)

# Todo Flow v0.2.67

Los títulos de grupo de las columnas ya no se cortan por el límite de 160px: ahora usan todo el ancho restante de la columna y solo muestran puntos suspensivos cuando de verdad no caben. También se quitó el «+» redundante de la cabecera.

## Correcciones

- **El título se truncaba aunque sobrara espacio**: `board-column.css` tenía `.name { max-width: 160px }`, dejando una zona vacía a la derecha en una columna de 320px.
  - se quita `max-width` y se usa `flex: 1 1 auto; min-width: 0`, de modo que la caja del título ocupa todo el ancho restante tras el contador y el menú;
  - la insignia de cantidad y el menú `⋯` usan `flex: none` y quedan fijados a la derecha sin comprimirse;
  - se mantienen `overflow: hidden; text-overflow: ellipsis; white-space: nowrap`, así que los puntos suspensivos solo aparecen cuando el título supera el ancho disponible; los títulos cortos no se recortan.
- **Se quita el «+» de la cabecera**: la columna ya tiene una fila completa de «Añadir tarea»; el signo de la cabecera era redundante y ocupaba espacio. Añadir tareas dentro de la columna funciona igual que antes.
- Solo cambian plantilla y CSS del frontend; datos, esquema y protocolo de sincronización no cambian.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.67-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.67-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-0.2.67-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.67/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.67-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.67-windows-amd64-setup.exe /S`.

## Notas de actualización

- Al actualizar desde v0.2.63–v0.2.66 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas: se reutiliza la carpeta de instalación existente; v0.2.67 no añade nuevas migraciones de datos.
- **Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado)**: el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones.

> **Copia de seguridad antes de actualizar (si quieres conservar los datos de etiquetas antiguas)**: en v0.2.62 o anterior, abre Ajustes → Datos, pulsa «Crear copia ahora», pulsa «Verificar» para esa copia en la lista y guarda otra copia del archivo `.db` generado (en otra carpeta o en la nube).
>
> **Restaurar una copia de seguridad no recupera etiquetas utilizables**: v0.2.67 aún no ofrece interfaz de etiquetas ni agrupación por etiquetas; aunque restaures una copia anterior a la actualización, las etiquetas antiguas no se podrán usar en la aplicación. Esta nota no promete ninguna ruta de degradación ni de recuperación. Consulta [la nota de copia de seguridad previa a la actualización de v0.2.63](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).
- Nota: las correcciones anteriores (inicio silencioso, estilo de ventana al abrir, títulos en los avisos) ya están en sus versiones respectivas; esta versión solo cambia la cabecera de columna.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Mediciones CDP (columna de 320px, izquierda 60 / derecha 380):
  - Antes: la caja `.name` de título corto medía 93px con tope de 160px; la cabecera tenía 1 botón `.add`.
  - Después: la caja `.name` mide 246px (67→313), contador 325–341, menú `⋯` 347–370, alineado al relleno derecho de la columna; `.col-head .add` es **0**.
  - Título largo inyectado: `clientWidth=246`, `scrollWidth=622`, `text-overflow: ellipsis` calculado y puntos suspensivos visibles; al restaurar el título corto `scrollWidth<=clientWidth`, sin puntos suspensivos.
- Captura real de la ventana: el título largo usa el ancho disponible de la cabecera y solo se corta si hace falta, el contador y el menú quedan a la derecha, no hay «+» en la fila del título y la entrada «Añadir tarea» sigue en la columna.
- `vue-tsc --noEmit`, 67 pruebas de vitest, build de producción, `gofmt`, `go vet ./app/...` y `go test ./app/...` pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: otras escalas de pantalla / columnas muy estrechas; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.67)
