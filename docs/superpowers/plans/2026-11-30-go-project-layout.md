# Go Project Layout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move the application implementation out of the repository root and split oversized files while preserving all behavior and Wails bindings.

**Architecture:** Keep a root `main.App` facade that embeds `*internal/app.App`; Wails continues binding the root type and sees promoted methods. Move implementation/tests into `internal/app`, then split declarations at existing section boundaries without changing their bodies.

**Tech Stack:** Go 1.22+, Wails v2, existing Sliver protobuf client, `go test`, `go vet`.

**Spec:** `docs/superpowers/specs/2026-11-30-go-project-layout.md`

## Global Constraints

- Root runtime files after completion: `main.go`, `app.go`, `version.go` only, plus a focused facade test.
- Frontend namespace remains `window.go.main.App`; do not bind `internal/app.App` directly.
- No behavior edits during declaration moves; imports may be recomputed only as required by each resulting file.
- Do not touch `frontend/`, `internal/sliverclient/`, build metadata ldflags, untracked build artifacts, or unrelated user changes.
- Every task ends with `gofmt`, `go test ./...`, and a commit through the harness `commit` namespace.

## Review Focus

- Wails method promotion: Task 1 adds a reflection test for representative promoted methods and Task 3 runs `wails build`.
- Tests relying on same-package helpers: Task 1 moves tests beside their implementations and keeps `package app`.
- Cross-file types such as `ExecResult`, `ServiceView`, `GenerateRequest`, and `ScriptResult`: Tasks 2 and 3 move declarations with all consumers into the same package and run the complete Go tests.
- Localization tables and helpers: Task 3 keeps them in `package app` and runs `TestBackendLocalization` plus all existing localization tests.
- Build metadata: Task 1 leaves `Version`, `GitCommit`, `BuildDate`, `BuildInfo`, and `AppVersion` in root `version.go` so existing `-X main.*` ldflags continue working.

---

### Task 1: Extract `internal/app` behind a root Wails facade

**Files:**
- Create: `internal/app/*.go` by moving root implementation and test files except `main.go`, `app.go`, and `version.go`.
- Replace: `app.go` with a thin root facade.
- Modify: `main.go` only if lifecycle wrappers require it.
- Keep: `version.go` unchanged.
- Test: `app_facade_test.go`.

**Interfaces:**
- Produces: `internal/app.NewApp() *app.App`, package-level lifecycle adapters callable from root, and all existing exported `App` methods.
- Produces: root `NewApp() *main.App` returning a facade that embeds `*internal/app.App`.
- Consumes: existing frontend `window.go.main.App` binding and root `main.Version` metadata.

- [ ] **Step 1: Move implementation/tests**
Move `armory.go`, `audit.go`, `config_store.go`, `extensions.go`, `features.go`, `panels.go`, `scripts.go`, `scripts_i18n.go`, `shell.go`, and all non-root-specific tests into `internal/app`. Move the current large root `app.go` to `internal/app/app.go`. Change moved package declarations from `package main` to `package app`; preserve all declarations and imports.

- [ ] **Step 2: Add the root compatibility facade**
Root `app.go` embeds the internal pointer and forwards lifecycle hooks without exporting new lifecycle methods on the Wails-bound type:

```go
type App struct { *gui.App }
func NewApp() *App { return &App{App: gui.NewApp()} }
func (a *App) startup(ctx context.Context) { gui.Startup(a.App, ctx) }
func (a *App) shutdown(ctx context.Context) { gui.Shutdown(a.App, ctx) }
```

`internal/app` exposes package-level `Startup(*App, context.Context)` and `Shutdown(*App, context.Context)` adapters to the existing unexported lifecycle implementations.

- [ ] **Step 3: Pin binding compatibility**
Add `app_facade_test.go` using `reflect.TypeOf(NewApp())` and `MethodByName` for `Connect`, `GenerateImplant`, `ListScripts`, `ArmoryList`, and `AppVersion`. The test fails if embedding stops promoting a frontend-consumed method.

- [ ] **Step 4: Verify and commit**
Run `gofmt -w` on changed Go files, `go test ./...`, and `go vet ./...`. Expected: all pass. Commit subject: `refactor: extract app implementation package`.

### Task 2: Split core RPC files by responsibility

**Files:**
- Split: `internal/app/app.go`, `internal/app/features.go`, `internal/app/panels.go`.
- Create cohesive files under `internal/app`: lifecycle/connection, sessions/execution, files/registry, server data, generate/listeners, beacons, tunnels, engagement/panels.
- Test: existing `internal/app/*_test.go`.

**Interfaces:**
- Consumes: Task 1's `internal/app.App` and all existing same-package helpers.
- Produces: identical exported method sets and types; no new packages or facade changes.

- [ ] **Step 1: Inventory declarations**
Use the existing section comments and declaration list to assign every type/function to exactly one destination. Keep `App`, `NewApp`, localization, connection, event stream, and dialogs in a focused core file. Group session operations, filesystem/registry, transfers, generation/listeners, beacon tasks, tunnels, credentials/loot/websites, and engagement state into separate files.

- [ ] **Step 2: Move declarations without rewriting bodies**
Use AST-aware moves or exact contiguous source ranges. Remove blank marker sections and duplicate imports. Recompute imports per destination with `goimports` if available, otherwise `gofmt` plus compiler-guided cleanup. Do not rename symbols or alter strings.

- [ ] **Step 3: Verify declaration preservation and tests**
Run `gofmt`, `go test ./...`, and `go vet ./...`. Expected: all pass and no root implementation files reappear. Commit subject: `refactor: split core app RPC responsibilities`.

### Task 3: Split Script Manager and verify the Wails build

**Files:**
- Split: `internal/app/scripts.go` and, if useful, `internal/app/scripts_i18n.go`.
- Create focused `internal/app/scripts_*.go` files for lateral movement, privilege escalation, persistence, enumeration, spawning, catalog/preview, and shared helpers.
- Test: existing localization/extension tests and `app_facade_test.go`.

**Interfaces:**
- Consumes: `ScriptResult`, `ScriptInfo`, `ScriptParam`, `GenerateRequest`, `ExecResult`, session helpers, and localization functions from the same `app` package.
- Produces: unchanged Script Manager methods and preview output.

- [ ] **Step 1: Split scripts by existing sections**
Move each script method and its directly associated private helpers into the appropriate focused file. Keep shared session execution, agent discovery, listener checks, generation helpers, and Loot routing in one helpers file. Keep catalog/preview data separate from execution recipes. Do not delete instructional limitations or `nolint` annotations still attached to used declarations.

- [ ] **Step 2: Verify behavior and formatting**
Run `gofmt`, `go test ./...`, `go vet ./...`, and all existing frontend-independent localization tests. Expected: all pass with identical preview results.

- [ ] **Step 3: Verify actual Wails surface**
Run `wails build -nosyncgomod` (or the repository's standard Wails build if that flag is unsupported). Expected: build succeeds and continues binding root `main.App`; no generated frontend changes are committed.

- [ ] **Step 4: Commit**
Commit subject: `refactor: organize script manager implementation`.
