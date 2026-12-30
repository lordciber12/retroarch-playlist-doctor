<p align="center">
  <a href="README.md"><img src="assets/banner.svg" width="100%" alt="RetroArch Playlist Doctor: find and fix broken RetroArch playlists, safely"></a>
</p>

<h1 align="center">RetroArch Playlist Doctor</h1>

<p align="center">
  <strong>Find and fix broken RetroArch playlists - missing files, duplicates, wrong cores, thumbnail mismatches - safely.</strong>
</p>

<p align="center">
  <a href="README.es.md">Español</a> · English
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-teal"></a>
  <img alt="Go version (from go.mod)" src="https://img.shields.io/github/go-mod/go-version/lordciber12/retroarch-playlist-doctor?color=8b5cf6&logo=go&logoColor=white">
  <img alt="Platforms: Windows, Linux" src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux-0d1530">
  <img alt="Price: free" src="https://img.shields.io/badge/price-free-3fb950">
  <img alt="Status: alpha" src="https://img.shields.io/badge/status-alpha-orange">
  <a href="https://github.com/lordciber12/retroarch-playlist-doctor/releases"><img alt="Latest release (including pre-releases)" src="https://img.shields.io/github/v/release/lordciber12/retroarch-playlist-doctor?include_prereleases"></a>
  <a href="https://github.com/lordciber12/retroarch-playlist-doctor/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/lordciber12/retroarch-playlist-doctor?style=social"></a>
</p>

<p align="center">
  <a href="https://github.com/lordciber12/retroarch-playlist-doctor/releases/latest"><img alt="Download latest release" src="https://img.shields.io/badge/Download-latest%20release-3fb950?style=for-the-badge&logo=github"></a>
</p>

<p align="center">
  <sub>No release is published yet, so that button may show "not found" until the first one exists. Meanwhile, from source with Go (see <a href="#download">Download</a>):</sub><br>
  <code>go install github.com/lordciber12/retroarch-playlist-doctor/cmd/playlist-doctor@latest</code>
</p>

<p align="center">
  <sub>Not affiliated with or endorsed by Libretro or RetroArch.</sub>
</p>

Free, open-source (MIT) tool that finds and fixes broken RetroArch playlists: missing files, duplicates, wrong cores and thumbnail name mismatches. **Dry-run first, always backs up.**

