[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.49/docs/releases/v0.2.49/README.ja.md)

# Todo Flow v0.2.49

El buscador pasa al centro de la barra de título, así ya no empuja el tablero hacia abajo, y ahora tiene un tamaño adecuado.

## Mejoras

- **Posición**: el buscador sale del tablero y va a la cabecera (el hueco entre `待办` y los controles de vista/orden), centrado con posicionamiento absoluto para que **no aumente la altura de la cabecera**: el tablero y las columnas quedan exactamente donde estaban sin buscador (cabecera 44px, primera columna a 92px).
- **Tamaño y estilo**:
  - ancho `clamp(220px, 30vw, 460px)`, alto 38px (antes 260×30);
  - radio 12px, sombra suave, el icono toma el color de acento al enfocar y aparece un halo suave;
  - texto de 13px y cifras tabulares para que el contador `1/12` no baile;
  - botones anterior/siguiente de 28×28.
- **Según el modo**: solo en modo tablero; al pasar a lista desaparece y al volver reaparece (sin duplicarse).

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.49-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.49-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-0.2.49-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.49/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.49-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.49-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.48 o anterior: instala encima; los datos no se tocan.
- Solo cambian la posición y el estilo del buscador; la lógica de búsqueda, los datos y el protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Diseño medido: cabecera 44px, `.scroller` a 88px, primera columna a 92px — idéntico a v0.2.47 (sin buscador), así que el tablero ya no se desplaza.
- Buscador medido 460×38px dentro de `#board-search-slot` (centro de la cabecera).
- Ida y vuelta de modo: en lista hay 0 `.board-search`, en tablero 1 dentro del slot (sin duplicados).
- Regresión de búsqueda: buscar «看板列任务» da `1/1` y resalta la tarjeta.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: cómo evita los controles derechos en ventanas muy estrechas (<900px); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.49)
