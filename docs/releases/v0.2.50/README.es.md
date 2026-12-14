[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.50/docs/releases/v0.2.50/README.ja.md)

# Todo Flow v0.2.50

Corrige el campo «añadir grupo» que no se podía usar; la búsqueda ahora se lanza con Enter, la columna anterior vuelve arriba al pasar de resultado y la tarjeta encontrada se resalta claramente.

## Correcciones

- **No se podía hacer clic ni escribir en «añadir grupo» de la última columna**: el desplazamiento del tablero trataba cualquier elemento fuera de una columna como lienzo vacío, así que pulsar un input llamaba a `preventDefault()` e iniciaba el arrastre, sin foco nunca.
  - los elementos interactivos (input / textarea / select / button / a / zona de añadir columna / buscador / menú de columna) ya no cuentan como vacío;
  - arrastrar en el espacio realmente vacío sigue funcionando.

## Mejoras en la búsqueda

- **Buscar solo con Enter**: escribir ya no salta (antes cada tecla repetía la búsqueda y movía el tablero). Escribe, pulsa **Enter** y salta al primer resultado; vaciar el campo sale del modo búsqueda.
- **La columna anterior vuelve arriba**: al pasar al siguiente resultado, la columna del anterior **se desplaza de nuevo al principio**.
- **Resaltado**: ya no es «pasa y desaparece». La tarjeta encontrada recibe:
  - **contorno de 3px en color de acento + halo de 6px + fondo tenue** que **permanece** hasta cambiar de resultado o limpiar;
  - un pulso único de 0,7s para localizarla de un vistazo.
- `Enter` busca, `‹ ›` navega, `Esc` limpia; Shift+Enter ahora equivale a Enter.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.50-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.50-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-0.2.50-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.50/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.50-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.50-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.49 o anterior: instala encima; los datos no se tocan.
- Solo cambian comportamiento y estilos; datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Añadir grupo: al pulsar «añadir grupo» el `.group-input` recibe el foco (`document.activeElement` coincide), admite el texto chino «测试分组» y Esc lo cierra sin crear el grupo.
- Momento de búsqueda: escribir «看板» mantiene `0/0` sin resaltado; pulsar Enter da `1/1` con tarjeta resaltada.
- Persistencia del resaltado: `.card.search-hit` sigue presente segundos después (ya no desaparece a los 1,6s).
- Reinicio de columna: buscar «验收» (2 resultados en dos columnas) y pulsar siguiente registró `scrollTo({ top: 0 })` en el `.col-body` de la columna anterior.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: la sensación de desplazamiento pulsando «siguiente» con ratón real; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.50)
