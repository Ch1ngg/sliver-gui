# File Browser Usability Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Complete the file browser's root navigation, file reading, context actions, and column layout using real Sliver RPCs.

**Architecture:** Add a small root-inventory DTO/method around `Mount`, then rebuild the existing file-browser interaction in `main.js` with scoped CSS. Keep existing ReadRemoteFile/MoveFile/DownloadFile/Delete APIs and the shared international decoder.

**Tech Stack:** Go protobuf, Wails, vanilla JavaScript, CSS, Node/browser tests.

**Spec:** `docs/superpowers/specs/2026-11-30-file-browser-usability.md`

## Global Constraints

- Windows roots come from `Mount`, not shell commands; Unix root is `/`.
- Text preview maximum 2 MiB; binary downloads remain binary.
- No console-only placeholder actions and no live mutation in tests.
- Root Wails DTOs remain `main.*`; preserve existing browser/tab APIs.

## Review Focus

- Drive-root `C:\` and Unix `/` parent behavior: Task 1 DTO tests and Task 2 navigation tests.
- Quotes/backslashes/non-ASCII in paths: Task 2 attribute and closure tests.
- Async read after selecting another file/closing tab: Task 2 stale-response tests.
- Large/binary files: Task 2 must not call ReadRemoteFile over 2 MiB and must offer real download.
- Size/Mode grid at narrow widths: Task 2 CSS/browser inspection.

---

### Task 1: File-system root inventory

**Files:**
- Modify: `internal/app/panels.go`, root Wails DTO/forwarding files, focused tests.

**Interfaces:**
- Produces: `FileBrowserRoots(sessionID)` returning OS and root entries `{name,path,label,fileSystem,freeSpace}`.
- Consumes: existing `ListMounts` RPC metadata and session OS.

- [ ] **Step 1: Add failing tests** for Windows mount-point normalization/labels/free space, Unix `/`, RPC errors, and root DTO conversion.
- [ ] **Step 2: Implement root inventory** using `Mount` on Windows and `/` on Unix; no shell fallback. Sort entries and preserve raw paths.
- [ ] **Step 3: Verify** with `gofmt`, `go test ./...`, `go vet ./...`; commit `feat: add filesystem root inventory`.

### Task 2: Complete file-browser interactions

**Files:**
- Modify: `frontend/dist/main.js`, `frontend/dist/style.css`, `frontend/dist/i18n.js`, focused tests/facade if needed.

**Interfaces:**
- Consumes: Task 1 roots plus existing FileBrowserList, ReadRemoteFile, DownloadFile, MoveFile, FileBrowserDelete.
- Produces: coherent root/directory navigation, file reader, preview actions, and context menu.

- [ ] **Step 1: Add root/history navigation** with Windows drive view and Unix `/`; support Back/Forward/Up/root and safe breadcrumbs.
- [ ] **Step 2: Add file reading and real actions** with 2 MiB limit, stale-response protection, real Download/Rename/Delete, and Copy path. Double-click files to read.
- [ ] **Step 3: Add context menu and layout** for file/directory actions, keyboard access, column gap/alignment, responsive overflow, and Chinese copy.
- [ ] **Step 4: Verify** with Node/browser tests covering drives/root, quotes, stale reads, large files, exact RPC arguments and menu actions; no live mutations. Run all existing tests and commit `feat: complete file browser interactions`.
