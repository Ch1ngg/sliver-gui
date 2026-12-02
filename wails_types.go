package main

// These DTOs mirror internal/app so Wails keeps the historical main namespace.
type AgentIPs struct {
	InternalIP string `json:"internalIP"`
	ExternalIP string `json:"externalIP"`
	Error      string `json:"error,omitempty"`
}

type ArmoryTarget struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
}

type ArmoryPackage struct {
	ID               string         `json:"id"`
	SourceID         string         `json:"sourceId"`
	SourceName       string         `json:"sourceName"`
	Name             string         `json:"name"`
	CommandName      string         `json:"commandName"`
	CommandNames     []string       `json:"commandNames"`
	RepoURL          string         `json:"repoUrl"`
	PublicKey        string         `json:"publicKey"`
	Kind             string         `json:"kind"`
	Version          string         `json:"version"`
	Description      string         `json:"description"`
	OriginalAuthor   string         `json:"originalAuthor,omitempty"`
	ExtensionAuthor  string         `json:"extensionAuthor,omitempty"`
	Targets          []ArmoryTarget `json:"targets"`
	Installed        bool           `json:"installed"`
	InstalledID      string         `json:"installedId,omitempty"`
	InstalledVersion string         `json:"installedVersion,omitempty"`
	UpdateAvailable  bool           `json:"updateAvailable"`
	Error            string         `json:"error,omitempty"`
}

type ArmoryBundle struct {
	ID          string   `json:"id"`
	SourceID    string   `json:"sourceId"`
	SourceName  string   `json:"sourceName"`
	Name        string   `json:"name"`
	Packages    []string `json:"packages"`
	Installed   int      `json:"installed"`
	UpdateCount int      `json:"updateCount"`
}

type ArmoryInstalled struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	Directory       string         `json:"directory"`
	Kind            string         `json:"kind"`
	Version         string         `json:"version"`
	Description     string         `json:"description"`
	OriginalAuthor  string         `json:"originalAuthor,omitempty"`
	ExtensionAuthor string         `json:"extensionAuthor,omitempty"`
	CommandNames    []string       `json:"commandNames"`
	Targets         []ArmoryTarget `json:"targets"`
	RepoURL         string         `json:"repoUrl"`
	InstallPath     string         `json:"installPath"`
	PackageID       string         `json:"packageId,omitempty"`
	UpdateAvailable bool           `json:"updateAvailable"`
	SourceName      string         `json:"sourceName,omitempty"`
}

type ArmorySource struct {
	ID                      string `json:"id"`
	Name                    string `json:"name"`
	RepoURL                 string `json:"repoUrl"`
	PublicKey               string `json:"publicKey"`
	Enabled                 bool   `json:"enabled"`
	HasAuthorization        bool   `json:"hasAuthorization"`
	HasAuthorizationCommand bool   `json:"hasAuthorizationCommand"`
	Error                   string `json:"error,omitempty"`
}

type ArmorySourceInput struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	RepoURL       string `json:"repoUrl"`
	PublicKey     string `json:"publicKey"`
	Enabled       bool   `json:"enabled"`
	Authorization string `json:"authorization"`
}

type ArmorySnapshot struct {
	RootPath    string            `json:"rootPath"`
	Sources     []ArmorySource    `json:"sources"`
	Installed   []ArmoryInstalled `json:"installed"`
	Packages    []ArmoryPackage   `json:"packages"`
	Bundles     []ArmoryBundle    `json:"bundles"`
	RefreshedAt string            `json:"refreshedAt,omitempty"`
	Warnings    []string          `json:"warnings"`
}

type AssemblyResult struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

type BeaconTaskResult struct {
	TaskID string `json:"taskId"`
	Status string `json:"status"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Error  string `json:"error,omitempty"`
}

type BeaconTaskView struct {
	ID          string `json:"id"`
	State       string `json:"state"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	CompletedAt string `json:"completedAt"`
	Response    string `json:"response"`
}

