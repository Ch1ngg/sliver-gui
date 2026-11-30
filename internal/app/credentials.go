package app

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
)

type CredView struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Plain    string `json:"plaintext"`
	Hash     string `json:"hash"`
	Cracked  bool   `json:"cracked"`
}

func (a *App) ListCreds() ([]CredView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.Creds(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]CredView, 0, len(resp.Credentials))
	for _, c := range resp.Credentials {
		out = append(out, CredView{ID: c.ID, Username: c.Username, Plain: c.Plaintext, Hash: c.Hash, Cracked: c.IsCracked})
	}
	return out, nil
}

func (a *App) AddCred(username, plaintext, hash string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.CredsAdd(a.ctx, &clientpb.Credentials{
		Credentials: []*clientpb.Credential{{Username: username, Plaintext: plaintext, Hash: hash}},
	})
	return err
}

func (a *App) DeleteCred(id string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.CredsRm(a.ctx, &clientpb.Credentials{
		Credentials: []*clientpb.Credential{{ID: id}},
	})
	return err
}

// ─── Credentials enrichment ─────────────────────────────────────────────────

// UpdateCredential updates a stored credential (e.g. add a cracked plaintext).
func (a *App) UpdateCredential(id, username, plaintext, hash string, cracked bool) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("cred-update", id, username)
	_, err = client.RPC.CredsUpdate(a.ctx, &clientpb.Credentials{
		Credentials: []*clientpb.Credential{{
			ID: id, Username: username, Plaintext: plaintext, Hash: hash, IsCracked: cracked,
		}},
	})
	return err
}

// SniffCredHashType asks the teamserver to identify a hash's type (hashcat mode).
func (a *App) SniffCredHashType(hash string) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	resp, err := client.RPC.CredsSniffHashType(a.ctx, &clientpb.Credential{Hash: hash})
	if err != nil {
		return "", err
	}
	return resp.HashType.String(), nil
}

// GetCredential fetches a single credential by ID.
func (a *App) GetCredential(id string) (CredView, error) {
	client, err := a.requireClient()
	if err != nil {
		return CredView{}, err
	}
	c, err := client.RPC.GetCredByID(a.ctx, &clientpb.Credential{ID: id})
	if err != nil {
		return CredView{}, err
	}
	return CredView{ID: c.ID, Username: c.Username, Plain: c.Plaintext, Hash: c.Hash, Cracked: c.IsCracked}, nil
}

// ─── Credential Auto-Populate ─────────────────────────────────────────────────

type ParsedCredential struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Hash     string `json:"hash"`
	Source   string `json:"source"`
}

// ParseAndStoreCredentials parses script output for well-known credential formats.
// It does NOT auto-store into Sliver's cred DB — call ConfirmAndStoreCredentials
// with the returned slice after the operator reviews them.
func (a *App) ParseAndStoreCredentials(output, source string) []ParsedCredential {
	creds := parseCredentials(output)
	for i := range creds {
		creds[i].Source = source
	}
	if len(creds) > 0 {
		a.audit.log("creds-parsed", "", fmt.Sprintf("%d candidates from %s", len(creds), source))
	}
	return creds
}

// ConfirmAndStoreCredentials stores operator-confirmed credentials in Sliver's DB.
func (a *App) ConfirmAndStoreCredentials(creds []ParsedCredential) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	for _, c := range creds {
		hashType := int32(0) // plaintext
		if c.Hash != "" {
			hashType = 1
		}
		_, _ = client.RPC.CredsAdd(a.ctx, &clientpb.Credentials{
			Credentials: []*clientpb.Credential{{
				Username:   c.Username,
				Plaintext:  c.Password,
				Hash:       c.Hash,
				HashType:   clientpb.HashType(hashType),
				Collection: c.Source,
			}},
		})
	}
	a.audit.log("creds-stored", "", fmt.Sprintf("%d credentials confirmed+stored", len(creds)))
	return nil
}

// Compiled credential regexes — only match well-known output formats.
var (
	// SAM dump: user:RID:LM_hash:NTLM_hash:::
	reSAMHash = regexp.MustCompile(`(?m)^([\w$\.\-]+):\d+:[a-fA-F0-9]{32}:([a-fA-F0-9]{32})`)
	// impacket secretsdump: DOMAIN\user:plaintext or DOMAIN/user:plaintext (after ":::")
	reSecretsDump = regexp.MustCompile(`(?m)^([\w\.\-]+(?:[/\\][\w\.\-]+)?):[^:]+:[a-fA-F0-9]{32}:([a-fA-F0-9]{32})`)
	// mimikatz: "Username : value" / "* Password : value" / "* NTLM     : hex"
	reMimikatzUser = regexp.MustCompile(`(?i)Username\s*:\s*(\S+)`)
	reMimikatzPass = regexp.MustCompile(`(?i)\*\s*Password\s*:\s*(.+)$`)
	reMimikatzNTLM = regexp.MustCompile(`(?i)\*\s*NTLM\s*:\s*([a-fA-F0-9]{32})`)
)

func parseCredentials(output string) []ParsedCredential {
	var creds []ParsedCredential
	seen := map[string]bool{}
	add := func(user, pass, hash string) {
		user = strings.TrimSpace(user)
		pass = strings.TrimSpace(pass)
		hash = strings.TrimSpace(hash)
		if user == "" || (pass == "" && hash == "") {
			return
		}
		// Skip obvious noise
		if user == "(null)" || pass == "(null)" || pass == "(null" {
			return
		}
		key := user + ":" + pass + ":" + hash
		if seen[key] {
			return
		}
		seen[key] = true
		creds = append(creds, ParsedCredential{Username: user, Password: pass, Hash: hash})
	}

	// 1. SAM hash lines: user:RID:LM:NTLM
	for _, m := range reSAMHash.FindAllStringSubmatch(output, -1) {
		add(m[1], "", m[2])
	}
	// 2. secretsdump NTLM lines
	for _, m := range reSecretsDump.FindAllStringSubmatch(output, -1) {
		add(m[1], "", m[2])
	}

	// 3. mimikatz block parsing: Username line followed by Password/NTLM lines
	lines := strings.Split(output, "\n")
	var curUser string
	for _, line := range lines {
		if m := reMimikatzUser.FindStringSubmatch(line); m != nil {
			curUser = m[1]
		} else if curUser != "" {
			if m := reMimikatzPass.FindStringSubmatch(line); m != nil {
				p := strings.TrimSpace(m[1])
				if p != "" && p != "(null)" {
					add(curUser, p, "")
				}
			}
			if m := reMimikatzNTLM.FindStringSubmatch(line); m != nil {
				add(curUser, "", m[1])
			}
		}
		// Reset on blank lines (new logon block)
		if strings.TrimSpace(line) == "" {
			curUser = ""
		}
	}
	return creds
}
