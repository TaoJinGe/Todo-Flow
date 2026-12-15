[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.62/docs/releases/v0.2.62/README.ja.md)

# Todo Flow v0.2.62

Vuelve la edición de etiquetas en el detalle: las etiquetas que se ven en las tarjetas (como `download-ebook`) ahora se pueden ver, añadir y quitar al abrir una tarea.

## Correcciones

- **Las etiquetas se veían en la tarjeta pero no en el detalle**: el rediseño del detalle mínimo eliminó el selector de etiquetas (`TagPicker.vue`) y solo quedó la línea de la tarjeta, lo que hacía parecer ese chip un botón misterioso.
  - la fila de fecha ahora incluye un **área de etiquetas**: las asignadas se ven como chips y `×` las quita al instante;
  - el botón **Nueva etiqueta** abre un desplegable donde puedes elegir una existente o escribir un nombre y pulsar Enter para **crearla y asignarla**;
  - hacer clic fuera del panel o pulsar `Esc` cierra el desplegable.

## Cómo se usa

1. Abre cualquier tarea.
2. El área de etiquetas está a la derecha del chip de fecha; si está vacía muestra «Nueva etiqueta».
3. Escribe un nombre → aparece «Crear etiqueta …» → pulsa Enter; o haz clic en una etiqueta de la lista.
4. Pulsa `×` en un chip para quitarla; tarjetas y filas se refrescan al momento.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.62-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.62-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-0.2.62-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.62/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.62-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.62-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.61 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Solo añade una entrada de edición en el frontend, reutilizando `TaskService.Update` / `TagService.Create`; sin endpoints ni cambios de esquema.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- La fila de etiquetas se muestra: existe `.tags-row` y el botón dice «New tag».
- Crear y asignar: al escribir un nombre aparece «Crear etiqueta…»; tras pulsarlo los chips del detalle son `["测试标签"]` y los `.tag` de la tarjeta también.
- Quitar: pulsar `×` deja los chips en `[]`.
- Cerrar: pulsar en un espacio en blanco del cuerpo elimina `.pop`.
- Datos de prueba limpiados: se borró la etiqueta temporal y se restauraron estado y contadores.
- `vue-tsc`, build de producción, `gofmt`, `go vet`, `go test ./app/...` y 67 pruebas de vitest pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: colores personalizados de etiqueta (las nuevas no llevan color), página de gestión de etiquetas (renombrar/borrar); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.62)
