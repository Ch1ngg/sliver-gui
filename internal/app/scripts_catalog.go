package app

// ─── List available scripts (for the panel) ──────────────────────────────────

type ScriptParam struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Type        string   `json:"type"` // "text", "number", "password", "select"
	Required    bool     `json:"required"`
	Default     string   `json:"default"`
	Options     []string `json:"options,omitempty"`
	Placeholder string   `json:"placeholder"`
}

type ScriptInfo struct {
	Name        string        `json:"name"`
	Category    string        `json:"category"`
	Description string        `json:"description"`
	Method      string        `json:"method"`
	AttckID     string        `json:"attck"`
	OpsecNoise  string        `json:"opsec"`
	TargetOS    string        `json:"targetOS"` // "windows", "linux", "all"
	Params      []ScriptParam `json:"params"`
}

func (a *App) ListScripts() []ScriptInfo {
	return []ScriptInfo{
		// Lateral Movement — Linux
		{
			Name: "Spawn Local", Category: "Spawn (Current Host)", Description: "Generate + run new beacon on THIS machine (like CS spawn x64 http)", Method: "ScriptSpawnLocal",
			AttckID: "T1055", OpsecNoise: "Low", TargetOS: "all",
			Params: []ScriptParam{
				{Name: "targetOS", Label: "Target OS", Type: "select", Options: []string{"windows", "linux", "darwin"}, Default: "windows"},
				{Name: "arch", Label: "Architecture", Type: "select", Options: []string{"amd64", "386", "arm64"}, Default: "amd64"},
				{Name: "profileName", Label: "Profile Name", Type: "text", Required: true, Placeholder: "e.g. my-http-profile"},
			},
		},
		{
			Name: "SSH Deploy", Category: "Lateral Movement (Linux)", Description: "Deploy beacon on remote host via SSH from pivot", Method: "ScriptSSHDeploy",
			AttckID: "T1021.004", OpsecNoise: "Low", TargetOS: "linux",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "targetPort", Label: "Target Port", Type: "number", Default: "22"},
				{Name: "user", Label: "SSH Username", Type: "text", Default: "root"},
				{Name: "pass", Label: "SSH Password", Type: "password", Placeholder: "password"},
				{Name: "beaconPath", Label: "Beacon Path (on Pivot)", Type: "text", Required: true, Placeholder: "/tmp/pivot-beacon"},
			},
		},
		{
			Name: "Spawn Linux", Category: "Lateral Movement (Linux)", Description: "AUTO-GENERATE + deploy beacon via SSH (like CS jump ssh)", Method: "ScriptSpawnLinux",
			AttckID: "T1021.004", OpsecNoise: "Medium", TargetOS: "linux",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "targetPort", Label: "Target Port", Type: "number", Default: "22"},
				{Name: "user", Label: "SSH Username", Type: "text", Default: "root"},
				{Name: "pass", Label: "SSH Password", Type: "password", Placeholder: "password"},
				{Name: "listenerURL", Label: "Listener C2 URL", Type: "text", Required: true, Placeholder: "mtls://10.10.10.1:8443"},
			},
		},
		{
			Name: "SSH Execute", Category: "Lateral Movement (Linux)", Description: "Run a single command on target via SSH", Method: "ScriptSSHExecSimple",
			AttckID: "T1021.004", OpsecNoise: "Low", TargetOS: "linux",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "targetPort", Label: "Target Port", Type: "number", Default: "22"},
				{Name: "user", Label: "SSH Username", Type: "text", Default: "root"},
				{Name: "pass", Label: "SSH Password", Type: "password", Placeholder: "password"},
				{Name: "command", Label: "Command", Type: "text", Default: "id", Placeholder: "Command to run"},
			},
		},
		{
			Name: "SSH Check", Category: "Lateral Movement (Linux)", Description: "Verify SSH connectivity to target", Method: "ScriptSSHCheck",
			AttckID: "T1021.004", OpsecNoise: "Low", TargetOS: "linux",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "targetPort", Label: "Target Port", Type: "number", Default: "22"},
				{Name: "user", Label: "SSH Username", Type: "text", Default: "root"},
				{Name: "pass", Label: "SSH Password", Type: "password", Placeholder: "password"},
			},
		},

		// Lateral Movement — Windows
		{
			Name: "Spawn Windows", Category: "Lateral Movement (Windows)", Description: "AUTO-GENERATE + deploy via PsExec (like CS jump psexec64)", Method: "ScriptSpawnWindows",
			AttckID: "T1021.002", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "user", Label: "Admin Username", Type: "text", Default: "Administrator"},
				{Name: "pass", Label: "Admin Password", Type: "password", Required: true},
				{Name: "listenerURL", Label: "Listener C2 URL", Type: "text", Required: true, Placeholder: "mtls://10.10.10.1:8443"},
			},
		},
		{
			Name: "PsExec", Category: "Lateral Movement (Windows)", Description: "Deploy existing beacon via service creation", Method: "ScriptPsExec",
			AttckID: "T1543.003", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "user", Label: "Admin Username", Type: "text", Default: "Administrator"},
				{Name: "pass", Label: "Admin Password", Type: "password", Required: true},
				{Name: "beaconPath", Label: "Beacon Path (on Pivot)", Type: "text", Required: true, Placeholder: `C:\Windows\Temp\svc.exe`},
			},
		},
		{
			Name: "WMI Exec", Category: "Lateral Movement (Windows)", Description: "Execute command via WMI on remote host", Method: "ScriptWMIExec",
			AttckID: "T1047", OpsecNoise: "Medium", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "user", Label: "Admin Username", Type: "text", Default: "Administrator"},
				{Name: "pass", Label: "Admin Password", Type: "password", Required: true},
				{Name: "command", Label: "Command", Type: "text", Default: "whoami"},
			},
		},
		{
			Name: "WinRM Exec", Category: "Lateral Movement (Windows)", Description: "Execute command via WinRM/PSRemoting", Method: "ScriptWinRMExec",
			AttckID: "T1021.006", OpsecNoise: "Low", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "user", Label: "Admin Username", Type: "text", Default: "Administrator"},
				{Name: "pass", Label: "Admin Password", Type: "password", Required: true},
				{Name: "command", Label: "Command", Type: "text", Default: "whoami; hostname"},
			},
		},
		{
			Name: "SC Deploy", Category: "Lateral Movement (Windows)", Description: "Create and start remote service with beacon", Method: "ScriptSCDeploy",
			AttckID: "T1543.003", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "user", Label: "Admin Username", Type: "text", Default: "Administrator"},
				{Name: "pass", Label: "Admin Password", Type: "password", Required: true},
				{Name: "beaconPath", Label: "Beacon Path", Type: "text", Required: true, Placeholder: `C:\Windows\Temp\svc.exe`},
			},
		},
		{
			Name: "SMB Upload+Exec", Category: "Lateral Movement (Windows)", Description: "Upload beacon via SMB then execute", Method: "ScriptSMBUploadExec",
			AttckID: "T1021.002", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "targetHost", Label: "Target Host", Type: "text", Required: true, Placeholder: "192.168.50.20"},
				{Name: "user", Label: "Admin Username", Type: "text", Default: "Administrator"},
				{Name: "pass", Label: "Admin Password", Type: "password", Required: true},
				{Name: "beaconPath", Label: "Beacon Path", Type: "text", Required: true, Placeholder: `C:\Windows\Temp\update.exe`},
			},
		},

		// Privilege Escalation — Linux
		{
			Name: "Privesc Check (Linux)", Category: "Privilege Escalation", Description: "Enumerate sudo, SUID, writable dirs", Method: "ScriptPrivescCheck",
			AttckID: "T1082", OpsecNoise: "Low", TargetOS: "linux",
			Params: nil,
		},
		{
			Name: "Sudo Exploit", Category: "Privilege Escalation", Description: "Exploit sudo misconfiguration (find/vim/awk)", Method: "ScriptSudoExploit",
			AttckID: "T1548.003", OpsecNoise: "High", TargetOS: "linux",
			Params: []ScriptParam{
				{Name: "method", Label: "Exploit Binary Method", Type: "select", Options: []string{"find", "vim", "awk"}, Default: "find"},
			},
		},

		// Privilege Escalation — Windows
		{
			Name: "Privesc Check (Windows)", Category: "Privilege Escalation", Description: "Check AlwaysInstallElevated, unquoted paths, weak services", Method: "ScriptWinPrivescCheck",
			AttckID: "T1082", OpsecNoise: "Low", TargetOS: "windows",
			Params: nil,
		},
		{
			Name: "Token Impersonate", Category: "Privilege Escalation", Description: "List and impersonate available tokens", Method: "ScriptTokenImpersonate",
			AttckID: "T1134", OpsecNoise: "Medium", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "targetUser", Label: "Target Username (blank to list tokens)", Type: "text", Placeholder: "e.g. DOMAIN\\Administrator"},
			},
		},
		{
			Name: "GetSystem", Category: "Privilege Escalation", Description: "Escalate to SYSTEM via named pipe/service", Method: "ScriptGetSystem",
			AttckID: "T1134.001", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "profile", Label: "Saved Implant Profile Name", Type: "text", Required: true, Placeholder: "e.g. my-profile"},
			},
		},
		{
			Name: "UAC Bypass", Category: "Privilege Escalation", Description: "Bypass UAC via fodhelper/eventvwr (auto-stages current binary if blank)", Method: "ScriptUACBypass",
			AttckID: "T1548.002", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "beaconPath", Label: "Implant Executable Path (on target)", Type: "text", Default: `C:\Windows\Temp\svc.exe`, Placeholder: `C:\Windows\Temp\svc.exe`},
			},
		},

		// Persistence — Linux
		{
			Name: "Cron Persistence", Category: "Persistence (Linux)", Description: "Add cron job for beacon restart", Method: "ScriptPersistCron",
			AttckID: "T1053.003", OpsecNoise: "Medium", TargetOS: "linux",
			Params: []ScriptParam{
				{Name: "cronLine", Label: "Cron Entry Line", Type: "text", Default: "*/10 * * * * root /tmp/.svc"},
			},
		},
		{
			Name: "SSH Key Inject", Category: "Persistence (Linux)", Description: "Add SSH public key for backdoor access", Method: "ScriptPersistSSHKey",
			AttckID: "T1098.004", OpsecNoise: "Medium", TargetOS: "linux",
			Params: []ScriptParam{
				{Name: "pubKey", Label: "SSH Public Key", Type: "text", Required: true, Placeholder: "ssh-rsa AAAA..."},
				{Name: "targetUser", Label: "Target System User", Type: "text", Default: "root"},
			},
		},
		{
			Name: "Systemd Service", Category: "Persistence (Linux)", Description: "Create systemd service for persistence", Method: "ScriptPersistSystemd",
			AttckID: "T1543.002", OpsecNoise: "Medium", TargetOS: "linux",
			Params: []ScriptParam{
				{Name: "serviceName", Label: "Service Name", Type: "text", Default: "system-update"},
				{Name: "execPath", Label: "Executable Path", Type: "text", Default: "/tmp/.svc"},
			},
		},

		// Persistence — Windows
		{
			Name: "Registry Run Key", Category: "Persistence (Windows)", Description: "Add Run key for user-level persistence", Method: "ScriptPersistRegRun",
			AttckID: "T1547.001", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "name", Label: "Registry Value Name", Type: "text", Default: "SecurityUpdate"},
				{Name: "beaconPath", Label: "Target Binary Path", Type: "text", Default: `C:\Windows\Temp\svc.exe`},
			},
		},
		{
			Name: "Scheduled Task", Category: "Persistence (Windows)", Description: "Create scheduled task for SYSTEM persistence", Method: "ScriptPersistSchedTask",
			AttckID: "T1053.005", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "taskName", Label: "Task Name Path", Type: "text", Default: `\Microsoft\Windows\Maintenance\SecurityUpdate`},
				{Name: "beaconPath", Label: "Target Binary Path", Type: "text", Default: `C:\Windows\Temp\svc.exe`},
			},
		},
		{
			Name: "Service Install", Category: "Persistence (Windows)", Description: "Install beacon as a Windows service", Method: "ScriptPersistService",
			AttckID: "T1543.003", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "svcName", Label: "Service Name", Type: "text", Default: "WinUpdateSvc"},
				{Name: "beaconPath", Label: "Service Executable Path", Type: "text", Default: `C:\Windows\Temp\svc.exe`},
			},
		},
		{
			Name: "WMI Subscription", Category: "Persistence (Windows)", Description: "WMI event subscription persistence (stealthy)", Method: "ScriptPersistWMI",
			AttckID: "T1546.003", OpsecNoise: "Low", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "beaconPath", Label: "Payload Executable Path", Type: "text", Default: `C:\Windows\Temp\svc.exe`},
			},
		},
		{
			Name: "Startup Folder", Category: "Persistence (Windows)", Description: "Drop beacon in startup folder", Method: "ScriptPersistStartup",
			AttckID: "T1547.001", OpsecNoise: "High", TargetOS: "windows",
			Params: []ScriptParam{
				{Name: "beaconPath", Label: "Payload Executable Path", Type: "text", Default: `C:\Windows\Temp\svc.exe`},
			},
		},

		// Credential Harvesting
		{
			Name: "Harvest Creds (Linux)", Category: "Credentials", Description: "Search for passwords, keys, tokens on Linux", Method: "ScriptHarvestCreds",
			AttckID: "T1552", OpsecNoise: "Low", TargetOS: "linux", Params: nil,
		},
		{
			Name: "Harvest Creds (Windows)", Category: "Credentials", Description: "SAM dump, LSASS, cached creds, DPAPI", Method: "ScriptWinHarvestCreds",
			AttckID: "T1003", OpsecNoise: "High", TargetOS: "windows", Params: nil,
		},
		{
			Name: "Kerberoast", Category: "Credentials", Description: "Request TGS tickets for offline cracking", Method: "ScriptKerberoast",
			AttckID: "T1558.003", OpsecNoise: "Medium", TargetOS: "windows", Params: nil,
		},
		{
			Name: "DCSync", Category: "Credentials", Description: "Replicate AD hashes (requires DA)", Method: "ScriptDCSync",
			AttckID: "T1003.006", OpsecNoise: "High", TargetOS: "windows", Params: nil,
		},

		// Enumeration
		{
			Name: "Network Scan (Bash)", Category: "Enumeration", Description: "Port scan internal subnet from Linux implant", Method: "ScriptNetworkScan",
			AttckID: "T1046", OpsecNoise: "High", TargetOS: "linux",
			Params: []ScriptParam{
				{Name: "subnet", Label: "Subnet Prefix", Type: "text", Default: "192.168.50"},
				{Name: "ports", Label: "Space-separated Ports", Type: "text", Default: "22 80 443 445 3306 2375 3000 8080"},
			},
		},
		{
			Name: "AD Enumerate", Category: "Enumeration", Description: "Enumerate domain users, groups, SPNs", Method: "ScriptADEnum",
			AttckID: "T1069.002", OpsecNoise: "Low", TargetOS: "windows", Params: nil,
		},
		{
			Name: "Local Enum (Windows)", Category: "Enumeration", Description: "Whoami /all, net sessions, local admins", Method: "ScriptWinLocalEnum",
			AttckID: "T1082", OpsecNoise: "Low", TargetOS: "windows", Params: nil,
		},
	}
}
