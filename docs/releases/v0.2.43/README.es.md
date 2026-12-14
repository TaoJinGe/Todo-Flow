[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.43/docs/releases/v0.2.43/README.ja.md)

# Todo Flow v0.2.43

Con Shift pulsado, varias barras de desplazamiento de columna se encendían a la vez y tardaban en apagarse; ya no se activan.

## Correcciones

- **Varias barras de columna a la vez con Shift + rueda**: la barra vertical de una columna aparece al pasar el ratón o cuando esa columna acaba de desplazarse, y "acaba de desplazarse" se recordaba con un temporizador de 900ms sobre el evento `wheel`. Shift + rueda debe desplazar el **tablero horizontalmente**, pero el evento llega igualmente a la columna bajo el puntero, así que cada columna por la que pasaba el ratón quedaba marcada como desplazándose con su propio temporizador de 900ms — varias barras quedaban encendidas un rato. Sin Shift solo actúa el estilo de hover, que desaparece al salir el puntero.
  - Ahora las columnas ignoran los eventos `wheel` con `shiftKey`, así Shift + rueda solo mueve el tablero y no enciende barras;
  - el indicador del desplazamiento normal baja de 900ms a **500ms**.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.43-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.43-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-0.2.43-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.43/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.43-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.43-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.42 o anterior: instala encima; los datos no se tocan.
- Solo cambia la lógica del indicador de desplazamiento de columna; modelo y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Shift + rueda: al enviar un `wheel` con `shiftKey: true` sobre una columna, esa columna **no** obtiene la clase `scrolling` (sin barra).
- Rueda normal: un `wheel` normal añade `scrolling`, que se elimina solo 600ms después.
- Hover sin cambios: pasar el ratón por una columna sigue mostrando su barra, que desaparece al salir.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: la sensación con ratón real barriendo varias columnas con Shift (la lógica se cubrió con eventos sintéticos); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.43)
