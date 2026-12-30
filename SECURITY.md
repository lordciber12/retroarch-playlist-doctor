# Security policy

## Scope and design

Playlist Doctor is a local command-line tool. It contains **no network code, no telemetry and no credentials**. It reads RetroArch playlists, `retroarch.cfg`, and file listings, and (only with `--apply`) rewrites `.lpl` files and renames thumbnail files after making a backup.

## Reporting a vulnerability

Please report problems privately through GitHub's "Report a vulnerability" feature (Security tab) of this repository, or by contacting the maintainer, Anthony Atencio, through his GitHub profile (lordciber12). Do not open a public issue for security problems. Include the version, your OS, and steps to reproduce. Never attach ROMs, BIOS files, or other copyrighted material.

Examples of in-scope issues: data loss despite a backup, writes outside the playlist/thumbnail folders, path handling that could overwrite unintended files, or crashes on crafted playlist files.

This is an early, unreleased project; fixes are made on a best-effort basis.
