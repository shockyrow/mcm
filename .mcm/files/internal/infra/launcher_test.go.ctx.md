# File Context: internal/infra/launcher_test.go

## Purpose
Tests command-string tokenization used when invoking configured editors and file managers.

## Responsibilities
- Assert Windows executable paths retain backslash separators when quoted.
- Assert escaped whitespace is combined into a single command argument.

## Important elements
The tests call the unexported `splitCommand` helper in the same package and compare its output with expected argument slices.

## Dependencies and relationships
Uses only `reflect` and `testing`; exercises `internal/infra/launcher.go` without launching any process.

## Constraints and invariants
Tests must be deterministic and must not invoke a real editor, file manager, shell, or OS-specific executable.

## Change guidance
Extend coverage when quoting or escaping rules change, especially for Windows paths and shell-free command execution.

## Uncertainties
Platform-specific process-launch behavior is not integration-tested here.
