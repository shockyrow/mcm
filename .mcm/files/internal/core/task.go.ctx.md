# File Context: internal/core/task.go

## Purpose
Implements workspace creation, active workspace selection, task listing/editing/completion/cleanup, and bug-fix recovery workspaces.

## Responsibilities
- Persist task metadata, manifest, and Task.md outside the project.
- Resolve and switch active workspaces.
- Archive completed workspaces and apply retention rules.
- Create fix workspaces using backup snapshots from prior tasks.

## Important elements
`createWorkspace` creates unique task directories and sets active state. `CreateFixTask` loads the source task, copies its backups, carries over the manifest and original task text, then uses the task-fix template.

## Dependencies and relationships
Uses `domain`, workspace/manifest helpers, and file persistence functions from other core files.

## Constraints and invariants
Task names are normalized to safe slugs. Active task state is scoped to the project's UUID. Archived workspaces preserve their backups until cleanup removes them.

## Change guidance
When changing lifecycle operations, test both active and archived task sources and verify backup recovery survives archiving.

## Uncertainties
Retention rules currently delete if either supplied condition matches.
