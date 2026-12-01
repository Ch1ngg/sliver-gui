# HTTP Staging Workbench Spec

## Goal

Make Sliver HTTP(S) staging usable and understandable in the current project rather than copying the reference UI.

## Behavior

- Builds expose staged state and ResourceID from the real ImplantBuilds RPC.
- Users select a staging allowlist and apply it with StageImplantBuild; this is explicitly replace-all, so unselected builds stop being staged.
- Active staged builds show ResourceID and copyable HTTP(S) staging URLs derived from actual HTTP listener jobs and ResourceIDs.
- URLs are for first-stage download only and must not be presented as the implant's normal C2 endpoint.
- Builds without an active HTTP(S) listener show a clear prerequisite instead of fabricated URLs.
- UI distinguishes executable download/run from shellcode loader workflows and links Generate users back to Builds for staging.
- Inventory, selection, apply and URL rendering are asynchronous-safe and fully localized. No live staging mutation in tests.
