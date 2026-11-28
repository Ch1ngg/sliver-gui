window.SliverI18n = (() => {
  'use strict';

  const STORAGE_KEY = 'sliver-gui:language';
  const translations = Object.create(null);
  const patterns = [];
  const textCache = new WeakMap();
  const attributeCache = new WeakMap();
  const observedAttributes = ['placeholder', 'title', 'aria-label'];
  const excludedSelector = 'script,style,code,pre,.shell-out,.console-input,.console-prompt,.console-out .out,.console-out .cmd,[data-no-i18n],#operator-tag,#config-path,#saved-config-select,.event-detail,.event-type,.interact-tab,#agents-body td:nth-child(n+2):nth-child(-n+9),.gnode text:nth-of-type(-n+2),.csb-recipe-btn,.csb-cat-tab:not([data-cat="All"]),.csb-card-header,.csb-form-grid label,.csb-form-grid input,.csb-form-grid select';
  let language = 'en';
  let observer = null;
  let initialized = false;

  try {
    language = localStorage.getItem(STORAGE_KEY) === 'zh-CN' ? 'zh-CN' : 'en';
  } catch (e) {}

  const HELP_EN = `
Core commands (session & beacon):
  help                       Show this help
  info                       Show agent info
  clear                      Clear the console
  shell <cmd>                Run a command in the OS shell (raw text works too)
  shell -i  (or  pty)        Open a real-time interactive shell (session only)
  execute <path> [args]      Run a program directly (no shell wrapper)
  grep [-r] <pattern> <path> Search file contents on the target
  mount                      List mounted drives/filesystems
  memfiles [list|add|rm <fd>]  Anonymous in-memory files
  ssh <user>@<host>[:port] [-p <pass>] <cmd>   Run a command over SSH from the implant
  ps                         List processes
  ls [path]                  List files (uses current dir)
  cd <path>                  Change working directory
  pwd                        Show current directory
  download <remote> [local]  Download a file (2nd arg = local path, else dialog)
  upload <local> <remote>    Upload a local file to the target (or 'upload' for dialog)
  cat <remote>               Print a remote text file
  mkdir <path>               Create a directory
  rm <path>                  Remove a file/dir
  mv <src> <dst>             Move/rename a file
  cp <src> <dst>             Copy a file
  screenshot                 Capture the desktop
  netstat                    Network connections
  ifconfig                   Network interfaces
  env / getenv <name>        Environment variables
  setenv <K> <V>             Set an env var
  unsetenv <K>               Unset an env var
  reg query|read|write|read-hive ...   Windows registry (HKLM/HKCU/...)
  whoami                     Current token owner
  getprivs                   Token privileges (Windows)
  procdump <pid>             Dump process memory
  kill <pid>                 Terminate a remote process
  loot [add <file>|rm <id>]  Save a target file to the shared loot store / list

  chmod <path> <mode>        Change file mode (e.g. 0755)
  chown <path> <uid> <gid>   Change file owner

Privilege / execution (session only):
  getsystem <profile> [proc] Escalate to SYSTEM via an implant profile
  make-token <dom> <u> <p>   Create a token from credentials
  impersonate <user>         Impersonate a logged-on user
  rev2self                   Drop an impersonated token
  runas -u <u> [-p <p>] <prog> [args]   Run a program as another user
  migrate <pid> <profile>    Migrate the implant into another process
  execute-assembly <local.exe> [args]   Run a .NET assembly (path or dialog)
  execute-shellcode <local.bin> [pid]   Inject shellcode (path or dialog)
  sideload <local.dll> [args]           Sideload a DLL/.so (path or dialog)
  spawndll <local.dll> [args]           Reflectively load a DLL (path or dialog)
  extensions                            List installed + loaded extensions/BOFs
  ext <command> [args...]               Run an extension/BOF (e.g. ext sa-whoami)
  wasm [list|register <f> [name]|exec <name> [args]]   WASM extensions
  execute-windows [-t][-H][--ppid <pid>] <path> [args]  Execute w/ token/PPID spoof (Windows)
  ping                                  Round-trip liveness check (session)
  wg-forwarders / wg-list-socks         List active WireGuard forwarders / socks
  close                                 Gracefully close this session
  backdoor <remote_pe> <profile>        Backdoor an on-disk PE with an implant
  dllhijack <ref_dll> <target> <profile>  Plant a hijacking DLL
  msf <payload> <lhost> <lport>         Run a Metasploit payload in-process
  msf-inject <payload> <lhost> <lport> <pid>  Inject an msf payload into a PID

Pivoting / tunneling (session only):
  socks start <port>|stop|status
  portfwd add <lport> <rhost> <rport> | rm <lport> | list
  rportfwd add <bindport> <fwdhost> <fwdport> | rm <id> | list
  wg-portfwd add <lport> <rhost:port> | rm <id>   (WireGuard implants)
  wg-socks <port> | stop <id>                      (WireGuard implants)
  pivot  start tcp|pipe <bind> | stop <id> | list
  services [detail <name>|start <name>]   Windows services (list / inspect / start)

Beacon only:
  tasks                      Show the beacon task queue
  reconfig <interval> <jitter>   Change the beacon check-in interval (seconds)
  interactive                Open an interactive session from this beacon
  (all commands are queued and run on next check-in)

Scripts (session & beacon — auto-generate + deploy):
  spawn <os> <arch> <profile>                             Spawn new beacon on CURRENT host (no creds needed)
                                                          e.g. spawn windows x64 my-http-profile
                                                          e.g. spawn linux x64 my-mtls-profile
  spawn linux <user>@<host> [-p <pass>] <profile>         Generate + deploy to remote via SSH
  spawn windows <user>@<host> [-p <pass>] <profile>       Generate + deploy to remote via PsExec
  jump ssh <user>@<host> [-p <pass>] <profile>            Alias for remote spawn linux
  jump psexec <user>@<host> [-p <pass>] <profile>         Alias for remote spawn windows
  jump winrm <user>@<host> [-p <pass>] <cmd>              Execute via WinRM
  jump wmi <user>@<host> [-p <pass>] <cmd>                Execute via WMI
  privesc-check                  Enumerate privilege escalation vectors
  harvest                        Search for credentials, keys, tokens
  ad-enum                        Enumerate Active Directory (domain info, admins, SPNs)
  local-enum                     Local system enumeration (whoami, admins, AV, network)
  kerberoast                     Request TGS tickets for offline cracking
  persist cron <line>            Add cron persistence
  persist reg <name> <path>      Add registry Run key persistence
  persist schtask <name> <path>  Add scheduled task persistence
  persist service <name> <path>  Install as Windows service
  scan <subnet> [ports]          Port scan from implant (e.g. scan 192.168.50 22,445,3306)

  NOTE: Create profiles first in Profiles panel or Server console:
    profiles new --mtls 10.10.10.1:8443 --os windows --arch amd64 --beacon --name win-mtls
    profiles new --http 10.10.10.1:8080 --os linux --arch amd64 --beacon --name lin-http
`.trim();

  const HELP_ZH = `
核心命令（会话与信标）：
  help                       显示此帮助
  info                       显示代理信息
  clear                      清空控制台
  shell <cmd>                在操作系统 shell 中运行命令（也可直接输入原始命令）
  shell -i  (or  pty)        打开实时交互 shell（仅限会话）
  execute <path> [args]      直接运行程序（不经过 shell 包装）
  grep [-r] <pattern> <path> 搜索目标上的文件内容
  mount                      列出已挂载的驱动器/文件系统
  memfiles [list|add|rm <fd>]  匿名内存文件
  ssh <user>@<host>[:port] [-p <pass>] <cmd>   从植入体通过 SSH 运行命令
  ps                         列出进程
  ls [path]                  列出文件（使用当前目录）
  cd <path>                  更改工作目录
  pwd                        显示当前目录
  download <remote> [local]  下载文件（第二参数为本地路径，否则打开对话框）
  upload <local> <remote>    上传本地文件到目标（或仅输入 upload 打开对话框）
  cat <remote>               打印远程文本文件
  mkdir <path>               创建目录
  rm <path>                  删除文件/目录
  mv <src> <dst>             移动/重命名文件
  cp <src> <dst>             复制文件
  screenshot                 截取桌面
  netstat                    网络连接
  ifconfig                   网络接口
  env / getenv <name>        环境变量
  setenv <K> <V>             设置环境变量
  unsetenv <K>               取消设置环境变量
  reg query|read|write|read-hive ...   Windows 注册表（HKLM/HKCU/...）
  whoami                     当前令牌所有者
  getprivs                   令牌权限（Windows）
  procdump <pid>             转储进程内存
  kill <pid>                 终止远程进程
  loot [add <file>|rm <id>]  将目标文件保存到共享战利品库 / 列出条目

  chmod <path> <mode>        更改文件权限（例如 0755）
  chown <path> <uid> <gid>   更改文件所有者

权限提升 / 执行（仅限会话）：
  getsystem <profile> [proc] 通过植入体配置提升至 SYSTEM
  make-token <dom> <u> <p>   使用凭据创建令牌
  impersonate <user>         模拟已登录用户
  rev2self                   丢弃模拟令牌
  runas -u <u> [-p <p>] <prog> [args]   以其他用户身份运行程序
  migrate <pid> <profile>    将植入体迁移到另一个进程
  execute-assembly <local.exe> [args]   运行 .NET 程序集（路径或对话框）
  execute-shellcode <local.bin> [pid]   注入 shellcode（路径或对话框）
  sideload <local.dll> [args]           侧加载 DLL/.so（路径或对话框）
  spawndll <local.dll> [args]           反射加载 DLL（路径或对话框）
  extensions                            列出已安装和已加载的扩展/BOF
  ext <command> [args...]               运行扩展/BOF（例如 ext sa-whoami）
  wasm [list|register <f> [name]|exec <name> [args]]   WASM 扩展
  execute-windows [-t][-H][--ppid <pid>] <path> [args]  使用令牌/PPID 欺骗执行（Windows）
  ping                                  往返存活检查（会话）
  wg-forwarders / wg-list-socks         列出活动的 WireGuard 转发器 / socks
  close                                 正常关闭此会话
  backdoor <remote_pe> <profile>        使用植入体为磁盘上的 PE 植入后门
  dllhijack <ref_dll> <target> <profile>  放置 DLL 劫持文件
  msf <payload> <lhost> <lport>         在进程内运行 Metasploit 载荷
  msf-inject <payload> <lhost> <lport> <pid>  将 msf 载荷注入 PID

Pivot / 隧道（仅限会话）：
  socks start <port>|stop|status
  portfwd add <lport> <rhost> <rport> | rm <lport> | list
  rportfwd add <bindport> <fwdhost> <fwdport> | rm <id> | list
  wg-portfwd add <lport> <rhost:port> | rm <id>   （WireGuard 植入体）
  wg-socks <port> | stop <id>                      （WireGuard 植入体）
  pivot  start tcp|pipe <bind> | stop <id> | list
  services [detail <name>|start <name>]   Windows 服务（列出 / 查看 / 启动）

仅限信标：
  tasks                      显示信标任务队列
  reconfig <interval> <jitter>   更改信标回连间隔（秒）
  interactive                从此信标打开交互会话
  （所有命令均排队，并在下次回连时运行）

脚本（会话与信标 — 自动生成并部署）：
  spawn <os> <arch> <profile>                             在当前主机生成新信标（无需凭据）
                                                          例如 spawn windows x64 my-http-profile
                                                          例如 spawn linux x64 my-mtls-profile
  spawn linux <user>@<host> [-p <pass>] <profile>         生成并通过 SSH 部署到远程主机
  spawn windows <user>@<host> [-p <pass>] <profile>       生成并通过 PsExec 部署到远程主机
  jump ssh <user>@<host> [-p <pass>] <profile>            远程 spawn linux 的别名
  jump psexec <user>@<host> [-p <pass>] <profile>         远程 spawn windows 的别名
  jump winrm <user>@<host> [-p <pass>] <cmd>              通过 WinRM 执行
  jump wmi <user>@<host> [-p <pass>] <cmd>                通过 WMI 执行
  privesc-check                  枚举权限提升途径
  harvest                        搜索凭据、密钥和令牌
  ad-enum                        枚举 Active Directory（域信息、管理员、SPN）
  local-enum                     本地系统枚举（whoami、管理员、AV、网络）
  kerberoast                     请求 TGS 票据以离线破解
  persist cron <line>            添加 cron 持久化
  persist reg <name> <path>      添加注册表 Run 键持久化
  persist schtask <name> <path>  添加计划任务持久化
  persist service <name> <path>  安装为 Windows 服务
  scan <subnet> [ports]          从植入体进行端口扫描（例如 scan 192.168.50 22,445,3306）

  注意：请先在“配置”面板或服务器控制台中创建配置：
    profiles new --mtls 10.10.10.1:8443 --os windows --arch amd64 --beacon --name win-mtls
    profiles new --http 10.10.10.1:8080 --os linux --arch amd64 --beacon --name lin-http
`.trim();

  addTranslations({
    'Connect via operator config': '通过操作员配置连接',
    'Saved operator config': '已保存的操作员配置',
    'Remove selected config': '移除所选配置',
    '[+] Add operator .cfg': '[+] 添加操作员 .cfg 配置',
    'Connect': '连接',
    'Connecting...': '正在连接…',
    'Disconnect': '断开连接',
    'Sessions': '会话',
    'Beacons': '信标',
    'Listeners': '监听器',
    'Generate': '生成',
    'Builds': '构建',
    'Profiles': '配置',
    'Event Log': '事件日志',
    'Loot': '战利品',
    'Creds': '凭据',
    'Hosts': '主机',
    'Operators': '操作员',
    'Scripts': '脚本',
    'Report': '报告',
    'C2 Profiles': 'C2 配置',
    'Table': '表格',
    'Graph': '拓扑图',
    '0 sessions | 0 beacons': '0 个会话 | 0 个信标',
    'Refresh': '刷新',
    'Type': '类型',
    'Name / ID': '名称 / ID',
    'Host': '主机',
    'User': '用户',
    'Remote IP': '远端 IP',
    'Transport': '传输',
    'Last Checkin': '最近回连',
    'Status': '状态',
    'User session': '普通用户会话',
    'Privileged session': '高权限会话',
    'Beacon': '信标',
    'Jump / Lateral move': '跳转 / 横向移动',
    'Dead agent': '失活代理',
    'Active selection': '当前选中',
    'Jump-linked node': '跳转关联节点',
    'drag · scroll zoom · drag bg to pan': '拖动节点 · 滚轮缩放 · 拖动背景平移',
    'Reset Layout': '重置布局',
    'No agent selected - double-click an agent above to interact': '未选择代理 — 双击上方代理开始交互',
    'Operator notes for this agent': '此代理的操作员备注',
    '📝 Notes': '📝 备注',
    'Double-click a session or beacon in the table/graph to open an interaction console.': '双击表格或拓扑图中的会话或信标，打开交互控制台。',
    'Available views: Sessions, Beacons, Listeners, Generate, Event Log, Loot, Operators': '可用视图：会话、信标、监听器、生成、事件日志、战利品、操作员',
    'Made by Raj Kumar Mullapudi': '作者：Raj Kumar Mullapudi',
    'Connection to teamserver lost': '与 teamserver 的连接已断开',
    'Reconnecting...': '正在重新连接…',
    'Next attempt in': '下次重连倒计时',
    'Retry now': '立即重试',
    'Give up': '放弃重连',
    'Panel': '面板',
    'Search agents & panels…  (↑↓ to move, Enter to open, Esc to close)': '搜索代理和面板…（↑↓ 移动，Enter 打开，Esc 关闭）',
    'Interact': '交互',
    'File Browser': '文件浏览器',
    'Process Browser': '进程浏览器',
    'Check Integrity': '检查完整性',
    'Rename': '重命名',
    'Kill': '终止',
    'OK': '确定',
    'Cancel': '取消',
    '(config)': '（配置）',
    'Double-click an agent to interact.': '双击代理开始交互。',
    'No events yet.': '暂无事件。',
    'Privileged (right-click → Check Integrity for the real level)': '高权限（右键 → 检查完整性以获取实际级别）',
    'SESSION': '会话',
    'BEACON': '信标',
    'DEAD': '已失活',
    'ALIVE': '存活',
    'Graph layout reset': '拓扑布局已重置',
    'Integrity check needs an interactive session (for a beacon, run getprivs in its console)': '完整性检查需要交互会话（信标请在其控制台运行 getprivs）',
    'Integrity levels are a Windows concept': '完整性级别是 Windows 特有的概念',
    'getprivs failed (needs a live Windows session)': 'getprivs 失败（需要在线的 Windows 会话）',
    'New name:': '新名称：',
    'Session renamed': '会话已重命名',
    'Kill agent': '终止代理',
    'SCRIPTS': '脚本',
    'Hide Scripts': '隐藏脚本',
    'Show Scripts': '显示脚本',
    'Preview / Dry-Run': '预览 / 试运行',
    'Execute Recipe': '执行配方',
    'type a command...': '输入命令…',
    'All': '全部',
    'low Noise': '低噪声',
    'medium Noise': '中噪声',
    'high Noise': '高噪声',
    'No extra parameters needed. Click Preview or Execute to run recipe on': '无需额外参数。点击“预览”或“执行”即可在以下主机运行配方：',
    '[+] Done': '[+] 完成',
    [HELP_EN]: HELP_ZH,
  });

  addPatterns([
    { pattern: /^or paste path: (?<path>.*)$/, translation: '或粘贴路径：{path}' },
    { pattern: /^\(config\) — (?<target>.*)$/, translation: '（配置）— {target}' },
    { pattern: /^New session: (?<name>.*)$/, translation: '新会话：{name}' },
    { pattern: /^Beacon registered: (?<name>.*)$/, translation: '信标已注册：{name}' },
    { pattern: /^(?<sessions>\d+) sessions? \| (?<beacons>\d+) beacons?$/, translation: '{sessions} 个会话 | {beacons} 个信标' },
    { pattern: /^Checking integrity of (?<name>.*)\.\.\.$/, translation: '正在检查 {name} 的完整性…' },
    { pattern: /^(?<name>.*): (?<label>SYSTEM|HIGH|MEDIUM|LOW) integrity$/, translation: '{name}：完整性级别 {label}' },
    { pattern: /^Rename failed: (?<error>[\s\S]*)$/, translation: '重命名失败：{error}' },
    { pattern: /^Kill session on (?<name>.*)\?$/, translation: '终止 {name} 上的会话？' },
    { pattern: /^Kill beacon on (?<name>.*)\?$/, translation: '终止 {name} 上的信标？' },
    { pattern: /^Killed session(?: (?<name>.*))?$/, translation: match => match.groups.name ? `已终止会话 ${match.groups.name}` : '已终止会话' },
    { pattern: /^Killed beacon(?: (?<name>.*))?$/, translation: match => match.groups.name ? `已终止信标 ${match.groups.name}` : '已终止信标' },
    { pattern: /^Kill failed: (?<error>[\s\S]*)$/, translation: '终止失败：{error}' },
    { pattern: /^Pivot: (?<name>.*) \((?<platform>[^)]*)\)$/, translation: 'Pivot 目标：{name}（{platform}）' },
    { pattern: /^\[beacon\] (?<id>.*?) - (?<host>.*?) \((?<platform>.*?)\) - (?<user>.*?)\n\[info\] Interval: (?<interval>.*?) \| Jitter: (?<jitter>.*?)\n\[info\] Commands are queued and execute on next check-in\.\n\[info\] Type 'help' for available commands\.$/, translation: '[beacon] {id} - {host}（{platform}）- {user}\n[info] 间隔：{interval} | 抖动：{jitter}\n[info] 命令将排队，并在下次回连时执行。\n[info] 输入 help 查看可用命令。' },
    { pattern: /^\[session\] (?<id>.*?) - (?<host>.*?) \((?<platform>.*?)\) - (?<user>.*?)\n\[info\] Interactive session\. Commands execute immediately\.\n\[info\] Type 'help' for available commands\.$/, translation: '[session] {id} - {host}（{platform}）- {user}\n[info] 交互会话，命令立即执行。\n[info] 输入 help 查看可用命令。' },
    { pattern: /^\[\*\] Generating preview for recipe: (?<name>.*)\.\.\.$/, translation: '[*] 正在生成配方预览：{name}…' },
    { pattern: /^\[error\] Unknown script: (?<method>.*)$/, translation: '[error] 未知脚本：{method}' },
  ]);

  function translate(text) {
    if (language !== 'zh-CN' || typeof text !== 'string' || !text) return text;
    const whitespace = text.match(/^(\s*)([\s\S]*?)(\s*)$/);
    const leading = whitespace[1], core = whitespace[2], trailing = whitespace[3];
    if (!core) return text;
    if (Object.prototype.hasOwnProperty.call(translations, core)) {
      return leading + translations[core] + trailing;
    }
    for (const rule of patterns) {
      rule.pattern.lastIndex = 0;
      const match = rule.pattern.exec(core);
      if (!match) continue;
      let replacement;
      if (typeof rule.translation === 'function') {
        replacement = rule.translation(match);
      } else {
        replacement = rule.translation.replace(/\{([A-Za-z0-9_]+)\}/g, (token, name) => {
          if (match.groups && Object.prototype.hasOwnProperty.call(match.groups, name)) {
            return match.groups[name] == null ? '' : match.groups[name];
          }
          return match[name] == null ? token : match[name];
        });
      }
      return leading + core.slice(0, match.index) + replacement + core.slice(match.index + match[0].length) + trailing;
    }
    return text;
  }

  function addTranslations(entries) {
    if (!entries || typeof entries !== 'object') return;
    Object.keys(entries).forEach(key => {
      if (typeof entries[key] === 'string') translations[key] = entries[key];
    });
  }

  function addPatterns(entries) {
    if (!Array.isArray(entries)) return;
    entries.forEach(entry => {
      if (entry && entry.pattern instanceof RegExp &&
          (typeof entry.translation === 'string' || typeof entry.translation === 'function')) {
        patterns.push(entry);
      }
    });
  }

  function isExcluded(element) {
    return !!(element && element.nodeType === 1 &&
      ((element.closest && element.closest(excludedSelector)) ||
        (element.matches && element.matches(excludedSelector))));
  }

  function renderText(node) {
    if (!node || node.nodeType !== 3 || isExcluded(node.parentNode)) return;
    const current = node.nodeValue;
    const cached = textCache.get(node);
    const source = cached && current === cached.emitted ? cached.source : current;
    const emitted = language === 'zh-CN' ? translate(source) : source;
    if (current !== emitted) node.nodeValue = emitted;
    textCache.set(node, { source, emitted });
  }

  function renderAttributes(element) {
    if (!element || element.nodeType !== 1 || isExcluded(element)) return;
    let cache = attributeCache.get(element);
    if (!cache) { cache = {}; attributeCache.set(element, cache); }
    observedAttributes.forEach(name => {
      if (!element.hasAttribute(name)) return;
      const current = element.getAttribute(name);
      const cached = cache[name];
      const source = cached && current === cached.emitted ? cached.source : current;
      const emitted = language === 'zh-CN' ? translate(source) : source;
      if (current !== emitted) element.setAttribute(name, emitted);
      cache[name] = { source, emitted };
    });
  }

  function scan(root) {
    if (!root) return;
    if (root.nodeType === 3) { renderText(root); return; }
    if (root.nodeType !== 1 && root.nodeType !== 9 && root.nodeType !== 11) return;
    if (root.nodeType === 1) {
      if (isExcluded(root)) return;
      renderAttributes(root);
    }
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
      acceptNode(node) {
        if (node.nodeType === 3) return isExcluded(node.parentNode) ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT;
        return isExcluded(node) ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT;
      },
    });
    let node;
    while ((node = walker.nextNode())) {
      if (node.nodeType === 3) renderText(node);
      else renderAttributes(node);
    }
  }

  function setLanguage(next) {
    if (next !== 'en' && next !== 'zh-CN') return;
    language = next;
    try { localStorage.setItem(STORAGE_KEY, next); } catch (e) {}
    if (document.documentElement) document.documentElement.lang = next;
    const selector = document.getElementById('language-selector');
    if (selector) selector.value = next;
    scan(document);
  }

  function init() {
    if (initialized) return;
    initialized = true;
    if (document.documentElement) document.documentElement.lang = language;
    const selector = document.getElementById('language-selector');
    if (selector) {
      selector.value = language;
      selector.addEventListener('change', event => setLanguage(event.target.value));
    }
    scan(document);
    observer = new MutationObserver(records => {
      records.forEach(record => {
        if (record.type === 'characterData') renderText(record.target);
        else if (record.type === 'attributes') renderAttributes(record.target);
        else record.addedNodes.forEach(scan);
      });
    });
    observer.observe(document, {
      subtree: true,
      childList: true,
      characterData: true,
      attributes: true,
      attributeFilter: observedAttributes,
    });
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init, { once: true });
  else init();

  return { getLanguage: () => language, setLanguage, translate, addTranslations, addPatterns };
})();
