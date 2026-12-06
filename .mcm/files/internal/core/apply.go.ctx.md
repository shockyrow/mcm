# Context: `internal/core/apply.go`

## Purpose

Validate LLM response ZIPs, stage entries safely, classify protected changes, and apply accepted changes to the project.

## Main responsibilities

- Validate ZIP paths, reject traversal/absolute/drive-qualified paths, symlinks, duplicate targets, conflicting file/directory paths, and oversized archives.
- Before staging, read the private workspace `delivery-manifest.json` when a flat or ZIP-flat handoff was produced. It must match the active project's ID and active workspace name.
- Map exact root-level flattened filenames back to their original project-relative paths. Read-only bundle inputs and `MCM-MANIFEST.json` are ignored. Unknown sequence-prefixed flat names are rejected. Normal project-relative paths remain available for newly created files.
- Compare content hashes to skip unchanged entries.
- Protect project-map and system-prompt files, and source files in contextify/recontext workspaces. Per-file context updates are normally safe.
- Snapshot the previous version of existing source files before replacement so `mcm task fix` can create a recovery workspace.
- Apply files atomically and retain rejected protected entries for manual review when the user declines confirmation.

## Design notes

- `classifyApplyPath` controls `.mcm/` output allowances and workspace-mode source protection.
- `stageZip` performs validation/staging before any project file is written.
- Preserve the distinction between an input attachment's flattened filename and its canonical project destination.
