# Context: `internal/core/tokens.go`

## Purpose

Estimate the size of the handoff contents without loading large files into memory or depending on a provider tokenizer.

## Main responsibilities

- Count UTF-8 Unicode code points in text files as a stream and estimate tokens as `ceil(characters / 4)`.
- Detect NUL or invalid UTF-8 while reading. Prompt delivery Base64-encodes those files, so token estimation uses the Base64 encoded character length instead of undercounting their raw bytes.
- Include the handoff prompt, Task.md, project map, system prompt, the contextification template when relevant, selected source files, available per-file contexts, and previous versions for fix workspaces.
- Sort the report by estimated token count and optionally compare it with a configured or explicit budget.

The estimate remains a rough heuristic; it is not an exact model tokenizer and does not include every formatting/header character added by prompt export.
