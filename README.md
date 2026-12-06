# MCM — My Context Manager

MCM is a small, model-agnostic CLI for preparing focused project context for free-tier web LLMs and small local models. You select the files relevant to a task, MCM creates a fresh handoff bundle outside your project, and the LLM returns a ZIP containing its changes. MCM then validates and applies that ZIP locally.

MCM does not call an LLM, require an API key, depend on a paid AI agent, or require Git or another version-control system. It works with any project that can be represented as files: software, books, scripts, research, video projects, and more.

## Design principles

- **Model agnostic:** the bundle is a set of ordinary Markdown and project files that can be attached to almost any LLM.
- **VCS agnostic:** no Git commands, metadata, or assumptions.
- **Track first, pack on demand:** `mcm add` stores paths in a manifest. The source files are copied only when `mcm open` rebuilds the bundle, so the bundle uses current file contents.
- **Project-local customization:** embedded defaults are copied into each project's `.mcm/` directory. Editing one project's templates does not affect another project.
- **Safe application:** ZIP paths are validated; context-only tasks protect their source files; project map and system prompt changes require confirmation; existing source files are backed up before replacement.
- **Delivery-agnostic core:** business logic lives in `internal/core`. The current CLI adapter uses urfave/cli/v3; a future local web UI can call the same use cases.

## Requirements

