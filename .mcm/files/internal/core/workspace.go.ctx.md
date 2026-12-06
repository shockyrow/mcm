# File Context: internal/core/workspace.go

## Purpose
Manages selected project paths in a workspace manifest, contextify/recontext workspaces, and status reporting.

## Responsibilities
- Validate project-relative file and directory inputs and reject symlink components.
- Expand directory selections into regular files while skipping common generated directories.
- Allow explicitly selecting the project root (`.`) to track eligible files recursively while excluding `.mcm/` and ignored generated directories.
- Add/remove manifest entries without copying source files.
- Create context-generation/update workspaces.
- Report context coverage and live file status.

## Important elements
`safeRelativePath` prevents traversal outside the project. `ensureNoSymlinkPath` rejects symlink components and validates existing file targets. `collectProjectFiles` expands file/directory selections, including a root selection. `AddFiles` and `RemoveFiles` persist manifest updates. `Contextify` creates a dedicated context-only workspace, and `GetStatus` reports current manifest state.

## Dependencies and relationships
Uses domain manifests and workspace/task helpers; token estimation is used after add/status. `PackBundle` later reads the live paths recorded here.

## Constraints and invariants
Only regular project files are tracked. `.mcm/` is managed by MCM and cannot be added as a normal source path. Add is manifest-only; current content is copied later by PackBundle. Directory arguments are expanded rather than stored as directory entries.

## Change guidance
Any path-policy change must be mirrored in ZIP apply tests and bundle packing to keep project-root boundaries consistent.

## Uncertainties
The directory expansion ignore list is shared with project tree generation.
