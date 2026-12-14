[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.44/docs/releases/v0.2.44/README.ja.md)

# Todo Flow v0.2.44

Los títulos de las tarjetas del tablero muestran como máximo 6 líneas, el resto se recorta con puntos suspensivos; abre la tarea para leer el título completo.

## Mejoras

- **Los títulos largos ya no estiran las tarjetas**: el título se limita a **6 líneas** (`-webkit-line-clamp: 6`) y termina en «…», así la altura de la tarjeta es estable y caben más tareas por columna.
- **El texto completo sigue disponible**: haz clic en la tarjeta para abrir el panel de detalles y leer o editar el título entero; la vista de lista, el panel de detalles y los resultados de búsqueda no cambian (ahí debe verse completo).
- **Compatible con el tamaño de fuente**: el límite es de líneas, no una altura fija, así que sigue siendo 6 líneas con letra más grande.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.44-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.44-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-0.2.44-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.44/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.44-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.44-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.43 o anterior: instala encima; los datos no se tocan.
- Solo cambia la altura renderizada del título; el texto guardado no se recorta ni se modifica, y modelo/protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Con un título inyectado muy largo, el título de la tarjeta renderizó **6 líneas** (113px de alto con fuente 14px / interlínea 18,9px) mientras `scrollHeight 378 > clientHeight 113`, confirmando el recorte con puntos suspensivos.
- La tarea temporal de prueba se eliminó; el tablero vuelve a sus 3 tarjetas originales.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: cómo se ven 6 líneas con la fuente máxima de 20px en una columna llena; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.44)
