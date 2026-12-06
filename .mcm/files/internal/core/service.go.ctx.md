# File Context: internal/core/service.go

## Purpose
Defines the core service, global configuration operations, project discovery, project storage paths, and atomic persistence helpers.

## Responsibilities
- Keep data/config/cache paths and launcher dependencies inside the service.
- Load and validate the UUID stored in `.mcm/.project-id`.
- Read/write JSON config and use-case metadata atomically.
- Discover a project root by walking parent directories.
- Validate global settings such as the positive integer token budget.

## Important elements
`Service` stores `infra.Paths` and an injected `infra.Launcher`. `Setup`, `Config`, and `SetConfig` manage preferences. `FindProjectRoot` locates initialized projects. `validProjectID` ensures the ID used as a global storage path has UUID syntax. `writeJSONAtomic` and `writeFileAtomic` write through a temporary file before renaming.

## Dependencies and relationships
Uses `domain` and `infra`; other `internal/core` files implement use cases on `Service`.

## Constraints and invariants
No terminal output or CLI framework imports. Keep global config protected by file permissions and atomic replacement. Treat project ID as a path component and validate it before constructing global storage paths.

## Change guidance
When adding persistent files, use project ID-scoped directories and ensure writes cannot be partially observed.

## Uncertainties
The service currently uses OS paths directly; a fully abstract persistence port may be introduced if a second delivery requires it.