> Two ways to use it: the **command line** and a **local dark GUI** (`playlist-doctor gui`, see [GUI](#gui)).

## Download

1. **Get it.** There is **no published release or prebuilt binary yet**. Until there is one, build from source (Go 1.21+, see [Install](#install)) or use the `go install` one-liner above. Once a release exists, the button above leads to it. The Windows `.exe` is cross-compiled but **has not been run by the maintainer**.
2. **Preview first.** Run `playlist-doctor scan` (read-only) and then `playlist-doctor fix ...` without `--apply`: it is a dry run that only shows what would change. Or try `playlist-doctor demo --out ./demo-ra` for fake data.
3. **Review, then apply.** Check the preview and only then add `--apply` (or confirm in the GUI). Every changed playlist is backed up first, and `restore` brings it back.

## Why you will like it

- 🌙 **Dark, local GUI** - a modern dark web interface (`playlist-doctor gui`) on top of the same engine as the CLI; nothing leaves your machine.
- 👀 **Preview / dry-run first** - see a before/after diff; nothing is written until you confirm.
- 🛟 **Always backs up** - verified backups before any write, and one command to restore.
- 🖥️ **Windows + Linux** - Windows <-> Linux path remapping built in (the Windows build has not been run by the maintainer, see [Limitations](#limitations)).
- 🌍 **English / Spanish** - GUI language switch and documentation in both languages.

⭐ If it is useful to you, consider starring the repo on [GitHub](https://github.com/lordciber12/retroarch-playlist-doctor).

## Why

RetroArch playlists (`.lpl`) silently rot:

- You move your ROM folder or change drive letters and every entry becomes a dead path.
- Scanning twice leaves duplicate entries.
- A playlist points to a core (`core_path`) you deleted or that moved.
- Thumbnails do not show because the entry label does not match the thumbnail file name. RetroArch replaces `& * / : ` < > ? \ |` with `_` in thumbnail file names and looks for `thumbnails/<db_name without .lpl>/Named_Boxarts|Named_Snaps|Named_Titles/<label>.png`.

Playlist Doctor reports all of this and fixes it safely. (See libretro/RetroArch issues #15120 and #13724 for examples of the pain.)

## Install

Releases are **not published yet**. Build from source with Go 1.21 or newer (standard library only, no dependencies):

```sh
git clone https://github.com/lordciber12/retroarch-playlist-doctor
cd retroarch-playlist-doctor
go build -o playlist-doctor ./cmd/playlist-doctor            # Linux / macOS
GOOS=windows GOARCH=amd64 go build -o playlist-doctor.exe ./cmd/playlist-doctor   # Windows exe
```

## Usage

RetroArch's folder is auto-detected (Windows `%APPDATA%\RetroArch`, Linux `~/.config/retroarch`, Flatpak `~/.var/app/org.libretro.RetroArch/config/retroarch`, Snap). Override with `--dir`. `playlist_directory`, `thumbnails_directory` and `libretro_directory` are read from `retroarch.cfg`.

Try it on generated fake data first (invented game names, empty dummy files):

```sh
playlist-doctor demo --out ./demo-ra
playlist-doctor scan --dir ./demo-ra
```

```sh
playlist-doctor scan                       # report for every playlist (add --json for machine output)
playlist-doctor scan "My Playlist.lpl"     # or specific files

# Fixes are opt-in and a DRY RUN unless --apply is given:
playlist-doctor fix --remove-dead --dedupe
playlist-doctor fix --remap 'D:\Games\ROMs=/home/me/roms'     # prefix rewrite, Windows <-> Linux aware
playlist-doctor fix --reset-missing-cores --rename-thumbs
playlist-doctor fix --remap 'D:\Roms=E:\Roms' --remove-dead --dedupe --apply

playlist-doctor restore --list             # list backups
playlist-doctor restore --apply            # restore the newest (or --backup NAME)
playlist-doctor version
```

What `scan` reports per playlist: dead content paths (including `archive.zip#inner.rom`: the archive must exist), duplicate entries (same path **and** core), missing cores, thumbnail name mismatches (a similarly named image exists) and missing thumbnails (informational), unreadable JSON, legacy text playlists (reported as "legacy, unsupported"), and a health score 0-100. The score weights dead paths, duplicates, missing cores and thumbnail mismatches per entry; missing thumbnails are not scored. Entry numbers in text output start at 1, in `--json` indexes start at 0.

Fix options: `--remove-dead`, `--dedupe` (keeps the first), `--remap OLD=NEW` (repeatable, first matching rule wins, whole path components only, case-insensitive for Windows prefixes), `--reset-missing-cores` (sets core to `DETECT`), `--rename-thumbs` (renames the existing image to the name RetroArch expects). Other options: `--force`, `--backup-dir`, `--verbose`.

## GUI

A dark, local web interface on top of the same engine as the command line.

```sh
playlist-doctor gui                       # auto-detects RetroArch and opens your browser
playlist-doctor gui --dir ./demo-ra       # use a specific RetroArch folder
playlist-doctor gui --port 8765           # fixed port (default: a random free port)
playlist-doctor gui --no-open             # only print the URL, do not open a browser
```

- **Try with demo data**: a button that creates a fake RetroArch folder (invented games, empty files) in a temporary location, so you can experiment without touching your real playlists. It also lets the GUI start when no RetroArch folder is found.
- **Preview before apply**: pick the fixes you want, press *Preview changes* and review a before/after diff. Nothing is written until you confirm; every changed playlist is backed up first.
- **Backups tab**: lists the backups and restores them (the restore itself is backed up too).
- **English / Spanish switch** in the header.
- **Local only**: the server listens on `127.0.0.1` (loopback) only, checks the `Host` header, and every request needs a random per-run token that is generated at start-up and passed in the URL fragment, which browsers do not send to the server. No external resources are loaded and there is no telemetry.

### Screenshots

These are **real screenshots**: they were taken with a headless Chromium running against `playlist-doctor gui` on the built-in demo data (invented games, empty files).

| Dashboard | Playlist details |
| --- | --- |
| ![Dashboard with the summary, fix options and playlist cards](docs/screenshots/dashboard.png) | ![Detail drawer listing the dead paths of a playlist](docs/screenshots/detail-drawer.png) |
| **Preview of the changes** | **Backups** |
| ![Before/after diff shown before anything is written](docs/screenshots/preview-diff.png) | ![Backups tab after applying the demo fixes](docs/screenshots/backups.png) |

## Safety guarantees

- Nothing is written without `--apply`; the default is always a dry run (also for `restore`).
- Before any write, original playlists are copied to `playlist-doctor-backups/<timestamp>/` (inside the playlist folder) together with a manifest; the copy is verified byte for byte.
- Each new playlist is written to a temporary file, re-parsed to verify it, and only then moved into place.
- Unknown JSON fields and key order are preserved; a file written by RetroArch round-trips byte for byte when nothing changes.
- Thumbnail renames are recorded and undone by `restore`. `restore` itself saves the files it replaces to a new backup.
- Best-effort refusal to write while a RetroArch process is running (override with `--force`).
- Content files, cores and thumbnails are never deleted. No network code, no telemetry, no credentials.

## FAQ

**Does it work with the old text playlists?** No. They are reported as "legacy, unsupported". Re-create them with RetroArch 1.7.5 or newer.

**Why does scan say a Windows path is dead on Linux?** The path cannot exist there; use `--remap` to rewrite it.

**Is the same game with two cores a duplicate?** No, duplicates need the same path and core.

**Does it check inside archives?** Only that the archive file exists.

## Limitations

- JSON playlists only; relative content paths are checked as written (only `~` and RetroArch's `:` prefix are expanded).
- Content inside archives is not opened. Thumbnail matching ignores case and punctuation, and only `.png` files are considered.
- The "RetroArch is running" check is best effort (process list on Linux, `tasklist` on Windows).
- The Windows executable is cross-compiled but has not been run by the author of this change; Windows path logic is unit-tested on Linux.
- The GUI was only exercised on Linux with headless Chromium (screenshots above); it has not been tried on Windows.

## Roadmap

- Published releases / binaries.
- Possible future paid-once "Pro" edition: **roadmap idea only, nothing of the kind exists, there is no payment code**. Everything in this repository is free and MIT-licensed.

## Support the project

Playlist Doctor is free and MIT-licensed, and it stays that way. If it saved you some time and you feel like it, you can chip in towards its upkeep. This is entirely optional: using, sharing or starring the project is just as appreciated, and no donation is ever expected. Donations are not tied to any feature, promise or income.

<p align="center">
  [![Donate with PayPal](https://img.shields.io/badge/Donate-PayPal-00457C?style=for-the-badge&logo=paypal&logoColor=white)](https://www.paypal.com/donate/?business=selementx12%40gmail.com&no_recurring=0&currency_code=USD)
</p>

Ko-fi / GitHub Sponsors: coming soon

## Disclaimer

Not affiliated with or endorsed by Libretro or RetroArch. This repository contains no ROMs, BIOS files or copyrighted content; sample data is invented and consists of empty files.

## License

MIT. Copyright © 2026 Anthony Atencio / ElementX Corporation. See [LICENSE](LICENSE). See also [CONTRIBUTING](CONTRIBUTING.md) and [SECURITY](SECURITY.md).