type BeaconView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Hostname    string `json:"hostname"`
	Username    string `json:"username"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Transport   string `json:"transport"`
	RemoteAddr  string `json:"remoteAddress"`
	PID         int32  `json:"pid"`
	Interval    int64  `json:"interval"`
	Jitter      int64  `json:"jitter"`
	LastCheckin string `json:"lastCheckin"`
	NextCheckin string `json:"nextCheckin"`
	IsDead      bool   `json:"isDead"`
}

type BuildView struct {
	Name       string   `json:"name"`
	GOOS       string   `json:"goos"`
	GOARCH     string   `json:"goarch"`
	Format     string   `json:"format"`
	Debug      bool     `json:"debug"`
	Mode       string   `json:"mode"`
	C2URLs     []string `json:"c2Urls"`
	Staged     bool     `json:"staged"`
	ResourceID uint64   `json:"resourceId"`
}

type HTTPStagingView struct {
	Name       string   `json:"name"`
	ResourceID uint64   `json:"resourceId"`
	URLs       []string `json:"urls"`
	Error      string   `json:"error,omitempty"`
}

type BuilderView struct {
	Name         string `json:"name"`
	OperatorName string `json:"operatorName"`
	GOOS         string `json:"goos"`
	GOARCH       string `json:"goarch"`
	Templates    string `json:"templates"`
}

type C2ProfileView struct {
	Name string `json:"name"`
}

type CanaryView struct {
	Domain      string `json:"domain"`
	ImplantName string `json:"implantName"`
	Triggered   bool   `json:"triggered"`
	Count       uint32 `json:"count"`
	Latest      string `json:"latest"`
}

type CertView struct {
	CN           string `json:"cn"`
	Type         string `json:"type"`
	KeyAlgorithm string `json:"keyAlgorithm"`
	ValidStart   string `json:"validStart"`
	ValidExpiry  string `json:"validExpiry"`
	Created      string `json:"created"`
	ID           string `json:"id"`
}

type CompilerTargetView struct {
	GOOS   string `json:"goos"`
	GOARCH string `json:"goarch"`
	Format string `json:"format"`
}

type CompilerView struct {
	GOOS           string               `json:"goos"`
	GOARCH         string               `json:"goarch"`
	Targets        []CompilerTargetView `json:"targets"`
	CrossCompilers []string             `json:"crossCompilers"`
}

type ConnectResult struct {
	Connected    bool   `json:"connected"`
	OperatorName string `json:"operatorName"`
	Teamserver   string `json:"teamserver"`
	Error        string `json:"error,omitempty"`
}

type CredView struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Plain    string `json:"plaintext"`
	Hash     string `json:"hash"`
	Cracked  bool   `json:"cracked"`
}

type EnvVar struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ExecResult struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Status uint32 `json:"status"`
	Error  string `json:"error,omitempty"`
}

type ExtCommandView struct {
	Command      string `json:"command"`
	Extension    string `json:"extension"`
	Version      string `json:"version"`
	Author       string `json:"author"`
	Help         string `json:"help"`
	IsBOF        bool   `json:"isBof"`
	Args         string `json:"args"`
	ManifestPath string `json:"manifestPath"`
}

type FileBrowserResult struct {
	Path  string      `json:"path"`
	Files []FileEntry `json:"files"`
	Error string      `json:"error,omitempty"`
}

type FileRoot struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Label      string `json:"label"`
	FileSystem string `json:"fileSystem"`
	FreeSpace  uint64 `json:"freeSpace"`
}

type FileBrowserRootsResult struct {
	OS    string     `json:"os"`
	Roots []FileRoot `json:"roots"`
	Error string     `json:"error,omitempty"`
}

type FileEntry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
	Mode  string `json:"mode"`
}

type FileInfo struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
	Mode  string `json:"mode"`
}

type GenerateRequest struct {
	Name      string `json:"name"`
	GOOS      string `json:"goos"`
	GOARCH    string `json:"goarch"`
	Format    string `json:"format"`
	C2URL     string `json:"c2Url"`
	Debug     bool   `json:"debug"`
	Beacon    bool   `json:"beacon"`
	Interval  int64  `json:"interval"`
	Jitter    int64  `json:"jitter"`
	TimingSet bool   `json:"timingSet"`

	TemplateName        string            `json:"templateName"`
	ConnectionStrategy  string            `json:"connectionStrategy"`
	ReconnectSeconds    *int64            `json:"reconnectSeconds,omitempty"`
	PollTimeoutSeconds  *int64            `json:"pollTimeoutSeconds,omitempty"`
	MaxConnectionErrors *int64            `json:"maxConnectionErrors,omitempty"`
	Evasion             bool              `json:"evasion"`
	ObfuscateSymbols    *bool             `json:"obfuscateSymbols,omitempty"`
	NetGo               *bool             `json:"netGo,omitempty"`
	RunAtLoad           bool              `json:"runAtLoad"`
	Exports             string            `json:"exports"`
	CanaryDomains       string            `json:"canaryDomains"`
	HTTPC2Profile       string            `json:"httpC2Profile"`
	WGPeerTunIP         string            `json:"wgPeerTunIp"`
	WGKeyExchangePort   *int64            `json:"wgKeyExchangePort,omitempty"`
	WGTcpCommsPort      *int64            `json:"wgTcpCommsPort,omitempty"`
	LimitDomainJoined   bool              `json:"limitDomainJoined"`
	LimitDatetime       string            `json:"limitDatetime"`
	LimitHostname       string            `json:"limitHostname"`
	LimitUsername       string            `json:"limitUsername"`
	LimitFileExists     string            `json:"limitFileExists"`
	LimitLocale         string            `json:"limitLocale"`
	Shellcode           *ShellcodeOptions `json:"shellcode,omitempty"`
}

type ShellcodeOptions struct {
	Compress           *bool `json:"compress,omitempty"`
	Entropy            int64 `json:"entropy"`
	ExitOption         int64 `json:"exitOption"`
	Bypass             int64 `json:"bypass"`
	Headers            int64 `json:"headers"`
	RunInThread        bool  `json:"runInThread"`
	Unicode            bool  `json:"unicode"`
	OriginalEntryPoint int64 `json:"originalEntryPoint"`
}

type GenerateResult struct {
	File  string `json:"file"`
	Name  string `json:"name"`
	Error string `json:"error,omitempty"`
}

type GeoIPLocation struct {
	IP          string   `json:"ip"`
	Kind        string   `json:"kind"`
	Found       bool     `json:"found"`
	Country     string   `json:"country,omitempty"`
	CountryCode string   `json:"countryCode,omitempty"`
	Region      string   `json:"region,omitempty"`
	RegionCode  string   `json:"regionCode,omitempty"`
	City        string   `json:"city,omitempty"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
	TimeZone    string   `json:"timezone,omitempty"`
}

