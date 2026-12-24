[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.63/docs/releases/v0.2.63/README.ja.md)

# Todo Flow v0.2.63

La función de etiquetas se ha **eliminado por completo**, como pediste: tras actualizar, las etiquetas importadas desaparecen y no se pierde ninguna tarea.

## Qué cambia

- **Tarjetas y filas**: ya no se muestran los chips de etiqueta.
- **Detalle de tarea**: se elimina toda el área de etiquetas; no hay «Nueva etiqueta» junto a la fecha.
- **Añadido rápido**: ya no extrae `#etiqueta` del título.
- **Importación** (CSV de TickTick, etc.): sigue importando listas, secciones, tareas, subtareas y fechas, pero **no crea etiquetas**.
- **Agrupación del tablero**: desaparece la opción «agrupar por etiqueta».
- **Ajustes → Campos de tarjeta**: solo quedan fecha / prioridad / progreso de subtareas.
- **Datos existentes**: se ejecuta una limpieza única al actualizar
  - `DELETE FROM task_tags;`
  - `DELETE FROM tags;`
  - y las listas agrupadas por etiqueta pasan a «por sección».

  **Tareas, listas, secciones, subtareas, fechas y recordatorios no se tocan.**

> **Copia de seguridad antes de actualizar (solo si quieres conservar las etiquetas antiguas)**: abre Ajustes → Datos con v0.2.62 o anterior, pulsa «Crear copia ahora», pulsa «Verificar» sobre ese archivo en la lista de copias y guarda otra copia del archivo `.db` generado (en otra carpeta o en la nube).
>
> **Restaurar una copia no devuelve etiquetas utilizables**: al abrir por primera vez, v0.2.63 elimina las etiquetas existentes y sus vínculos con las tareas; restaurar una copia anterior a la actualización en v0.2.63 tampoco recupera etiquetas utilizables: esta versión eliminó la interfaz de etiquetas y su agrupación, así que las etiquetas restauradas no se ven ni se pueden usar. Esta nota no promete ninguna ruta de degradación ni de recuperación.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.63-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.63-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-0.2.63-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.63/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.63-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.63-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.62 o anterior: se reutiliza la carpeta y los datos de tareas no se tocan; las etiquetas se limpian en el primer arranque.
- Las tablas `tags` / `task_tags` se mantienen (compatibilidad con clientes antiguos y el protocolo de sincronización); simplemente ya no se escriben ni se muestran.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Test de migración: `TestMigrationV5PurgesTags` crea 1 etiqueta, 1 fila en `task_tags` y 1 lista con `group_by='tag'`; al reabrir quedan `tags=0`, `task_tags=0`, `group_by='section'`.
- UI: `.card .tag` es **0**; `.tags-row` ya no existe en el detalle; el desplegable solo ofrece «Sección / Sin agrupar / Prioridad».
- `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, build de producción y 67 pruebas vitest pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: sincronización entre clientes antiguos (≤ v0.2.62) y esta versión; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.63)
