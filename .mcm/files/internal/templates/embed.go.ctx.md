# File Context: internal/templates/embed.go

## Purpose
Exposes the Markdown defaults embedded into the MCM binary.

## Responsibilities
- Embed every file under `defaults/` at compile time.
- Read one named default.
- List embedded default names in deterministic order.

## Important elements
The `//go:embed defaults/*` directive compiles all template files into an `embed.FS`. `Read` and `Names` are small accessors.

## Dependencies and relationships
Uses only Go's `embed`, `io/fs`, `path`, and `sort` packages. Project initialization and reset use this package.

## Constraints and invariants
Keep prompt contents in separate Markdown files; do not move large strings into Go code. Names are relative to the embedded `defaults/` directory.

## Change guidance
When adding a default, add the Markdown file in `defaults/` and ensure project initialization/reset route it to the correct `.mcm/` location.

## Uncertainties
The package does not validate template placeholders; the core performs the currently required substitutions.