type GeoIPStatus struct {
	Configured   bool   `json:"configured"`
	Available    bool   `json:"available"`
	Path         string `json:"path,omitempty"`
	Source       string `json:"source"`
	DatabaseType string `json:"databaseType,omitempty"`
	BuildTime    string `json:"buildTime,omitempty"`
	Error        string `json:"error,omitempty"`
}

type ExecuteChildView struct {
	PID      int32    `json:"pid"`
	Path     string   `json:"path"`
	Args     []string `json:"args"`
	State    string   `json:"state"`
	ExitCode int32    `json:"exitCode"`
	Started  string   `json:"started"`
	Stdout   string   `json:"stdout"`
	Stderr   string   `json:"stderr"`
	Error    string   `json:"error,omitempty"`
}

type LootContentView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	FileName  string `json:"fileName"`
	Type      string `json:"type"`
	Size      int64  `json:"size"`
	Text      string `json:"text"`
	Binary    bool   `json:"binary"`
	Truncated bool   `json:"truncated"`
}

type HTTPC2View struct {
	Name    string `json:"name"`
	ID      string `json:"id"`
	Created int64  `json:"created"`
}

type HTTPC2ProfileFile struct {
	Name        string `json:"name"`
	ProfileJSON string `json:"profileJson"`
}

type HostIOCView struct {
	ID       string `json:"id"`
	Path     string `json:"path"`
	FileHash string `json:"fileHash"`
}

type HostView struct {
	ID        string        `json:"id"`
	Hostname  string        `json:"hostname"`
	OS        string        `json:"os"`
	UUID      string        `json:"uuid"`
	Locale    string        `json:"locale"`
	FirstSeen string        `json:"firstSeen"`
	IOCs      []HostIOCView `json:"iocs"`
}

