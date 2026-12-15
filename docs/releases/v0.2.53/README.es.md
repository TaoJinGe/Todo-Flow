[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.53/docs/releases/v0.2.53/README.ja.md)

# Todo Flow v0.2.53

Corrige la causa real de «pulso instalar y no pasa nada»: el instalador necesita permisos de administrador y la llamada antigua fallaba. Ahora se abre bien; además se quita la segunda confirmación y se indica y limpia la ubicación del instalador.

## Correcciones

- **El instalador nunca aparecía**: el manifiesto del paquete NSIS exige elevación para escribir en Program Files, mientras el código usaba `CreateProcess` normal, que el sistema rechaza con `ERROR_ELEVATION_REQUIRED (740)`.
  - ahora se lanza con `ShellExecute` + `runas`, así Windows muestra **UAC** y el asistente aparece al confirmar;
  - verificado: el proceso hijo tiene título «Todo Flow 安装» y un `MainWindowHandle` válido (ventana visible).
- **Se elimina la segunda confirmación**: pulsar Instalar lanza el instalador directamente. El asistente cierra la app con `taskkill` antes de copiar los archivos, así que la app ya no necesita salir antes.

## Ubicación del instalador y limpieza

- **Se muestra la ruta exacta**: el panel muestra la ruta completa y un botón **«Abrir carpeta»**.
  - por defecto: `%LOCALAPPDATA%\TodoFlow\updates\todoflow-0.2.53-windows-amd64-setup.exe`
  - no está en la carpeta Descargas a propósito: la app verifica origen y SHA-256 y solo ejecuta instaladores de su propio directorio de confianza.
- **Limpieza automática**: en cada inicio la app borra los instaladores que queden en `updates`.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.53-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.53-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-0.2.53-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.53/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.53-windows-amd64-setup.exe`.
2. Acepta el UAC (hacen falta permisos de administrador para Program Files).
3. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
4. Instalación silenciosa: `todoflow-0.2.53-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.52 o anterior: instala encima; los datos no se tocan.
- La actualización desde la app también pide UAC (lo exige Program Files); es requisito del sistema.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Lanzamiento: `LaunchInstaller` usa `ShellExecute("runas")`; el proceso mostró `MainWindowTitle = "Todo Flow 安装"` y `MainWindowHandle` distinto de cero (ventana visible).
- Ruta de fallo: `CreateProcess` sin elevar devolvía `ERROR_ELEVATION_REQUIRED`, ahora sustituido por runas.
- Limpieza: `CleanInstallers(dataDir)` borra `.exe/.msi` de `updates` al construir `NewUpdateService`.
- UI: el panel muestra la ruta completa con botón «Abrir carpeta»; Instalar ya no pide confirmación.
- Compilación: `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: completar el asistente tras un UAC real y relanzar la app (solo se verificó la aparición de la ventana); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.53)
