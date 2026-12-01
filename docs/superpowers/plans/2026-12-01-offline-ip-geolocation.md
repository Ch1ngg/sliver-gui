# Offline IP Geolocation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add local MMDB IP attribution lookup to the operator GUI.

**Architecture:** Add a small Go GeoIP service/property store, root DTO/forwarding, then expose lookup from Remote IP cells and the agent context menu through a dedicated modal.

**Tech Stack:** Go `maxminddb-golang`, Wails dialogs/DTOs, vanilla JavaScript, CSS, Node/browser tests.

**Spec:** `docs/superpowers/specs/2026-12-01-offline-ip-geolocation.md`

## Global Constraints

- Offline only; no public geolocation API.
- Never modify Sliver server or send extra requests to targets.
- Root Wails DTOs remain `main.*`.
- Database path/config errors must be actionable; private ranges must not query a DB.
- No live external lookup in tests.

## Review Focus

- Private/loopback/link-local classification must precede DB open: Task 1 tests.
- Invalid/missing DB and locale name fallback: Task 1 tests.
- Config path precedence/env and 0600 persistence: Task 1 tests.
- Lookup modal close/reopen and DB selection retry: Task 2 tests.
- IP cell/context menu exact IP and Chinese labels: Task 2 browser tests.

---

### Task 1: Local GeoIP backend

**Files:**
- Create: `internal/app/geoip.go`, tests.
- Modify: `go.mod`, root Wails DTO/forwarding/facade, dialog translations if needed.

**Interfaces:**
- Produces: `GeoIPStatus()`, `ChooseGeoIPDatabase()`, `LookupIPLocation(ip)`.
- Consumes: `safeOpenFileDialog`, config directory, maxminddb.

- [ ] **Step 1: Add failing tests** for precedence, persisted path permissions, invalid DB, missing DB, private/loopback/link-local/unspecified addresses, and malformed IP.
- [ ] **Step 2: Implement backend** with local City/Country record decoding and UI-language name selection. Do not invoke a network API.
- [ ] **Step 3: Verify** with `gofmt`, `go test ./...`, `go vet ./...`; commit `feat: add offline IP geolocation backend`.

### Task 2: IP location UI

**Files:**
- Modify: `frontend/dist/index.html`, `frontend/dist/main.js`, `frontend/dist/style.css`, `frontend/dist/i18n.js`, tests.

**Interfaces:**
- Consumes: Task 1 APIs and existing agent rows/context menu/modal.

- [ ] **Step 1: Add lookup entry points** on Session/Beacon Remote IP and context menu, preserving row selection/double-click behavior.
- [ ] **Step 2: Implement result/setup modal** with country/region/city/coordinates/timezone, choose/change DB, retry and actionable errors. Ensure stale close/reopen results cannot overwrite.
- [ ] **Step 3: Localize and verify** desktop/narrow/Chinese, private IP, missing DB, valid result and DB selection flows with mocks. Run all tests. Commit `feat: add IP location lookup UI`.
