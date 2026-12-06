# Update existing file context

The selected project files may have changed since their context documents were written. Refresh the context for each selected file using the current source and its existing context.

- Update only `.mcm/files/<relative-path>.ctx.md` documents.
- Do not modify, reformat, rename, or return source/project files.
- Preserve accurate existing information and remove statements that are now demonstrably false.
- Use `.mcm/file-context.template.md` as the structure.
- Propose changes to `.mcm/project-map.md` only when the supplied changes reveal a meaningful project-level structural or responsibility change.
- Propose changes to `.mcm/system-prompt.md` only when a durable project-wide rule or constraint has changed.
- Never change either global file merely to make the prose more polished.

Return only changed context documents and any genuinely necessary global context proposal. The user will be asked separately before global context changes are applied. Follow `00_PROMPT.md`.
