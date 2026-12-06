# Context: `internal/core/bundle.go`

## Purpose

Builds the traditional tree bundle and all supported LLM handoff formats. It is part of the core use-case layer and does not depend on the CLI or OS-specific process implementation.

## Main responsibilities

- `PackBundle` rebuilds `workspace/bundle/` from live project files, workspace Task.md, project map, system prompt, selected per-file contexts, and mode-specific files such as contextify templates or fix-task snapshots.
- `BuildDelivery` selects `flat`, `prompt`, `zip`, or `tree` output.
- Flat output is stored in `workspace/bundle-flat/`. Every file is written at the directory root with a sequence-prefixed unique filename. `MCM-MANIFEST.json` maps each attachment name to its project-relative target, role, and writable status.
- The same flat manifest is persisted privately as `delivery-manifest.json` in the workspace so `apply.go` can map response-ZIP entries back to project paths.
- ZIP output contains the flat files plus the manifest, with root-level archive entries.
- Prompt output is `workspace/MCM-PROMPT.txt`. It concatenates the actual prompt, task, project/system context, selected source files and file contexts, and mode-specific references. UTF-8 text uses dynamically sized Markdown fences; binary/non-UTF-8 content is represented as Base64.
- `OpenDelivery` opens flat/tree directories in the configured file manager, opens ZIP output's containing workspace directory, or opens the prompt file in the configured editor.

## Design notes

- `copyFile` and archive writing stream bytes with `io.Copy`.
- Sequence prefixes prevent collisions between different source paths that share the same basename.
- `classifyBundleInput` identifies read-only instruction/task/reference files versus editable project files and contexts.
- Keep manifest mapping, prompt output instructions, and `apply.go` ZIP remapping in agreement.
