# Contributing

Thanks for helping! Quick rules:

- **Go 1.21+, standard library only.** No third-party dependencies, no network code, no telemetry.
- Run `gofmt -l .`, `go vet ./...` and `go test ./...` before opening a PR.
- Safety first: anything that writes files must stay opt-in, dry-run by default, and back up first.
- Tests must use invented data and empty dummy files (`playlist-doctor demo --out DIR` shows the idea). Never add ROMs, BIOS files, or other copyrighted material, and no RetroArch/Libretro logos or artwork.
- Path logic lives in `internal/pathx` and must be testable on Linux for Windows paths too.
- Layout: `cmd/playlist-doctor` (CLI), `internal/lpl` (playlist parse/serialize), `internal/scan` (checks), `internal/fix` (fixes, backup, restore), `internal/detect` (RetroArch folders), `internal/demo` (test data generator).
- `.github/` is maintained by the owner; CI templates live in `ci/github-workflows/`.

By contributing you agree that your work is released under the MIT license of this project.
