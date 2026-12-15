[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.ja.md)

# Todo Flow v0.2.54

El instalador ahora usa **la unidad D** por defecto (`D:\Program Files (x86)\Todo Flow`) y vuelve a la carpeta de C cuando no hay una D utilizable.

## Mejoras

- **Carpeta por defecto en D**: en una instalación nueva, si **D es un disco fijo disponible**, la ruta por defecto es `D:\Program Files (x86)\Todo Flow`.
- **Retroceso inteligente**: sin unidad D, o si D es una unidad de CD o no tiene medio, vuelve a `C:\Program Files (x86)\Todo Flow`; una letra inexistente nunca rompe la instalación.
- **Cómo se detecta**: `GetDriveTypeW("D:\\")` (solo `3` = disco fijo), más fiable que "¿hay archivos en la raíz" y válido también para una D vacía.
- **Sigue siendo elegible**: la página de directorio del asistente permite elegir C o cualquier carpeta.
- **Las actualizaciones conservan la ruta**: una instalación existente se lee de `InstallLocation` en el registro y no se migra a la fuerza a D.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.54-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.54-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.54-windows-amd64-setup.exe` y acepta el UAC.
2. La página de carpeta muestra `D:\Program Files (x86)\Todo Flow` (con D) o `C:\Program Files (x86)\Todo Flow` (sin D).
3. Usa «Examinar» si quieres otra ubicación.
4. Instalación silenciosa: `todoflow-0.2.54-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.53 o anterior: se reutiliza la carpeta anterior; los datos no se tocan.
- Solo cambió la carpeta por defecto; la app, los datos y el protocolo siguen igual.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Retroceso sin D: en esta máquina D es un CD vacío (`GetDriveType` = 5); la instalación silenciosa registró `InstallLocation = C:\Program Files (x86)\Todo Flow` y escribió los archivos.
- Rama D: cambiando temporalmente la letra a C y el destino a `C:\Temp\tfD\Todo Flow`, el instalador registró esa ruta y `todoflow.exe` existía; la rama «disco fijo → carpeta personalizada» se ejecuta.
  (Aquí no hay una D fija real, así que no se verificó en hardware.)
- Ambas instalaciones de prueba se desinstalaron con su propio desinstalador; se borraron carpetas y scripts temporales.
- `gofmt`, `go vet`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción correctos; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: la ruta por defecto en una máquina real con dos discos (C + D); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.54)
