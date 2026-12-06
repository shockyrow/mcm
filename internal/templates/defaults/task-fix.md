# Diagnose and repair a regression

A previous LLM-generated change introduced a bug or regression. Re-examine the task and files rather than defending the earlier output.

The current project files are under `files/`. When available, `previous_working/` contains the exact pre-apply versions saved by MCM before the earlier task overwrote them. Compare the current files with those originals to identify accidental removals, broken initialization or registration, missing wiring, and other unintended changes.

The user may add symptoms, error messages, or extra instructions below. Treat those details as important evidence.

## Required approach

1. Read the original task and supplied context.
2. Compare current files with `previous_working/` where both versions are available.
3. Identify the smallest safe correction that restores intended behavior while preserving legitimate requested changes.
4. Do not blindly revert the entire previous task.
5. Do not claim to have run checks that were not available.
6. Return only the files that need changing, with paths relative to the project root, as described in `00_PROMPT.md`.

## Additional details from the user

_Add symptoms, errors, or observations here._
