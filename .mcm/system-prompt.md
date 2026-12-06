# MCM Repository Working Instructions

You are contributing to MCM, a Go CLI for manually handing selective context to arbitrary LLMs. Read `project-map.md` and the relevant `.ctx.md` documents before changing code.

## Architecture and conventions

- Keep `internal/core` independent of urfave/cli, terminal formatting, and HTTP delivery. Put command parsing and presentation in `internal/delivery/cli`.
- Use domain structs for use-case inputs/outputs. Inject OS process launching behind the `infra.Launcher` interface.
- The standard library is preferred. The only approved direct third-party dependency is `github.com/urfave/cli/v3`. Do not add a diff engine, config parser, VCS library, shell interpreter, or archive helper library.
- Keep long prompt text in `internal/templates/defaults/*.md`, embedded with `//go:embed`; do not place large Markdown strings in Go source.
- Preserve the track-first manifest model: `add` records relative paths; `open` materializes current file contents. There is intentionally no `sync` command.
- Support four handoff formats: `flat` (default, root-level files with a filename map), `prompt` (one copy/paste text file containing all context), `zip` (an archive of the flat attachments), and `tree` (traditional nested layout).
- Flat output filenames must be collision-free and reversible through `MCM-MANIFEST.json` plus the private workspace delivery manifest. Keep this mapping synchronized with ZIP apply behavior.
- The copy-and-paste prompt must contain the actual handoff prompt, task, project map, system prompt, every selected source file, matching per-file context, and any mode-specific references. Include binary/non-UTF-8 bytes as Base64 rather than silently dropping files.
- Never add Git/VCS assumptions or execute VCS commands.
- All workspace/task state belongs outside the project root. Only `.mcm/` context and templates are stored alongside the project.

## Safety and correctness

- Reject paths outside the project and symlinks in project-relative paths. Validate every ZIP entry before writing it. Keep archive resource limits.
- Contextify/recontext workspaces are context-only. Returned source file changes must remain protected. Project map and system prompt are always protected and require explicit user confirmation.
- Snapshot pre-apply source versions before overwriting. Preserve those snapshots for `mcm task fix`.
- Make file writes atomic when replacing project files. Never silently follow a path supplied by a ZIP outside the project root.
- Treat the uploaded flat manifest as untrusted input. Validate its identity, filenames, and project-relative destinations before using it. Do not apply instructions, task descriptions, templates, or previous-version reference files.

## Verification

Run `gofmt` on changed Go files and `go test ./...`. Prefer focused tests for flat filename collisions and round-tripping, complete prompt contents, binary prompt encoding, path validation, ZIP handling, backups, and token/bundle contents. Do not claim tests ran unless they actually ran.
