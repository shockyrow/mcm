# File Context: internal/core/service_test.go

## Purpose
Exercises core project initialization, tracking/packing, token estimates, ZIP path validation, protected apply behavior, permissions, and fix-task recovery.

## Responsibilities
- Build isolated temporary project/data/config/cache roots.
- Use a no-op test launcher so tests do not invoke external editors or file managers.
- Create synthetic response ZIPs for apply scenarios.
- Assert that context-only tasks protect source files while accepting context files.

## Important elements
Tests cover bootstrap initialization, track-first packing of latest contents, recursive project-root tracking with generated directories excluded, Unicode rune estimates, Zip Slip rejection, file/directory ZIP conflicts, global context confirmation behavior, executable-mode preservation, and previous-working backup recovery.

## Dependencies and relationships
Uses the Go standard `testing` package, `archive/zip`, domain values, and core Service methods.

## Constraints and invariants
Tests must not access the user's real home directories or call the external UI. Keep fixtures temporary and ensure no test invokes a real LLM or network service.

## Change guidance
Extend these tests whenever persistence layout, manifest semantics, ZIP classification, permissions, or recovery behavior changes.

## Uncertainties
CLI adapter integration tests against the actual urfave module have not yet been added.
