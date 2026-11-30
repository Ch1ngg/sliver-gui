# File Browser Usability Spec

## Requirements

- Add clear Size/Mode column spacing and alignment.
- Double-click files to read text content in the preview pane; directories still navigate. Limit text preview to 2 MiB and offer real download instead for large files.
- File preview/actions and right-click menu support Open/Read, Copy path, Download, Rename, Delete. Directories support Open and Copy path. Use real RPCs, not console hints.
- Add Root navigation: Windows lists volumes from the real Mount RPC; Unix/macOS navigates to `/`. Back/Forward/Up and breadcrumbs remain coherent across the root view.
- Preserve international text decoding and use safe path/attribute handling.
- Use confirmations for deletion, prevent stale async preview/read updates, and provide English/Chinese UI copy.
- No live target mutation during tests.
