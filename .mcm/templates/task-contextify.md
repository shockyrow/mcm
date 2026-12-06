# Create file context

Create a new per-file context document for every source file listed in this workspace.

For each file `files/<relative-path>`, create `.mcm/files/<relative-path>.ctx.md`. Use `.mcm/file-context.template.md` as the required structure and fill every section with facts supported by the source and supplied project context.

Do not modify, reformat, rename, or return any source/project file. Do not create a context document for a file you were not given. Be explicit about uncertain relationships rather than guessing. Return only the new context files, following `00_PROMPT.md`.
