# File Context: internal/templates/defaults/project-map.md

## Purpose
Starter project map to be populated by the first bootstrap task; it outlines the sections expected for project purpose, structure, data flow, constraints, and verification.

## Responsibilities
Provides reusable prompt/template text that is copied into each initialized project.

## Important elements
The Markdown body itself is the user-facing prompt content; it is kept outside Go source and embedded by internal/templates/embed.go.

## Dependencies and relationships
Consumed by project initialization, bundle packing, contextify/recontext, task creation, or LLM handoff as appropriate.

## Constraints and invariants
Project-local copies may be customized independently. Reset restores the embedded default.

## Change guidance
When changing this file, verify that placeholder names and output paths match the core implementation and README.

## Uncertainties
Model-specific behavior is not guaranteed; prompts define an explicit cross-model file/ZIP contract.
