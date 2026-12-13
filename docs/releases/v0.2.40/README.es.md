[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.40/docs/releases/v0.2.40/README.ja.md)

# Todo Flow v0.2.40

Corrige «pulsé instalar pero la aplicación siguió abierta y el instalador no pudo reemplazarla»: ahora la instalación desde la app cierra la aplicación primero, y el instalador también cierra cualquier proceso restante.

## Correcciones

- **La actualización desde la app no podía instalarse**: el diálogo decía «la app se cerrará para instalar la actualización», pero el código solo iniciaba el instalador y **nunca cerraba la aplicación**, así que `todoflow.exe` seguía bloqueado.
  - `UpdateService.Install` ahora llama a `RequestQuit()` tras lanzar el instalador, de modo que la app se cierra de forma normal (el hook `app:before-quit` sigue guardando el texto de notas sin guardar);
  - el instalador se inicia independiente, así que sobrevive a la salida de la app.
- **El instalador no tenía forma de cerrar la app**: ahora, antes de escribir archivos, **termina cualquier `todoflow.exe` en ejecución** (`taskkill /F /IM todoflow.exe`, silencioso, ignorando fallos) y espera 600ms antes de copiar. También funciona si abres el instalador a mano con la app abierta.
- **Mensaje más claro**: el aviso pasa de «Instalador iniciado» a «Cerrando la app e iniciando el instalador…» (cinco idiomas).

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.40-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.40-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-0.2.40-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.40/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.40-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.40-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.39 o anterior: instala encima; los datos no se tocan.
- Solo cambian el flujo de instalación y los mensajes; modelo y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- El instalador cierra restos: se inició `todoflow.exe` (1 proceso) y se ejecutó `/S /D=C:\Temp\tf-install-test`; el instalador salió con `0`, el número de procesos `todoflow.exe` quedó en **0** y se escribieron `todoflow.exe` y `uninstall.exe` en la carpeta destino (limpiada después con su desinstalador).
- Lanzador: una comprobación unitaria confirmó que `update.LaunchInstaller` crea un proceso independiente (verificado con notepad, luego terminado); `Install` llama a `RequestQuit()` justo después.
- El aviso se actualizó en los cinco idiomas; `vue-tsc` y el build de producción pasan.
- `gofmt`, `go vet`, `go test ./app/...` y 67 pruebas de vitest pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: el flujo completo «buscar actualizaciones → descargar → instalar» dentro de la app (requiere descargar 9MB, no ejecutado aquí); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.40)
