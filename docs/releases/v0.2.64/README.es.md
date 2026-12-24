[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.64/docs/releases/v0.2.64/README.ja.md)

# Todo Flow v0.2.64

Corrige «tengo el inicio silencioso activado, pero al arrancar sigue apareciendo la ventana principal y ocupa un botón en la barra de tareas». Con el inicio silencioso activado, al iniciar sesión solo queda el icono de la bandeja: no se muestra la ventana principal ni hay botón en la barra de tareas.

## Correcciones

- **La ventana seguía apareciendo con inicio silencioso**: si la ventana estaba maximizada antes de cerrarla (`maximised: true` en `window-state.json`), la opción «recordar el último estado» pedía a Wails que la creara maximizada. Wails restaura la maximización con `ShowWindow(SW_MAXIMIZE)`, que muestra la ventana `Hidden` y le crea un botón en la barra de tareas.
  - cuando el arranque oculta la ventana (`--silent` o `launch.mode=tray`), ya **no se aplica el estado inicial maximizado/minimizado**;
  - tu estado maximizado se conserva: se restaura la primera vez que abres la ventana desde la bandeja o con un atajo;
  - hasta que la ventana se muestra por primera vez, la geometría temporal de la ventana oculta ya no sobrescribe `window-state.json`, así que salir estando oculta no borra tu estado anterior.
- El icono de la bandeja, su menú contextual y los atajos globales funcionan igual que antes.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.64-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.64-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-0.2.64-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.64/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.64-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.64-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.63 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Para arrancar solo en la bandeja, activa a la vez «Iniciar al arrancar» y «Inicio silencioso» en Ajustes → General / Inicio. Con solo el inicio silencioso activado y el inicio al arrancar desactivado, no se escribe ninguna entrada de inicio y la aplicación no se ejecuta al iniciar sesión.
- Si una entrada existente se escribió sin `--silent`, arrancar una vez o cambiar cualquiera de los dos interruptores la reescribe con `--silent`.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Condiciones de reproducción: `window-state.json` con `maximised: true`, `window.restoreLastState=true`, `launch.mode=normal`, arranque con `--silent`.
- Antes: la ventana se hacía visible unos 0,4 s tras el arranque (`IsWindowVisible=true`, aparecía el botón en la barra de tareas).
- Después: con `--silent`, `MainWindowHandle=0` e `IsWindowVisible=false`; `runtime-status.json` informa `launchMode: "tray"`, `silentArg: true`, `trayReady: true`.
- Primera apertura: lanzar una segunda instancia (foco de instancia única) dejó la ventana con `IsWindowVisible=true` e `IsZoomed=true` (maximizado restaurado); `window-state.json` siguió en `maximised: true`.
- `gofmt`, `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: un reinicio real del PC (entrada de inicio al iniciar sesión) de extremo a extremo; configuraciones multimonitor/DPI; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.64)
