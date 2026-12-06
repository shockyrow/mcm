# File Context: internal/templates/defaults/system-prompt.md

## Purpose
Generic default LLM working rules emphasizing scope control, factuality, preservation of existing behavior, context-only scope, and ZIP delivery.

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
