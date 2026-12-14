[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.45/docs/releases/v0.2.45/README.ja.md)

# Todo Flow v0.2.45

Se elimina la función «ocultar columna»: el menú de columna ya no tiene «Ocultar esta columna» y el tablero no muestra «N columnas ocultas, haz clic para restaurar».

## Cambios

- **El menú de columna queda en tres entradas**: Editar / Vaciar esta columna / Eliminar esta columna.
- **Estado relacionado eliminado**: `hiddenLists`, el ajuste `board.hiddenColumns`, el botón de restaurar y las traducciones de ocultar; las columnas ocultas antes vuelven a aparecer (la función ya no existe).
- **Se mantiene la regla de la bandeja**: una bandeja vacía sigue sin ocupar columna (así `Inbox 0` no aparece al iniciar) y se muestra sola en cuanto tiene tareas.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.45-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.45-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-0.2.45-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.45/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.45-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.45-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.44 o anterior: instala encima; los datos no se tocan.
- El valor `board.hiddenColumns` que quede en la base de datos se conserva pero no se lee (inocuo); las columnas ocultas vuelven a mostrarse.
- Eliminar una columna mantiene su semántica: las listas normales van a la papelera (recuperables), de la bandeja solo se vacían las tareas.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- El menú contextual de columna midió `["编辑","清空本列","删除本列"]` —sin opción de ocultar— y no existe el botón `.restore-columns`.
- Búsqueda en código: `frontend/src` ya no referencia `hideList` / `unhideLists` / `hiddenColumns`, y `app/settings/schema.go` no define `board.hiddenColumns`.
- Una bandeja vacía sigue sin renderizar columna (la regla anterior se mantiene).
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.45)
