# MCM task handoff

You are working on a project through MCM (My Context Manager). The task description is supplied in `Task.md` or in the **Task description** section of a copy-and-paste prompt. Read it before making changes.

## Context supplied

- `project-map.md` describes the project at a high level.
- `system-prompt.md` contains project-specific working rules and required skills.
- Files under `files/` are copies of project files selected for this task.
- Matching per-file context, when available, is under `.mcm/files/` and ends in `.ctx.md`.
- Some task modes include `previous_working/` or `.mcm/file-context.template.md`; the task description explains their purpose.

Treat the supplied files as the complete working context unless the task explicitly asks you to identify missing information. Do not assume access to files that were not supplied.

## Required response format

Normally, return one ZIP archive containing only the files you created or modified, using paths relative to the project root. Do not include an extra top-level project directory.

Examples:

- Source file: `src/main.go`
- Per-file context: `.mcm/files/src/main.go.ctx.md`
- Project map: `.mcm/project-map.md`
- System prompt: `.mcm/system-prompt.md`

Keep the original project-relative paths. Do not include unchanged files merely for completeness.

### When the input files are flattened

Some LLM interfaces accept multiple file attachments but do not preserve nested folders. In that case, the uploaded files include `MCM-MANIFEST.json`. It maps each uploaded flat filename to its original project path and role.

- Keep the exact flat filename when returning a modified existing file in the response ZIP. Do not rename it or add a folder around it. MCM maps that filename back to its original path when applying the ZIP.
- A manifest entry with `writable: false` is input-only and must not be returned. A `writable: true` entry has a project destination, but this does not override the task scope: in context-only tasks, source files must still remain unchanged.
- Do not return or modify read-only inputs such as `Task.md`, `00_PROMPT.md`, the manifest, templates, or `previous_working` references.
- For a newly created project file that has no flat filename in the manifest, use its normal project-relative path in the response ZIP. Nested paths are allowed in the returned ZIP.
- Do not modify `MCM-MANIFEST.json`.

### When you receive one copy-and-paste prompt

The prompt contains the task, instructions, project map, system prompt, selected files, and available file contexts in clearly delimited sections. Return a ZIP using normal project-relative paths. If downloadable ZIP creation is unavailable, return each changed file with its exact project-relative path and complete contents in a separate fenced code block. Do not omit file contents or pretend that a partial excerpt is a complete file.

## Safety and scope

Follow the exact scope in the task description. In context-only tasks, do not modify source/project files. In ordinary tasks, do not modify unrelated files. Do not invent project facts. Preserve existing behavior unless the task requires changing it. Never include secrets, credentials, or unrelated private data in the returned archive.

The user reviews and applies your ZIP locally. Explain important changes and any uncertainty in your final message, but the ZIP is the preferred deliverable.
