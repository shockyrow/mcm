# File Context: Makefile

## Purpose
Provides host-facing make targets that run Go commands through the existing Docker Compose dev service. `build` creates mcm from ./cmd/mcm; test/tidy/shell invoke the corresponding Go or shell command in the container; clean removes the host binary.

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
