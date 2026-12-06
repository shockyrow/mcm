# Context: `internal/infra/launcher.go`

## Purpose

Defines a small process-launching abstraction and its cross-platform OS implementation.

## Main responsibilities

- `Launcher` exposes `Edit(command, file)` and `Open(command, target)` so core use cases can open a task or prompt file in an editor, or a bundle location in a file manager.
- `OSLauncher.Edit` uses the configured editor, then `$EDITOR`, then a platform default (`vi` or `notepad`).
- `OSLauncher.Open` uses a configured file-manager command or the platform default (`xdg-open`, `open`, or `explorer`).
- `splitCommand` handles basic quotes and escaped whitespace without invoking a shell or performing shell expansion.

`Service.OpenDelivery` uses `Edit` for the one-file copy-and-paste prompt and `Open` for flat/tree directories or the workspace directory containing the ZIP file.
