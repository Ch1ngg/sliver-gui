# Listeners UI Parity Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Align Listeners with the reference Jobs & listeners page and implement every protocol option end to end.

**Architecture:** Add a unified `StartListener` Wails request while preserving legacy protocol methods. Implement validation, certificate capabilities and staged payload construction in Go, then a focused `listeners.js` classic script for the page/modal and scoped CSS.

**Tech Stack:** Go protobuf/crypto/compression, Wails native dialogs, vanilla JavaScript, CSS, Node/browser tests.

**Spec:** `docs/superpowers/specs/2026-11-30-listeners-ui-parity.md`

## Global Constraints

- Reference commit `a24d50ec10478a164b13209bbcd2c3be19df0b00`.
- No React/HeroUI, cloud firewall, or nonfunctional controls.
- No private key/certificate secret returned to frontend; no sensitive buffers logged.
- Exact reviewed job IDs for stop operations; no live mutation during verification.
- Root Wails DTOs remain `main.*`; legacy Start* and Generate listener callers keep working.

## Review Focus

- WG/DNS/HTTP seconds, domains and port validation: Task 1 table tests before RPC.
- Certificate pairing, expiry/single-use and key zeroization: Task 1 tests with temporary PEM fixtures.
- Stage framing/compression/encryption and full profile identity clearing: Task 1 fixture tests against the reference algorithm.
- Async close/reopen and Stop reviewed set: Task 2 deferred-Promise/browser tests.
- Generate `ListenerC2Options` must include the same new jobs without treating operator/stager jobs as normal C2: Task 1/2 integration review.

---

### Task 1: Complete listener RPCs, certificate capabilities and stage payloads

**Files:**
- Modify: `internal/app/listeners.go`, `internal/app/app.go` state if needed, root Wails DTO/forwarding files.
- Create: focused listener/stage Go tests and implementation files if responsibilities benefit.

**Interfaces:**
- Produces: `StartListener(ListenerRequest)`, `ChooseCertificatePair()`, `StopJobs(ids)`, expanded `JobView`; legacy methods remain.
- Consumes: full saved profile configs and existing Sliver RPC/protobuf types.

- [ ] **Step 1: Add failing tests**
Cover six protocol mappings, validation, Job DTO fields, exact Stop IDs, certificate validation/expiry/single-use, and stage compression/AES/RC4/framing. Use fake RPC/temporary files only.

- [ ] **Step 2: Implement unified listener backend**
Map mTLS/WG/DNS/HTTP/HTTPS to full RPC requests including domain, website, OTP, long-poll nanoseconds, ACME/JARM. Return job ID/results without breaking old methods. Expand jobs and stop only supplied IDs.

- [ ] **Step 3: Implement certificate capabilities**
Choose cert/key through safe native dialogs, validate with `tls.X509KeyPair`, store opaque token in Go with expiry and one-time consumption, clear byte slices after use/cancel/expiry/disconnect.

- [ ] **Step 4: Implement TCP stage**
Clone full profile config while clearing database identity, generate payload, apply reference-compatible compression and AES-CBC/RC4 framing with size prefix, call StartTCPStagerListener with `StageProtocol_TCP`, and zero payload/key buffers.

- [ ] **Step 5: Verify and commit**
Run `gofmt`, `go test ./...`, `go vet ./...`. Commit subject: `feat: complete listener protocol backends`.

### Task 2: Rebuild Jobs & listeners UI

**Files:**
- Create: `frontend/dist/listeners.js`, focused tests.
- Modify: `frontend/dist/main.js`, `frontend/dist/index.html`, `frontend/dist/style.css`, `frontend/dist/i18n.js`, generated scalar/DTO facade as needed.

**Interfaces:**
- Consumes: Task 1 App APIs, existing `eventLog`, `openViewPanel`/modal infrastructure, profiles/websites, confirmation/toast helpers.
- Produces: `ListenersUI.open()` and main toolbar delegation.

- [ ] **Step 1: Implement page and active jobs**
Build heading/New listener, jobs table with protocol/host/domains/port/profile/actions, Stop/Stop all confirmations using exact current IDs, and recent events fed from existing structured event data.

- [ ] **Step 2: Implement six-protocol modal**
Use reference defaults/order and protocol-specific fields. Load profiles/websites safely, select certificates via opaque tokens, validate before enabling Start, and expose busy/error states.

- [ ] **Step 3: Localize and protect lifecycle**
Add natural English/Chinese entries, raw value exclusions, accessible labels/descriptions/errors, and stale-async protection on close/reopen/stop/start.

- [ ] **Step 4: Verify actual UI**
Run Go/Node/syntax tests and browser checks for all protocol field sets, desktop/narrow layout, Chinese, stop reviewed IDs, async close/reopen, and validation. Do not invoke real Start/Stop RPCs. Commit subject: `feat: align listeners interface with reference UI`.
