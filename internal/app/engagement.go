package app

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// ─── Kill Chain Tracker ───────────────────────────────────────────────────────

// KillChainStage represents the progress of an engagement.
type KillChainState struct {
	Recon       bool   `json:"recon"`
	Access      bool   `json:"access"`
	PrivEsc     bool   `json:"privesc"`
	Lateral     bool   `json:"lateral"`
	DomainAdmin bool   `json:"domainAdmin"`
	Persistence bool   `json:"persistence"`
	LastUpdate  string `json:"lastUpdate"`
}

var (
	stateMu         sync.Mutex
	killChain       = KillChainState{}
	iocList         []IOCEntry
	iocCounter      int
	engagementStart *time.Time
)

// GetKillChain returns current kill chain progress.
func (a *App) GetKillChain() KillChainState {
	stateMu.Lock()
	defer stateMu.Unlock()
	return killChain
}

// UpdateKillChain advances a kill chain stage.
func (a *App) UpdateKillChain(stage string) KillChainState {
	stateMu.Lock()
	defer stateMu.Unlock()
	switch strings.ToLower(stage) {
	case "recon":
		killChain.Recon = true
	case "access":
		killChain.Access = true
	case "privesc":
		killChain.PrivEsc = true
	case "lateral":
		killChain.Lateral = true
	case "domainadmin", "da":
		killChain.DomainAdmin = true
	case "persistence", "persist":
		killChain.Persistence = true
	}
	killChain.LastUpdate = time.Now().Format(time.RFC3339)
	a.audit.log("killchain", stage, "")
	return killChain
}

// ResetKillChain resets all stages.
func (a *App) ResetKillChain() KillChainState {
	stateMu.Lock()
	defer stateMu.Unlock()
	killChain = KillChainState{}
	return killChain
}

// ResetEngagementState clears all per-engagement state (call on disconnect).
func (a *App) ResetEngagementState() {
	stateMu.Lock()
	defer stateMu.Unlock()
	killChain = KillChainState{}
	iocList = nil
	iocCounter = 0
	engagementStart = nil
	a.audit.log("engagement", "reset", "")
}

// ─── Engagement Timer ─────────────────────────────────────────────────────────

// StartEngagementTimer marks the beginning of the engagement.
func (a *App) StartEngagementTimer() string {
	stateMu.Lock()
	defer stateMu.Unlock()
	now := time.Now()
	engagementStart = &now
	a.audit.log("engagement", "start", now.Format(time.RFC3339))
	return now.Format(time.RFC3339)
}

// GetEngagementElapsed returns seconds since engagement started.
func (a *App) GetEngagementElapsed() int64 {
	stateMu.Lock()
	defer stateMu.Unlock()
	if engagementStart == nil {
		return 0
	}
	return int64(time.Since(*engagementStart).Seconds())
}

// ─── IOC Tracker ──────────────────────────────────────────────────────────────

// IOCEntry represents an Indicator of Compromise left on a target.
type IOCEntry struct {
	ID        int    `json:"id"`
	Timestamp string `json:"timestamp"`
	Host      string `json:"host"`
	Type      string `json:"type"` // file, service, regkey, schtask, user, cron
	Path      string `json:"path"`
	Detail    string `json:"detail"`
}

// AddIOC records a new IOC. Thread-safe.
func (a *App) AddIOC(host, iocType, path, detail string) IOCEntry {
	stateMu.Lock()
	defer stateMu.Unlock()
	iocCounter++
	entry := IOCEntry{
		ID:        iocCounter,
		Timestamp: time.Now().Format("15:04:05"),
		Host:      host,
		Type:      iocType,
		Path:      path,
		Detail:    detail,
	}
	iocList = append(iocList, entry)
	a.audit.log("ioc-added", host, fmt.Sprintf("%s: %s", iocType, path))
	return entry
}

// GetIOCs returns all tracked IOCs.
func (a *App) GetIOCs() []IOCEntry {
	stateMu.Lock()
	defer stateMu.Unlock()
	out := make([]IOCEntry, len(iocList))
	copy(out, iocList)
	return out
}

// ClearIOCs resets the IOC list.
func (a *App) ClearIOCs() {
	stateMu.Lock()
	defer stateMu.Unlock()
	iocList = nil
	iocCounter = 0
}

