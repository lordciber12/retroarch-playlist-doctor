<p align="center">
  <a href="README.es.md"><img src="assets/banner.svg" width="100%" alt="RetroArch Playlist Doctor: encuentra y repara playlists de RetroArch rotas, sin riesgo"></a>
</p>

<h1 align="center">RetroArch Playlist Doctor</h1>

<p align="center">
  <strong>Encuentra y repara playlists de RetroArch rotas - archivos perdidos, duplicados, cores incorrectos, miniaturas - sin riesgo.</strong>
</p>

<p align="center">
  Español · <a href="README.md">English</a>
</p>

<p align="center">
  <a href="LICENSE"><img alt="Licencia: MIT" src="https://img.shields.io/badge/license-MIT-teal"></a>
  <img alt="Versión de Go (según go.mod)" src="https://img.shields.io/github/go-mod/go-version/lordciber12/retroarch-playlist-doctor?color=8b5cf6&logo=go&logoColor=white">
  <img alt="Plataformas: Windows, Linux" src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux-0d1530">
  <img alt="Precio: gratis" src="https://img.shields.io/badge/price-free-3fb950">
  <img alt="Estado: alfa" src="https://img.shields.io/badge/status-alpha-orange">
  <a href="https://github.com/lordciber12/retroarch-playlist-doctor/releases"><img alt="Última release (incluye pre-releases)" src="https://img.shields.io/github/v/release/lordciber12/retroarch-playlist-doctor?include_prereleases"></a>
  <a href="https://github.com/lordciber12/retroarch-playlist-doctor/stargazers"><img alt="Estrellas en GitHub" src="https://img.shields.io/github/stars/lordciber12/retroarch-playlist-doctor?style=social"></a>
</p>

<p align="center">
  <a href="https://github.com/lordciber12/retroarch-playlist-doctor/releases/latest"><img alt="Descargar la última release" src="https://img.shields.io/badge/Download-latest%20release-3fb950?style=for-the-badge&logo=github"></a>
</p>

<p align="center">
  <sub>Todavía no hay ninguna release publicada, así que el botón puede mostrar "no encontrado" hasta que exista la primera. Mientras tanto, desde el código con Go (ver <a href="#descarga">Descarga</a>):</sub><br>
  <code>go install github.com/lordciber12/retroarch-playlist-doctor/cmd/playlist-doctor@latest</code>
</p>

<p align="center">
  <sub>No está afiliado ni respaldado por Libretro ni RetroArch.</sub>
</p>

Herramienta gratuita y de código abierto (MIT) que encuentra y arregla listas de reproducción de RetroArch rotas: archivos que faltan, duplicados, núcleos incorrectos y miniaturas que no coinciden. **Primero simulación (dry-run) y siempre con copia de seguridad.**

