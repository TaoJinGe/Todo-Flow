[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.ja.md)

# Todo Flow v0.2.57

Hacer clic en el hueco entre columnas ya no desplaza una columna entera: la barra es ahora un pulgar propio, solo el pulgar se arrastra y el hueco sirve para mover el tablero.

## Correcciones

- **Al pulsar un hueco vacío se desplazaba la columna**: las columnas usaban la **barra nativa**. Aunque el pulgar fuera transparente, **la pista nativa sigue recibiendo clics**, así que pulsar el hueco a la derecha de una columna hacía que el navegador paginara esa columna y se comiera el arrastre.
  - se desactiva la barra nativa (`scrollbar-width: none` + `::-webkit-scrollbar { display: none }`) y se sustituye por un **pulgar dibujado**;
  - el contenedor de la barra es `pointer-events: none` y **solo el pulgar de 6px recibe eventos**, así que los clics en el hueco/pista pasan al tablero y comienzan el arrastre;
  - el pulgar sigue apareciendo al pasar el ratón o al desplazar, y se puede arrastrar para mover la columna.
- También desaparece el temblor de ancho causado por reservar el canal de la barra nativa (`scrollbar-gutter: stable` eliminado).

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.57-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.57-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.57-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.57-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.56 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Solo cambian la barra de las columnas y el paso de eventos; datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Barra nativa desactivada: `.col-body` calcula `scrollbar-width: none`.
- Pulgar propio: con contenido muy alto aparece `.col-scrollbar` y el pulgar mide 257px (proporcional).
- Clic en el hueco: un `pointerdown` en el hueco entre columnas llega a `.scroller`, inicia el desplazamiento del tablero (`tf-panning`) y deja el `scrollTop` de esa columna **sin cambios**.
- Arrastre del pulgar: mover el pulgar 120px bajó el `scrollTop` de la columna a 314 y el pulgar siguió ahí.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: sensación de arrastre con ratón real en listas muy largas y con trackpad; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.57)
