# File Context: cmd/mcm/main.go

## Purpose
Executable entry point for the `mcm` CLI.

## Responsibilities
- Resolves OS-standard global paths.
- Constructs the core service and OS launcher.
- Runs the urfave/cli v3 adapter and reports fatal errors.

## Important elements
`main` wires `infra.DefaultPaths`, `core.NewService`, and `cli.New`; `fatal` writes an error to stderr and exits non-zero.

## Dependencies and relationships
Depends on `internal/core`, `internal/delivery/cli`, and `internal/infra`. It contains no command logic.

## Constraints and invariants
Keep this as composition/wiring code. Avoid moving business logic or output formatting here.

## Change guidance
Update when application startup, global wiring, or process-level error handling changes. Verify with `go build ./cmd/mcm`.

## Uncertainties
The repository's eventual installation/distribution mechanism has not been selected.
