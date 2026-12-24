[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.66/docs/releases/v0.2.66/README.ja.md)

# Todo Flow v0.2.66

El aviso ocasional abajo a la derecha con un «ding» que no decía de qué tarea se trataba es el **recordatorio diario de tareas vencidas**: antes solo mostraba «Recordatorio de tarea · N». Ahora enumera los títulos concretos de las tareas.

## Correcciones

- **El recordatorio de vencidas solo mostraba la cantidad, no las tareas**: `fireOverdueReminders` usaba el nombre de la app `Todo Flow` como título y solo «任务提醒 · 3» como cuerpo, así que no se sabía qué tareas estaban vencidas.
  - el título ahora es «Tareas vencidas»;
  - el cuerpo muestra **hasta tres títulos de tarea, uno por línea**, ordenados por fecha de vencimiento, y añade «{n} más» cuando hay más;
  - con «Ocultar contenido de las notificaciones» activado se sigue mostrando solo el título de categoría, sin nombres de tareas.
- **El resumen diario también es concreto**: el título ahora es «Hoy» y el cuerpo lista hasta tres títulos de tareas que vencen hoy o ya vencieron, con «{n} más» si hay más.
- Los recordatorios de tarea («Recordatorio de tarea» + título de la tarea) y de hábitos («Recordatorio de hábito» + nombre del hábito) ya incluían el nombre y no cambian.
- Datos de tareas, esquema de base de datos y protocolo de sincronización sin cambios.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.66-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.66-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-0.2.66-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.66/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.66-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.66-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.65 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- El recordatorio de vencidas sigue emitiéndose como máximo una vez al día; tras actualizar, la primera ejecución usa el nuevo formato (si hoy aún no se había emitido).
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Pruebas unitarias: `go test ./app/reminder` incluye `TestOverdueNotificationListsTaskTitles` (4 vencidas → 3 títulos + «{1} más»), `TestDailyDigestNotificationListsTaskTitles` y `TestOverdueNotificationHidesContent`, todas correctas.
- Notificación real (comprobada en `wpndatabase.db`): se activó temporalmente el resumen diario a las 00:00 y se abrió la app; se registraron dos toasts nuevos: «逾期任务» (Tareas vencidas) con cuerpo `看板列任务 / 导入验收 001 / ICS导入验收` (una por línea) y «今日待办» (Hoy) con los mismos tres títulos. El XML contiene `<text><![CDATA[逾期任务]]></text>` y un cuerpo CDATA multilínea. Después se restauraron `notifications.dailyDigest=false`, `dailyDigestTime=09:00`, `habitReminder=true`, se borraron las claves de deduplicación `overdue:2026-12-25` / `digest:2026-12-25` creadas por la prueba y se restauró `window-state.json`.
- `gofmt`, `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: el diseño real del toast con más de tres tareas (la prueba unitaria cubre «{n} más»; el XML multilínea sí se verificó); el toast real con «Ocultar contenido» activado (la prueba unitaria cubre el ocultamiento); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.66)
