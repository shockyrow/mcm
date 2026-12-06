# File Context: compose.yaml

## Purpose
Defines the existing development container: golang:latest, current UID/GID, /app working directory, repository mount, Go cache mount, and read-only passwd mount. It is preserved from the user-supplied environment.

## Responsibilities
See purpose above.

## Important elements
The file is small and self-contained; its names and values are consumed by the development workflow.

## Dependencies and relationships
See the project map for how this file relates to the build and documentation flow.

## Constraints and invariants
Preserve the user's supplied Docker Compose development environment.

## Change guidance
Update this context if the file's actual behavior or build contract changes.

## Uncertainties
No hidden behavior is assumed beyond the file contents.
