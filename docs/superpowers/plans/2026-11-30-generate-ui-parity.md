# Generate UI Parity Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Align Generate with the reference project's complete form layout and make every new option functional through the existing Wails/Go pipeline.

**Architecture:** Extend the existing `GenerateRequest` and protobuf mapping compatibly, then implement a focused classic-script `generate.js` plus scoped CSS. `main.js` delegates Generate opening and profile prefill to that module; existing App bindings and build download functions remain the integration points.

**Tech Stack:** Go protobuf, Wails v2, vanilla JavaScript, CSS, Node syntax checks, browser DOM inspection.

**Spec:** `docs/superpowers/specs/2026-11-30-generate-ui-parity.md`

## Global Constraints

- Reference commit: `a24d50ec10478a164b13209bbcd2c3be19df0b00`.
- No React/Electron/HeroUI dependency; reproduce the structure and interactions in the current classic-script UI.
- No nonfunctional controls and no live Generate RPC during tests.
- Preserve existing request keys, `window.go.main.App`, root `main.*` DTOs, profile callers, and build save behavior.
- Keep changes scoped to Generate implementation, request DTOs/mapping, localization, and focused tests.

## Review Focus

- Multiple C2 endpoints must produce ordered `ImplantC2` entries and exactly the required transport flags: Task 1 table tests.
- Seconds must convert to nanoseconds without overflow/negative values and numeric ports must stay in range: Task 1 validation tests.
- Root and internal request DTOs must have identical JSON fields: Task 1 reflection test plus full Go tests.
- Reset, conditional beacon/shellcode fields, target normalization, listener insertion, and busy-state actions: Task 2 browser inspection and deterministic script tests.
- All new visible copy must survive en→zh→en without raw C2/profile values being translated: Task 2 localization test/inspection.

---

### Task 1: Complete generation configuration mapping

**Files:**
- Modify: `internal/app/generate.go`, root Wails request DTO definitions, and relevant callers/tests.
- Create: focused `internal/app/generate_test.go` additions if absent.

**Interfaces:**
- Consumes: existing `GenerateImplant(GenerateRequest)`, `SaveImplantProfile(GenerateRequest)`, `GetCompilerInfo()`, and `clientpb.ImplantConfig`.
- Produces: backward-compatible request fields matching the reference defaults and a validated protobuf configuration.

- [ ] **Step 1: Add failing mapping tests**
Cover multi-line/comma C2 parsing and priority, defaults (`template=sliver`, reconnect 60, poll 360, max errors 1000, WG 1337/8888, NetGo/obfuscation true), transport flags, beacon values, hardening/limits, and shellcode fields. Cover invalid URL/port/range/name inputs without making an RPC.

- [ ] **Step 2: Extend request DTOs and mapping**
Keep `name/goos/goarch/format/c2Url/debug/beacon/interval/jitter`; add reference-compatible fields using explicit JSON names. Accept `exe` and `executable` for compatibility. Update both root and internal DTOs identically. Build real `clientpb.ImplantConfig` values including `IsSharedLib`, `IsService`, `IsShellcode`, `RunAtLoad`, `Exports`, `CanaryDomains`, `ConnectionStrategy`, limits, `NetGoEnabled`, and `ShellcodeConfig`.

- [ ] **Step 3: Validate before side effects**
Add a validation method/helper called by Generate and Save Profile before RPC. Reject empty/invalid endpoints, unsupported format, negative values, invalid ports, and malformed shellcode values with actionable errors. Do not silently coerce invalid input.

- [ ] **Step 4: Verify and commit**
Run `gofmt`, `go test ./...`, `go vet ./...`. Commit subject: `feat: map complete implant generation options`.

### Task 2: Rebuild Generate UI and localize interactions

**Files:**
- Create: `frontend/dist/generate.js`, focused Generate browser/script tests if a harness is available.
- Modify: `frontend/dist/main.js`, `frontend/dist/index.html`, `frontend/dist/style.css`, `frontend/dist/i18n.js`.

**Interfaces:**
- Consumes: Task 1 request JSON, `App().GetCompilerInfo()`, `App().ListenerC2Options()`, `App().GenerateImplant()`, `App().SaveImplantProfile()`, existing `openViewPanel`, `buildRegen`, `toast`, `uiConfirm`, and `genFromProfile` caller.
- Produces: `GenerateUI.open(prefill?)` and a main `openGeneratePanel()` delegation with the same external behavior.

- [ ] **Step 1: Implement reference structure**
Build heading, Artifact and C2 cards, advanced details sections, conditional Shellcode section, and sticky footer. Use scoped `gen-*` classes, responsive grids, accessible labels/fieldsets, and scroll containment. Do not change unrelated modal/page CSS.

- [ ] **Step 2: Wire real state and actions**
Load compiler targets and listeners, normalize dependent OS/arch/format choices, append listener endpoints without duplicating them, toggle beacon/shellcode controls, reset defaults, validate before submit, disable busy actions, save profiles with overwrite confirmation, and retain the existing post-build save/download path. Support prefill from saved profiles.

- [ ] **Step 3: Localize all new copy**
Add exact English→Chinese entries and necessary patterned action errors. Mark raw endpoint, build, profile, and compiler values `data-no-i18n` where appropriate.

- [ ] **Step 4: Verify actual UI and tests**
Run JS syntax checks and focused tests. Open the actual Generate UI in a browser with no build submission; inspect desktop and narrow layouts, advanced sections, conditional fields, footer, and Chinese rendering. Run `go test ./...` after integration. Commit subject: `feat: align generate interface with reference UI`.
