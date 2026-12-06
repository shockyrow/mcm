# Context: `internal/delivery/cli/app.go`

## Purpose

Defines the urfave/cli/v3 command tree and adapts terminal input/output to core service calls.

## Main responsibilities

- Registers setup, config, init, template, task, file tracking, contextify, status, tokens, open, and apply commands.
- `mcm open [task-name] --format <format>` defaults to `flat`; accepted formats are `flat`, `prompt`, `zip`, and `tree`.
- The `open` action validates the selected format and calls `Service.OpenDelivery`. Prompt output is opened in the configured editor; other delivery types are opened in the configured file manager by the service.
- `mcm apply` previews the response ZIP, asks once before protected changes, and delegates actual application to the core.

## Design notes

- Keep format selection and output messages in the CLI layer. Packaging, manifest mapping, prompt generation, ZIP writing, and apply validation belong in `internal/core`.
- The file imports `internal/domain` for the bundle format constants.
