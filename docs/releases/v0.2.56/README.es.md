[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.56/docs/releases/v0.2.56/README.ja.md)

# Todo Flow v0.2.56

El buscador del tablero queda alineado con la primera columna y ya no se pega a la barra lateral.

## Correcciones

- **El buscador quedaba más a la izquierda que las columnas**: su contenedor usaba `left: 0`, mientras el área de columnas (`.scroller`) tiene 10px de relleno, así que el campo sobresalía 10px.
  - ahora usa `left: 10px` y queda alineado exactamente con la primera columna (título, fila de añadir, tarjetas);
  - se mantienen los 320px de la derecha reservados para los controles de vista/orden.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.56-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.56-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-0.2.56-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.56/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.56-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.56-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.55 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Solo cambia el desplazamiento de 10px del buscador; lógica y datos siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Medido: buscador `left = 60px`, primera columna `left = 60px` (ventana 1920), `aligned = true`.
- Sin solapamiento: el buscador termina en 520px y el selector de vista empieza en 1374px, `overlap = false`.
- `vue-tsc`, build de producción, `gofmt`, `go vet`, `go test ./app/...` y 67 pruebas de vitest pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: el aspecto en ventanas muy estrechas (<900px) con columnas comprimidas; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.56)
