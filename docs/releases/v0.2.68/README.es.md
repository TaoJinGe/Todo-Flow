[简体中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.md) · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.en.md) · **Español** · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.68/docs/releases/v0.2.68/README.ja.md)

# Todo Flow v0.2.68

Corrige «tengo el inicio silencioso activado, pero al arrancar sigue apareciendo la ventana principal». Ahora tanto **abrir la app manualmente** como **iniciarla al arrancar** muestran solo el icono de la bandeja abajo a la derecha cuando «Inicio silencioso» está activado; la ventana principal solo aparece con el atajo o al hacer clic en el icono de la bandeja.

## Causa raíz

1. **La app podía arrancar dos veces al iniciar sesión**: las versiones antiguas usaban el autostart de Wails, que registraba en `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` un valor llamado `todo-flow` (sin `--silent`). Desde v0.2.41 la app escribe su propio valor `Todo Flow` (con `--silent`), pero nunca borró el antiguo `todo-flow`. Si quedaba ese residuo, Windows iniciaba dos instancias al entrar; el callback de instancia única de la segunda llamaba a «mostrar ventana principal» y rompía el inicio silencioso.
2. **El callback de instancia única siempre mostraba la ventana**: `OnSecondInstanceLaunch` llamaba siempre a `ShowWindow()`, aunque la primera instancia se hubiera iniciado en silencio/solo bandeja con la ventana oculta.

## Correcciones

- **Limpieza de entradas de inicio antiguas/duplicadas**: cada vez que se aplica la configuración de inicio automático, la app recorre HKCU Run y elimina los valores distintos de `Todo Flow` que apuntan a esta app (la ruta actual del exe, o el nombre antiguo de Wails `todo-flow` apuntando a `todoflow.exe`); también se ejecuta al desactivar el inicio automático. Los residuos de versiones anteriores ya no pueden causar un doble arranque.
- **Un segundo lanzamiento ya no rompe el modo silencioso**: nuevo `Desktop.HandleSecondInstance()`. Si la instancia principal se inició en modo silencioso/solo bandeja y su ventana está oculta, una segunda instancia **no** muestra la ventana principal (cubre el arranque conjunto de entradas y el doble clic manual en el icono); el atajo y el clic en la bandeja la siguen mostrando. Una segunda instancia de un arranque no silencioso sigue trayendo la ventana al frente.
- **Redacción más clara (5 idiomas)**: la descripción de «Inicio silencioso» ahora dice «Al abrir la app manualmente o al iniciarla en el arranque, solo se muestra el icono de la bandeja…; usa el atajo o haz clic en el icono para mostrarla». No se añade otro ajuste.
- Datos de tareas, esquema de base de datos, protocolo de sincronización y las reglas de estilo de ventana del modo silencioso no cambian.

## Descargas

| Plataforma | Tipo | Descarga |
| --- | --- | --- |
| Windows x64 | **Recomendado**: instalador (NSIS) | [todoflow-0.2.68-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64-setup.exe) |
| Windows x64 | Versión portable (zip) | [todoflow-0.2.68-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-0.2.68-windows-amd64.zip) |
| Servidor | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-windows-amd64.exe) |
| Servidor | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/todoflow-server-linux-amd64) |
| Verificación | Lista SHA-256 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.68/SHA256SUMS.txt) |

## Instalación

1. Ejecuta `todoflow-0.2.68-windows-amd64-setup.exe` y acepta el UAC.
2. La carpeta por defecto es `D:\Program Files (x86)\Todo Flow` (sin D vuelve a C).
3. Usa «Examinar» para cambiarla.
4. Instalación silenciosa: `todoflow-0.2.68-windows-amd64-setup.exe /S`.

## Notas de actualización

- Al actualizar desde v0.2.63–v0.2.67 con una base de datos que ha completado la migración de limpieza de etiquetas antiguas: se reutiliza la carpeta de instalación existente; v0.2.68 no añade nuevas migraciones de datos.
- **Al actualizar directamente desde v0.2.62 o anterior (o usar una base de datos en la que la limpieza de etiquetas antiguas aún no se ha ejecutado)**: el primer inicio elimina las etiquetas antiguas y los vínculos de etiquetas en las tareas, y restablece la agrupación por etiquetas a agrupación por secciones.

> **Copia de seguridad antes de actualizar (si quieres conservar los datos de etiquetas antiguas)**: en v0.2.62 o anterior, abre Ajustes → Datos, pulsa «Crear copia ahora», pulsa «Verificar» para esa copia en la lista y guarda otra copia del archivo `.db` generado (en otra carpeta o en la nube).
>
> **Restaurar una copia de seguridad no recupera etiquetas utilizables**: v0.2.68 aún no ofrece interfaz de etiquetas ni agrupación por etiquetas; aunque restaures una copia anterior a la actualización, las etiquetas antiguas no se podrán usar en la aplicación. Esta nota no promete ninguna ruta de degradación ni de recuperación. Consulta [la nota de copia de seguridad previa a la actualización de v0.2.63](https://github.com/TaoJinGe/Todo-Flow/releases/tag/v0.2.63).
- Si una versión anterior dejó un valor `todo-flow` con el inicio automático activado, la primera ejecución tras actualizar lo limpia; los siguientes arranques solo inician una vez.
- Para comprobar: Ajustes → General / Modo de inicio → «Inicio silencioso»; para arrancar al iniciar sesión también hay que activar «Iniciar al arrancar».
- **No hay clave de firma de actualizaciones**; el cliente muestra la actualización como no firmada.

## Avisos de seguridad

- Todos los archivos se compilan localmente; `SHA256SUMS.txt` cubre todos los adjuntos.
- El instalador **no está firmado**; SmartScreen puede avisar de un editor desconocido.

## Alcance de la verificación

- Reproducción (build previo al arreglo): `general.startupSilent=true`, una instancia con `--silent` (simulando el inicio automático) y 400ms después otra sin argumentos → la ventana principal aparecía: `IsWindowVisible=true`.
- Tras el arreglo, mismo escenario: `MainWindowHandle=0`, `IsWindowVisible=false`.
- Limpieza del registro: se escribieron temporalmente `todo-flow` y `Todo Flow Stale` apuntando al exe actual; tras abrir la app ambos desaparecieron; con el inicio automático desactivado no queda `Todo Flow`.
- Inicio automático simulado: con `general.startAtLogin=true` + `general.startupSilent=true`, un arranque generó el valor de Run `"C:\...\todoflow.exe" --silent`; iniciar la app con ese comando dio `MainWindowHandle=0`, `IsWindowVisible=false`, y `runtime-status.json` con `launchMode: "tray"` y `silentArg: true`.
- Nuevas pruebas unitarias: `TestCommandExecutable`, `TestIsStaleRunValue`, `TestSecondInstanceShowsWindow`.
- Se restauró el estado: `general.startAtLogin=false`, `general.startupSilent=false`, `launch.mode=normal`, y se eliminaron los valores de registro de prueba.
- `gofmt`, `go vet ./app/...`, `go test ./app/...`, `vue-tsc`, 67 pruebas de vitest y build de producción pasan; GitHub Actions con cinco tareas en verde.
- **Sin verificar**: un reinicio real de extremo a extremo (se verificó con el comando de Run y lanzamientos duplicados simulados); residuos de otras rutas de instalación antiguas; firma de código, Docker, macOS/Linux/ARM64.

[Volver a la página de la versión](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.68)
