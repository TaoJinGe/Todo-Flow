[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.42/docs/releases/v0.2.42/README.ja.md)

# Todo Flow v0.2.42

Corrige que la ventana se quede en blanco y «no responde» tras pulsar instalar: la aplicación ya no se cierra sola, lo hace el instalador al empezar.

## Correcciones

- **La ventana se ponía blanca y «no responde» al pulsar instalar**: en v0.2.40 la app llamaba a `RequestQuit()` justo después de lanzar el instalador, pero ese cierre se disparaba dentro de una llamada del frontend, así que webview y proceso principal se esperaban y la interfaz se congelaba con el círculo de carga.
  - Ahora la app **solo lanza el instalador y vuelve de inmediato** (sin cerrar ni bloquear), y la interfaz sigue respondiendo;
  - el cierre lo hace el instalador: al llegar al paso de instalación ejecuta `taskkill /F /IM todoflow.exe`, espera 600ms y copia los archivos. El orden es el que pediste: **primero aparece el instalador → cierra la app en segundo plano → continúa la instalación**.
  - si cancelas el asistente, la app sigue abierta; nada se cierra antes de tiempo.
- **Mensajes actualizados**: la confirmación dice «Se iniciará el instalador, que cerrará la app automáticamente antes de reemplazar los archivos. ¿Continuar?» y el aviso «Iniciando el instalador…» (cinco idiomas).

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.42-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.42-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-0.2.42-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.42/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.42-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.42-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.41 o anterior: instala encima; los datos no se tocan.
- Solo cambian el flujo de instalación y los mensajes; modelo y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Instalador: se inició `todoflow.exe` (1 proceso) y se ejecutó `/S /D=C:\Temp\tf-install-242`; el instalador salió con `0`, los procesos `todoflow.exe` quedaron en **0** y se escribieron `todoflow.exe` y `uninstall.exe` en la carpeta destino (limpiada con su desinstalador).
- Código: `UpdateService.Install` ahora solo inicia el instalador y devuelve; ya no llama a `RequestQuit()`, así que el await del frontend resuelve de inmediato y no puede colgarse.
- Confirmación y aviso actualizados en los cinco idiomas; `vue-tsc` y el build de producción pasan.
- `gofmt`, `go vet`, `go test ./app/...` y 67 pruebas de vitest pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: el flujo real «buscar actualizaciones → descargar → instalar» dentro de la app (requiere descargar 9MB, no ejecutado aquí); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.42)
