[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.47/docs/releases/v0.2.47/README.ja.md)

# Todo Flow v0.2.47

El campo «añadir tarea» admite varias líneas y las tarjetas sin fecha ya no dejan una banda vacía bajo el título.

## Correcciones

- **No se podía saltar de línea al añadir una tarea**: el campo de la columna era un `<input>` de una línea, así que el texto se desplazaba en horizontal. Ahora es un campo multilínea que crece:
  - al pasar del ancho **se ajusta automáticamente** y el campo crece (hasta unas 8 líneas, luego desplaza dentro);
  - **Enter envía**, **Shift + Enter inserta un salto de línea**;
  - tras enviar, el campo se vacía y vuelve a una línea;
  - los títulos multilínea se guardan tal cual y se muestran con sus saltos (la tarjeta sigue limitada a 6 líneas con puntos suspensivos).
- **Banda vacía bajo el título de las tarjetas sin fecha**: la fila de fecha usaba `opacity: 0` como marcador de posición, invisible pero ocupando altura.
  - ahora solo se renderiza si hay fecha, prioridad, etiqueta, subtarea, repetición o fijado;
  - si no hay nada, el título ocupa toda la tarjeta;
  - para poner fecha, abre el detalle de la tarea.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.47-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.47-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-0.2.47-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.47/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.47-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.47-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.46 o anterior: instala encima; los datos no se tocan.
- Solo cambian la interacción del campo y el diseño de la tarjeta; datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Entrada multilínea: el campo empieza en 32px, creció a 84px con tres líneas y `scrollWidth <= clientWidth` (sin desplazamiento horizontal).
- Shift + Enter: no envía, el campo sigue abierto.
- Enter: crea una tarjeta con título multilínea y el campo vuelve a 32px.
- Diseño de tarjeta: las tarjetas sin fecha/prioridad/etiquetas ya no renderizan `ul.meta` (`hasMeta=false`); las que tienen fecha siguen mostrando «12月6日».
- La tarea temporal de prueba se eliminó.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: cómo desplaza el campo con más de ocho líneas; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.47)
