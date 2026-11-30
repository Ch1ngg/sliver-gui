# File Creation and Hosted Websites Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Complete directory creation/upload actions and add a real Hosted Websites workbench.

**Architecture:** Add small Go methods for generic file selection, remote text upload, website details/read/create, and root DTO forwarding. Extend the existing file context menu, then add a focused Websites classic-script page using the shared modal reader.

**Tech Stack:** Go protobuf, Wails, vanilla JavaScript, CSS, Node/browser tests.

**Spec:** `docs/superpowers/specs/2026-12-01-file-creation-and-websites.md`

## Global Constraints

- Real RPCs only; no console-hint placeholders or live mutation in tests.
- Basename validation and current-directory refresh for file creation.
- Website creation uses WebsiteAddContent with `/index.html`; no invented Create RPC.
- Text previews capped at 2 MiB; root Wails DTOs remain `main.*`.

## Review Focus

- Upload destination uses the selected current directory and local basename: Task 1/2 exact RPC tests.
- Empty-file/text UTF-8 content and basename rejection: Task 1 tests.
- Website create/detail/read DTO conversion and stale selection: Task 1/2 tests.
- Blank-area versus row context menu lifecycle: Task 2 tests.
- Website content update/delete confirmations and async close/reopen: Task 3 tests.

---

### Task 1: Shared file and Website backend capabilities

**Files:**
- Modify: `internal/app/files.go`, `internal/app/websites.go`, root Wails DTO/forwarding files.
- Test: focused Go tests.

**Interfaces:**
- Produces: `ChooseLocalFile(title)`, `WriteRemoteTextFile`, `GetWebsite`, `ReadWebsiteContent`, `CreateWebsite`.
- Consumes: existing Upload, Website, WebsiteAddContent RPCs and shared text decoder.

- [ ] **Step 1: Add failing tests** for remote text bytes/basename, website detail metadata, 2 MiB preview, initial website content, and root DTO conversion.
- [ ] **Step 2: Implement APIs** with real RPCs, path/name validation, content-type detection, and no secret/binary return beyond the requested text preview.
- [ ] **Step 3: Verify** with `gofmt`, `go test ./...`, `go vet ./...`; commit `feat: add file and website backend actions`.

### Task 2: Complete directory context actions

**Files:**
- Modify: `frontend/dist/main.js`, `frontend/dist/style.css`, `frontend/dist/i18n.js`, file-browser tests.

**Interfaces:**
- Consumes: Task 1 picker/text upload plus existing UploadFileFrom and MakeDirectory.

- [ ] **Step 1: Add Upload/New folder/New text file** to directory rows and blank-list context menus with basename validation and current-directory refresh.
- [ ] **Step 2: Test** exact upload destination, text bytes, invalid names, refresh, menu cleanup and async behavior. Commit `feat: complete directory context actions`.

### Task 3: Add Hosted Websites workbench

**Files:**
- Create: `frontend/dist/websites.js`, focused tests.
- Modify: `frontend/dist/index.html`, `frontend/dist/main.js`, `frontend/dist/style.css`, `frontend/dist/i18n.js`, generated facade as needed.

**Interfaces:**
- Consumes: Task 1 Website APIs and existing Add/Update/Remove content and RemoveWebsite.

- [ ] **Step 1: Implement list/detail/create** with initial editor, content metadata and safe async selection.
- [ ] **Step 2: Implement content import/read/update/delete** using native selection, shared large reader, confirmations and refresh.
- [ ] **Step 3: Localize and verify** desktop/narrow/Chinese, exact RPCs, close/reopen and no live mutations. Commit `feat: add hosted websites workbench`.
