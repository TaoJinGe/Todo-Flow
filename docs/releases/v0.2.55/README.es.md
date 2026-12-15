[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.55/docs/releases/v0.2.55/README.ja.md)

# Todo Flow v0.2.55

Se elimina la columna de avisos «Descargando 0% / 25% / 50%…» al descargar una actualización; el progreso solo se ve en el panel de actualización.

## Mejoras

- **Ya no salta un aviso cada 25%**: al descargar una actualización hay un aviso al **empezar** y otro al **terminar**; el progreso intermedio solo aparece en la barra de Ajustes → Actualización de software.
- Antes se lanzaba un aviso por cada `percent % 25 === 0` desde el listener global de inicio, apilando 5–6 tarjetas por descarga y tapando el tablero.
- Los avisos se siguen pudiendo cerrar uno a uno; ese comportamiento no cambia.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.55-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.55-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-0.2.55-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.55/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.55-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.55-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.54 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Solo cambia la frecuencia de los avisos; descarga, barra de progreso e instalación siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Búsqueda en código: no queda lógica de avisos por progreso en `frontend/src` (se eliminó el bloque `percent % 25 === 0` de `useAppBootstrap.ts`); solo quedan la barra del panel y el aviso único de «descargado».
- `vue-tsc`, build de producción, `gofmt`, `go vet`, `go test ./app/...` y 67 pruebas de vitest pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: el comportamiento de los avisos en una descarga real de 9MB (aquí no se completó la descarga); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.55)
