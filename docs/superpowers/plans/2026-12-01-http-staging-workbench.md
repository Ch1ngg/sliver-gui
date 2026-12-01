# HTTP Staging Workbench Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a real HTTP staging editor and actionable staging URLs to Builds.

**Architecture:** Extend BuildView with staged/ResourceID metadata, add Set/List HTTP staging Go APIs around StageImplantBuild and GetJobs, then rebuild the Builds panel with a staging allowlist and active URL cards.

**Tech Stack:** Go protobuf/neturl, Wails DTOs, vanilla JavaScript, CSS, Node/browser tests.

**Spec:** `docs/superpowers/specs/2026-12-01-http-staging-workbench.md`

## Global Constraints

- StageImplantBuild is replace-all; never mutate per-row implicitly.
- Staging URLs require actual staged ResourceID and active HTTP/HTTPS jobs.
- Do not confuse staging URL with implant C2 URL or TCP Stage.
- Root Wails DTOs remain `main.*`; no live mutation in tests.

## Review Focus

- Empty selection must unstage every build: Task 1 exact RPC test.
- Multiple HTTP listeners/domains produce valid URLs with numeric ResourceID: Task 1 mapping tests.
- Deleted/missing ResourceID cannot produce a URL: Task 1 error tests.
- Apply/discard/async refresh state: Task 2 deferred tests.
- URL copy and format-specific guidance: Task 2 browser tests.

---

### Task 1: HTTP staging backend and DTOs

**Files:**
- Modify: `internal/app/server.go`, listener helpers if needed, root Wails DTO/forwarding files.
- Test: focused Go tests.

**Interfaces:**
- Produces: expanded BuildView, `SetStagedBuilds(names)`, `ListHTTPStaging()` returning staged build/resource/URL metadata.
- Consumes: ImplantBuilds ResourceIDs/staged, StageImplantBuild and GetJobs.

- [ ] **Step 1: Add failing tests** for staged metadata, replace-all names including empty, ResourceID-required errors, HTTP/HTTPS job filtering, domains and URL generation.
- [ ] **Step 2: Implement APIs** with real RPCs and deterministic staged URL cards. Preserve existing build/delete/download behavior.
- [ ] **Step 3: Verify** with `gofmt`, `go test ./...`, `go vet ./...`; commit `feat: add HTTP staging backend`.

### Task 2: Builds staging workbench

**Files:**
- Modify: `frontend/dist/main.js`, `frontend/dist/style.css`, `frontend/dist/i18n.js`, focused tests; create `builds.js` if it keeps the workbench focused.

**Interfaces:**
- Consumes: Task 1 staging APIs and existing build download/delete functions.

- [ ] **Step 1: Implement allowlist editing** with staged state, checkboxes, dirty/discard/apply and replace-all explanation.
- [ ] **Step 2: Implement active URL cards** with ResourceID, copy actions, listener prerequisites and format-specific first-stage guidance. Add Generate-to-Builds guidance where useful.
- [ ] **Step 3: Localize and verify** exact apply sets, empty apply, copy URLs, async close/reopen, desktop/narrow/Chinese and no live mutations. Commit `feat: add HTTP staging workbench`.
