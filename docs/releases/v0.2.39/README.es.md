[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.39/docs/releases/v0.2.39/README.ja.md)

# Todo Flow v0.2.39

Una tanda de arreglos de "esto no se siente bien": velocidad de Shift + rueda ajustable, las columnas ocultas ya no reaparecen tras actualizar, «Abrir ajustes» del área de notificación funciona, se acabó la selección de texto al arrastrar para desplazar, vuelve el renombrado al hacer clic en el título y se añade el modo «ordenar por uso».

## Correcciones

- **Shift + rueda iba lento**: ahora la aplicación gestiona el desplazamiento con un multiplicador en Ajustes → Apariencia → «Velocidad de desplazamiento» (1–4, por defecto 2). Con `deltaY 50` el tablero avanza 100px.
- **La Bandeja de entrada borrada volvía tras actualizar**: las columnas ocultas solo se guardaban en el `localStorage` del navegador y un directorio de datos nuevo en la actualización las perdía. Ahora se guardan en el ajuste `board.hiddenColumns`, con migración única desde `localStorage`; ocultar una columna sobrevive a recargar la página.
- **«Abrir ajustes» del área de notificación no hacía nada**: seguía navegando a `/settings`, una página eliminada en v0.2.34. El nuevo evento `app:open-settings` abre la ventana de ajustes (y «Sincronizar ahora» / «Buscar actualizaciones» van a su sección); queda la ruta `/settings/:section` como respaldo que abre la ventana y vuelve a la página anterior.
- **Arrastrar en el borde iniciaba selección de texto**: el desplazamiento no desactivaba la selección y al pasar del borde se marcaban los títulos en azul. Ahora se llama a `preventDefault`, se aplica `user-select: none` y se limpia cualquier selección.
- **Hacer clic en el título de la columna dejó de renombrar**: desde el arrastre con puntero de v0.2.33, pulsar el título iniciaba el arrastre. Ahora hay un umbral de 5px: pulsar y soltar sin mover renombra; mover más de 5px arrastra.
- **El número junto al título se leía como índice**: es el número de tareas. Ahora es una píldora aparte (fondo gris, esquinas redondeadas, 6px de separación); se oculta en Ajustes → Apariencia → «Mostrar número de tareas».

## Novedades

- **Ordenar por uso**: Ajustes → Apariencia → «Ordenar por uso». Al activarlo, las columnas se ordenan por frecuencia de uso: la más usada primero, la segunda después, la menos usada al final; en caso de empate se mantiene tu orden manual.
  - El uso se cuenta al crear una tarea, completarla o abrir su detalle, y se guarda localmente;
  - al desactivarlo vuelve tu orden manual y el arrastre sigue funcionando.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.39-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.39-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-0.2.39-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.39/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.39-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.39-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.38 o anterior: instala encima; los datos no se tocan.
- Las columnas ocultas migran una vez desde el `localStorage` antiguo y después siguen el ajuste de la base de datos (y se sincronizan).
- Ajustes nuevos: `appearance.wheelSpeed` (2), `appearance.autoSortByUsage` (desactivado), `board.hiddenColumns` (vacío).
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Rueda: un evento `wheel` con `shiftKey` y `deltaY=20` movió `scrollLeft` 40px, y `deltaY=50` 100px (multiplicador 2), con `defaultPrevented=true`.
- Columnas ocultas: una lista temporal oculta siguió oculta tras recargar, con el botón «Restaurar columnas», y la clave antigua de `localStorage` quedó vacía; luego se restauró y eliminó.
- Entrada antigua de ajustes: `#/settings/update` abrió la ventana en «Actualizaciones» y volvió a `#/`.
- Renombrar con clic: `pointerdown` + `pointerup` en el sitio mostró `.rename-input` sin columna flotante; mover 50px produjo columna flotante.
- Sin selección al arrastrar: `body.user-select = none` durante el arrastre, restaurado después, con `getSelection()` vacío.
- Orden por uso: con contadores sembrados y el interruptor activo, el orden fue 9 → 3 → 2 → 0; al desactivar y limpiar volvió a `[Inbox, 项目看板4978, 导入清单, 导入日历]`.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: clic en el icono real del área de notificación (el evento y la ruta están cubiertos, no el clic manual); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.39)
