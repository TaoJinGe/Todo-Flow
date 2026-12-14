[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.41/docs/releases/v0.2.41/README.ja.md)

# Todo Flow v0.2.41

Añade «inicio silencioso al arrancar» y corrige que el campo de renombrado no se cierre al hacer clic fuera, además de la columna `Inbox 0` que aparecía en cada inicio.

## Novedades

- **Inicio silencioso**: Ajustes → Inicio → «Inicio silencioso al arrancar». Al activarlo, la entrada de inicio automático incluye `--silent`, de modo que al iniciar sesión **solo aparece el icono de la bandeja, sin ventana**; abre la interfaz desde la bandeja o con un atajo.
  - Depende de «Iniciar al arrancar» (General); ambos interruptores se pueden cambiar en cualquier momento;
  - al desactivarlo, la línea de comandos vuelve a ser normal y la ventana se abre al iniciar sesión.

## Correcciones

- **Renombrar no terminaba al hacer clic en un espacio vacío**: el campo mantenía el borde resaltado. Al hacer clic en el tablero vacío se llama a `preventDefault`, el foco no cambia y `blur` nunca se dispara; además la columna no reaccionaba cuando el padre cerraba el estado. Ahora cualquier `pointerdown` fuera del campo lo confirma y lo cierra, y un cambio de estado del padre también lo cierra.
- **`Inbox 0` aparecía en cada inicio**: la bandeja de entrada es una lista interna (destino por defecto cuando una tarea no tiene lista) y no se puede borrar de verdad. Ahora **la columna de la bandeja no se muestra mientras esté vacía**; en cuanto añades una tarea aparece (y se desoculta), así nada queda oculto. También puedes ocultarla desde el menú contextual.
- **Diagnóstico**: `runtime-status.json` registra ahora `launchMode` y `silentArg`.

## Sobre «ordenar por uso»

Ya está en v0.2.39 y se activa en **Ajustes → Apariencia → «Ordenar por uso»** (desactivado por defecto). Cómo funciona:

1. **Recuento**: crear una tarea, completarla o abrir su detalle en una columna suma 1 al contador de esa columna, guardado localmente (`localStorage["tf.listUsage"]`); no se sube.
2. **Orden**: con el interruptor activo, las columnas se ordenan por uso descendente — la más usada a la izquierda, la segunda después, la menos usada al final; **los empates mantienen el orden manual**.
3. **Arrastre manual**: sigue funcionando con el interruptor activo, pero el siguiente cambio de uso vuelve a ordenar; desactívalo para control manual puro.
4. Reiniciar contadores: aún no hay botón «restablecer estadísticas»; pídelo y lo añado.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.41-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.41-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-0.2.41-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.41/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.41-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.41-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.40 o anterior: instala encima; los datos no se tocan.
- Nuevo ajuste `general.startupSilent` (desactivado); el inicio automático ahora escribe su propio valor en `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\Todo Flow` para poder llevar `--silent`.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Inicio silencioso: con «Iniciar al arrancar» e «Inicio silencioso» activos, el valor del registro fue `"...\todoflow.exe" --silent`; al arrancar con `--silent`, `runtime-status.json` registró `launchMode: "tray"` y `silentArg: true`, y la página informó `document.visibilityState = "hidden"`. Después se desactivaron ambos y se eliminó la entrada.
- Renombrar: al pulsar el título se enfocó `.rename-input`; al pulsar un espacio vacío desapareció.
- Bandeja: con la bandeja vacía el tablero ya no muestra la columna `inbox`; al añadir una tarea se desoculta.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: un reinicio real para confirmar el inicio silencioso; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.41)
