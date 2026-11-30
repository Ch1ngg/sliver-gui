# Go Project Layout Refactor Spec

## Goal

Organize the root-level Go implementation into maintainable responsibilities without changing runtime behavior or the Wails frontend binding namespace.

## Requirements

- The repository root contains only the Wails entry point, build metadata, and a thin `main.App` compatibility facade.
- Business implementation and its tests live under `internal/app`; the existing `internal/sliverclient` package remains unchanged.
- The bound value remains a root `main.App`, so frontend calls continue using `window.go.main.App` and generated model names remain compatible.
- Split the 3,333-line `app.go`, 1,060-line `features.go`, 599-line `panels.go`, and 2,003-line `scripts.go` into cohesive files by existing section responsibilities. Do not create packages with circular dependencies.
- Preserve method signatures, JSON fields, RPC arguments, timeouts, errors, state fields, comments that document behavior, and localization output.
- Do not modify frontend source, protobuf dependencies, build metadata ldflags, or unrelated files.
- Verify with formatting, unit tests, vet, and a Wails build that exercises the actual root facade binding.
