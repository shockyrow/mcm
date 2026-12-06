# Context: `internal/templates/defaults/00_PROMPT.md`

## Purpose

The default instruction document supplied to every LLM handoff. It is embedded at build time and copied into each project's `.mcm/templates/00_PROMPT.md` for local customization.

## Content contract

- Identifies Task.md as the task description and explains the project map, system prompt, source files, contexts, and optional mode-specific references.
- Normally requests a ZIP of only modified/new files with project-relative paths.
- Explains flat handoffs: `MCM-MANIFEST.json` maps attachment names; modified existing files must retain exact flat filenames; new files use normal project-relative ZIP paths; manifest/read-only inputs are not to be returned.
- Explains single-prompt handoffs: use normal project-relative paths in the output ZIP, or provide complete file contents with exact paths when downloadable ZIP output is unavailable.
- States safety and scope rules, including no unrelated changes and no invented project facts.

Keep this prompt synchronized with the filename mapping and apply behavior in `internal/core/bundle.go` and `internal/core/apply.go`.
