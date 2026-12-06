# Context: `internal/domain/models.go`

## Purpose

Defines plain domain types used between the core, infrastructure, and delivery layers.

## Relevant types

- `BundleFormat` and its constants: `flat`, `prompt`, `zip`, and `tree` handoff variants.
- `WorkspaceMode`: standard, bootstrap, contextify, recontext, and fix.
- `Config`, `Project`, `WorkspaceMeta`, and `Manifest` hold preferences and project/workspace identity/state.
- Token and apply report types carry inspection results to presentation code.

The bundle format type is intentionally a small domain enum-like string type, allowing the CLI to validate and the core to implement formats without importing urfave/cli.
