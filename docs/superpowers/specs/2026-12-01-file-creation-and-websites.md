# File Creation and Hosted Websites Spec

## File browser

- Directory context menus include Upload here, New folder, New text file in addition to Open/Copy path.
- Blank-list right-click exposes the same current-directory actions.
- Upload uses a native local-file picker and real Upload RPC into the current directory; new folder uses Mkdir; new text file uses a real Upload with UTF-8 content.
- New names are validated as basenames; successful mutations refresh the current directory.

## Hosted Websites

- Add a top-level Websites view associated with listener/C2 operations.
- List websites and content metadata; create a website with an initial `/index.html`; add/update/remove content; delete websites with confirmation.
- Read text content in the dedicated large reader with the same 2 MiB limit and international decoding.
- File-based content import uses native file selection and real WebsiteAdd/UpdateContent RPCs.
- All visible actions are functional, localized, responsive, and protected against stale async updates. No live mutation in tests.
