[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.48/docs/releases/v0.2.48/README.ja.md)

# Todo Flow v0.2.48

El modo lista deja de estar limitado a 900px: la lista de tareas ocupa toda la ventana.

## Correcciones

- **Media ventana vacía en modo lista**: el contenedor `TaskRows` tenía `max-width: 900px` fijo, así que en ventanas más anchas la lista solo ocupaba la izquierda y la barra de desplazamiento se quedaba a 900px.
  - ahora usa `width: 100%` y sigue a la ventana;
  - las fechas y demás datos de la derecha quedan en el borde derecho y la barra al extremo derecho.
- El modo tablero no cambia (sus columnas ya se reparten en horizontal).

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.48-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.48-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-0.2.48-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.48/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.48-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.48-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.47 o anterior: instala encima; los datos no se tocan.
- Solo cambia el ancho del contenedor de la lista; datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Modo lista medido: `.rows` mide 1486px, igual que `.view-body` (antes topado a 900px).
- La captura confirma que la lista ocupa la ventana, las fechas quedan a la derecha y la barra en el extremo derecho.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: legibilidad de filas muy largas en pantallas 2K/4K; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.48)
