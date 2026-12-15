[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.51/docs/releases/v0.2.51/README.ja.md)

# Todo Flow v0.2.51

Tres mejoras de uso: el inicio silencioso es más fácil de encontrar, la búsqueda de ajustes localiza y resalta la fila, y el buscador del tablero queda a la izquierda con un cursor que ya no se superpone al marcador.

## Mejoras

- **«Inicio silencioso al arrancar» más fácil de encontrar**: además de Ajustes → Inicio, el mismo interruptor aparece en **Ajustes → General**, justo debajo de «Iniciar al arrancar» (es el mismo ajuste); la descripción indica que primero hay que activar el inicio automático.
- **La búsqueda de ajustes ahora navega de verdad**: buscar «静默» muestra «开机时静默启动 (General)»; al pulsarlo cambia de sección, **desplaza la fila al centro** y la resalta con **contorno de 2px en color de acento + fondo tenue + pulso de 0,6s**; el resaltado **se quita al hacer clic en cualquier sitio** y también a los 5 segundos.
- **Buscador del tablero a la izquierda**: alineado con el relleno izquierdo de la cabecera en vez de centrado; se reservan 320px a la derecha para los controles de vista/orden, sin solaparse en ventanas estrechas.
- **El cursor ya no se superpone al marcador**: fuente 14px y altura de línea 22px, cursor en color de acento y 2px extra de separación del icono; el **marcador se oculta al enfocar**, así el cursor cae en un campo vacío.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.51-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.51-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-0.2.51-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.51/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.51-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.51-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.50 o anterior: instala encima; los datos no se tocan.
- Solo cambian la ubicación del ajuste, la navegación de la búsqueda y los estilos; datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Entrada de inicio silencioso: la fila de la página General lleva `general.startupSilent` con la descripción que exige «Iniciar al arrancar».
- Búsqueda de ajustes: «静默» devuelve «开机时静默启动 (常规)»; al pulsar, `navActive=常规`, la fila `general.startupSilent` tiene `setting-flash` y `inView=true`.
- Retirada del resaltado: tras pulsar en otro sitio el número de `setting-flash` es 0.
- Buscador del tablero: borde izquierdo medido a 50px en una ventana de 1536px (antes centrado, ~900px+).
- Cursor/marcador: al enfocar, `document.activeElement` es el input y el marcador está oculto (captura con campo vacío y cursor de acento).
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: grosor del cursor en distintos DPI; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.51)