// GenerateCleanupScript produces a script to remove all IOCs.
func (a *App) GenerateCleanupScript() string {
	if len(iocList) == 0 {
		return "# No IOCs tracked"
	}

	var winCmds, linCmds []string

	for _, ioc := range iocList {
		switch ioc.Type {
		case "file":
			winCmds = append(winCmds, fmt.Sprintf(`del /f "%s"`, ioc.Path))
			linCmds = append(linCmds, fmt.Sprintf(`rm -f "%s"`, ioc.Path))
		case "service":
			winCmds = append(winCmds, fmt.Sprintf(`sc stop %s & sc delete %s`, ioc.Path, ioc.Path))
			linCmds = append(linCmds, fmt.Sprintf(`systemctl stop %s && systemctl disable %s && rm /etc/systemd/system/%s.service`, ioc.Path, ioc.Path, ioc.Path))
		case "regkey":
			winCmds = append(winCmds, fmt.Sprintf(`reg delete "%s" /f`, ioc.Path))
		case "schtask":
			winCmds = append(winCmds, fmt.Sprintf(`schtasks /delete /tn "%s" /f`, ioc.Path))
		case "cron":
			linCmds = append(linCmds, fmt.Sprintf(`sed -i '/%s/d' /etc/crontab`, strings.ReplaceAll(ioc.Path, "/", `\/`)))
		case "user":
			winCmds = append(winCmds, fmt.Sprintf(`net user %s /delete`, ioc.Path))
			linCmds = append(linCmds, fmt.Sprintf(`userdel -r %s`, ioc.Path))
		}
	}

	script := "# ═══ VulnNetRed IOC Cleanup Script ═══\n"
	script += fmt.Sprintf("# Generated: %s\n", time.Now().Format(time.RFC3339))
	script += fmt.Sprintf("# IOCs tracked: %d\n\n", len(iocList))

	if len(winCmds) > 0 {
		script += "# ── Windows Cleanup ──\n"
		for _, c := range winCmds {
			script += c + "\n"
		}
		script += "\n"
	}
	if len(linCmds) > 0 {
		script += "# ── Linux Cleanup ──\n"
		for _, c := range linCmds {
			script += c + "\n"
		}
	}
	return script
}

// ─── Engagement Report ────────────────────────────────────────────────────────

// GenerateReport creates a Markdown engagement report from audit log + IOCs + kill chain.
func (a *App) GenerateReport() string {
	lang := a.currentLanguage()
	elapsed := a.GetEngagementElapsed()
	h := elapsed / 3600
	m := (elapsed % 3600) / 60
	s := elapsed % 60

	report := localizedText(lang, "# Engagement Report", "# 行动报告") + "\n\n"
	report += fmt.Sprintf("%s %02d:%02d:%02d\n\n", localizedText(lang, "**Duration:**", "**持续时间：**"), h, m, s)
	report += fmt.Sprintf("%s %s\n\n", localizedText(lang, "**Generated:**", "**生成时间：**"), time.Now().Format(time.RFC3339))

	// Kill Chain
	report += localizedText(lang, "## Kill Chain Progress", "## 攻击链进度") + "\n\n"
	report += localizedText(lang, "| Stage | Status |", "| 阶段 | 状态 |") + "\n|-------|--------|\n"
	stages := []struct {
		name string
		done bool
	}{
		{localizedText(lang, "Reconnaissance", "侦察"), killChain.Recon},
		{localizedText(lang, "Initial Access", "初始访问"), killChain.Access},
		{localizedText(lang, "Privilege Escalation", "权限提升"), killChain.PrivEsc},
		{localizedText(lang, "Lateral Movement", "横向移动"), killChain.Lateral},
		{localizedText(lang, "Domain Admin", "域管理员"), killChain.DomainAdmin},
		{localizedText(lang, "Persistence", "持久化"), killChain.Persistence},
	}
	for _, st := range stages {
		status := localizedText(lang, "[----]", "[未完成]")
		if st.done {
			status = localizedText(lang, "[DONE]", "[完成]")
		}
		report += fmt.Sprintf("| %s | %s |\n", st.name, status)
	}

	// IOCs
	report += "\n" + localizedText(lang, "## Indicators of Compromise", "## 失陷指标") + "\n\n"
	if len(iocList) == 0 {
		report += localizedText(lang, "No IOCs tracked.", "暂无 IOC 记录。") + "\n"
	} else {
		report += localizedText(lang, "| Time | Host | Type | Path | Detail |", "| 时间 | 主机 | 类型 | 路径 | 详情 |") + "\n|------|------|------|------|--------|\n"
		for _, ioc := range iocList {
			report += fmt.Sprintf("| %s | %s | %s | `%s` | %s |\n",
				ioc.Timestamp, ioc.Host, ioc.Type, ioc.Path, ioc.Detail)
		}
	}

	// Audit trail (last 50 entries)
	report += "\n" + localizedText(lang, "## Operator Actions (Last 50)", "## 操作员操作（最近 50 条）") + "\n\n"
	entries, _ := a.RecentAudit(50)
	if len(entries) > 0 {
		report += localizedText(lang, "| Time | Action | Target | Detail |", "| 时间 | 操作 | 目标 | 详情 |") + "\n|------|--------|--------|--------|\n"
		for _, e := range entries {
			report += fmt.Sprintf("| %s | %s | %s | %s |\n",
				e.Time, e.Action, e.Target, e.Detail)
		}
	} else {
		report += localizedText(lang, "No audit entries.", "暂无审计记录。") + "\n"
	}

	// Cleanup script
	report += "\n" + localizedText(lang, "## Cleanup Script", "## 清理脚本") + "\n\n```bash\n"
	report += a.GenerateCleanupScript()
	report += "\n```\n"

	return report
}
