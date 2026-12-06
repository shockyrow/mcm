# File Context: internal/core/project.go

## Purpose
Implements project initialization, embedded template copying, project directory-tree generation, and template reset.

## Responsibilities
- Generate a UUID project identifier.
- Create `.mcm/` with root context documents, templates, and per-file context storage.
- Optionally create a bootstrap workspace containing the project directory tree.
- Restore project copies from embedded template defaults.

## Important elements
`InitProject` seeds `.mcm` and creates the bootstrap task. `BuildProjectTree` skips common dependency/build directories and caps the tree size. `ResetTemplates` copies embedded defaults back into the project.

## Dependencies and relationships
Uses `domain`, `templates`, and other core helpers.

## Constraints and invariants
Embedded defaults are the source of truth; editing a project's copies must not mutate the executable defaults. Only `.mcm/` is project-local; workspaces are external.

## Change guidance
Changing the directory layout requires updating packing, token estimation, reset logic, README, and project contexts together.

## Uncertainties
The ignore list for project-tree generation is currently a practical built-in set, not user-configurable.
