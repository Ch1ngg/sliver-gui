package main

import "strings"

type scriptPreviewPair struct {
	prefix   string
	suffix   string
	zhPrefix string
	zhSuffix string
}

var scriptPreviewExactZH = map[string]string{
	"Step 6: Poll sessions/beacons (12s) to confirm new agent check-in":                                                           "步骤 6：轮询会话/信标（12 秒）以确认新代理回连",
	"Execute Linux privilege escalation check commands on pivot session:":                                                         "在 Pivot 会话上执行 Linux 权限提升检查命令：",
	"Execute Windows privilege escalation checks on pivot session:":                                                               "在 Pivot 会话上执行 Windows 权限提升检查命令：",
	"Execute query on pivot session:":                                                                                             "在 Pivot 会话上执行查询：",
	"RPC Impersonate user on pivot session:":                                                                                      "在 Pivot 会话上调用 RPC Impersonate：",
	"RPC GetSystem on pivot session:":                                                                                             "在 Pivot 会话上调用 RPC GetSystem：",
	"Execute UAC Bypass commands (fodhelper method) on pivot session:":                                                            "在 Pivot 会话上执行 UAC 绕过命令（fodhelper 方法）：",
	"Execute on pivot session to add cron persistence:":                                                                           "在 Pivot 会话上添加 cron 持久化：",
	"Execute on pivot session to add Registry Run key:":                                                                           "在 Pivot 会话上添加注册表 Run 键：",
	"Execute on pivot session to create scheduled task:":                                                                          "在 Pivot 会话上创建计划任务：",
	"Execute PowerShell WMI Event Subscription persistence on pivot session:":                                                     "在 Pivot 会话上执行 PowerShell WMI 事件订阅持久化：",
	"Execute Linux credential harvest on pivot session:":                                                                          "在 Pivot 会话上收集 Linux 凭据：",
	"  Search /etc/shadow, id_rsa, id_ed25519, .bash_history, .env, .conf, .git-credentials, .aws/credentials":                    "  搜索 /etc/shadow、id_rsa、id_ed25519、.bash_history、.env、.conf、.git-credentials、.aws/credentials",
	"Execute Windows credential harvest on pivot session:":                                                                        "在 Pivot 会话上收集 Windows 凭据：",
	"Execute Kerberoasting PowerShell script on pivot session:":                                                                   "在 Pivot 会话上执行 Kerberoasting PowerShell 脚本：",
	"  Query AD SPNs and request Kerberos TGS tickets for offline cracking":                                                       "  查询 AD SPN 并请求 Kerberos TGS 票据以离线破解",
	"Execute DCSync guidance / domain controller check on pivot session:":                                                         "在 Pivot 会话上执行 DCSync 指导 / 域控制器检查：",
	"  Check Domain Controller accessibility and print mimikatz/secretsdump commands":                                             "  检查域控制器可达性并打印 mimikatz/secretsdump 命令",
	"Execute Bash /dev/tcp port scan on pivot session:":                                                                           "在 Pivot 会话上执行 Bash /dev/tcp 端口扫描：",
	"Execute Active Directory enumeration checks on pivot session:":                                                               "在 Pivot 会话上执行 Active Directory 枚举检查：",
	"Execute local Windows enumeration checks on pivot session:":                                                                  "在 Pivot 会话上执行本地 Windows 枚举检查：",
	"Execute on pivot session to drop beacon in Startup folder:":                                                                  "在 Pivot 会话上将信标放入启动文件夹：",
	"  [Loot Routing Enabled]: Harvested output will automatically be stored in Teamserver Loot as 'harvest-linux-XXXX.txt'":      "  [已启用战利品路由]：收集的输出将自动保存到 Teamserver 战利品库，文件名为 'harvest-linux-XXXX.txt'",
	"  [Loot Routing Enabled]: Harvested output will automatically be stored in Teamserver Loot as 'harvest-windows-XXXX.txt'":    "  [已启用战利品路由]：收集的输出将自动保存到 Teamserver 战利品库，文件名为 'harvest-windows-XXXX.txt'",
	"  [Loot Routing Enabled]: Harvested tickets/output will automatically be stored in Teamserver Loot as 'kerberoast-XXXX.txt'": "  [已启用战利品路由]：收集的票据/输出将自动保存到 Teamserver 战利品库，文件名为 'kerberoast-XXXX.txt'",
	"  [Loot Routing Enabled]: Output will automatically be stored in Teamserver Loot as 'dcsync-XXXX.txt'":                       "  [已启用战利品路由]：输出将自动保存到 Teamserver 战利品库，文件名为 'dcsync-XXXX.txt'",
}

