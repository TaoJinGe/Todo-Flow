[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.52/docs/releases/v0.2.52/README.ja.md)

# Todo Flow v0.2.52

La búsqueda avisa «pulsa Enter», cualquier clic quita el resaltado y solo una columna puede quedar desplazada: al desplazar o usar otra columna, la anterior vuelve arriba.

## Mejoras

- **Feedback claro al escribir**: aparece una píldora **«Pulsa Enter para buscar»** a la derecha del campo y desaparece al pulsar Enter, cuando se muestra `actual/total`. Ya no hay «escribo y no pasa nada».
- **Cualquier clic quita el resaltado**: tras un resultado la tarjeta queda resaltada y **al hacer clic en cualquier sitio fuera del buscador el resaltado se quita al instante** (los clics dentro del buscador no lo quitan, para poder seguir avanzando); la palabra se mantiene y `‹ ›` siguen funcionando.
- **Al pasar al siguiente resultado, el anterior se reinicia del todo**: la columna del anterior (**incluso la misma columna**) vuelve primero al principio, se quita su resaltado y después se localiza y resalta el nuevo.
- **Regla de «una sola columna desplazada»**:
  - tras desplazar una columna, **desplazar cualquier otra** devuelve la anterior al principio;
  - **hacer clic / editar / añadir una tarea / marcarla** en otra columna hace lo mismo;
  - **añadir un grupo** y pulsar en espacio vacío siguen la misma regla;
  - el desplazamiento automático de la búsqueda usa exactamente la misma regla.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.52-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.52-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-0.2.52-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.52/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.52-windows-amd64-setup.exe`.
2. Elige el idioma y confirma la carpeta (por defecto `C:\Program Files (x86)\Todo Flow`).
3. La casilla «Ejecutar Todo Flow ahora» viene marcada.
4. Instalación silenciosa: `todoflow-0.2.52-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.51 o anterior: instala encima; los datos no se tocan.
- Solo cambian la respuesta de la búsqueda y el desplazamiento de columnas; datos y protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Aviso de Enter: al escribir «不会命中» aparece la píldora «按回车搜索»; al pulsar Enter desaparece y se muestra el contador (p. ej. `1/1`).
- Quitar resaltado: tras un resultado `search-hit` es 1; al hacer clic en otro sitio pasa a 0.
- Reinicio entre columnas (scroll): columna A a 300 → desplazar B → A vuelve a 0.
- Reinicio entre columnas (clic): columna A a 400 → pulsar en B → A vuelve a 0.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: la sensación con ratón real en ocho columnas largas; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.52)
