[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.65/docs/releases/v0.2.65/README.ja.md)

# Todo Flow v0.2.65

El inicio silencioso ahora se aplica a cualquier arranque en frío, y «Estado al abrir la ventana principal» decide cómo aparece la ventana al abrirla con el atajo o al hacer clic en el icono de la bandeja (y al iniciar si el inicio silencioso está desactivado).

## Cambios de comportamiento

- **El inicio silencioso se aplica a cualquier arranque en frío**: basta con marcar «Inicio silencioso» en Ajustes → General / Modo de inicio. Si se abre la app desde el exe, el menú Inicio o el inicio automático al iniciar sesión y la app no está en marcha, solo aparece el icono de la bandeja abajo a la derecha: sin ventana principal ni botón en la barra de tareas.
  - Ya no hace falta activar «Iniciar al arrancar». Con solo el inicio silencioso activado, abrir la app manualmente también la oculta en la bandeja; con ambos activados, el inicio de sesión también entra en silencio.
  - Si la app ya está en marcha, volver a abrirla trae al frente la ventana existente (instancia única).
- **«Estado al abrir» controla la ventana invocada**: el atajo global (por defecto `Ctrl+Shift+Space`) y el clic en el icono de la bandeja usan el mismo camino y producen el mismo resultado; el ajuste también decide el estilo de arranque cuando el inicio silencioso está desactivado:
  - Ventana normal: con ventana, aunque el último cierre fuera maximizado;
  - Maximizada: siempre se abre maximizada;
  - Restaurar el estado del último cierre: restaura cómo estaba al cerrar (p. ej. maximizada);
  - Solo bandeja / Minimizada: se mantienen como modos de arranque; al abrirla desde la bandeja o el atajo se restaura el último estado de la ventana.
- **Se guarda el estado antes de ocultar a la bandeja**: `window-state.json` se escribe antes de ocultar la ventana, así que «restaurar el estado del último cierre» refleja el estado real (maximizado/normal) al cerrar.
- **Sin reinicio**: `launch.mode` deja de mostrar «requiere reinicio»; la próxima vez que se abra la ventana principal usará el nuevo estilo.
- Los datos de tareas, el esquema de base de datos y el protocolo de sincronización no cambian.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.65-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.65-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-0.2.65-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.65/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.65-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.65-windows-amd64-setup.exe /S`.

## Notas de actualización

- Desde v0.2.64 o anterior: se reutiliza la carpeta existente; los datos no se tocan.
- Si antes solo estaba activado el inicio silencioso (sin «Iniciar al arrancar»), abrir la app manualmente ahora también la oculta en la bandeja; usa el atajo o haz clic en el icono para mostrarla.
- Si una entrada existente se escribió sin `--silent`, arrancar una vez o cambiar cualquiera de los dos interruptores la reescribe con `--silent`.
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Inicio silencioso (arranque manual en frío, sin `--silent`): con `general.startupSilent=true` y `launch.mode=normal`, ejecutar `todoflow.exe` deja `MainWindowHandle=0` e `IsWindowVisible=false`; `runtime-status.json` registra `launchMode: "tray"`, `silentArg: false`, `trayReady: true`.
- Estilos al abrir (el segundo lanzamiento usa el mismo `ShowWindow` que el clic en la bandeja o el atajo): `normal` → visible sin maximizar; `maximized` → visible y maximizada; `last` con `maximised:true` → visible y maximizada; `last` con `maximised:false` → visible sin maximizar.
- Cerrar a la bandeja y volver a abrir: tras `WM_CLOSE`, `IsWindowVisible=false` y `window-state.json` guarda `maximised:true`; el segundo lanzamiento la muestra con `IsWindowVisible=true` e `IsZoomed=true`.
- Con el inicio silencioso desactivado: ejecutar `todoflow.exe` muestra la ventana; `normal` → sin maximizar, `maximized` → maximizada, `last` (guardada maximizada) → maximizada.
- Textos de la interfaz (comprobados con CDP): la página de inicio muestra «Estado al abrir la ventana principal», la nueva descripción, «Restaurar el estado del último cierre» e «Inicio silencioso»; la página General muestra la descripción actualizada del inicio silencioso.
- Nueva `app/platform/window_start_test.go`: el inicio oculto nunca usa StartState maximizado, precedencia de `startupSilent`/`last`, normal ignora la máxima anterior, `last` restaura maximizada/normal y las decisiones de `hiddenStart`.
- `gofmt`, `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: reinicio real del PC (entrada de inicio al iniciar sesión) de extremo a extremo; esta automatización no hizo clic físico en la bandeja ni inyectó el atajo global (se verificó el `ShowWindow` compartido mediante la revelación por instancia única); firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.65)