var scriptPreviewPrefixZH = []struct {
	en string
	zh string
}{
	{"=== PREVIEW / DRY-RUN: ", "=== 预览 / 试运行："},
	{"[Pivot Session]: ", "[Pivot 会话]："},
	{"Step 1: Check active listeners matching profile ", "步骤 1：检查与配置匹配的活动监听器 "},
	{"Step 2: Generate beacon implant (", "步骤 2：生成信标植入体（"},
	{"Step 3: Upload implant to pivot: ", "步骤 3：将植入体上传到 Pivot："},
	{"Step 4: Chmod ", "步骤 4：chmod "},
	{"Step 5: Execute on pivot session: ", "步骤 5：在 Pivot 会话上执行："},
	{"Step 1: Read local beacon file: ", "步骤 1：读取本地信标文件："},
	{"Step 2: Upload to pivot session: ", "步骤 2：上传到 Pivot 会话："},
	{"Step 3: Chmod ", "步骤 3：chmod "},
	{"Step 4: Start background HTTP server on pivot: ", "步骤 4：在 Pivot 上启动后台 HTTP 服务器："},
	{"Step 1: Verify listener running for C2: ", "步骤 1：验证 C2 对应的监听器正在运行："},
	{"Step 2: Generate fresh Linux amd64 beacon for C2: ", "步骤 2：为 C2 生成新的 Linux amd64 信标："},
	{"Step 2: Generate fresh Windows amd64 beacon for C2: ", "步骤 2：为 C2 生成新的 Windows amd64 信标："},
	{"  Username: ", "  用户名："},
	{"  HostingProcess: ", "  宿主进程："},
	{"  Implant Profile: ", "  植入体配置："},
	{"  Subnet: ", "  子网："},
	{"  Ports: ", "  端口："},
	{"  Create ", "  创建 "},
}

var scriptPreviewPairsZH = []scriptPreviewPair{
	{prefix: "Step 5: SSH to ", suffix: " from pivot and execute:", zhPrefix: "步骤 5：从 Pivot 通过 SSH 连接到 ", zhSuffix: "，并执行："},
	{prefix: "SSH to ", suffix: " and execute command:", zhPrefix: "通过 SSH 连接到 ", zhSuffix: "，并执行命令："},
	{prefix: "SSH to ", suffix: " and execute test command:", zhPrefix: "通过 SSH 连接到 ", zhSuffix: "，并执行测试命令："},
	{prefix: "Step 4: Execute on pivot to deploy via PsExec to ", suffix: ":", zhPrefix: "步骤 4：在 Pivot 上通过 PsExec 部署到 ", zhSuffix: "："},
	{prefix: "Execute on pivot to deploy via PsExec to ", suffix: ":", zhPrefix: "在 Pivot 上通过 PsExec 部署到 ", zhSuffix: "："},
	{prefix: "Execute on pivot via WMI on ", suffix: ":", zhPrefix: "在 Pivot 上通过 WMI 执行，目标 ", zhSuffix: "："},
	{prefix: "Execute on pivot via WinRM (PowerShell Remoting) on ", suffix: ":", zhPrefix: "在 Pivot 上通过 WinRM（PowerShell Remoting）执行，目标 ", zhSuffix: "："},
	{prefix: "Execute on pivot to create and start remote service on ", suffix: ":", zhPrefix: "在 Pivot 上创建并启动远程服务，目标 ", zhSuffix: "："},
	{prefix: "Execute on pivot to upload via SMB and execute on ", suffix: ":", zhPrefix: "在 Pivot 上通过 SMB 上传并执行，目标 ", zhSuffix: "："},
	{prefix: "Execute sudo exploit (", suffix: ") on pivot session:", zhPrefix: "在 Pivot 会话上执行 sudo 漏洞利用（", zhSuffix: "）："},
	{prefix: "Execute on pivot session to inject SSH key for ", suffix: ":", zhPrefix: "在 Pivot 会话上为 ", zhSuffix: " 注入 SSH 公钥："},
	{prefix: "Execute on pivot session to create systemd service '", suffix: "':", zhPrefix: "在 Pivot 会话上创建 systemd 服务 '", zhSuffix: "'："},
	{prefix: "Execute on pivot session to install Windows service '", suffix: "':", zhPrefix: "在 Pivot 会话上安装 Windows 服务 '", zhSuffix: "'："},
}

func localizeScriptPreview(lang, output string) string {
	if lang != "zh-CN" {
		return output
	}
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		if translated, ok := scriptPreviewExactZH[line]; ok {
			lines[i] = translated
			continue
		}
		matched := false
		for _, rule := range scriptPreviewPairsZH {
			if strings.HasPrefix(line, rule.prefix) && strings.HasSuffix(line, rule.suffix) {
				raw := strings.TrimSuffix(strings.TrimPrefix(line, rule.prefix), rule.suffix)
				lines[i] = rule.zhPrefix + raw + rule.zhSuffix
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		for _, rule := range scriptPreviewPrefixZH {
			if strings.HasPrefix(line, rule.en) {
				raw := strings.TrimPrefix(line, rule.en)
				if rule.en == "Step 2: Generate beacon implant (" {
					raw = strings.Replace(raw, "Profile: ", "配置：", 1)
				}
				lines[i] = rule.zh + raw
				break
			}
		}
	}
	return strings.Join(lines, "\n")
}
