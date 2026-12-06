# Bootstrap project context

Create the initial project context for this project. The supplied directory tree is below. Use it as a navigation aid, not as proof of what a file does.

## Required output

1. Populate `.mcm/project-map.md` with an accurate high-level overview: purpose (only if inferable), important directories/files, architecture, relationships, and known build/run/test entry points.
2. Populate `.mcm/system-prompt.md` with project-specific instructions, technical conventions, safety constraints, and verification guidance that are supported by the supplied tree and files.
3. Do not modify source/project files. Do not invent functionality or claim to have inspected files that were not provided.

## Project directory tree

{{PROJECT_TREE}}

If the tree alone does not provide enough information, say so in the relevant context document and request the most useful additional files. Return changed global context files using the ZIP contract in `00_PROMPT.md`.
