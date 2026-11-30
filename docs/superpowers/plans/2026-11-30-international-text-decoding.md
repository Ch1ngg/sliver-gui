# International Text and Event Decoding Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a shared international text decoding path and structured Beacon event handling.

**Architecture:** Use `chardet` only for invalid UTF-8 one-shot text and `x/text/htmlindex` for actual decoding. Use target session locale to select a WHATWG-compatible streaming `TextDecoder` for interactive shell chunks. Decode Beacon protobuf before emitting event payloads and keep raw bytes out of toast text.

**Tech Stack:** Go, `golang.org/x/text`, `github.com/saintfish/chardet`, vanilla JavaScript `TextDecoder`, Node/browser tests.

**Spec:** `docs/superpowers/specs/2026-11-30-international-text-decoding.md`

## Global Constraints

- Never assume target encoding from the GUI language.
- Valid UTF-8 behavior and raw binary file downloads remain unchanged.
- Do not print arbitrary binary protobuf bytes as toast/event detail text.
- Preserve public App method behavior except returning correct Unicode and structured event metadata.
- Keep existing user modifications in `go.mod`/`go.sum`; commit only the dependency lines required by this change.

## Review Focus

- Short legacy text can be ambiguous: use established detection and locale fallback, with fixtures for every required encoding family.
- Split multibyte sequences: streaming decoder must not decode each shell event independently.
- Beacon protobuf may be absent/malformed: frontend fallback must not display raw `ev.data`.
- Shared helper adoption: registry parsing and Script Manager must receive decoded text, not only the primary ExecuteCommand path.
- Dependency edits: Task 1 must not sweep unrelated go.mod/go.sum changes into its commit.

---

### Task 1: Shared Go text decoder and structured Beacon events

**Files:**
- Create: `internal/app/text_encoding.go`, focused tests.
- Modify: direct text-output consumers in `internal/app`, `internal/app/app.go`, `go.mod`, `go.sum`.

**Interfaces:**
- Produces: shared `decodeText([]byte, localeHint ...string) string`, locale-to-encoding helper for shell use, and event payloads containing structured Beacon session metadata.
- Consumes: existing Execute/Beacon/script/registry/extension outputs and `clientpb.Event.Data`.

- [ ] **Step 1: Add failing multilingual and event tests**
Fixtures cover UTF-8, GB18030 Chinese `dir` output, Big5, Shift_JIS, EUC-KR, Windows-1251, UTF-16 BOM, malformed bytes, and Beacon protobuf with international hostname/username. Assert no raw binary is placed in the session display fields.

- [ ] **Step 2: Implement and adopt the shared decoder**
Detect only after UTF-8/BOM checks, decode through `htmlindex`, use locale fallback, and use valid Unicode replacement only as a last resort. Replace direct stdout/stderr/text conversions in session, beacon, scripts, registry, assembly/extension and equivalent text paths. Do not alter binary download/base64 paths.

- [ ] **Step 3: Decode Beacon events**
For beacon registration, unmarshal `clientpb.Beacon` and emit `session` hostname/OS/arch/username plus locale where available. Preserve other event behavior.

- [ ] **Step 4: Verify and commit**
Run `gofmt`, focused tests, `go test ./...`, `go vet ./...`. Commit subject: `fix: decode international command and event text`.

### Task 2: Streaming interactive shell decoding and safe frontend event fallback

**Files:**
- Modify: `internal/app/shell.go` or a focused session locale method, `frontend/dist/main.js`, focused frontend tests.

**Interfaces:**
- Consumes: target locale from the session and Task 1's encoding selection helper.
- Produces: a shell encoding query compatible with existing tunnel IDs and streaming frontend decode/flush lifecycle.

- [ ] **Step 1: Add streaming tests**
Include a GB18030 or UTF-8 character split across two Base64 chunks and verify exact output after both chunks; include decoder flush on close and binary Beacon event fallback without mojibake.

- [ ] **Step 2: Expose shell encoding**
Determine encoding from target OS/locale, defaulting to UTF-8. Support common locale mappings for Chinese, Japanese, Korean, Cyrillic, Western/Central European, Greek, Turkish, Baltic, Hebrew, Arabic, Thai, and Vietnamese encodings supported by `TextDecoder`.

- [ ] **Step 3: Implement streaming frontend decoding**
Replace `decodeURIComponent(escape(atob(...)))` with byte conversion plus `TextDecoder(..., {stream:true})` per shell tunnel. Flush on close and remove decoder state with the tunnel. Keep UTF-8 input encoding for operator keystrokes.

- [ ] **Step 4: Prevent raw event toast text**
Beacon toast uses structured hostname first and a generic safe label otherwise. Event Log must not print raw protobuf/binary data; plain valid UTF-8 event text may remain.

- [ ] **Step 5: Verify and commit**
Run JS syntax/focused tests and `go test ./...`; use browser/component checks for split output and Beacon events without a live server. Commit subject: `fix: stream international shell text safely`.