- Go **1.26 or newer** to build from source.
- The only direct third-party dependency is [`github.com/urfave/cli/v3`](https://github.com/urfave/cli), pinned in `go.mod`.
- Docker and Docker Compose for the included development workflow. The Compose service uses the official `golang:latest` image.

The repository is configured with `go 1.26.0`. Go 1.27.4 is the latest stable toolchain as of December 6, 2026. The CLI dependency is pinned to urfave/cli v3.14.0. See the [Go release history](https://go.dev/doc/devel/release) and [urfave/cli releases](https://github.com/urfave/cli/releases).

## Quick start

From the repository root:

```sh
make tidy
make test
make build
```

This produces the `mcm` executable in the repository root. The supplied `compose.yaml` and Makefile are intended to be used as-is; Docker runs the Go commands inside the container and writes the binary into the mounted project directory.

Install or place `mcm` somewhere on your `PATH`, then initialize its global directories once:

```sh
mcm setup --editor "nvim" --budget 32000
```

The editor setting is optional. When unset, MCM uses `$EDITOR`, then `vi` on Unix-like systems or `notepad` on Windows. The file manager defaults to `xdg-open`, `open`, or `explorer` according to the operating system.

Initialize a project from its root:

```sh
cd ~/projects/my-app
mcm init
```

`mcm init` creates `.mcm/` in the project and activates a bootstrap workspace. The bootstrap `Task.md` asks an LLM to write the initial project map and system prompt from the generated directory tree. Open the workspace in the default **flat** format:

```sh
mcm open
```

The `bundle-flat/` directory contains individual files only—no nested folders—plus `MCM-MANIFEST.json`. Attach all of them to the LLM. The manifest maps each flattened filename back to its original project path. Ask the LLM to preserve the exact filenames in its response ZIP, then apply that ZIP:

```sh
mcm apply ~/Downloads/response.zip
```

For an LLM that cannot accept file uploads, generate one copy-and-paste document instead:

```sh
mcm open --format prompt
```

MCM creates `MCM-PROMPT.txt` and opens it in your configured editor. It contains the handoff instructions, task, project map, system prompt, selected source files, file contexts, and any mode-specific references. Copy the entire document into the LLM conversation.

Other supported formats are a single ZIP containing the flattened files (`mcm open --format zip`) and the original nested-folder layout (`mcm open --format tree`).

After reviewing and testing the result, archive the workspace:

```sh
mcm task done
```

## Typical workflow

### Software development

```sh
# In an initialized project:
mcm task new "add-session-timeout"

# Track just the files needed for the task (directories are expanded recursively).
mcm add src/auth/session.go src/config/

# Or track eligible files throughout the project, excluding .mcm/ and common generated directories.
# mcm add .

# Review the estimated context size.
mcm tokens --budget 12000

# Build a flat bundle (no nested folders) and open it in your file manager.
mcm open

# Or create one archive when the LLM accepts ZIP uploads.
mcm open --format zip

# Or create a single long prompt when the LLM has no file-upload support.
mcm open --format prompt

# Apply the LLM's response ZIP. Flat filenames are mapped to original paths.
mcm apply ~/Downloads/session-timeout.zip

# Run your own checks, inspect the project, and archive the completed task.
mcm task done
```

MCM intentionally does not run project-specific build or test commands. It cannot know whether a project is a Go service, a Vue application, a novel, or a video-editing project. The user remains responsible for reviewing and verifying the LLM's work.

### Writing, video, and other creative work

```sh
cd ~/writing/my-novel
mcm init

# After completing bootstrap, create a focused task.
mcm task new "rewrite-chapter-4"
mcm add chapters/chapter-4.md characters/lead-character.md
mcm open
```

The same workflow applies to a video script, research folder, lesson plan, or any other file-based project. The project map and per-file contexts can describe narrative continuity, style rules, research sources, character relationships, production conventions, or whatever domain matters to that project.

## Project directory layout

Only the `.mcm/` directory is added to the project. Workspaces and temporary bundles are stored outside the project root.

```text
my-project/
├── .mcm/
│   ├── .project-id
│   ├── project-map.md
│   ├── system-prompt.md
│   ├── file-context.template.md
│   ├── templates/
│   │   ├── 00_PROMPT.md
│   │   ├── task-bootstrap.md
│   │   ├── task-contextify.md
│   │   ├── task-recontext.md
│   │   └── task-fix.md
│   └── files/
│       └── src/main.go.ctx.md
└── src/
    └── main.go
```

Global state is stored in OS-appropriate configuration/cache directories and the user's data directory. On Linux, the default locations are:

```text
~/.config/mcm/config.json
~/.cache/mcm/
~/.local/share/mcm/projects/<project-id>/
├── active
├── workspaces/
│   └── <task-name>/
│       ├── meta.json
│       ├── manifest.json
│       ├── Task.md
│       ├── backup/
│       ├── rejected/
│       └── bundle/
└── archive/
```

MCM uses `.mcm/.project-id` to link a project to its external workspaces. This lets a project folder be moved without losing its workspace association, provided `.mcm/.project-id` is preserved.

## Task and workspace lifecycle

- `mcm task new [name]` creates an empty standard task and opens `Task.md` in the configured editor. Use `--no-edit` or `-n` to skip the editor.
- `mcm task list` lists active workspaces; `mcm task list --archived` lists completed workspaces.
- `mcm task switch <name>` changes the active workspace.
- `mcm task edit [name]` opens a task description.
- `mcm task done [name]` moves a workspace to the external archive.
- `mcm task clean --keep 3` keeps the three most recently archived workspaces. `--older-than 7d` removes workspaces older than seven days. When both are supplied, a workspace is removed if either retention condition selects it.
- `mcm task fix [source-task]` creates a recovery workspace from pre-apply backups. It includes the current files and the pre-apply versions under `previous_working/` in the bundle. This is useful when an LLM change introduces a regression such as accidentally deleting app initialization or registration code.

Backups are local to the task workspace. Keep the workspace (or archive it) until you are confident the applied changes are correct. `mcm task clean` can permanently remove archived backups.

## Tracking files and context

`mcm add <paths...>` records project-relative file paths in the active workspace's `manifest.json`; it does not copy source files. Directory arguments are expanded recursively, and common generated/dependency directories are skipped. A newly added or subsequently edited source file is therefore packed with its latest contents.

`mcm remove <paths...>` removes tracked paths from the manifest. It does not delete project files or their project-level context documents.

A per-file context for `src/main.go` lives at `.mcm/files/src/main.go.ctx.md`. When the file is tracked, its context is included automatically if present.

```sh
# Generate missing per-file context for selected files.
mcm contextify src/main.go src/config.go

# Refresh context after you manually edit the files.
mcm contextify --update src/main.go src/config.go
```

Both commands create and activate a dedicated workspace. `contextify` asks the LLM to create new per-file context documents; `contextify --update` asks it to refresh existing context documents. Neither task is intended to change source files. MCM treats any returned source-file changes in these modes as protected and asks before applying them.

The LLM may propose project-map or system-prompt changes when a meaningful project-level change warrants it. MCM always treats those two files as protected and requires confirmation before applying them.

## Templates and project customization

The default Markdown prompts live in `internal/templates/defaults/` and are embedded into the executable with `//go:embed`. `mcm init` copies them into each project. Users edit the project copies, not the embedded source defaults.

```sh
# Restore one prompt to the defaults embedded in the installed binary.
mcm template reset task-fix.md

# Restore every embedded template/document.
mcm template reset
```

The files `project-map.md`, `system-prompt.md`, and `file-context.template.md` are stored directly in `.mcm/`; task and handoff templates live in `.mcm/templates/`.

## Delivery formats and ZIP contract

`mcm open` accepts `--format` (or `-f`) with four choices:

| Format | Output | Best for |
|---|---|---|
| `flat` (default) | `bundle-flat/` with root-level files and `MCM-MANIFEST.json` | LLMs that accept multiple attachments but do not preserve nested folders |
| `prompt` | `MCM-PROMPT.txt`, opened in the configured editor | LLMs that do not support file uploads |
| `zip` | `MCM-BUNDLE.zip` containing the same flattened files and manifest | LLMs that accept one archive upload |
| `tree` | `bundle/` with the original nested directory structure | LLMs that support folder uploads |

### Flat attachment handoff

Every file in `bundle-flat/` is at the directory root. Names are prefixed with a sequence number, so two different project files with the same basename remain distinct. `MCM-MANIFEST.json` records each attachment's original project path, role, and whether it has a project destination. A `writable` entry does not override task scope: source files remain off-limits in context-only tasks, and project-map/system-prompt changes still require user confirmation. Attach the manifest along with the other files.

When returning a ZIP, the LLM must keep the exact flat filename for every modified existing file and put those files at the ZIP root. MCM uses the private `delivery-manifest.json` saved in the active workspace to restore each file to its original project-relative path. The manifest and read-only handoff files are ignored if echoed back. Newly created files may use their normal project-relative paths inside the response ZIP.

### Copy-and-paste handoff

`mcm open --format prompt` writes one UTF-8 text document containing the same task context as the regular bundle: the actual handoff prompt, Task.md, project map, system prompt, selected project files, available per-file contexts, and mode-specific material such as the file-context template or previous versions. Text files are included as text; binary or non-UTF-8 files are represented as Base64 so no tracked bytes are silently omitted. Binary data may not be meaningful to the LLM and can significantly increase prompt size.

The copy-and-paste prompt asks the LLM for a regular response ZIP using original project-relative paths. If ZIP creation is unavailable, it requests complete file contents with exact paths in separate code blocks for manual application.

### Archive handoff

`mcm open --format zip` creates one archive containing the flattened attachments and `MCM-MANIFEST.json`. This solves the upload-side limitation while keeping each attachment's filename mapping intact. The LLM's response ZIP should keep changed existing flat filenames at its root; new files can use original project-relative paths.

### Traditional tree handoff

`mcm open --format tree` retains the original directory layout. Its response ZIP uses normal project-relative paths, as in the example below:

```text
response.zip
├── src/main.go
├── .mcm/files/src/main.go.ctx.md
└── .mcm/project-map.md
```

Do not include an extra top-level project folder. MCM also recognizes a wrapper whose name exactly matches the current project directory's basename.

MCM validates every path and rejects absolute paths, traversal (`..`), duplicate entries, symlinks, and unsupported `.mcm/` metadata paths. ZIP entries are subject to limits of 10,000 files, 512 MiB per file, and 2 GiB total uncompressed content. These limits reduce accidental oversized bundles and archive-bomb risk.

The apply behavior is:

1. Unchanged files are skipped.
2. Per-file context documents are safe to apply directly.
3. Source files in contextify/recontext workspaces are protected because those task modes are context-only.
4. `.mcm/project-map.md` and `.mcm/system-prompt.md` are always protected.
5. If protected changes exist, MCM lists them and asks once: `Apply these protected changes as well? [y/N]`.
6. Answering `N` applies safe per-file context changes, while rejected protected files are saved under the active workspace's `rejected/` directory for manual review.
7. Before overwriting an existing source file, MCM saves its pre-apply version under the active workspace's `backup/` directory. Use `mcm task fix` to create a recovery handoff later.

Use `mcm apply <zip> --dry-run` to inspect an archive without making changes.

## Token estimates

`mcm tokens [task-name] [--budget N]` counts the content that would be included in the bundle: handoff prompt, task, project map, system prompt, tracked source files, available per-file contexts, and mode-specific context templates or recovery copies.

The current estimate is `Unicode character count / 4`, rounded up per file. It is intentionally a quick ballpark, not a model tokenizer. Tokenization varies by model and text; non-English prose, source code, and punctuation can differ substantially. The copy-and-paste format Base64-encodes binary/non-UTF-8 files, so its final size can be larger than the normal estimate. Use the report as a warning signal, not a guarantee of how many tokens a provider will bill or accept.

`mcm status` includes a compact estimate, and `mcm add` prints the new total after tracking files.

## Command reference

| Command | Purpose |
|---|---|
| `mcm setup` | Create global config, data, and cache directories. |
| `mcm config <key> [value]` | Read or set `editor`, `file_manager`, or `token_budget`. |
| `mcm init [--no-workspace]` | Initialize `.mcm/` and optionally create the bootstrap workspace. |
| `mcm template reset [name]` | Restore one or all embedded defaults. |
| `mcm task new [name] [-n]` | Create and activate a standard task. |
| `mcm task list [-a]` | List active or archived tasks. |
| `mcm task switch <name>` | Activate a workspace. |
| `mcm task edit [name]` | Edit `Task.md`. |
| `mcm task done [name]` | Archive a workspace. |
| `mcm task clean [--keep N] [--older-than D]` | Clean archived workspaces. |
| `mcm task fix [source-task] [-n]` | Create a regression-repair workspace from backups. |
| `mcm add <paths...>` | Track project files or directories in the active manifest. |
| `mcm remove <paths...>` | Untrack project paths. |
| `mcm contextify <paths...> [--update]` | Generate or refresh per-file context. |
| `mcm status` | Show active workspace and tracked-file context coverage. |
| `mcm tokens [task-name] [--budget N]` | Estimate the context size. |
| `mcm open [task-name] [--format flat\|prompt\|zip\|tree]` | Rebuild and open a fresh delivery in the selected format. |
| `mcm apply <zip-path> [--dry-run]` | Inspect and apply an LLM response archive. |

Aliases include `t` for `task`, `ls` for `task list`, `sw` for `task switch`, `rm` for `remove`, `ctx` for `contextify`, `st` for `status`, and `tok` for `tokens`.

## Configuration

Global configuration is JSON. The default is equivalent to:

```json
{
  "editor": "",
  "file_manager": "",
  "token_budget": 32000
}
```

Examples:

```sh
mcm config editor "code --wait"
mcm config file_manager "ranger"
mcm config token_budget 16000
mcm config token_budget
```

Editor/file manager commands are split into arguments without shell evaluation. Simple quoting is supported; shell pipelines, variable expansion, and compound shell expressions are intentionally not executed.

## Project implementation layout

```text
cmd/mcm/                  executable entry point
internal/domain/          domain models
internal/core/             delivery-agnostic use cases
internal/templates/        embedded Markdown defaults
internal/infra/             OS paths and process launching
internal/delivery/cli/      urfave/cli/v3 adapter
.mcm/                      MCM context for this repository
```

## Current limitations

- MCM does not contact or integrate with LLM providers. The handoff is manual by design.
- Token estimates are approximate and do not call provider tokenizers.
- MCM does not run builds, tests, formatters, or other project-specific checks.
- File-manager and editor launching uses the host OS. A custom command is executed directly (not through a shell).
- A project should not be edited by another process during the short interval between ZIP validation and apply. MCM checks paths and stages ZIP contents, but cannot lock every external editor/cloud-sync writer.
- The included self-hosted `.mcm/` context describes this implementation and should be updated as the project evolves.

## License

No license has been selected yet. Add a license before publishing or redistributing the project.
