# MCM Project Map

## Purpose

MCM (My Context Manager) is a local, model-agnostic and VCS-agnostic CLI. It prepares selective project context for manual LLM handoff, supports several delivery formats for upload-limited models, and validates/applies a returned ZIP. It is designed to work for software and non-code projects alike.

## Entry point and delivery

- `cmd/mcm/main.go` creates OS path configuration, the filesystem/process launcher, core service, and CLI application.
- `internal/delivery/cli/app.go` defines all commands using urfave/cli/v3. In particular, `mcm open --format` selects flat attachments (default), a single copy-and-paste prompt, a flat ZIP archive, or the traditional tree layout.
- `internal/core/bundle.go` builds the delivery artifacts. Flat attachments use sequence-prefixed filenames plus `MCM-MANIFEST.json`; the active workspace stores a private mapping so `mcm apply` can restore the original project-relative destinations. Prompt delivery writes `MCM-PROMPT.txt` and opens it in the configured editor. ZIP delivery archives the flat attachments.
- The core does not import the CLI framework or write directly to standard output. It accepts plain arguments and returns domain values/reports.

## Core packages

- `internal/domain/models.go` defines project, configuration, workspace, bundle-format, manifest, token, and apply report types.
- `internal/core/` implements setup/configuration, project initialization, task lifecycle, path tracking, contextification, token estimates, nested/flat/prompt/ZIP bundle generation, ZIP validation, protected apply, and backup/recovery behavior.
- `internal/infra/` provides OS-specific config/data/cache paths and editor/file-manager launching.
- `internal/templates/` embeds the Markdown defaults using `//go:embed`; `defaults/` contains the source-of-truth templates.

## Data flow

1. `mcm init` creates `.mcm/` in a project and registers a UUID in `.mcm/.project-id`.
2. Workspaces live outside the project under the user's data directory, keyed by project ID. Each workspace stores metadata, Task.md, and a manifest of project-relative file paths.
3. `mcm add` updates the manifest only. `mcm open` reads live project files, global context, selected per-file contexts, and task data to build the requested delivery format.
4. Flat deliveries contain only root-level attachment files and a manifest mapping each generated filename to its original path. ZIP deliveries contain the same flat set in one archive. Prompt deliveries concatenate every supplied file into a single text document, preserving text and Base64-encoding binary/non-UTF-8 data.
5. An LLM returns a ZIP. `mcm apply` maps flattened filenames back to original paths when a flat delivery manifest is active, rejects unsafe paths, checks unchanged files, asks before protected changes, snapshots overwritten source files, and applies accepted files.
6. `mcm task fix` creates a new workspace containing current source plus pre-apply snapshots under `previous_working/`.
7. `mcm tokens` estimates the context using a streaming Unicode-character count divided by four; it is a lightweight heuristic, not a provider tokenizer.

## Project constraints

- Target Go 1.26.0 or newer; development Compose uses `golang:latest`.
- Only direct third-party dependency: `github.com/urfave/cli/v3`.
- Do not invoke or depend on Git or any other VCS.
- Do not copy project source files during `add`; pack current contents only on `open`. There is intentionally no `sync` command.
- Prompts are separate embedded Markdown files, then copied to per-project `.mcm/` for customization/reset.
- Keep core use cases independent of CLI delivery so a future UI can reuse them.

## Build and verification

Run `make tidy`, `make test`, and `make build` using the supplied Compose development environment. The local user is responsible for project-specific verification after applying LLM changes.
