# Context: `internal/core/delivery_test.go`

## Purpose

Regression tests for the multi-format LLM handoff implementation.

## Coverage

- Flat output contains no directories and generates a project/workspace-bound mapping manifest.
- Flat filenames remain distinct when source files share the same basename.
- A response ZIP using a mapped flat filename is applied to the correct original project path.
- Echoed handoff instructions and manifest files are not applied as project content.
- Prompt output contains the handoff prompt, task description, project map, system prompt, selected source, and matching per-file context.
- Binary/non-UTF-8 selected files are represented as Base64 in the prompt file.
- ZIP delivery contains only root-level entries and retains the same reversible mapping as flat attachment delivery.

The tests use the shared helpers in `service_test.go` and an in-memory temporary MCM project. They do not require a live LLM or network access.
