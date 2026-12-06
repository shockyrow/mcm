# File Context: internal/infra/paths.go

## Purpose
Resolves MCM's global configuration, data, and cache directories and creates them when required.

## Responsibilities
- Use Go's user config and cache directory helpers.
- Select platform-appropriate data locations: XDG/`~/.local/share` on Linux-like systems, Application Support on macOS, and Local AppData on Windows.
- Honor `XDG_DATA_HOME` on the default Unix-like path.
- Provide project-ID-scoped storage paths and create global directories.

## Important elements
`DefaultPaths` builds the platform paths. `Paths.ConfigFile` returns `config.json`, and `Paths.ProjectData` returns the data directory for a project ID. `EnsurePaths` creates config, data, cache, and projects directories.

## Dependencies and relationships
Used by `cmd/mcm` and injected into `core.Service`; `infra` contains the platform process launcher as well.

## Constraints and invariants
Do not store workspaces under the project root. Keep path construction centralized so tests can substitute temporary directories.

## Change guidance
When changing platform paths, preserve XDG behavior and document the resulting locations in README.md.

## Uncertainties
The Windows fallback assumes the conventional `AppData/Local` location when `LOCALAPPDATA` is not set.
