# Listeners UI Parity Spec

## Reference

`https://github.com/sliverarmory/sliver-gui` at `a24d50ec10478a164b13209bbcd2c3be19df0b00`, especially `OperationsPage.tsx`, `operations-listener.ts`, and listener construction in `connection-registry.ts`.

## Goal

Replace the minimal Listener form with the reference Jobs & listeners workflow, using the current vanilla JavaScript/Wails architecture and theme.

## Required UI

- Jobs & listeners heading, New listener action, active job table, recent event sidebar, empty states.
- Per-job Stop and reviewed Stop all; no decorative Restart or cloud-firewall controls.
- Six protocols: mTLS, WireGuard, DNS, HTTP, HTTPS, TCP stage.
- Protocol-specific defaults and fields: WG tunnel/ports; DNS domains/canaries/OTP; HTTP domain/website/OTP/long-poll; HTTPS ACME/JARM/certificate; stage profile/compression/AES/RC4.
- Validation, busy state, async lifecycle protection, confirmation dialogs, English/Chinese copy, responsive layout.

## Required backend behavior

- Every displayed option maps to the corresponding real Sliver RPC field.
- Job DTO includes ID/name/description/protocol/port/domains/profile name where available.
- Stop Jobs acts on the exact reviewed IDs; no implicit broad kill.
- HTTPS certificate/key selection uses native dialogs, validates a PEM pair, keeps key material in Go memory with bounded lifetime/one-time use, and never returns secret bytes to JavaScript.
- TCP stage uses a saved full implant profile, generates a payload, applies requested compression/encryption with correct size-prefixed framing, starts the TCP stager, and clears sensitive buffers.
- Existing listener methods and Generate listener endpoint discovery remain compatible.
- Verification uses fake RPCs/unit/browser tests only; no live listener or implant generation.
