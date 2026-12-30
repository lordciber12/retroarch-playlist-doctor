<p align="center"><img src="assets/logo.svg" width="128" alt="Logo de RetroArch Playlist Doctor"></p>

<h1 align="center">RetroArch Playlist Doctor</h1>

<p align="center">
  Español · <a href="README.md">English</a>
</p>

<p align="center">
  <img alt="Licencia: MIT" src="https://img.shields.io/badge/license-MIT-teal">
  <img alt="Go 1.21+" src="https://img.shields.io/badge/Go-1.21%2B-8b5cf6">
  <img alt="Plataformas: Windows, Linux" src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux-0d1530">
  <img alt="Estado: parte 1 (CLI)" src="https://img.shields.io/badge/estado-CLI%20(parte%201)-19d3c5">
</p>

Herramienta gratuita y de código abierto (MIT) que encuentra y arregla listas de reproducción de RetroArch rotas: archivos que faltan, duplicados, núcleos incorrectos y miniaturas que no coinciden. **Primero simulación (dry-run) y siempre con copia de seguridad.**

> **La interfaz gráfica llega en la parte 2 (UI oscura y moderna).** Esta versión es el núcleo de línea de comandos.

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

## Hoja de ruta

- Parte 2: interfaz gráfica (UI oscura y moderna).
- Publicar releases / binarios.
- Posible edición "Pro" de pago único en el futuro: **solo una idea de hoja de ruta, no existe nada de eso ni hay código de pagos**. Todo lo de este repositorio es gratuito y MIT.

## Aviso

No está afiliado ni respaldado por Libretro ni RetroArch. Este repositorio no contiene ROMs, BIOS ni contenido con copyright; los datos de ejemplo son inventados y son archivos vacíos.

## Licencia

MIT. Copyright © 2026 Anthony Atencio / ElementX Corporation. Ver [LICENSE](LICENSE), [CONTRIBUTING](CONTRIBUTING.md) y [SECURITY](SECURITY.md).
