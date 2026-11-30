# Generate UI Parity Spec

## Reference

`https://github.com/sliverarmory/sliver-gui`, inspected at commit `a24d50ec10478a164b13209bbcd2c3be19df0b00`, especially `src/renderer/src/pages/GeneratePage.tsx`, `src/shared/generate-defaults.ts`, and `src/main/implant-config.ts`.

## Goal

Replace the current minimal Generate modal form with the reference page's information architecture and interactions while retaining this project's vanilla JavaScript, Wails bindings, visual theme, and English/Chinese localization.

## Required UI

- Heading with compiler-target count and a scrollable configuration area.
- Artifact card: build name, session/beacon type, OS, architecture, output format, template.
- Command and control card: multi-endpoint editor, active-listener selector, strategy, reconnect/poll values, beacon interval/jitter when applicable.
- Collapsible Build hardening and Execution limits sections; Shellcode section only for shellcode output.
- Sticky footer with reusable profile name, Reset, Save profile, and Generate and save.
- Disable invalid actions, prevent duplicate submissions, show field/action errors, preserve successful build download behavior.
- Populate target choices from `GetCompilerInfo`; provide safe standard defaults if compiler inventory cannot be loaded and surface that status.

## Required behavior

- Every displayed generation option maps to a real `clientpb.ImplantConfig` field. No decorative controls.
- Support multiple prioritized C2 endpoints, relevant transport flags, template, symbol obfuscation, NetGo, evasion, exports, canaries, WireGuard values, connection settings, execution limits, and shellcode configuration.
- Preserve existing `GenerateRequest` JSON keys used by Profiles and other callers; add fields compatibly.
- Save Profile uses the same configuration mapping and requires a non-empty profile name.
- Root Wails DTOs remain `main.*` and field-compatible with internal DTOs.
- Natural English and Simplified Chinese labels, descriptions, options, errors, and action feedback.
- No live implant generation during verification; use unit tests and browser UI inspection without submitting a build.
