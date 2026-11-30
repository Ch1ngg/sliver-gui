# International Text and Event Decoding Spec

## Goal

Eliminate mojibake in command output, interactive shells, and session/beacon notifications without assuming that every target uses UTF-8 or Chinese.

## Requirements

- Valid UTF-8 passes through byte-for-byte as text; UTF-16 BOM and common legacy encodings decode to Unicode correctly.
- One-shot stdout/stderr paths use one shared decoder with encoding detection and safe fallback; cover session, beacon, scripts, registry, assembly/extensions, and other text-output consumers found by the same direct-byte conversion pattern.
- Interactive shell output uses a streaming decoder so multibyte characters split across events are preserved. Select encoding from target OS/locale when available; never use the operator UI language as the target encoding.
- Support at least UTF-8, UTF-16LE/BE, GB18030/GBK, Big5, Shift_JIS, EUC-JP, EUC-KR, and Windows-125x through established encoding libraries. Do not hand-roll statistical character guessing.
- Beacon registration events decode `clientpb.Beacon` protobuf and expose hostname/OS/arch/username. Raw event bytes never appear as human-readable toast text; unparsed binary is identified safely, not printed with replacement characters.
- Existing frontend string/base64 event compatibility is retained where practical.
- Tests include multilingual fixtures, split-stream characters, valid UTF-8 preservation, binary events, and malformed input. No live teamserver is required.