> Dos formas de usarlo: la **línea de comandos** y una **GUI local oscura** (`playlist-doctor gui`, ver [Interfaz gráfica](#interfaz-gráfica-gui)).

## Descarga

1. **Consíguelo.** **Todavía no hay ninguna release ni binario ya compilado.** Hasta que exista, compila desde el código (Go 1.21+, ver [Instalación](#instalación)) o usa el comando `go install` de arriba. Cuando haya una release, el botón de arriba llevará a ella. El `.exe` de Windows se compila de forma cruzada pero **el mantenedor no lo ha ejecutado**.
2. **Primero la vista previa.** Ejecuta `playlist-doctor scan` (solo lectura) y luego `playlist-doctor fix ...` sin `--apply`: es una simulación que solo muestra qué cambiaría. O prueba `playlist-doctor demo --out ./demo-ra` con datos falsos.
3. **Revisa y después aplica.** Comprueba la vista previa y solo entonces añade `--apply` (o confirma en la GUI). Cada lista modificada se respalda antes, y `restore` la recupera.

## Por qué te va a gustar

- 🌙 **GUI local y oscura** - una interfaz web moderna y oscura (`playlist-doctor gui`) sobre el mismo motor que la línea de comandos; nada sale de tu equipo.
- 👀 **Vista previa / dry-run primero** - ves un diff antes/después; no se escribe nada hasta que confirmas.
- 🛟 **Siempre con copia de seguridad** - copias verificadas antes de escribir y un comando para restaurar.
- 🖥️ **Windows + Linux** - reescritura de rutas Windows <-> Linux incluida (la versión de Windows no ha sido ejecutada por el mantenedor, ver [Limitaciones](#limitaciones)).
- 🌍 **Español / Inglés** - selector de idioma en la GUI y documentación en ambos idiomas.

⭐ Si te resulta útil, considera darle una estrella al repositorio en [GitHub](https://github.com/lordciber12/retroarch-playlist-doctor).

## Por qué

Las listas de RetroArch (`.lpl`) se estropean sin avisar:

- Mueves la carpeta de ROMs o cambia la letra de unidad y todas las entradas quedan con rutas muertas.
- Escanear dos veces deja entradas duplicadas.
- Una lista apunta a un núcleo (`core_path`) que borraste o movió.
- Las miniaturas no aparecen porque la etiqueta no coincide con el nombre del archivo. RetroArch reemplaza `& * / : ` < > ? \ |` por `_` en los nombres de miniaturas y busca `thumbnails/<db_name sin .lpl>/Named_Boxarts|Named_Snaps|Named_Titles/<etiqueta>.png`.

Playlist Doctor lo detecta y lo arregla de forma segura (ver issues libretro/RetroArch #15120 y #13724).

## Instalación

Todavía **no hay releases publicadas**. Compila desde el código con Go 1.21 o superior (solo biblioteca estándar):

```sh
git clone https://github.com/lordciber12/retroarch-playlist-doctor
cd retroarch-playlist-doctor
go build -o playlist-doctor ./cmd/playlist-doctor            # Linux / macOS
GOOS=windows GOARCH=amd64 go build -o playlist-doctor.exe ./cmd/playlist-doctor   # exe de Windows
```

## Uso

La carpeta de RetroArch se detecta sola (Windows `%APPDATA%\RetroArch`, Linux `~/.config/retroarch`, Flatpak `~/.var/app/org.libretro.RetroArch/config/retroarch`, Snap). Puedes forzarla con `--dir`. Se leen `playlist_directory`, `thumbnails_directory` y `libretro_directory` de `retroarch.cfg`.

Prueba primero con datos falsos generados (nombres inventados, archivos vacíos):

```sh
playlist-doctor demo --out ./demo-ra
playlist-doctor scan --dir ./demo-ra
```

```sh
playlist-doctor scan                       # informe de cada lista (--json para salida de máquina)
playlist-doctor scan "Mi Lista.lpl"        # o archivos concretos

# Las correcciones son opcionales y SIMULACIÓN salvo que uses --apply:
playlist-doctor fix --remove-dead --dedupe
playlist-doctor fix --remap 'D:\Games\ROMs=/home/yo/roms'     # reescribe el prefijo, Windows <-> Linux
playlist-doctor fix --reset-missing-cores --rename-thumbs
playlist-doctor fix --remap 'D:\Roms=E:\Roms' --remove-dead --dedupe --apply

playlist-doctor restore --list             # lista las copias de seguridad
playlist-doctor restore --apply            # restaura la más reciente (o --backup NOMBRE)
playlist-doctor version
```

`scan` informa por lista: rutas muertas (incluye `archivo.zip#interno.rom`: debe existir el archivo comprimido), entradas duplicadas (misma ruta **y** núcleo), núcleos que faltan, miniaturas con nombre distinto (existe una imagen parecida) y miniaturas ausentes (solo informativo), JSON ilegible, listas de texto antiguas ("legacy, no soportada") y una puntuación de salud de 0 a 100. En el texto las entradas se numeran desde 1; en `--json` los índices empiezan en 0.

Opciones de `fix`: `--remove-dead`, `--dedupe` (conserva la primera), `--remap ANTIGUO=NUEVO` (repetible, gana la primera regla que coincida, solo componentes completos, sin distinguir mayúsculas en prefijos de Windows), `--reset-missing-cores` (pone el núcleo en `DETECT`), `--rename-thumbs` (renombra la imagen existente al nombre que RetroArch espera). Otras: `--force`, `--backup-dir`, `--verbose`.

## Interfaz gráfica (GUI)

Una interfaz web local, oscura y moderna, sobre el mismo motor que la línea de comandos.

```sh
playlist-doctor gui                       # detecta RetroArch y abre el navegador
playlist-doctor gui --dir ./demo-ra       # usa una carpeta de RetroArch concreta
playlist-doctor gui --port 8765           # puerto fijo (por defecto: uno libre al azar)
playlist-doctor gui --no-open             # solo muestra la URL, sin abrir el navegador
```

- **Probar con datos de demo**: un botón que crea una carpeta de RetroArch falsa (juegos inventados, archivos vacíos) en una ubicación temporal, para experimentar sin tocar tus listas reales. También permite iniciar la GUI cuando no se encuentra ninguna carpeta de RetroArch.
- **Vista previa antes de aplicar**: elige las correcciones, pulsa *Vista previa* y revisa un diff antes/después. No se escribe nada hasta que confirmas; antes se hace copia de seguridad de cada lista modificada.
- **Pestaña de copias de seguridad**: lista las copias y las restaura (la propia restauración también se respalda).
- **Selector Inglés / Español** en la cabecera.
- **Solo local**: el servidor escucha únicamente en `127.0.0.1` (loopback), comprueba la cabecera `Host`, y cada petición necesita un token aleatorio por ejecución, generado al arrancar y pasado en el fragmento de la URL, que los navegadores no envían al servidor. No se cargan recursos externos y no hay telemetría.

### Capturas de pantalla

Son **capturas reales**: se hicieron con un Chromium sin interfaz (headless) ejecutando `playlist-doctor gui` sobre los datos de demo incluidos (juegos inventados, archivos vacíos). La interfaz de las capturas está en inglés.

| Panel principal | Detalle de una lista |
| --- | --- |
| ![Panel con resumen, opciones de arreglo y tarjetas de listas](docs/screenshots/dashboard.png) | ![Panel lateral con las rutas muertas de una lista](docs/screenshots/detail-drawer.png) |
| **Vista previa de los cambios** | **Copias de seguridad** |
| ![Diff antes/después mostrado antes de escribir nada](docs/screenshots/preview-diff.png) | ![Pestaña de copias tras aplicar los arreglos de demo](docs/screenshots/backups.png) |

## Garantías de seguridad

- No se escribe nada sin `--apply`; por defecto siempre es simulación (también en `restore`).
- Antes de escribir, las listas originales se copian a `playlist-doctor-backups/<fecha-hora>/` (dentro de la carpeta de listas) con un manifiesto; la copia se verifica byte a byte.
- Cada lista nueva se escribe en un archivo temporal, se vuelve a leer para verificarla y solo entonces se mueve a su sitio.
- Se conservan los campos JSON desconocidos y el orden de claves.
- Los renombrados de miniaturas se registran y `restore` los deshace. `restore` guarda antes los archivos que reemplaza en una copia nueva.
- Se niega a escribir (mejor esfuerzo) si RetroArch está en ejecución; `--force` lo omite.
- Nunca borra ROMs, núcleos ni miniaturas. Sin código de red, sin telemetría, sin credenciales.

## Preguntas frecuentes

**¿Funciona con las listas de texto antiguas?** No: se informan como "legacy, no soportada". Vuelve a crearlas con RetroArch 1.7.5 o superior.

**¿Por qué en Linux una ruta de Windows sale como muerta?** Ahí no puede existir; usa `--remap`.

**¿El mismo juego con dos núcleos es duplicado?** No; hace falta misma ruta y mismo núcleo.

**¿Mira dentro de los comprimidos?** Solo comprueba que exista el archivo comprimido.

## Limitaciones

- Solo listas JSON; las rutas relativas se comprueban tal cual (solo se expanden `~` y el prefijo `:` de RetroArch).
- No abre los archivos comprimidos. La comparación de miniaturas ignora mayúsculas y puntuación y solo considera `.png`.
- La detección de "RetroArch en ejecución" es de mejor esfuerzo.
- El ejecutable de Windows se compila de forma cruzada pero el autor de este cambio no lo ha ejecutado; la lógica de rutas de Windows se prueba en Linux.
- La GUI solo se ha probado en Linux con Chromium headless (capturas de arriba); no se ha probado en Windows.

## Hoja de ruta

- Publicar releases / binarios.
- Posible edición "Pro" de pago único en el futuro: **solo una idea de hoja de ruta, no existe nada de eso ni hay código de pagos**. Todo lo de este repositorio es gratuito y MIT.

## Apoya el proyecto

Playlist Doctor es gratuito y de licencia MIT, y seguirá siéndolo. Si te ahorró tiempo y te apetece, puedes colaborar con su mantenimiento. Es totalmente opcional: usarlo, compartirlo o darle una estrella se agradece igual y nunca se espera una donación. Las donaciones no están ligadas a ninguna función, promesa ni ingreso.

<p align="center">
  [![Donate with PayPal](https://img.shields.io/badge/Donate-PayPal-00457C?style=for-the-badge&logo=paypal&logoColor=white)](https://www.paypal.com/donate/?business=selementx12%40gmail.com&no_recurring=0&currency_code=USD)
</p>

Ko-fi / GitHub Sponsors: próximamente

## Aviso

No está afiliado ni respaldado por Libretro ni RetroArch. Este repositorio no contiene ROMs, BIOS ni contenido con copyright; los datos de ejemplo son inventados y son archivos vacíos.

## Licencia

MIT. Copyright © 2026 Anthony Atencio / ElementX Corporation. Ver [LICENSE](LICENSE), [CONTRIBUTING](CONTRIBUTING.md) y [SECURITY](SECURITY.md).