type IOCEntry struct {
	ID        int    `json:"id"`
	Timestamp string `json:"timestamp"`
	Host      string `json:"host"`
	Type      string `json:"type"`
	Path      string `json:"path"`
	Detail    string `json:"detail"`
}

type JobView struct {
	ID          uint32   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Protocol    string   `json:"protocol"`
	Port        uint32   `json:"port"`
	Domains     []string `json:"domains"`
	ProfileName string   `json:"profileName"`
}

type KillChainState struct {
	Recon       bool   `json:"recon"`
	Access      bool   `json:"access"`
	PrivEsc     bool   `json:"privesc"`
	Lateral     bool   `json:"lateral"`
	DomainAdmin bool   `json:"domainAdmin"`
	Persistence bool   `json:"persistence"`
	LastUpdate  string `json:"lastUpdate"`
}

type LootView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type LsResult struct {
	Path  string     `json:"path"`
	Files []FileInfo `json:"files"`
	Error string     `json:"error,omitempty"`
}

type MonitorProviderView struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type MountView struct {
	Volume     string `json:"volume"`
	Type       string `json:"type"`
	MountPoint string `json:"mountPoint"`
	Label      string `json:"label"`
	FileSystem string `json:"fileSystem"`
	UsedSpace  uint64 `json:"usedSpace"`
	FreeSpace  uint64 `json:"freeSpace"`
	TotalSpace uint64 `json:"totalSpace"`
}

type NetInterfaceView struct {
	Name string   `json:"name"`
	MAC  string   `json:"mac"`
	IPs  []string `json:"ips"`
}

type NetstatEntry struct {
	LocalAddr  string `json:"localAddr"`
	RemoteAddr string `json:"remoteAddr"`
	Protocol   string `json:"protocol"`
	State      string `json:"state"`
	PID        uint32 `json:"pid"`
	Process    string `json:"process"`
}

type OperatorView struct {
	Name   string `json:"name"`
	Online bool   `json:"online"`
}

type ParsedCredential struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Hash     string `json:"hash"`
	Source   string `json:"source"`
}

type PivotNodeView struct {
	PeerID    int64           `json:"peerId"`
	SessionID string          `json:"sessionId"`
	Name      string          `json:"name"`
	Hostname  string          `json:"hostname"`
	Children  []PivotNodeView `json:"children"`
}

type PivotView struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	BindAddress string `json:"bindAddress"`
}

type PortForwardView struct {
	LocalPort int    `json:"localPort"`
	Remote    string `json:"remote"`
}

type PrivEntry struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type PrivsResult struct {
	Integrity   string      `json:"integrity"`
	ProcessName string      `json:"processName"`
	Privs       []PrivEntry `json:"privs"`
}

type ProcessBrowserResult struct {
	Processes []ProcessEntry `json:"processes"`
	Error     string         `json:"error,omitempty"`
}

type ProcessEntry struct {
	PID        int32  `json:"pid"`
	PPID       int32  `json:"ppid"`
	Executable string `json:"executable"`
	Owner      string `json:"owner"`
	Arch       string `json:"arch"`
	SessionID  string `json:"sessionID"`
}

type ProcessView struct {
	PID        int32  `json:"pid"`
	PPID       int32  `json:"ppid"`
	Executable string `json:"executable"`
	Owner      string `json:"owner"`
	Arch       string `json:"arch"`
	CmdLine    string `json:"cmdLine"`
}

type ProfileView GenerateRequest

type RegistryValue struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

type RportFwdView struct {
	ID      uint32 `json:"id"`
	Bind    string `json:"bind"`
	Forward string `json:"forward"`
}

type SSHResult struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Error  string `json:"error,omitempty"`
}

type SavedConfig struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Operator   string `json:"operator"`
	Teamserver string `json:"teamserver"`
}

type ScriptInfo struct {
	Name        string        `json:"name"`
	Category    string        `json:"category"`
	Description string        `json:"description"`
	Method      string        `json:"method"`
	AttckID     string        `json:"attck"`
	OpsecNoise  string        `json:"opsec"`
	TargetOS    string        `json:"targetOS"`
	Params      []ScriptParam `json:"params"`
}

