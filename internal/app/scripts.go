package app

// scripts.go implements "Script Manager" — one-click lateral movement,
// privilege escalation, and persistence recipes (like Cobalt Strike's
// jump/spawn/remote-exec commands).
//
// All methods are bound to the frontend via Wails and appear in the
// Script Manager panel.

// ─── Result types ─────────────────────────────────────────────────────────────

type ScriptResult struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
}