type ScriptParam struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Type        string   `json:"type"`
	Required    bool     `json:"required"`
	Default     string   `json:"default"`
	Options     []string `json:"options,omitempty"`
	Placeholder string   `json:"placeholder"`
}

type ScriptResult struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
}

type ServiceView struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Status      string `json:"status"`
	StartupType string `json:"startupType"`
	BinPath     string `json:"binPath"`
	Account     string `json:"account"`
	Description string `json:"description"`
}

type SessionView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Hostname    string `json:"hostname"`
	Username    string `json:"username"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Transport   string `json:"transport"`
	RemoteAddr  string `json:"remoteAddress"`
	LastCheckin string `json:"lastCheckin"`
	PID         int32  `json:"pid"`
	IsDead      bool   `json:"isDead"`
}

type ListenerRequest struct {
	Kind string `json:"kind"`
	Host string `json:"host"`
	Port uint32 `json:"port"`

	TunnelIP        string `json:"tunnelIp"`
	TCPCommsPort    uint32 `json:"tcpCommsPort"`
	KeyExchangePort uint32 `json:"keyExchangePort"`

	Domains    string `json:"domains"`
	Canaries   bool   `json:"canaries"`
	EnforceOTP bool   `json:"enforceOtp"`

	Domain                 string `json:"domain"`
	Website                string `json:"website"`
	LongPollTimeoutSeconds int64  `json:"longPollTimeoutSeconds"`
	LongPollJitterSeconds  int64  `json:"longPollJitterSeconds"`
	ACME                   bool   `json:"acme"`
	RandomizeJARM          bool   `json:"randomizeJarm"`
	CertificateToken       string `json:"certificateToken"`
	ProfileName            string `json:"profileName"`
	Compression            string `json:"compression"`
	AESKey                 string `json:"aesKey"`
	AESIV                  string `json:"aesIv"`
	RC4Key                 string `json:"rc4Key"`
}

type StartListenerResult struct {
	Job JobView `json:"job"`
}

type CertificatePairSelection struct {
	Token           string `json:"token"`
	CertificateName string `json:"certificateName"`
	KeyName         string `json:"keyName"`
}

type StartDNSReq struct {
	Domains []string `json:"domains"`
}

type StartHTTPReq struct {
	Host   string `json:"host"`
	Port   uint32 `json:"port"`
	Secure bool   `json:"secure"`
}

type StartMTLSReq struct {
	Host string `json:"host"`
	Port uint32 `json:"port"`
}

type StartWGReq struct {
	Port    uint32 `json:"port"`
	NPort   uint32 `json:"nPort"`
	KeyPort uint32 `json:"keyPort"`
}

type TransferResult struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
	Error string `json:"error,omitempty"`
}

type VersionInfo struct {
	Major    int32  `json:"major"`
	Minor    int32  `json:"minor"`
	Patch    int32  `json:"patch"`
	Commit   string `json:"commit"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Compiled string `json:"compiled"`
}

type WGClientConfigView struct {
	ServerPubKey     string `json:"serverPubKey"`
	ClientPrivateKey string `json:"clientPrivateKey"`
	ClientPubKey     string `json:"clientPubKey"`
	ClientIP         string `json:"clientIP"`
}

type WGForwarderView struct {
	ID         int32  `json:"id"`
	LocalAddr  string `json:"localAddr"`
	RemoteAddr string `json:"remoteAddr"`
}

type WGSocksView struct {
	ID        int32  `json:"id"`
	LocalAddr string `json:"localAddr"`
}

type WebsiteContentView struct {
	Path        string `json:"path"`
	ContentType string `json:"contentType"`
	Size        uint64 `json:"size"`
}

type WebsiteDetail struct {
	ID       string               `json:"id"`
	Name     string               `json:"name"`
	Contents []WebsiteContentView `json:"contents"`
}

type WebsiteView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Paths int    `json:"paths"`
}

type auditEntry struct {
	Time     string `json:"time"`
	Operator string `json:"operator"`
	Server   string `json:"server"`
	Action   string `json:"action"`
	Target   string `json:"target"`
	Detail   string `json:"detail"`
}
