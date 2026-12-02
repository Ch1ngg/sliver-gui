window.SliverI18n = (() => {
  'use strict';

  const STORAGE_KEY = 'sliver-gui:language';
  const translations = Object.create(null);
  const patterns = [];
  const applicationErrorRules = [];
  const textCache = new WeakMap();
  const attributeCache = new WeakMap();
  const observedAttributes = ['placeholder', 'title', 'aria-label'];
  const excludedTextSelector = 'script,style,code,.console-prompt,.console-out .out,.console-out .cmd,[data-no-i18n],#notes-area,#operator-tag,#config-path,#saved-config-select option,.event-detail,.event-type,#agents-body td:nth-child(n+2):nth-child(-n+9),.gnode text:nth-of-type(-n+2)';
  const excludedAttributeSelector = 'script,style,code,[data-no-i18n],#saved-config-select option,.csb-form-grid select option';
  let language = 'en';
  let observer = null;
  let initialized = false;
  let backendSyncQueue = Promise.resolve();
  let backendSyncVersion = 0;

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
  execute children           List tracked background execute children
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
  loot [add <file>|fetch <id>|rename <id> <name>|rm <id>]  Manage the shared loot store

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
  services [detail|start|stop|remove <name>]   Windows services (list / inspect / manage)

Beacon only:
  tasks                      Show the beacon task queue
  tasks fetch <id>           Show the complete task result and output
  tasks cancel <id>          Cancel a queued task before it is sent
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
  execute children           列出后台 execute 跟踪的子进程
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
  loot [add <file>|fetch <id>|rename <id> <name>|rm <id>]  管理共享战利品库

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
  services [detail|start|stop|remove <name>]   Windows 服务（列出 / 查看 / 管理）

仅限信标：
  tasks                      显示信标任务队列
  tasks fetch <id>           显示完整任务结果和输出
  tasks cancel <id>          取消尚未发送的排队任务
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

  const SERVER_HELP_EN = `Server console — runs teamserver commands (NOT on a target).
  help                     this help
  version                  teamserver version
  sessions                 list sessions
  beacons                  list beacons
  jobs | listeners         list active listeners
  jobs kill <id>           kill a listener/job
  operators | players      list operators
  loot [rm <id> | rename <id> <name> | fetch <id>]   list / remove / rename / view loot
  hosts [rm <id> | iocs <host-id> | ioc-rm <ioc-id>]   list / inspect / remove hosts and host IOCs
  creds [add <u> <p> | rm <id>]   list / add / remove credentials
  builds                   list implant builds
  regenerate <name>        re-download a previous build
  profiles                 list implant profiles
  websites [rm <name>]     list / remove hosted websites
  canaries                 list DNS canaries (tripwires)
  stager <host> <port> <profile>   start a TCP stager listener
  use <id-prefix>          interact with a session/beacon
  c2profiles               list HTTP C2 profiles
  c2profile <name>         view a full HTTP C2 profile (JSON)
  c2profile edit <name>    open the HTTP C2 profile editor
  c2profile new            create a new HTTP C2 profile
  certificates | ca        list issued / CA certificates
  compiler                 teamserver build capabilities
  builders                 external build servers
  traffic-encoders         list WASM traffic encoders
  shellcode-encoders       list shellcode encoders
  armory                   list available armory packages
  armory install <name>    install an armory package
  armory remove <name>     remove an armory package
  shellcode-rdi <dll> <func> [args]   convert a DLL to shellcode (sRDI)
  shellcode-encode <bin> [arch] [iter]   encode shellcode (shikata-ga-nai)
  monitor [start|stop|list|add <type> <key>|del <id>]  threat-monitoring
  website add|update <site> <web-path> <local-file> | rm <site> <web-path>
  pivots | pivot-graph     show the pivot (peer) topology
  wg-client-config         generate a WireGuard client config
  wg-unique-ip             allocate a unique WireGuard peer IP
  creds [add|rm|update <id> <plain>|sniff <hash>|get <id>]   credential store
  restart-jobs <id...>     restart listener jobs
  rename <id> <name>       rename a session
  kill-session <id>        kill a session
  kill-beacon <id>         remove a beacon
  mtls [port]              start an mTLS listener (default 8443)
  http [port]              start an HTTP listener (default 80)
  https [port]             start an HTTPS listener (default 443)
  dns <domain...>          start a DNS listener
  wg [port] [nport] [key]  start a WireGuard listener
  clear                    clear this console`;

  const SERVER_HELP_ZH = `服务器控制台 — 在 teamserver 上运行命令（不在目标上运行）。
  help                     显示此帮助
  version                  teamserver 版本
  sessions                 列出会话
  beacons                  列出信标
  jobs | listeners         列出活动监听器
  jobs kill <id>           终止监听器/作业
  operators | players      列出操作员
  loot [rm <id> | rename <id> <name> | fetch <id>]   列出 / 删除 / 重命名 / 查看战利品
  hosts [rm <id> | iocs <host-id> | ioc-rm <ioc-id>]   列出 / 查看 / 删除主机和主机 IOC
  creds [add <u> <p> | rm <id>]   列出 / 添加 / 删除凭据
  builds                   列出植入体构建
  regenerate <name>        重新下载以前的构建
  profiles                 列出植入体配置
  websites [rm <name>]     列出 / 删除托管网站
  canaries                 列出 DNS 预警域名（诱饵标记）
  stager <host> <port> <profile>   启动 TCP stager 监听器
  use <id-prefix>          与会话/信标交互
  c2profiles               列出 HTTP C2 配置
  c2profile <name>         查看完整 HTTP C2 配置（JSON）
  c2profile edit <name>    打开 HTTP C2 配置编辑器
  c2profile new            创建新的 HTTP C2 配置
  certificates | ca        列出已签发证书 / CA 证书
  compiler                 teamserver 构建能力
  builders                 外部构建服务器
  traffic-encoders         列出 WASM 流量编码器
  shellcode-encoders       列出 shellcode 编码器
  armory                   列出可用的 armory 软件包
  armory install <name>    安装 armory 软件包
  armory remove <name>     移除 armory 软件包
  shellcode-rdi <dll> <func> [args]   将 DLL 转换为 shellcode（sRDI）
  shellcode-encode <bin> [arch] [iter]   编码 shellcode（shikata-ga-nai）
  monitor [start|stop|list|add <type> <key>|del <id>]  威胁监控
  website add|update <site> <web-path> <local-file> | rm <site> <web-path>
  pivots | pivot-graph     显示 Pivot（对等）拓扑
  wg-client-config         生成 WireGuard 客户端配置
  wg-unique-ip             分配唯一的 WireGuard 对等 IP
  creds [add|rm|update <id> <plain>|sniff <hash>|get <id>]   凭据库
  restart-jobs <id...>     重启监听器作业
  rename <id> <name>       重命名会话
  kill-session <id>        终止会话
  kill-beacon <id>         移除信标
  mtls [port]              启动 mTLS 监听器（默认 8443）
  http [port]              启动 HTTP 监听器（默认 80）
  https [port]             启动 HTTPS 监听器（默认 443）
  dns <domain...>          启动 DNS 监听器
  wg [port] [nport] [key]  启动 WireGuard 监听器
  clear                    清空此控制台`;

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
    'Websites': '网站',
    'C2 operations': 'C2 操作',
    'Hosted websites': '托管网站',
    'Create sites and manage the files served by the teamserver.': '创建网站并管理 teamserver 提供的文件。',
    '+ Create Website': '+ 创建网站',
    'Create Website': '创建网站',
    'sites on this server': '个此服务器上的网站',
    'Loading websites…': '正在加载网站…',
    'Reading the teamserver inventory.': '正在读取 teamserver 清单。',
    'Unable to load websites': '无法加载网站',
    'No hosted websites': '没有托管网站',
    'Create a website with an initial /index.html page.': '创建带有初始 /index.html 页面的网站。',
    'files': '个文件',
    'Website content': '网站内容',
    'Select a website to view its content.': '选择网站以查看其内容。',
    'Loading content metadata…': '正在加载内容元数据…',
    'Unable to load website': '无法加载网站',
    '+ Add content': '+ 添加内容',
    'Add content': '添加内容',
    'Delete website': '删除网站',
    'No content': '没有内容',
    'Add a local file at a web path to publish it.': '在 Web 路径添加本地文件以发布。',
    'Content exceeds the 2 MiB preview limit.': '内容超过 2 MiB 预览限制。',
    'Preview limited to 2 MiB': '预览限制为 2 MiB',
    'Creating…': '正在创建…',
    'Adding…': '正在添加…',
    'Adding content…': '正在添加内容…',
    'Choosing a replacement file…': '正在选择替换文件…',
    'Replacing content…': '正在替换内容…',
    'Reviewing content deletion…': '正在复核内容删除操作…',
    'Deleting content…': '正在删除内容…',
    'Reviewing website deletion…': '正在复核网站删除操作…',
    'Deleting website…': '正在删除网站…',
    'Website created': '网站已创建',
    'Content added': '内容已添加',
    'Content replaced': '内容已替换',
    'Content deleted': '内容已删除',
    'Website deleted': '网站已删除',
    'The initial page is published at /index.html.': '初始页面将发布到 /index.html。',
    'Website name': '网站名称',
    'Initial /index.html': '初始 /index.html',
    'Website name is required.': '网站名称不能为空。',
    'website name is required': '网站名称不能为空',
    'Initial website content is required.': '初始网站内容不能为空。',
    'initial website content is required': '初始网站内容不能为空',
    'website content path is required': '网站内容路径不能为空',
    'website content exceeds the 2 MiB preview limit': '网站内容超过 2 MiB 预览限制',
    'Close create website dialog': '关闭创建网站对话框',
    'Close add content dialog': '关闭添加内容对话框',
    'Web path': 'Web 路径',
    'Local file': '本地文件',
    'No file selected': '未选择文件',
    'Choose file…': '选择文件…',
    'Select file to add to website': '选择要添加到网站的文件',
    'Web path is required.': 'Web 路径不能为空。',
    'Enter a valid web path beginning with /.': '请输入以 / 开头的有效 Web 路径。',
    'Choose a local file.': '请选择本地文件。',
    'Delete website content?': '删除网站内容？',
    'Delete content': '删除内容',
    'Delete hosted website?': '删除托管网站？',
    'Replace': '替换',
    'Read': '读取',
    'Generate': '生成',
    'Build pipeline': '构建流程',
    'Generate implant': '生成植入体',
    'Configure a reproducible artifact, compile it on the connected server, and save it locally.': '配置可复现的构建产物，在已连接的服务器上编译，并保存到本地。',
    'compiler targets': '个编译目标',
    'Loading compiler targets…': '正在加载编译目标…',
    'Compiler inventory unavailable; using safe standard defaults.': '编译器清单不可用；正在使用安全的标准默认值。',
    'No supported compiler targets': '没有受支持的编译目标',
    'Artifact': '构建产物',
    'Choose the build identity, target, and output container.': '选择构建标识、目标和输出格式。',
    'Build name': '构建名称',
    'Random if left blank': '留空则随机生成',
    'Letters, numbers, dots, dashes, and underscores.': '可使用字母、数字、点、连字符和下划线。',
    'Implant type': '植入体类型',
    'Interactive session': '交互式会话',
    'Asynchronous beacon': '异步信标',
    'Operating system': '操作系统',
    'Architecture': '架构',
    'Output format': '输出格式',
    'Shared library': '共享库',
    'Go archive': 'Go 归档',
    'Template': '模板',
    'Command and control': '命令与控制',
    'Endpoints are attempted in the listed order unless a strategy is selected.': '除非选择连接策略，否则将按列出顺序尝试端点。',
    'C2 endpoints': 'C2 端点',
    'Add listener': '添加监听器',
    'Add listener…': '添加监听器…',
    'No active listeners': '没有活动监听器',
    'No active listeners available': '没有可用的活动监听器',
    'One URL per line or comma-separated. Endpoints without a scheme default to mTLS.': '每行一个 URL，或使用逗号分隔。没有协议的端点默认使用 mTLS。',
    'Connection strategy': '连接策略',
    'Sequential': '顺序连接',
    'Random start': '随机起点',
    'Random': '随机',
    'Random domain': '随机域',
    'Sequential is the deterministic default.': '顺序连接是确定性的默认策略。',
    'Reconnect delay (seconds)': '重连延迟（秒）',
    'Poll timeout (seconds)': '轮询超时（秒）',
    'Beacon interval (seconds)': '信标间隔（秒）',
    'Beacon jitter (seconds)': '信标抖动（秒）',
    'Build hardening': '构建加固',
    'Obfuscate symbols': '混淆符号',
    'Randomize identifiers in the generated source.': '随机化生成源代码中的标识符。',
    'Pure Go networking': '纯 Go 网络',
    'Prefer the portable Go resolver and networking stack.': '优先使用可移植的 Go 解析器和网络栈。',
    'Evasion': '防御规避',
    'Enable target-specific defensive evasion at compile time.': '在编译时启用针对目标的防御规避。',
    'Debug build': '调试构建',
    'Retain diagnostic information and verbose runtime logging.': '保留诊断信息和详细运行时日志。',
    'Run at load': '加载时运行',
    'Invoke shared-library entry behavior when the module loads.': '模块加载时调用共享库入口行为。',
    'Maximum connection errors': '最大连接错误数',
    'Exported symbols': '导出符号',
    'Comma-separated; shared libraries and archives only.': '使用逗号分隔；仅适用于共享库和归档。',
    'HTTP C2 profile': 'HTTP C2 配置',
    'Used by HTTP/HTTPS endpoints. Leave unset to let the server use its default profile.': '用于 HTTP/HTTPS 端点。留空时由服务端使用默认配置。',
    'Loading HTTP C2 profiles…': '正在加载 HTTP C2 配置…',
    'Server default (profile list unavailable)': '服务端默认（配置列表不可用）',
    'No profiles (server default)': '没有配置（使用服务端默认）',
    'HTTP C2 profile list unavailable; the server will use its default profile.': 'HTTP C2 配置列表不可用；服务端将使用默认配置。',
    'Canary domains': '预警域名（诱饵）',
    'Canary domains (tripwires)': '预警域名（诱饵）',
    'Domains embedded as detection tripwires; they do not receive C2 traffic.': '嵌入植入体作为检测标记的域名；不会用于 C2 通信。',
    'One domain per line or comma-separated.': '每行一个域名，或使用逗号分隔。',
    'WireGuard peer IP': 'WireGuard 对等 IP',
    'Assigned automatically': '自动分配',
    'WG key exchange port': 'WG 密钥交换端口',
    'WG TCP comms port': 'WG TCP 通信端口',
    'Execution limits': '执行限制',
    'Require domain membership': '要求域成员身份',
    'Run only when the endpoint is joined to a domain.': '仅在终端已加入域时运行。',
    'Not after': '不晚于',
    'Hostname': '主机名',
    'Limit username': '限定用户名',
    'Required file': '必需文件',
    'Locale': '区域设置',
    'Compress shellcode': '压缩 Shellcode',
    'Reduce the local payload size.': '减小本地载荷大小。',
    'Run in a new thread': '在新线程中运行',
    'Transfer control through a newly created thread.': '通过新创建的线程转移控制权。',
    'Unicode': 'Unicode',
    'Use the Unicode-compatible execution path.': '使用兼容 Unicode 的执行路径。',
    'Entropy': '熵',
    'None': '无',
    'Low': '低',
    'High': '高',
    'Exit behavior': '退出行为',
    'Thread': '线程',
    'Process': '进程',
    'Bypass': '绕过',
    'Abort on failure': '失败时中止',
    'Continue on failure': '失败时继续',
    'Headers': '头部',
    'Overwrite': '覆盖',
    'Copy': '复制',
    'Original entry point': '原始入口点',
    'Reusable profile name': '可复用配置名称',
    'Saving an existing name requires explicit replacement confirmation.': '保存为已有名称时需要明确确认替换。',
    '↶ Reset': '↶ 重置',
    'Save profile': '保存配置',
    'Generate and save': '生成并保存',
    'Generate actions': '生成操作',
    'Saving…': '正在保存…',
    'Building…': '正在构建…',
    '[OK] Build created:': '[OK] 构建已创建：',
    'Maximum connection errors must be between 0 and 4294967295': '最大连接错误数必须介于 0 和 4294967295 之间',
    'Seconds must be a whole number between 0 and 9223372036': '秒数必须是介于 0 和 9223372036 之间的整数',
    'Replace profile': '替换配置',
    'Could not save profile': '无法保存配置',
    'Generation failed': '生成失败',
    'At least one C2 endpoint is required': '至少需要一个 C2 端点',
    'Enter a non-negative whole number': '请输入非负整数',
    'Port must be between 1 and 65535': '端口必须介于 1 和 65535 之间',
    'Beacon interval must be at least 5 seconds': '信标间隔至少为 5 秒',
    'Beacon jitter must be a non-negative whole number': '信标抖动必须是非负整数',
    'Beacon jitter cannot exceed the beacon interval': '信标抖动不能超过信标间隔',
    'Service output is supported only for Windows targets': '服务输出仅支持 Windows 目标',
    'Shared libraries and Go archives require at least one export': '共享库和 Go 归档至少需要一个导出符号',
    'Shellcode output is not supported for this target': '此目标不支持 Shellcode 输出',
    'Original entry point must be a non-negative whole number': '原始入口点必须是非负整数',
    'Select a target and output format advertised by the connected server': '请选择已连接服务器通告的目标和输出格式',
    'Build name must be alphanumeric or use dots, dashes, and underscores only': '构建名称只能使用字母、数字、点、连字符和下划线',
    'Profile name must be alphanumeric or use dots, dashes, and underscores only': '配置名称只能使用字母、数字、点、连字符和下划线',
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
    'Extensions': '扩展',
    'Extensions & Armory': '扩展与 Armory',
    'Tooling': '工具',
    'Install local extensions, review installed commands, and manage armory extension packages.': '安装本地扩展、查看已安装命令，并管理 Armory 扩展包。',
    'Installed extensions': '已安装扩展',
    'Commands available through the extension runner.': '可通过扩展运行器执行的命令。',
    'Install .tar.gz': '安装 .tar.gz',
    'Install folder': '安装目录',
    'Loading installed extensions…': '正在加载已安装扩展…',
    'No extensions installed. Install a local extension or choose one from the Armory.': '尚未安装扩展。可安装本地扩展或从 Armory 选择。',
    'Armory': 'Armory',
    'Extension packages published by the sliverarmory project.': '由 sliverarmory 项目发布的扩展包。',
    'Search packages…': '搜索软件包…',
    'Loading armory packages…': '正在加载 Armory 软件包…',
    'No packages match this search': '没有匹配的软件包',
    'No armory packages available': '没有可用的 Armory 软件包',
    'Alias (CLI only)': '别名（仅 CLI）',
    'Install': '安装',
    'Remove Extension': '移除扩展',
    'Remove Armory Package': '移除 Armory 软件包',
    'Overwrite the installed extension?': '覆盖已安装的扩展？',
    'Overwrite': '覆盖',
    'Extension installed': '扩展已安装',
    'Extension removed': '扩展已移除',
    'Get the latest Armory package list': '获取最新 Armory 软件包列表',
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
    'Noise': '噪声',
    'Spawn (Current Host)': '生成（当前主机）',
    'Lateral Movement (Linux)': '横向移动（Linux）',
    'Lateral Movement (Windows)': '横向移动（Windows）',
    'Privilege Escalation': '权限提升',
    'Persistence (Linux)': '持久化（Linux）',
    'Persistence (Windows)': '持久化（Windows）',
    'Credentials': '凭据',
    'Enumeration': '枚举',
    'Spawn Local': '本地生成',
    'SSH Deploy': 'SSH 部署',
    'Spawn Linux': '生成 Linux 信标',
    'SSH Execute': 'SSH 执行',
    'SSH Check': 'SSH 检查',
    'Spawn Windows': '生成 Windows 信标',
    'WMI Exec': 'WMI 执行',
    'WinRM Exec': 'WinRM 执行',
    'SC Deploy': 'SC 部署',
    'SMB Upload+Exec': 'SMB 上传并执行',
    'Privesc Check (Linux)': '权限提升检查（Linux）',
    'Sudo Exploit': 'Sudo 漏洞利用',
    'Privesc Check (Windows)': '权限提升检查（Windows）',
    'Token Impersonate': '令牌模拟',
    'GetSystem': '获取 SYSTEM',
    'UAC Bypass': 'UAC 绕过',
    'Cron Persistence': 'Cron 持久化',
    'SSH Key Inject': 'SSH 公钥注入',
    'Systemd Service': 'Systemd 服务',
    'Registry Run Key': '注册表 Run 键',
    'Scheduled Task': '计划任务',
    'Service Install': '服务安装',
    'WMI Subscription': 'WMI 订阅',
    'Startup Folder': '启动文件夹',
    'Harvest Creds (Linux)': '凭据收集（Linux）',
    'Harvest Creds (Windows)': '凭据收集（Windows）',
    'Network Scan (Bash)': '网络扫描（Bash）',
    'AD Enumerate': 'AD 枚举',
    'Local Enum (Windows)': '本地枚举（Windows）',
    'Generate + run new beacon on THIS machine (like CS spawn x64 http)': '在本机生成并运行新信标（类似 CS 的 spawn x64 http）',
    'Deploy beacon on remote host via SSH from pivot': '通过 Pivot 使用 SSH 在远程主机部署信标',
    'AUTO-GENERATE + deploy beacon via SSH (like CS jump ssh)': '自动生成信标并通过 SSH 部署（类似 CS 的 jump ssh）',
    'Run a single command on target via SSH': '通过 SSH 在目标上运行单个命令',
    'Verify SSH connectivity to target': '验证到目标的 SSH 连接',
    'AUTO-GENERATE + deploy via PsExec (like CS jump psexec64)': '自动生成并通过 PsExec 部署（类似 CS 的 jump psexec64）',
    'Deploy existing beacon via service creation': '通过创建服务部署现有信标',
    'Execute command via WMI on remote host': '通过 WMI 在远程主机执行命令',
    'Execute command via WinRM/PSRemoting': '通过 WinRM/PSRemoting 执行命令',
    'Create and start remote service with beacon': '创建并启动承载信标的远程服务',
    'Upload beacon via SMB then execute': '通过 SMB 上传信标并执行',
    'Enumerate sudo, SUID, writable dirs': '枚举 sudo、SUID 和可写目录',
    'Exploit sudo misconfiguration (find/vim/awk)': '利用 sudo 错误配置（find/vim/awk）',
    'Check AlwaysInstallElevated, unquoted paths, weak services': '检查 AlwaysInstallElevated、未加引号的路径和弱服务权限',
    'List and impersonate available tokens': '列出并模拟可用令牌',
    'Escalate to SYSTEM via named pipe/service': '通过命名管道/服务提升至 SYSTEM',
    'Bypass UAC via fodhelper/eventvwr (auto-stages current binary if blank)': '通过 fodhelper/eventvwr 绕过 UAC（留空时自动投放当前二进制文件）',
    'Add cron job for beacon restart': '添加用于重启信标的 cron 任务',
    'Add SSH public key for backdoor access': '添加 SSH 公钥用于后门访问',
    'Create systemd service for persistence': '创建 systemd 服务实现持久化',
    'Add Run key for user-level persistence': '添加 Run 键实现用户级持久化',
    'Create scheduled task for SYSTEM persistence': '创建计划任务实现 SYSTEM 持久化',
    'Install beacon as a Windows service': '将信标安装为 Windows 服务',
    'WMI event subscription persistence (stealthy)': 'WMI 事件订阅持久化（隐蔽）',
    'Drop beacon in startup folder': '将信标放入启动文件夹',
    'Search for passwords, keys, tokens on Linux': '在 Linux 上搜索密码、密钥和令牌',
    'SAM dump, LSASS, cached creds, DPAPI': 'SAM 转储、LSASS、缓存凭据和 DPAPI',
    'Request TGS tickets for offline cracking': '请求 TGS 票据以离线破解',
    'Replicate AD hashes (requires DA)': '复制 AD 哈希（需要域管理员权限）',
    'Port scan internal subnet from Linux implant': '从 Linux 植入体扫描内部子网端口',
    'Enumerate domain users, groups, SPNs': '枚举域用户、组和 SPN',
    'Whoami /all, net sessions, local admins': 'Whoami /all、net sessions 和本地管理员',
    'Target OS': '目标操作系统',
    'Architecture': '架构',
    'Profile Name': '配置名称',
    'Target Host': '目标主机',
    'Target Port': '目标端口',
    'SSH Username': 'SSH 用户名',
    'SSH Password': 'SSH 密码',
    'Beacon Path (on Pivot)': '信标路径（Pivot 上）',
    'Listener C2 URL': '监听器 C2 URL',
    'Command': '命令',
    'Admin Username': '管理员用户名',
    'Admin Password': '管理员密码',
    'Beacon Path': '信标路径',
    'Exploit Binary Method': '漏洞利用二进制程序',
    'Target Username (blank to list tokens)': '目标用户名（留空则列出令牌）',
    'Saved Implant Profile Name': '已保存的植入体配置名称',
    'Implant Executable Path (on target)': '植入体可执行文件路径（目标上）',
    'Cron Entry Line': 'Cron 条目',
    'SSH Public Key': 'SSH 公钥',
    'Target System User': '目标系统用户',
    'Service Name': '服务名称',
    'Executable Path': '可执行文件路径',
    'Registry Value Name': '注册表值名称',
    'Target Binary Path': '目标二进制文件路径',
    'Task Name Path': '任务名称路径',
    'Service Executable Path': '服务可执行文件路径',
    'Payload Executable Path': '载荷可执行文件路径',
    'Subnet Prefix': '子网前缀',
    'Space-separated Ports': '以空格分隔的端口',
    'e.g. my-http-profile': '例如 my-http-profile',
    'e.g. my-profile': '例如 my-profile',
    'e.g. DOMAIN\\Administrator': '例如 DOMAIN\\Administrator',
    'password': '密码',
    'Command to run': '要运行的命令',
    'No extra parameters needed. Click Preview or Execute to run recipe on': '无需额外参数。点击“预览”或“执行”即可在以下主机运行配方：',
    '[+] Done': '[+] 完成',
    [HELP_EN]: HELP_ZH,
  });

  addTranslations({
    'Close': '关闭',
    'Confirmation': '确认',
    'Operations': '操作',
    'Jobs & listeners': '作业与监听器',
    'Start transport listeners, monitor server jobs, and respond to live gRPC events.': '启动传输监听器、监控服务器作业，并响应实时 gRPC 事件。',
    'New listener': '新建监听器',
    'Active server jobs': '活动服务器作业',
    'listener on this backend': '个此后端监听器',
    'listeners on this backend': '个此后端监听器',
    'Stop all': '全部停止',
    'Active Sliver jobs': '活动 Sliver 作业',
    'Protocol': '协议',
    'Host': '主机',
    'All interfaces': '所有接口',
    'Domains': '域名',
    'Port': '端口',
    'Profile': '配置',
    'Actions': '操作',
    'Stop': '停止',
    'Loading active jobs…': '正在加载活动作业…',
    'Reading the current server inventory.': '正在读取当前服务器清单。',
    'No active jobs': '没有活动作业',
    'Start a listener to accept new Sliver connections on this backend.': '启动监听器以接受此后端上的新 Sliver 连接。',
    'Start listener': '启动监听器',
    'Recent events': '最近事件',
    'Live updates from the gRPC event stream': '来自 gRPC 事件流的实时更新',
    'Waiting for activity': '等待活动',
    'Job, session, beacon, and listener events will appear here in real time.': '作业、会话、信标和监听器事件将在这里实时显示。',
    'Start a listener': '启动监听器',
    'Close listener dialog': '关闭监听器对话框',
    'Authenticated Sliver transport over mutual TLS.': '通过双向 TLS 提供经过身份验证的 Sliver 传输。',
    'WireGuard transport with dedicated key exchange and TCP channels.': '使用独立密钥交换和 TCP 通道的 WireGuard 传输。',
    'DNS tunneling for one or more authoritative domains.': '通过一个或多个权威域名进行 DNS 隧道传输。',
    'HTTP C2 listener with website and long-poll controls.': '具有网站和长轮询控制选项的 HTTP C2 监听器。',
    'TLS HTTP C2 with ACME, certificate, and JARM controls.': '具有 ACME、证书和 JARM 控制选项的 TLS HTTP C2。',
    'Generate a profile payload and serve it as a size-prefixed TCP stage.': '生成配置载荷，并作为带长度前缀的 TCP stage 提供。',
    'Mutual TLS': '双向 TLS',
    'TCP stage': 'TCP stage',
    'Bind host': '绑定主机',
    'Listener port': '监听端口',
    'WireGuard channels': 'WireGuard 通道',
    'Tunnel IP': '隧道 IP',
    'TCP comms port': 'TCP 通信端口',
    'Key exchange port': '密钥交换端口',
    'DNS transport': 'DNS 传输',
    'Authoritative domains': '权威域名',
    'Separate multiple authoritative domains with commas or spaces. Trailing dots are added by the backend.': '使用逗号或空格分隔多个权威域名，后端会添加末尾点。',
    'DNS canaries': 'DNS 预警域名',
    'Enable DNS canary behavior for this listener.': '启用 DNS 预警域名检测：植入体中的诱饵域名被解析时记录告警。',
    'Enforce OTP': '强制 OTP',
    'Require one-time-password authentication for new implants.': '要求新植入体使用一次性密码进行身份验证。',
    'HTTP transport': 'HTTP 传输',
    'Domain': '域名',
    'Required for ACME issuance.': 'ACME 签发证书时必填。',
    'Website profile': '网站配置',
    'No website': '不使用网站',
    'Loading websites from the server…': '正在从服务器加载网站…',
    'Unable to load websites. Retry or use no website.': '无法加载网站。请重试或选择不使用网站。',
    'No websites are stored on this server.': '此服务器上没有保存的网站。',
    'Choose a server website or use no website.': '选择服务器网站，或选择不使用网站。',
    'Retry website list': '重试网站列表',
    'Unable to list websites from the server.': '无法从服务器列出网站。',
    'Long-poll timeout (s)': '长轮询超时（秒）',
    'Maximum server wait before returning a poll response.': '服务器返回轮询响应前的最长等待时间。',
    'Long-poll jitter (s)': '长轮询抖动（秒）',
    'Randomized delay added to long-poll responses.': '添加到长轮询响应的随机延迟。',
    'ACME certificate': 'ACME 证书',
    'Request and manage a public TLS certificate with ACME.': '通过 ACME 请求并管理公共 TLS 证书。',
    'Randomize JARM': '随机化 JARM',
    "Randomize the listener's TLS JARM fingerprint.": '随机化监听器的 TLS JARM 指纹。',
    'Custom certificate pair': '自定义证书对',
    'Disabled while ACME is enabled': '启用 ACME 时不可用',
    'Optional PEM certificate and private key': '可选的 PEM 证书和私钥',
    'Choose pair': '选择证书对',
    'Replace pair': '更换证书对',
    'Choosing…': '正在选择…',
    'Stage payload': 'Stage 载荷',
    'Implant profile': '植入体配置',
    'Loading profiles…': '正在加载配置…',
    'No profiles available': '没有可用配置',
    'The server generates this profile as the stage payload.': '服务器生成此配置作为 stage 载荷。',
    'Unable to list implant profiles.': '无法列出植入体配置。',
    'Retry profile list': '重试配置列表',
    'Compression': '压缩',
    'Applied before encryption and size prefixing.': '在加密和添加长度前缀之前应用。',
    'None': '无',
    'Deflate level 9': 'Deflate 9 级',
    'Optional stage encryption': '可选的 stage 加密',
    'Use AES or RC4, never both.': '使用 AES 或 RC4，不能同时使用。',
    'AES key': 'AES 密钥',
    'AES IV': 'AES IV',
    '16 or 32 UTF-8 bytes': '16 或 32 个 UTF-8 字节',
    'Optional 16-byte IV': '可选的 16 字节 IV',
    'Empty uses sixteen zero bytes.': '留空则使用十六个零字节。',
    'RC4 key': 'RC4 密钥',
    '1 to 256 UTF-8 bytes': '1 至 256 个 UTF-8 字节',
    'The server generates the selected profile before binding the TCP listener.': '服务器在绑定 TCP 监听器之前生成所选配置。',
    'Cancel': '取消',
    'Starting…': '正在启动…',
    'Enter a valid bind host or address.': '请输入有效的绑定主机或地址。',
    'Use a whole number from 1 to 65535.': '请输入 1 至 65535 的整数。',
    'Enter an IPv4 tunnel address, such as 100.64.0.1.': '请输入 IPv4 隧道地址，例如 100.64.0.1。',
    'Key exchange and TCP comms need different ports.': '密钥交换和 TCP 通信必须使用不同端口。',
    'Add at least one authoritative domain.': '请至少添加一个权威域名。',
    'Use comma-separated DNS names, for example corp.example.com.': '请使用逗号分隔 DNS 名称，例如 corp.example.com。',
    'Enter a valid domain name or leave this empty.': '请输入有效域名，或留空。',
    'Use whole seconds from 0 to 9223372036.': '请输入 0 至 9223372036 的整数秒数。',
    'Choose a website currently stored on this server.': '请选择当前存储在此服务器上的网站。',
    'ACME requires a domain name.': 'ACME 需要域名。',
    'Choose ACME or a certificate pair, not both.': '请选择 ACME 或证书对，不能同时使用。',
    'Choose an implant profile for the stage payload.': '请为 stage 载荷选择植入体配置。',
    'Reload implant profiles before starting a TCP stage.': '请先重新加载植入体配置，再启动 TCP stage。',
    'Wait for the implant profile list to load.': '请等待植入体配置列表加载完成。',
    'Choose a profile currently stored on this server.': '请选择当前存储在此服务器上的配置。',
    'Choose a supported compression method.': '请选择受支持的压缩方式。',
    'AES and RC4 encryption cannot be enabled together.': '不能同时启用 AES 和 RC4 加密。',
    'AES key must be exactly 16 or 32 UTF-8 bytes.': 'AES 密钥必须恰好为 16 或 32 个 UTF-8 字节。',
    'An AES IV requires an AES key.': 'AES IV 需要同时提供 AES 密钥。',
    'AES IV must be exactly 16 UTF-8 bytes.': 'AES IV 必须恰好为 16 个 UTF-8 字节。',
    'RC4 key must be between 1 and 256 UTF-8 bytes.': 'RC4 密钥长度必须为 1 至 256 个 UTF-8 字节。',
    'Unable to load that certificate pair.': '无法加载该证书对。',
    'The previous certificate selection was cleared. Choose the pair again before retrying.': '先前的证书选择已清除。重试前请重新选择证书对。',
    'No active jobs to stop.': '没有可停止的活动作业。',
    'Stop all reviewed server jobs?': '停止所有已复核的服务器作业？',
    'Stop this reviewed server job?': '停止这个已复核的服务器作业？',
    'Unsupported listener protocol.': '不支持的监听器协议。',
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
    { pattern: /^\[\*\] Executing script recipe: (?<name>.*)\.\.\.$/, translation: '[*] 正在执行脚本配方：{name}…' },
    { pattern: /^\[error\] Unknown script: (?<method>.*)$/, translation: '[error] 未知脚本：{method}' },
    { pattern: /^Stop job #(?<id>\d+)$/, translation: '停止作业 #{id}' },
    { pattern: /^Stop (?<count>\d+) jobs?$/, translation: '停止 {count} 个作业' },
    { pattern: /^Job #(?<id>\d+) is no longer active\.$/, translation: '作业 #{id} 已不再活动。' },
    { pattern: /^Stop jobs (?<ids>[\d#, ]+)\? Existing implant sessions are not terminated, but they may lose their callback path\. Only these reviewed job IDs will be stopped\.$/, translation: '停止作业 {ids}？现有植入体会话不会被终止，但可能失去回连路径。只会停止这些已复核的作业 ID。' },
    { pattern: /^Stopped jobs: (?<ids>[\d#, ]+)$/, translation: '已停止作业：{ids}' },
    { pattern: /^(?<protocol>mTLS|WG|DNS|HTTP|HTTPS|TCP) listener started(?: as job #(?<id>\d+))?\.$/, translation: match => `${match.groups.protocol} 监听器已启动${match.groups.id ? `，作业 #${match.groups.id}` : ''}。` },
    { pattern: /^Unable to load active jobs: (?<error>[\s\S]*)$/, translation: '无法加载活动作业：{error}' },
    { pattern: /^Unable to start listener: (?<error>[\s\S]*)$/, translation: '无法启动监听器：{error}' },
    { pattern: /^Unable to stop jobs: (?<error>[\s\S]*)$/, translation: '无法停止作业：{error}' },
  ]);

  addTranslations({
    [SERVER_HELP_EN]: SERVER_HELP_ZH,

    // Agent / beacon console: usage, GUI status and fixed labels.
    '[!] interactive shell requires a session (beacons are async). For a beacon use: shell <command>': '[!] 交互 shell 需要会话（信标采用异步执行）。信标请使用：shell <command>',
    'usage: reconfig <interval_sec> <jitter_sec>': '用法：reconfig <interval_sec> <jitter_sec>',
    '[+] interactive session requested — it will appear as a session on next check-in': '[+] 已请求交互会话，将在下次回连时显示为会话',
    '[*] command queued — waiting for beacon check-in': '[*] 命令已排队，等待信标回连',
    'usage: cd <path>': '用法：cd <path>',
    'usage: download <remote> [local]   (no local path → save dialog)': '用法：download <remote> [local]（省略本地路径时打开保存对话框）',
    '[*] capturing...': '[*] 正在截图…',
    '[error] screenshot failed': '[error] 截图失败',
    'usage: getsystem <profile> [hosting_process]': '用法：getsystem <profile> [hosting_process]',
    '[error] the teamserver failed to generate the shellcode implant for getsystem (server-side codegen error, not the GUI). This is a known Sliver server issue with shellcode/inject generation. Workaround: use the service-persistence method (sc create + a generated exe) to get SYSTEM, which you\'ve already done successfully.': '[error] teamserver 无法为 getsystem 生成 shellcode 植入体（服务端代码生成错误，并非 GUI 问题）。这是 Sliver 服务器在 shellcode/inject 生成方面的已知问题。解决方法：使用服务持久化方式（sc create + 生成的 exe）获取 SYSTEM；你此前已成功使用此方法。',
    '[*] getsystem accepted by the teamserver. It builds a NEW shellcode implant and injects it — watch the sessions list for a SYSTEM node in ~1-2 min.\n    If nothing appears, the server-side shellcode build or the injection was blocked (Defender/EDR). Reliable alternative: create a service that runs a generated implant (sc create ... + start) — that returns a SYSTEM session directly.': '[*] teamserver 已接受 getsystem 请求。服务器会构建新的 shellcode 植入体并注入，请在约 1–2 分钟后查看会话列表中的 SYSTEM 节点。\n    如果未出现，可能是服务端 shellcode 构建或注入被 Defender/EDR 阻止。可靠的替代方法是创建运行已生成植入体的服务（sc create ... + start），这会直接返回 SYSTEM 会话。',
    'usage: make-token <domain> <username> <password>': '用法：make-token <domain> <username> <password>',
    '[+] token created': '[+] 令牌已创建',
    'usage: impersonate <user>': '用法：impersonate <user>',
    '[+] reverted to self': '[+] 已恢复为自身令牌',
    '[*] no path given — opening file dialog...': '[*] 未提供路径，正在打开文件对话框…',
    '[+] executed, but NO output was captured.\n    execute-assembly runs .NET/CLR assemblies ONLY. If this is a native binary\n    (e.g. mimikatz.exe), use: upload it then `execute`, or `sideload` the mimikatz DLL.': '[+] 已执行，但未捕获到输出。\n    execute-assembly 只能运行 .NET/CLR 程序集。如果这是原生二进制文件\n    （例如 mimikatz.exe），请先上传再使用 `execute`，或对 mimikatz DLL 使用 `sideload`。',
    '[+] SOCKS5 stopped': '[+] SOCKS5 已停止',
    '[*] no SOCKS5 proxy running': '[*] 没有正在运行的 SOCKS5 代理',
    '[*] no port forwards': '[*] 没有端口转发',
    '[*] no pivot listeners': '[*] 没有 Pivot 监听器',
    'usage: services detail <name>': '用法：services detail <name>',
    'usage: services start <name>': '用法：services start <name>',
    'usage: services stop <name>': '用法：services stop <name>',
    'usage: services remove <name>': '用法：services remove <name>',
    'Use: services detail|start|stop|remove <name>': '使用：services detail|start|stop|remove <name>',
    'Remove Service': '移除服务',
    'Remove': '移除',
    'Path — SHA-256': '路径 — SHA-256',
    'No IOCs tracked on host': '该主机暂无 IOC',
    'no IOCs tracked on host': '该主机暂无 IOC',
    'Remove IOC': '移除 IOC',
    'IOC removed': 'IOC 已移除',
    'Delete Host': '删除主机',
    'Host deleted': '主机已删除',
    'usage: hosts iocs <host-id>': '用法：hosts iocs <host-id>',
    '[*] querying tracked background execute children...': '[*] 正在查询后台 execute 跟踪的子进程…',
    '[*] no tracked background execute children': '[*] 没有后台 execute 跟踪的子进程',
    '[!] services requires an interactive session (not a beacon)': '[!] services 需要交互式会话（不支持 beacon）',
    'usage: grep [-r] <pattern> <path>': '用法：grep [-r] <pattern> <path>',
    '[*] no mounts': '[*] 没有挂载点',
    'usage: memfiles rm <fd>': '用法：memfiles rm <fd>',
    'usage: ssh <user>@<host>[:port] <command...>  (prompts nothing; add password with -p <pass>)': '用法：ssh <user>@<host>[:port] <command...>（不会提示输入；使用 -p <pass> 提供密码）',
    'usage: ssh <user>@<host>[:port] <command...>': '用法：ssh <user>@<host>[:port] <command...>',
    'usage: wasm register <local.wasm> [name]': '用法：wasm register <local.wasm> [name]',
    '[+] registered WASM extension': '[+] WASM 扩展已注册',
    'usage: wasm exec <name> [args...]': '用法：wasm exec <name> [args...]',
    '[*] no WASM extensions registered': '[*] 尚未注册 WASM 扩展',
    'usage: execute-windows [-t] [-H] [--ppid <pid>] <path> [args...]': '用法：execute-windows [-t] [-H] [--ppid <pid>] <path> [args...]',
    '[*] no WG forwarders': '[*] 没有 WG 转发器',
    '[*] no WG socks servers': '[*] 没有 WG SOCKS 服务器',
    '[!] close applies to sessions (use kill-beacon for beacons)': '[!] close 仅适用于会话（信标请使用 kill-beacon）',
    '[+] session close requested (graceful)': '[+] 已请求正常关闭会话',
    'usage: mkdir <path>': '用法：mkdir <path>',
    'usage: rm <path>': '用法：rm <path>',
    'usage: setenv <KEY> <VALUE>': '用法：setenv <KEY> <VALUE>',
    'usage: unsetenv <KEY>': '用法：unsetenv <KEY>',
    '[*] no match': '[*] 没有匹配项',
    'usage: reg query <HIVE> <path>  (HIVE: HKLM HKCU HKCR HKU HKCC)': '用法：reg query <HIVE> <path>（HIVE：HKLM HKCU HKCR HKU HKCC）',
    '(default)': '（默认值）',
    '[+] value written': '[+] 值已写入',
    'usage: reg read-hive <ROOT_HIVE> [requested_hive]': '用法：reg read-hive <ROOT_HIVE> [requested_hive]',
    'usage: reg query|read|write|read-hive <HIVE> <path> [key] [value]': '用法：reg query|read|write|read-hive <HIVE> <path> [key] [value]',
    'usage: execute [-o] <path> [args...]': '用法：execute [-o] <path> [args...]',
    'usage: cat <remote_path>': '用法：cat <remote_path>',
    '(empty file)': '（空文件）',
    'usage: mv <src> <dst>': '用法：mv <src> <dst>',
    'usage: cp <src> <dst>': '用法：cp <src> <dst>',
    '(no interfaces)': '（没有网络接口）',
    'usage: procdump <pid>': '用法：procdump <pid>',
    '[*] dumping process memory...': '[*] 正在转储进程内存…',
    'INSTALLED COMMANDS  (run with:  ext <command> [args...])': '已安装命令（运行方式：ext <command> [args...]）',
    '(none installed — use the Sliver CLI: armory install <name>)': '（尚未安装 — 请使用 Sliver CLI：armory install <name>）',
    '(none yet)': '（暂无）',
    'LOADED IN THIS IMPLANT:': '此植入体已加载：',
    'usage: ext <command> [args...]   (list them with: extensions)': '用法：ext <command> [args...]（使用 extensions 列出扩展）',
    '[+] executed (no output)': '[+] 已执行（无输出）',
    'usage: backdoor <remote_pe_path> <profile>': '用法：backdoor <remote_pe_path> <profile>',
    'usage: dllhijack <reference_dll> <target_location> <profile>': '用法：dllhijack <reference_dll> <target_location> <profile>',
    'usage: msf <payload> <lhost> <lport>   (e.g. windows/x64/meterpreter/reverse_tcp)': '用法：msf <payload> <lhost> <lport>（例如 windows/x64/meterpreter/reverse_tcp）',
    '[+] msf payload staged into the implant process': '[+] msf 载荷已植入当前植入体进程',
    'usage: msf-inject <payload> <lhost> <lport> <pid>': '用法：msf-inject <payload> <lhost> <lport> <pid>',
    'usage: wg-portfwd add <lport> <remoteHost:port> | rm <id>': '用法：wg-portfwd add <lport> <remoteHost:port> | rm <id>',
    'usage: loot add <remote_path>': '用法：loot add <remote_path>',
    '[*] loot store is empty (use: loot add <remote_path>)': '[*] 共享战利品库为空（使用：loot add <remote_path>）',
    'usage: runas -u [DOMAIN\\]<user> [-p <pass>] <program> [args]': '用法：runas -u [DOMAIN\\]<user> [-p <pass>] <program> [args]',
    '[+] done': '[+] 完成',
    'usage: migrate <pid> <profile>  (profile = a saved implant profile)': '用法：migrate <pid> <profile>（profile 为已保存的植入体配置）',
    'usage: chmod <path> <mode>  (e.g. 0755)': '用法：chmod <path> <mode>（例如 0755）',
    'usage: chown <path> <uid> <gid>': '用法：chown <path> <uid> <gid>',
    'usage: chtimes <path> <YYYY-MM-DD HH:MM:SS>': '用法：chtimes <path> <YYYY-MM-DD HH:MM:SS>',
    'invalid date — use e.g. 2021-01-01 09:00:00': '日期无效 — 请使用类似 2021-01-01 09:00:00 的格式',
    '[*] no reverse port forwards': '[*] 没有反向端口转发',
    '[*] Running privilege escalation checks...': '[*] 正在检查权限提升途径…',
    '[*] Harvesting credentials...': '[*] 正在收集凭据…',
    '[*] Enumerating Active Directory...': '[*] 正在枚举 Active Directory…',
    '[*] Running local enumeration...': '[*] 正在执行本地枚举…',
    '[*] Kerberoasting...': '[*] 正在执行 Kerberoasting…',
    'usage: persist cron|reg|schtask|service|ssh-key|systemd|wmi|startup [args]': '用法：persist cron|reg|schtask|service|ssh-key|systemd|wmi|startup [args]',
    '(no output)': '（无输出）',
    '[*] no tasks in queue': '[*] 任务队列为空',
    'usage: tasks | tasks fetch <id> | tasks cancel <id>': '用法：tasks | tasks fetch <id> | tasks cancel <id>',
    'Use: tasks fetch <id> | tasks cancel <id>  (cancel only applies to pending tasks)': '使用：tasks fetch <id> | tasks cancel <id>（仅可取消 pending 状态的任务）',
    '(no output yet)': '（暂无输出）',

    // Interactive shell and Script Manager.
    'type a command and press Enter…': '输入命令并按 Enter…',
    '[*] shell closed': '[*] shell 已关闭',
    '-- Select Pivot Session --': '-- 选择 Pivot 会话 --',
    'PIVOT SESSION': 'PIVOT 会话',
    'Execute Script': '执行脚本',
    'CONSOLE OUTPUT / PREVIEW': '控制台输出 / 预览',
    'Clear': '清空',
    'Select a script and click Preview or Execute...': '请选择脚本，然后点击“预览”或“执行”…',
    'Select a script recipe on the left to configure parameters and run...': '在左侧选择脚本配方，配置参数后运行…',
    'Script Manager': '脚本管理器',
    'No extra parameters required. Click Preview or Execute to run on the selected pivot session.': '无需额外参数。点击“预览”或“执行”，在所选 Pivot 会话上运行。',
    '[!] Select a pivot session first': '[!] 请先选择 Pivot 会话',
    'Loading Script Manager...': '正在加载脚本管理器…',
    'Done': '完成',

    // Notes and server console.
    'Open an agent first (double-click a session/beacon)': '请先打开代理（双击会话/信标）',
    'Notes are per-agent, saved locally per teamserver, and restored on reconnect. Auto-saved as you type.': '备注按代理分别保存于对应 teamserver 的本地存储中，重新连接后自动恢复；输入时自动保存。',
    'Credentials found, next steps, IOCs, todo...': '已发现的凭据、后续步骤、IOC、待办事项…',
    'Server': '服务器',
    "Sliver server console — type 'help'. These commands run on the teamserver.": "Sliver 服务器控制台 — 输入 'help'。这些命令在 teamserver 上运行。",
    'server command...': '输入服务器命令…',
    'no sessions': '没有会话',
    'no beacons': '没有信标',
    'no active jobs': '没有活动作业',
    'no operators': '没有操作员',
    'usage: loot rename <id> <new-name>': '用法：loot rename <id> <new-name>',
    'usage: loot fetch <id>': '用法：loot fetch <id>',
    '[+] loot renamed': '[+] 战利品已重命名',
    'loot store empty': '战利品库为空',
    'no builds': '没有构建',
    'no profiles': '没有配置',
    'usage: use <id-prefix>': '用法：use <id-prefix>',
  });

  addPatterns([
    // Agent / beacon dynamic output. Captures carry user and server data through unchanged.
    { pattern: /^ID: (?<id>[\s\S]*?)\nHost: (?<host>[\s\S]*?)\nUser: (?<user>[\s\S]*?)\nOS: (?<os>[\s\S]*?)\nPID: (?<pid>[\s\S]*?)\nTransport: (?<transport>[\s\S]*?)\nRemote: (?<remote>[\s\S]*)$/, translation: 'ID：{id}\n主机：{host}\n用户：{user}\n操作系统：{os}\nPID：{pid}\n传输：{transport}\n远端：{remote}' },
    { pattern: /^\[\+\] reconfigure queued — interval (?<interval>.*?)s \/ jitter (?<jitter>.*?)s \(applies on next check-in\)$/, translation: '[+] 重新配置已排队 — 间隔 {interval} 秒 / 抖动 {jitter} 秒（下次回连时生效）' },
    { pattern: /^\[\*\] task (?<id>.*?) queued — polling for result\.\.\.$/, translation: '[*] 任务 {id} 已排队，正在轮询结果…' },
    { pattern: /^usage: (?<cmd>kill|terminate) <pid>$/, translation: '用法：{cmd} <pid>' },
    { pattern: /^\[\+\] terminated PID (?<pid>.*)$/, translation: '[+] 已终止 PID {pid}' },
    { pattern: /^\[\+\] impersonating (?<user>.*)$/, translation: '[+] 正在模拟 {user}' },
    { pattern: /^\[\*\] running (?!extension )(?<path>.*)\.\.\.$/, translation: '[*] 正在运行 {path}…' },
    { pattern: /^\[\*\] sideloading (?<path>.*)\.\.\.$/, translation: '[*] 正在侧加载 {path}…' },
    { pattern: /^\[\+\] (?!uploaded ->)(?<remote>.*?) -> (?<local>.*?) \((?<size>[^)]*)\)$/, translation: '[+] {remote} -> {local}（{size}）' },
    { pattern: /^\[\+\] uploaded -> (?<path>.*?) \((?<size>[^)]*)\)$/, translation: '[+] 已上传 -> {path}（{size}）' },
    { pattern: /^\[\+\] SOCKS5 on (?<address>.*)$/, translation: '[+] SOCKS5 已启动：{address}' },
    { pattern: /^\[\*\] SOCKS5 active on (?<address>.*)$/, translation: '[*] SOCKS5 正在监听：{address}' },
    { pattern: /^\[\+\] removed forward on :(?<port>.*)$/, translation: '[+] 已移除端口 :{port} 上的转发' },
    { pattern: /^\[\+\] pivot listener started \((?<details>.*)\)$/, translation: '[+] Pivot 监听器已启动（{details}）' },
    { pattern: /^\[\+\] pivot (?<id>.*?) stopped$/, translation: '[+] Pivot {id} 已停止' },
    { pattern: /^Name:        (?<name>[\s\S]*?)\nDisplay:     (?<display>[\s\S]*?)\nStatus:      (?<status>[\s\S]*?)\nStartup:     (?<startup>[\s\S]*?)\nAccount:     (?<account>[\s\S]*?)\nBinPath:     (?<binpath>[\s\S]*?)\nDescription: (?<description>[\s\S]*)$/, translation: '名称：      {name}\n显示名称：  {display}\n状态：      {status}\n启动类型：  {startup}\n账户：      {account}\nBinPath：   {binpath}\n描述：      {description}' },
    { pattern: /^\[\+\] service (?<name>.*?) start requested$/, translation: '[+] 已请求启动服务 {name}' },
    { pattern: /^\[\+\] service (?<name>.*?) stop requested$/, translation: '[+] 已请求停止服务 {name}' },
    { pattern: /^\[\+\] service (?<name>.*?) removed$/, translation: '[+] 已移除服务 {name}' },
    { pattern: /^Remove service (?<name>.*)\? This cannot be undone\.$/, translation: '移除服务 {name}？此操作无法撤销。' },
    { pattern: /^\[\+\] created memfile fd=(?<fd>.*)$/, translation: '[+] 已创建内存文件，fd={fd}' },
    { pattern: /^\[\+\] removed fd=(?<fd>.*)$/, translation: '[+] 已移除 fd={fd}' },
    { pattern: /^\[\+\] pong \((?<time>.*?)ms\)$/, translation: '[+] pong（{time}ms）' },
    { pattern: /^\[\+\] created (?<path>.*)$/, translation: '[+] 已创建 {path}' },
    { pattern: /^\[\+\] removed (?!reverse forward )(?<path>.*)$/, translation: '[+] 已删除 {path}' },
    { pattern: /^\[\+\] (?<key>.*?) set$/, translation: '[+] 已设置 {key}' },
    { pattern: /^\[\+\] (?<key>.*?) unset$/, translation: '[+] 已取消设置 {key}' },
    { pattern: /^\[\+\] hive saved to (?<path>.*)$/, translation: '[+] Hive 已保存到 {path}' },
    { pattern: /^\[exit (?<status>.*)\]$/, translation: '[退出状态 {status}]' },
    { pattern: /^\[\+\] copied (?<size>.*?) (?<src>.*?) -> (?<dst>.*)$/, translation: '[+] 已复制 {size}：{src} -> {dst}' },
    { pattern: /^\[\+\] dumped (?<size>.*?) -> (?<path>.*)$/, translation: '[+] 已转储 {size} -> {path}' },
    { pattern: /^\[\*\] running extension '(?<name>.*)'\.\.\.$/, translation: "[*] 正在运行扩展 '{name}'…" },
    { pattern: /^\[\+\] backdoored (?<path>.*?) with profile (?<profile>.*)$/, translation: '[+] 已使用配置 {profile} 为 {path} 植入后门' },
    { pattern: /^\[\+\] DLL hijack planted at (?<path>.*)$/, translation: '[+] DLL 劫持文件已放置到 {path}' },
    { pattern: /^\[\+\] msf payload injected into PID (?<pid>.*)$/, translation: '[+] msf 载荷已注入 PID {pid}' },
    { pattern: /^\[\+\] WG forward (?<local>.*?) -> (?<remote>.*)$/, translation: '[+] WG 转发 {local} -> {remote}' },
    { pattern: /^\[\+\] WG forward (?<id>.*?) stopped$/, translation: '[+] WG 转发 {id} 已停止' },
    { pattern: /^\[\+\] WG socks (?<id>.*?) stopped$/, translation: '[+] WG SOCKS {id} 已停止' },
    { pattern: /^\[\+\] WG SOCKS proxy on (?<address>.*)$/, translation: '[+] WG SOCKS 代理已启动：{address}' },
    { pattern: /^\[\*\] looting (?<path>.*)\.\.\.$/, translation: '[*] 正在收集 {path}…' },
    { pattern: /^\[\+\] added (?<path>.*?) to the shared loot store$/, translation: '[+] 已将 {path} 添加到共享战利品库' },
    { pattern: /^\[\+\] loot (?<id>.*?) removed$/, translation: '[+] 战利品 {id} 已删除' },
    { pattern: /^\[\+\] migration into PID (?<pid>.*?) requested$/, translation: '[+] 已请求迁移到 PID {pid}' },
    { pattern: /^\[\*\] injecting (?<path>.*)\.\.\.$/, translation: '[*] 正在注入 {path}…' },
    { pattern: /^\[\*\] spawning (?<path>.*)\.\.\.$/, translation: '[*] 正在生成 {path}…' },
    { pattern: /^\[\+\] chmod (?<mode>.*?) (?<path>.*)$/, translation: '[+] chmod {mode} {path}' },
    { pattern: /^\[\+\] chown (?<uid>.*?):(?<gid>.*?) (?<path>.*)$/, translation: '[+] chown {uid}:{gid} {path}' },
    { pattern: /^\[\+\] timestomped (?<path>.*?) -> (?<time>.*)$/, translation: '[+] 已修改时间戳：{path} -> {time}' },
    { pattern: /^\[\+\] reverse forward: target :(?<port>.*?) -> (?<target>.*)$/, translation: '[+] 反向转发：目标 :{port} -> {target}' },
    { pattern: /^\[\+\] removed reverse forward (?<id>.*)$/, translation: '[+] 已移除反向转发 {id}' },
    { pattern: /^usage: spawn (?<os>.*?) (?<arch>.*?) <profile_name>\n\nCreate a profile first:\n  Profiles panel → Create\n  Or: profiles new --mtls host:port --os (?<profileOs>.*?) --beacon --name my-profile$/, translation: '用法：spawn {os} {arch} <profile_name>\n\n请先创建配置：\n  “配置”面板 → 创建\n  或：profiles new --mtls host:port --os {profileOs} --beacon --name my-profile' },
    { pattern: /^\[\*\] Spawning (?<platform>.*?) from profile '(?<profile>.*?)' on current host\.\.\.$/, translation: "[*] 正在当前主机上使用配置 '{profile}' 生成 {platform}…" },
    { pattern: /^usage:\n  (?<cmd>.*?) <os> <arch> <listener>  \(local spawn\)\n  (?<cmd2>.*?) linux\|windows <user>@<host> \[-p <pass>\] <listener_url>  \(remote\)$/, translation: '用法：\n  {cmd} <os> <arch> <listener>（本地生成）\n  {cmd2} linux|windows <user>@<host> [-p <pass>] <listener_url>（远程）' },
    { pattern: /^\[\*\] (?<cmd>.*?) (?<sub>.*?) → (?<target>.*?) via (?<listener>.*)$/, translation: '[*] {cmd} {sub} → {target}，通过 {listener}' },
    { pattern: /^unknown type: (?<type>.*?)\. Use: linux, windows, ssh, psexec, winrm, wmi$/, translation: '未知类型：{type}。可用类型：linux、windows、ssh、psexec、winrm、wmi' },
    { pattern: /^\[\*\] Scanning (?<subnet>.*?) ports: (?<ports>.*?)\.\.\.$/, translation: '[*] 正在扫描 {subnet} 的端口：{ports}…' },
    { pattern: /^\[!\] '(?<cmd>.*?)' is a server\/management command — use the toolbar at the top \(this console runs commands on the target\)\. Type 'help' for session commands, or 'shell (?<raw>[\s\S]*)' to force an OS shell\.$/, translation: "[!] '{cmd}' 是服务器/管理命令，请使用顶部工具栏（此控制台在目标上运行命令）。输入 'help' 查看会话命令，或输入 'shell {raw}' 强制通过操作系统 shell 执行。" },
    { pattern: /^\[\*\] task (?<id>.*?) still pending — the beacon has not checked in yet \(interval\/jitter\)\. Use 'tasks' to check later\.$/, translation: "[*] 任务 {id} 仍在等待 — 信标尚未按当前间隔/抖动设置回连。稍后使用 'tasks' 查看。" },
    { pattern: /^\[\+\] task (?<id>.*?) completed$/, translation: '[+] 任务 {id} 已完成' },
    { pattern: /^\[error\] task (?<state>failed|canceled)$/, translation: match => `[error] 任务${match.groups.state === 'failed' ? '失败' : '已取消'}` },

    // Tables: translate only GUI headers/placeholders; captured rows and backend fields stay verbatim.
    { pattern: /^PID     PPID    OWNER                EXECUTABLE(?:\n(?<rows>[\s\S]*))?$/, translation: match => `PID     PPID    所有者                可执行文件${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^PROTO  LOCAL                 REMOTE                STATE        PID    PROCESS(?:\n(?<rows>[\s\S]*))?$/, translation: match => `协议  本地地址                 远程地址                状态        PID    进程${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^STATUS      NAME                           DISPLAY(?:\n(?<rows>[\s\S]*))?$/, translation: match => `状态        名称                           显示名称${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^MOUNT           FS         TYPE       LABEL           FREE\/TOTAL(?:\n(?<rows>[\s\S]*))?$/, translation: match => `挂载点          文件系统     类型       标签            可用/总计${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^NAME                 TYPE        VALUE(?:\n(?<rows>[\s\S]*))?$/, translation: match => `名称                 类型        值${match.groups.rows == null ? '' : '\n' + match.groups.rows}`.replace(/(^|\n)\(default\)(?= {2,})/g, '$1（默认值）') },
    { pattern: /^ID            TYPE        NAME(?:\n(?<rows>[\s\S]*))?$/, translation: match => `ID            类型        名称${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^ID        State       Created   Completed  Description\n--------  ----------  --------  ---------  -----------(?:\n(?<rows>[\s\S]*))?$/, translation: match => `ID        状态        创建时间  完成时间   描述\n--------  ----------  --------  ---------  -----------${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^Process: (?<process>.*?)   Integrity: (?<integrity>.*?)\n\nPRIVILEGE                          ENABLED\n(?<rows>[\s\S]*)$/, translation: match => `进程：${match.groups.process}   完整性：${match.groups.integrity}\n\n权限                              已启用\n${match.groups.rows}`.replace(/yes(?=\n|$)/g, '是').replace(/no(?=\n|$)/g, '否') },

    // Shell, Script Manager, Notes.
    { pattern: /^\[error\] could not start shell: (?<error>[\s\S]*)$/, translation: '[error] 无法启动 shell：{error}' },
    { pattern: /^\[\*\] interactive shell on (?<host>.*?) — type 'exit' or close the tab to end\.$/, translation: "[*] 已在 {host} 上打开交互 shell — 输入 'exit' 或关闭标签页即可结束。" },
    { pattern: /^\[send error\] (?<error>[\s\S]*)$/, translation: '[发送错误] {error}' },
    { pattern: /^\[\*\] Generating dry-run preview for (?<name>.*)\.\.\.$/, translation: '[*] 正在生成 {name} 的试运行预览…' },
    { pattern: /^\[\*\] Executing (?<name>.*)\.\.\.$/, translation: '[*] 正在执行 {name}…' },
    { pattern: /^\[ERROR\] Unknown script: (?<method>.*)$/, translation: '[错误] 未知脚本：{method}' },
    { pattern: /^Unknown script: (?<method>.*)$/, translation: '未知脚本：{method}' },
    { pattern: /^Notes — (?<agent>.*)$/, translation: '备注 — {agent}' },

    // Server console dynamic GUI output.
    { pattern: /^Sliver v(?<version>.*?)  (?<platform>.*?)  \((?<compiled>.*)\)$/, translation: 'Sliver v{version}  {platform}（{compiled}）' },
    { pattern: /^ID           HOST                 USER                 OS\/ARCH(?:\n(?<rows>[\s\S]*))?$/, translation: match => `ID           主机                 用户                 操作系统/架构${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^ID           HOST                 USER                 INTERVAL(?:\n(?<rows>[\s\S]*))?$/, translation: match => `ID           主机                 用户                 回连间隔${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^\[\+\] job (?<id>.*?) killed$/, translation: '[+] 作业 {id} 已终止' },
    { pattern: /^ID    NAME       PROTO   PORT(?:\n(?<rows>[\s\S]*))?$/, translation: match => `ID    名称       协议    端口${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^(?<operators>(?:\[(?:online|offline)\] .*(?:\n|$))+)$/, translation: match => match.groups.operators.replace(/^\[online\](?= )/gm, '[在线]').replace(/^\[offline\](?= )/gm, '[离线]').replace(/\n$/, '') },
    { pattern: /^no session\/beacon matching (?<prefix>.*)$/, translation: '没有匹配 {prefix} 的会话/信标' },
    { pattern: /^\[\+\] interacting with (?<host>.*)$/, translation: '[+] 正在与 {host} 交互' },
    { pattern: /^\[\+\] mTLS listener started on :(?<port>.*)$/, translation: '[+] mTLS 监听器已在 :{port} 上启动' },

  ]);

  addTranslations({
    // Server console, remaining panels and editors.
    'usage: dns <domain...>': '用法：dns <domain...>',
    'usage: kill-session <id-prefix>': '用法：kill-session <id-prefix>',
    'usage: kill-beacon <id-prefix>': '用法：kill-beacon <id-prefix>',
    'usage: rename <session-id-prefix> <new-name>': '用法：rename <session-id-prefix> <new-name>',
    'no matching session': '没有匹配的会话',
    'no matching beacon': '没有匹配的信标',
    '[+] renamed': '[+] 已重命名',
    'no HTTP C2 profiles': '没有 HTTP C2 配置',
    'no certificates': '没有证书',
    'no external builders registered': '没有已注册的外部构建器',
    'no traffic encoders': '没有流量编码器',
    'no shellcode encoders': '没有 shellcode 编码器',
    'usage: armory install <name>': '用法：armory install <name>',
    'usage: armory remove <name>': '用法：armory remove <name>',
    'no armory packages available': '没有可用的 armory 软件包',
    'usage: restart-jobs <id> [id...]': '用法：restart-jobs <id> [id...]',
    'no CA certificates': '没有 CA 证书',
    '[+] monitor started': '[+] 监控已启动',
    '[+] monitor stopped': '[+] 监控已停止',
    'usage: monitor add <type> <apikey> [apipassword]': '用法：monitor add <type> <apikey> [apipassword]',
    '[+] monitoring provider added': '[+] 监控提供方已添加',
    'usage: monitor del <id>': '用法：monitor del <id>',
    '[+] provider removed': '[+] 提供方已移除',
    'no monitoring providers configured': '尚未配置监控提供方',
    'no pivots': '没有 Pivot',
    'peer': '对等节点',
    'usage: dll2shellcode <local.dll> <function> [args]': '用法：dll2shellcode <local.dll> <function> [args]',
    'usage: shellcode-encode <local.bin> [arch=amd64] [iterations=1]': '用法：shellcode-encode <local.bin> [arch=amd64] [iterations=1]',
    'usage: c2profile edit <name>': '用法：c2profile edit <name>',
    '[*] new HTTP C2 profile editor opened': '[*] 已打开新的 HTTP C2 配置编辑器',
    'usage: c2profile <name> | edit <name> | new   (view/edit HTTP C2 profiles)': '用法：c2profile <name> | edit <name> | new（查看/编辑 HTTP C2 配置）',
    'usage: website add <site> <web-path> <local-file>': '用法：website add <site> <web-path> <local-file>',
    'usage: website update <site> <web-path> <local-file>': '用法：website update <site> <web-path> <local-file>',
    'usage: website rm <site> <web-path>': '用法：website rm <site> <web-path>',
    '[+] content added': '[+] 内容已添加',
    '[+] content updated': '[+] 内容已更新',
    '[+] content removed': '[+] 内容已移除',
    'no websites': '没有网站',
    'usage: hosts ioc-rm <ioc-id> [path] [filehash]': '用法：hosts ioc-rm <ioc-id> [path] [filehash]',
    '[+] host IOC removed': '[+] 主机 IOC 已移除',
    'no hosts in the database': '数据库中没有主机',
    'usage: creds add <username> <password>': '用法：creds add <username> <password>',
    '[+] credential added': '[+] 凭据已添加',
    '[+] credential updated': '[+] 凭据已更新',
    'usage: creds update <id> <plaintext>': '用法：creds update <id> <plaintext>',
    'usage: creds sniff <hash>': '用法：creds sniff <hash>',
    'usage: creds get <id>': '用法：creds get <id>',
    'no credentials stored': '没有已保存的凭据',
    'usage: regenerate <build-name>': '用法：regenerate <build-name>',
    'no canaries': '没有预警域名',
    'usage: stager <host> <port> <profile>': '用法：stager <host> <port> <profile>',
    'Pin to console': '固定到控制台',
    '📌 Pin to console': '📌 固定到控制台',
    '[online]': '[在线]',
    '[offline]': '[离线]',
    'No operators.': '暂无操作员。',
    'Loading...': '正在加载…',
    'Loading…': '正在加载…',
    'No loot.': '暂无战利品。',
    'Download': '下载',
    'Fetch': '查看',
    'Rename Loot': '重命名战利品',
    'New loot name:': '新战利品名称：',
    'Loot name cannot be empty': '战利品名称不能为空',
    'Loot renamed': '战利品已重命名',
    'Loot deleted': '战利品已删除',
    'Delete Loot': '删除战利品',
    'Del': '删除',
    'Add Credential': '添加凭据',
    'Username': '用户名',
    'Password / Plaintext': '密码 / 明文',
    'Hash (optional)': '哈希（可选）',
    'Edit Credential': '编辑凭据',
    'Edit': '编辑',
    'Cracked': '已破解',
    'Store that the plaintext for this hash is known.': '标记该哈希的明文已知。',
    'Sniff hash': '识别哈希类型',
    'Sniffing…': '正在识别…',
    'Cancel edit': '取消编辑',
    'Save changes': '保存更改',
    'Username is required': '用户名不能为空',
    'Plaintext or hash is required': '明文或哈希不能同时为空',
    'Cracked credentials require plaintext': '标记为已破解时必须填写明文',
    'Credential added': '凭据已添加',
    'Credential updated': '凭据已更新',
    'Credential deleted': '凭据已删除',
    'Enter a hash first': '请先输入哈希',
    'Delete Credential': '删除凭据',
    'Add': '添加',
    'Saving...': '正在保存…',
    'Added': '已添加',
    'cracked': '已破解',
    'No credentials stored.': '暂无已保存的凭据。',
    'No hosts in the database.': '数据库中暂无主机。',
    'No builds yet.': '暂无构建。',
    'Delete build': '删除构建',
    'Delete': '删除',
    'HTTP C2 Profile': 'HTTP C2 配置',
    'Edit the profile JSON below. To clone it, change the "name" field and click Save as new. Malformed JSON is rejected by the teamserver.': '在下方编辑配置 JSON。若要克隆，请修改 "name" 字段并点击“另存为新配置”。格式错误的 JSON 会被 teamserver 拒绝。',
    'Save (overwrite)': '保存（覆盖）',
    'Save as new': '另存为新配置',
    'Paste an HTTP C2 profile JSON (copy one from "c2profile <name>" as a starting point).': '粘贴 HTTP C2 配置 JSON（可复制 "c2profile <name>" 的输出作为起点）。',
    'nothing to save': '没有可保存的内容',
    'saving…': '正在保存…',
    '✓ saved': '✓ 已保存',
    'HTTP C2 profile saved': 'HTTP C2 配置已保存',
    'Saved configurations': '已保存配置',
    'Reuse complete implant settings created from the Generate workspace.': '复用从 Generate 工作区保存的完整植入体配置。',
    'Open Generate': '打开 Generate',
    'Create a profile from Generate, then reuse it for future builds, staging and deployment.': '在 Generate 中创建配置，然后用于后续构建、Staging 和部署。',
    'Create a profile:': '创建配置：',
    'configure the implant in Generate, enter a': '在 Generate 中配置植入体，填写',
    'in the footer, then choose': '，然后选择',
    'No saved profiles yet — create one from Generate.': '还没有已保存配置 — 请先在 Generate 中创建。',
    'Name': '名称',
    'Format': '格式',
    'Executable': '可执行文件',
    'Shared Lib': '共享库',
    'Service': '服务',
    'Shellcode': 'Shellcode',
    'OS': '操作系统',
    'Arch': '架构',
    'Debug': '调试',
    'Beacon mode': '信标模式',
    'Interval (s)': '间隔（秒）',
    'Jitter (s)': '抖动（秒）',
    'Save Profile': '保存配置',
    'Profile saved': '配置已保存',
    'No saved profiles yet — create one above.': '暂无已保存的配置，请在上方创建。',
    '📦 Profiles': '📦 配置',
    'Start Listener': '启动监听器',
    'Port': '端口',
    'Start': '启动',
    'Active Listeners': '活动监听器',
    'Starting...': '正在启动…',
    'None active': '暂无活动监听器',
    'Name (optional)': '名称（可选）',
    'From Listener': '从监听器获取',
    '- select an active listener -': '- 选择活动监听器 -',
    '- no active listeners -': '- 没有活动监听器 -',
    'Building...': '正在构建…',
    '⬇ Save to disk': '⬇ 保存到磁盘',
    'No matches': '没有匹配项',
    'Connection lost': '连接已断开',
    'Reconnected': '已重新连接',
    'Failed': '失败',
    'Loading file structure...': '正在加载文件结构…',
    'Root': '根目录',
    'Computer': '此电脑',
    'Open': '打开',
    'Open / Read': '打开 / 读取',
    'Copy path': '复制路径',
    'Path copied': '路径已复制',
    'Invalid file name. Enter a base name without path separators.': '文件名无效。请输入不含路径分隔符的文件名。',
    'Reading…': '正在读取…',
    'File is larger than 2 MiB. Download it to view its contents.': '文件超过 2 MiB，无法在此预览。请下载后查看。',
    'Binary file. Download it to view its contents.': '二进制文件无法在此预览，请下载后查看。',
    'Download cancelled': '已取消下载',
    'More': '更多',
    'More views': '更多视图',
    'Copy content': '复制内容',
    'Content copied': '内容已复制',
    'Right-click for more actions': '右键查看更多操作',
    'Cleanup dead': '清理失活',
    'Cleanup dead agents': '清理失活主机',
    'Cleanup': '清理',
    'No dead agents to clean up': '没有需要清理的失活主机',
    'Retry': '重试',
    'File Folder': '文件夹',
    'Application': '应用程序',
    'DLL Library': 'DLL 库',
    'System File': '系统文件',
    'Installer': '安装程序',
    'Batch Script': '批处理脚本',
    'Command Script': '命令脚本',
    'PowerShell Script': 'PowerShell 脚本',
    'Text File': '文本文件',
    'Log File': '日志文件',
    'Config File': '配置文件',
    'XML File': 'XML 文件',
    'JSON File': 'JSON 文件',
    'YAML File': 'YAML 文件',
    'HTML File': 'HTML 文件',
    'Python Script': 'Python 脚本',
    'Go Source': 'Go 源代码',
    'Rust Source': 'Rust 源代码',
    'C Source': 'C 源代码',
    'C++ Source': 'C++ 源代码',
    'C# Source': 'C# 源代码',
    'ZIP Archive': 'ZIP 压缩包',
    'RAR Archive': 'RAR 压缩包',
    'TAR Archive': 'TAR 归档',
    'GZip Archive': 'GZip 压缩包',
    'PNG Image': 'PNG 图像',
    'JPEG Image': 'JPEG 图像',
    'GIF Image': 'GIF 图像',
    'Bitmap Image': '位图图像',
    'PDF Document': 'PDF 文档',
    'Word Document': 'Word 文档',
    'Excel Spreadsheet': 'Excel 表格',
    'PEM Certificate': 'PEM 证书',
    'Certificate': '证书',
    'Private Key': '私钥',
    'Unknown File': '未知文件',
    'Select a file to see details': '选择文件以查看详情',
    'Path': '路径',
    'Size': '大小',
    'Mode': '权限',
    'Double-click to enter folder': '双击进入文件夹',
    'Delete File': '删除文件',
    'Upload here': '上传到当前目录',
    'New folder': '新建文件夹',
    'New text file': '新建文本文件',
    'Folder name:': '文件夹名称：',
    'File name:': '文件名：',
    'Content': '内容',
    'Create': '创建',
    'Select file to upload': '选择要上传的文件',
    'Back': '后退',
    'Forward': '前进',
    'Up one level': '上一级',
    'Loading processes...': '正在加载进程…',
    '🔍 Filter processes...': '🔍 筛选进程…',
    '🔄 Refresh': '🔄 刷新',
    '☠️ Kill': '☠️ 终止',
    '🎯 Migrate': '🎯 迁移',
    'Owner': '所有者',
    'No process selected': '未选择进程',
    'Select a process first': '请先选择进程',
    'Kill Process': '终止进程',
    'File browser requires an interactive session (not a beacon)': '文件浏览器需要交互会话（不支持信标）',
    'Process browser requires an interactive session (not a beacon)': '进程浏览器需要交互会话（不支持信标）',
    'Generate Cleanup Script': '生成清理脚本',
    '+ Add Manual IOC': '+ 手动添加 IOC',
    'Clear All': '全部清空',
    'No IOCs tracked yet.': '暂未跟踪到 IOC。',
    'IOCs are recorded automatically when persistence/spawn scripts run.': '运行持久化/生成脚本时，会自动记录 IOC。',
    'Time': '时间',
    'Detail': '详情',
    'IOC Tracker': 'IOC 跟踪器',
    'Clear all tracked IOCs?': '清空所有已跟踪的 IOC？',
    'Clear IOCs': '清空 IOC',
    'Host (IP or hostname):': '主机（IP 或主机名）：',
    'Add IOC – Host': '添加 IOC – 主机',
    'Type (file/service/regkey/schtask/user/cron):': '类型（file/service/regkey/schtask/user/cron）：',
    'Add IOC – Type': '添加 IOC – 类型',
    'Path / Name:': '路径 / 名称：',
    'Add IOC – Path': '添加 IOC – 路径',
    'Detail (optional):': '详情（可选）：',
    'Add IOC – Detail': '添加 IOC – 详情',
    'Copy to Clipboard': '复制到剪贴板',
    'Print to Console': '打印到控制台',
    'Engagement Report': '行动报告',
    'Copied!': '已复制！',
    'Report copied to clipboard': '报告已复制到剪贴板',
    'Text selected — Ctrl+C to copy': '文本已选中 — 按 Ctrl+C 复制',
    'Report printed to console': '报告已打印到控制台',
    'Open a session tab first, then use Print to Console': '请先打开会话标签页，再使用“打印到控制台”',
    'No HTTP C2 profiles found': '未找到 HTTP C2 配置',
    'HTTP C2 Profiles': 'HTTP C2 配置',
    '+ New Profile': '+ 新建配置',
    'Select a profile to edit': '选择要编辑的配置',
    'Save (Overwrite)': '保存（覆盖）',
    'Save as New': '另存为新配置',
    'Import JSON': '导入 JSON',
    'Export JSON': '导出 JSON',
    'Import cancelled': '已取消导入',
    'Reading profile…': '正在读取配置…',
    'Exporting…': '正在导出…',
    'Replace C2 profile': '替换 C2 配置',
    'Replace': '替换',
    'C2 Profile Editor': 'C2 配置编辑器',
    'Failed to load profile': '加载配置失败',
    'Editor is empty': '编辑器为空',
    'Saved!': '已保存！',
    'C2 profile saved (overwrite)': 'C2 配置已保存（覆盖）',
    'Saving as new...': '正在另存为新配置…',
    'Saved as new profile!': '已另存为新配置！',
    'New C2 profile created': '新 C2 配置已创建',
    'Edit JSON and click "Save as New"': '编辑 JSON，然后点击“另存为新配置”',

    // Known application-generated binding errors; wrapped causes stay verbatim.
    'application context not initialized': '应用上下文尚未初始化',
    'save cancelled': '已取消保存',
    'upload cancelled': '已取消上传',
    'selection cancelled': '已取消选择',
    'not connected to a teamserver': '尚未连接到 teamserver',
    'this loot item has no file content': '此战利品条目没有文件内容',
    'server returned an empty build': '服务器返回了空构建',
    'profile name is required': '配置名称不能为空',
    'a C2 URL is required': 'C2 URL 不能为空',
    'profile must have a "name"': '配置必须包含 "name" 字段',
    'a SOCKS5 proxy is already running for this session': '此会话已在运行 SOCKS5 代理',
    'no SOCKS5 proxy running for this session': '此会话没有正在运行的 SOCKS5 代理',
    'task queued — will execute on next beacon check-in': '任务已排队，将在信标下次回连时执行',
    'disconnected while waiting': '等待期间连接已断开',
    'task still pending — beacon has not checked in yet. It will execute on the next check-in.': '任务仍在等待，信标尚未回连；将在下次回连时执行。',
    'command queued - waiting for beacon check-in': '命令已排队，正在等待信标回连',
    'package name is required': '软件包名称不能为空',
    'session not found': '未找到会话',
  });

  addTranslations({
    'Implant delivery': '植入体投递',
    'Builds & HTTP staging': '构建与 HTTP Staging',
    'Download saved builds and choose which first stages active HTTP(S) listeners may serve.': '下载已保存的构建，并选择允许活动 HTTP(S) 监听器提供哪些第一阶段载荷。',
    'Staging allowlist': 'Staging 允许列表',
    'Checkbox edits are a draft. Nothing changes on the server until you apply the set.': '复选框修改仅为草稿，应用集合之前不会更改服务器。',
    'Unapplied changes': '有未应用的修改',
    'Replace-all:': '全量替换：',
    'Apply replaces the complete server staging allowlist. Unchecked builds will be unstaged; applying an empty selection stages nothing.': '应用会完整替换服务器 Staging 允许列表。未选中的构建将取消 Staging；应用空集合将不提供任何第一阶段载荷。',
    'Discard': '放弃修改',
    'Apply staging set': '应用 Staging 集合',
    'Applying…': '正在应用…',
    'Active HTTP staging': '活动 HTTP Staging',
    'Effective server-side builds, ResourceIDs, and URLs from active HTTP(S) listener jobs.': '服务器端实际生效的构建、ResourceID 以及来自活动 HTTP(S) 监听器作业的 URL。',
    'First-stage download only.': '仅用于下载第一阶段载荷。',
    'Never paste a staging URL into Generate as an implant C2 endpoint. Keep the implant\'s normal HTTP(S) C2 configuration unchanged.': '切勿将 Staging URL 填回“生成”作为植入体 C2 端点。植入体正常的 HTTP(S) C2 配置应保持不变。',
    'Loading builds…': '正在加载构建…',
    'Reading the teamserver build inventory and staged set.': '正在读取 teamserver 构建清单和 Staging 集合。',
    'Unable to load builds': '无法加载构建',
    'No builds yet': '暂无构建',
    'Generate and save an implant first, then return here to configure HTTP staging.': '请先生成并保存植入体，然后返回此处配置 HTTP Staging。',
    'Saved builds and draft staging allowlist': '已保存构建和 Staging 允许列表草稿',
    'Stage': 'Staging',
    'Build': '构建',
    'Target': '目标',
    'Mode': '模式',
    'HTTP stage': 'HTTP Staging',
    'Actions': '操作',
    'Not staged': '未 Staging',
    'Checking…': '正在检查…',
    'URL ready': 'URL 已就绪',
    'Listener required': '需要监听器',
    'ResourceID error': 'ResourceID 错误',
    'Staging unavailable': 'Staging 状态不可用',
    'Loading active staging…': '正在加载活动 Staging…',
    'Reading staged ResourceIDs and active HTTP(S) listener jobs.': '正在读取已 Staging 的 ResourceID 和活动 HTTP(S) 监听器作业。',
    'Unable to load HTTP staging': '无法加载 HTTP Staging',
    'No active staged builds': '没有生效的 Staging 构建',
    'Select one or more builds above and apply the staging set. An empty applied set serves no first stages.': '在上方选择一个或多个构建并应用 Staging 集合。应用空集合后不提供任何第一阶段载荷。',
    'ResourceID:': 'ResourceID：',
    'Unavailable': '不可用',
    'Location': '归属地',
    'Looking up IP location…': '正在查询 IP 归属地…',
    'First stage': '第一阶段载荷',
    'Download example (not executed)': '下载示例（不会执行）',
    'Copy command': '复制命令',
    'Command copied': '命令已复制',
    'PowerShell: download and run': 'PowerShell：下载并运行',
    'PowerShell (admin): download and install service': 'PowerShell（管理员）：下载并安装服务',
    'PowerShell: download and load shellcode (match process architecture)': 'PowerShell：下载并在内存中加载 Shellcode（需匹配进程架构）',
    'PowerShell: download only': 'PowerShell：仅下载',
    'sh: download, set executable, and run': 'sh：下载、赋予执行权限并运行',
    'sh: download only; provide a compatible loader': 'sh：仅下载；请提供兼容的加载器',
    'sh: download only': 'sh：仅下载',
    'Service:': '服务：',
    'Copy URL': '复制 URL',
    'Copy ResourceID': '复制 ResourceID',
    'Copy curl': '复制 curl',
    'No active HTTP(S) listener.': '没有活动的 HTTP(S) 监听器。',
    'Start an HTTP or HTTPS listener in Listeners, then refresh. No staging URL is available yet.': '请先在“监听器”中启动 HTTP 或 HTTPS 监听器，然后刷新。当前没有可用的 Staging URL。',
    'Open Listeners': '打开监听器',
    'Shellcode:': 'Shellcode：',
    'Executable:': '可执行文件：',
    'the generated command downloads this build and runs it on the intended target. Copy the command for the target OS rather than the operator machine.': '生成的命令会下载此构建并在目标主机上运行。请将命令复制到目标操作系统执行，而不是操作员机器。',
    'use the generated loader command or a compatible loader. Match the loader process architecture; a shellcode .bin is never double-clicked.': '使用生成的加载器命令或兼容的 loader。加载器进程架构必须匹配；Shellcode .bin 不能双击运行。',
    'the generated command downloads the service executable and installs it with sc.exe. Run it from an elevated PowerShell session.': '生成的命令会下载服务可执行文件并通过 sc.exe 安装。请在提升权限的 PowerShell 会话中运行。',
    'the generated command downloads the artifact only. Use a loader or delivery workflow compatible with this format.': '生成的命令仅下载该产物。请使用与此格式兼容的 loader 或投递流程。',
    'Other formats:': '其他格式：',
    'Refreshing…': '正在刷新…',
    'Reading builds and active HTTP staging…': '正在读取构建和活动 HTTP Staging…',
    'Applying the complete staging allowlist…': '正在应用完整 Staging 允许列表…',
    'Applying an empty staging allowlist; every build will be unstaged…': '正在应用空 Staging 允许列表；所有构建都将取消 Staging…',
    'Staging set applied': 'Staging 集合已应用',
    'Staging set cleared; no builds are staged': 'Staging 集合已清空；没有构建处于 Staging 状态',
    'Staging set applied. Refreshing effective URLs…': 'Staging 集合已应用。正在刷新生效 URL…',
    'Downloading build…': '正在下载构建…',
    'Reviewing build deletion…': '正在确认构建删除…',
    'Deleting build…': '正在删除构建…',
    'Staging URL copied': 'Staging URL 已复制',
    'ResourceID copied': 'ResourceID 已复制',
    'curl example copied': 'curl 示例已复制',
    'Clipboard is unavailable': '剪贴板不可用',
    'HTTP C2 build created. Open Builds to include it in the HTTP staging allowlist. Staging URLs are first-stage downloads only, not C2 endpoints.': 'HTTP C2 构建已创建。请打开“构建”将其加入 HTTP Staging 允许列表。Staging URL 仅用于下载第一阶段载荷，不是 C2 端点。',
    'Configure HTTP staging': '配置 HTTP Staging',
  });

  function appError(pattern, translateBody, nestedOnly = false) {
    const source = pattern.source.startsWith('^') ? pattern.source.slice(1) : pattern.source;
    const rule = {
      pattern: new RegExp(`^(?<prefix>\\[(?:error|ERROR|!)\\] |Error: )?${source}`, pattern.flags),
      nestedOnly,
      translation: match => {
        const prefix = match.groups.prefix === '[!] ' ? '[!] ' : match.groups.prefix === 'Error: ' ? '错误：' : match.groups.prefix ? '[错误] ' : '';
        return prefix + translateBody(match);
      },
    };
    applicationErrorRules.push(rule);
    return rule;
  }

  function translateApplicationError(text) {
    for (const rule of applicationErrorRules) {
      rule.pattern.lastIndex = 0;
      const match = rule.pattern.exec(text);
      if (match) return rule.translation(match);
    }
    return text;
  }

  addTranslations({
    'IP Location': 'IP 归属地',
    'IP location result': 'IP 归属地查询结果',
    'Looking up location…': '正在查询归属地…',
    'Public address': '公网地址',
    'Private address': '私有地址',
    'Loopback address': '回环地址',
    'Link-local address': '链路本地地址',
    'Multicast address': '组播地址',
    'Unspecified address': '未指定地址',
    'Special-use address': '特殊用途地址',
    'Address type': '地址类型',
    'Country': '国家',
    'Country code': '国家代码',
    'Region': '地区',
    'Region code': '地区代码',
    'City': '城市',
    'Coordinates': '坐标',
    'Time zone': '时区',
    'Unknown': '未知',
    'Local database': '本地数据库',
    'Database type': '数据库类型',
    'Build time': '构建时间',
    'Database path': '数据库路径',
    'Database source': '数据库来源',
    'Environment override': '环境变量覆盖',
    'Saved configuration': '已保存配置',
    'Retry': '重试',
    'Choose database': '选择数据库',
    'Change database': '更改数据库',
    'Local or special-use addresses are classified without a database lookup.': '本地或特殊用途地址无需数据库即可分类。',
    'GeoIP lookups use a local MaxMind database. Download GeoLite2 City or DB-IP City Lite, then choose its .mmdb file.': 'GeoIP 查询使用本地 MaxMind 数据库。请下载 GeoLite2 City 或 DB-IP City Lite，然后选择其 .mmdb 文件。',
    'IP database': 'IP 数据库',
    'Not configured': '未配置',
    'IP database download & usage': 'IP 数据库下载与使用',
    'Free databases (choose one)': '免费数据库（任选其一）',
    'Free, direct download': '免费，可直接下载',
    'Free account required': '需要免费注册账号',
    'Open download page': '打开下载页面',
    'Usage': '使用步骤',
    'Download the City database: GeoLite2-City.mmdb or dbip-city-lite-YYYY-MM.mmdb.': '下载 City 数据库：GeoLite2-City.mmdb 或 dbip-city-lite-YYYY-MM.mmdb。',
    'If the file is .gz or .zip, extract it to get the .mmdb file.': '如果下载的是 .gz 或 .zip 文件，请先解压得到 .mmdb 文件。',
    'Click Choose database or Change database, then select the .mmdb file.': '点击“选择数据库”或“更改数据库”，然后选择该 .mmdb 文件。',
    'Lookups run locally; IP addresses are not uploaded. Changing the database refreshes cached IP columns automatically.': '查询在本机完成，不会上传 IP 地址；更换数据库后，列表中的归属地缓存会自动刷新。',
    'No location data for this address in the database.': '数据库中该地址没有归属地数据。',
    'No location data was returned.': '未返回归属地数据。',
    'No remote address for this agent.': '此代理没有远程地址。',
    'Invalid IP address.': 'IP 地址无效。',
  });

  addPatterns([
    { pattern: /^(?<count>\d+) compiler targets$/, translation: '{count} 个编译目标' },
    { pattern: /^Invalid C2 endpoint: (?<endpoint>.*)$/, translation: '无效的 C2 端点：{endpoint}' },
    { pattern: /^Profile saved: (?<name>.*)$/, translation: '配置已保存：{name}' },
    { pattern: /^Could not save profile: (?<error>[\s\S]*)$/, translation: match => `无法保存配置：${translateApplicationError(match.groups.error)}` },
    { pattern: /^Generation failed: (?<error>[\s\S]*)$/, translation: match => `生成失败：${translateApplicationError(match.groups.error)}` },
    { pattern: /^(?<selected>\d+) of (?<total>\d+) selected$/, translation: '已选择 {selected}/{total} 项' },
    { pattern: /^Stage (?<name>[\s\S]*)$/, translation: 'Staging {name}' },
    { pattern: /^Unable to apply staging set: (?<error>[\s\S]*)$/, translation: match => `无法应用 Staging 集合：${translateApplicationError(match.groups.error)}` },
    { pattern: /^staged build (?<name>[\s\S]*) has no ResourceID$/, translation: 'Staging 构建 {name} 没有 ResourceID' },
    { pattern: /^Replace (?<name>.*)\? This replaces the saved server-side profile configuration\. Existing builds are not modified\.$/, translation: '替换 {name}？这将替换服务器上保存的配置，现有构建不会被修改。' },
    { pattern: /^⚙ (?<panel>Sessions|Beacons|Listeners|Websites|Generate|Builds|Profiles|Event Log|Loot|Operators)$/, translation: match => `⚙ ${translate(match.groups.panel)}` },
    { pattern: /^\[\+\] (?<protocol>HTTP|HTTPS) listener started on :(?<port>.*)$/, translation: '[+] {protocol} 监听器已在 :{port} 上启动' },
    { pattern: /^\[\+\] DNS listener for (?<domains>.*)$/, translation: '[+] DNS 监听器已配置：{domains}' },
    { pattern: /^\[\+\] WireGuard listener started$/, translation: '[+] WireGuard 监听器已启动' },
    { pattern: /^\[\+\] killed session (?<host>.*)$/, translation: '[+] 已终止会话 {host}' },
    { pattern: /^\[\+\] removed beacon (?<host>.*)$/, translation: '[+] 已移除信标 {host}' },
    { pattern: /^CN                             TYPE            KEYALG     EXPIRES(?:\n(?<rows>[\s\S]*))?$/, translation: match => `CN                             类型            密钥算法     过期时间${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^server: (?<server>[^\n]*)\ncross-compilers: (?<compilers>[^\n]*)\ntargets:(?:\n(?<targets>[\s\S]*))?$/, translation: match => `服务器：${match.groups.server}\n交叉编译器：${match.groups.compilers === 'none' ? '无' : match.groups.compilers}\n目标：${match.groups.targets == null ? '' : '\n' + match.groups.targets}` },
    { pattern: /^\[\*\] installing (?<name>.*)\.\.\.$/, translation: '[*] 正在安装 {name}…' },
    { pattern: /^\[\+\] (?<name>.*) installed$/, translation: '[+] {name} 已安装' },
    { pattern: /^\[\+\] (?!website |host |credential |loot |beacon )(?<name>.*) removed$/, translation: '[+] {name} 已移除' },
    { pattern: /^NAME {24}TYPE {7}INSTALLED {2}DESCRIPTION\n(?<rows>[\s\S]*)$/, translation: match => '名称                          类型         已安装      描述\n' + match.groups.rows.split('\n').map(line => {
      const installed = line.slice(39, 50).trim();
      if (installed !== 'yes' && installed !== 'no') return line;
      return line.slice(0, 39) + (installed === 'yes' ? '是' : '否').padEnd(11) + line.slice(50);
    }).join('\n') },
    { pattern: /^\[\+\] restarted jobs (?<ids>.*)$/, translation: '[+] 已重启作业 {ids}' },
    { pattern: /^ClientIP:         (?<clientIP>[^\n]*)\nClientPrivateKey: (?<clientPrivateKey>[^\n]*)\nClientPubKey:     (?<clientPubKey>[^\n]*)\nServerPubKey:     (?<serverPubKey>[\s\S]*)$/, translation: '客户端 IP：{clientIP}\n客户端私钥：{clientPrivateKey}\n客户端公钥：{clientPubKey}\n服务端公钥：{serverPubKey}' },
    { pattern: /^\[\+\] unique WG IP: (?<ip>.*)$/, translation: '[+] 唯一 WG IP：{ip}' },
    { pattern: /^\[\+\] shellcode saved to (?<path>.*)$/, translation: '[+] shellcode 已保存到 {path}' },
    { pattern: /^\[\+\] encoded shellcode saved to (?<path>.*)$/, translation: '[+] 编码后的 shellcode 已保存到 {path}' },
    { pattern: /^\[\*\] editing HTTP C2 profile (?<name>.*)$/, translation: '[*] 正在编辑 HTTP C2 配置 {name}' },
    { pattern: /^\[\+\] host (?<id>.*?) removed$/, translation: '[+] 主机 {id} 已移除' },
    { pattern: /^HOSTNAME             OS                             UUID(?:\n(?<rows>[\s\S]*))?$/, translation: match => `主机名               操作系统                       UUID${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^\[\+\] credential (?<id>.*?) removed$/, translation: '[+] 凭据 {id} 已移除' },
    { pattern: /^hash type: (?<type>.*)$/, translation: '哈希类型：{type}' },
    { pattern: /^Hash type: (?<type>[\s\S]*)$/, translation: '哈希类型：{type}' },
    { pattern: /^Editing (?<name>[\s\S]*)$/, translation: '正在编辑 {name}' },
    { pattern: /^Delete credential (?<name>[\s\S]*)\?$/, translation: '删除凭据 {name}？' },
    { pattern: /^ID:        (?<id>[^\n]*)\nUsername:  (?<username>[^\n]*)\nPlaintext: (?<plaintext>[^\n]*)\nHash:      (?<hash>[^\n]*)\nCracked:   (?<cracked>[\s\S]*)$/, translation: match => `ID：       ${match.groups.id}\n用户名：   ${match.groups.username}\n明文：     ${match.groups.plaintext}\n哈希：     ${match.groups.hash}\n已破解：   ${match.groups.cracked === 'true' ? '是' : match.groups.cracked === 'false' ? '否' : match.groups.cracked}` },
    { pattern: /^USERNAME             PLAINTEXT \/ HASH(?:\n(?<rows>[\s\S]*))?$/, translation: match => `用户名               明文 / 哈希${match.groups.rows == null ? '' : '\n' + match.groups.rows}` },
    { pattern: /^\[\+\] saved (?<path>.*?) \((?<size>[^)]*)\)$/, translation: '[+] 已保存 {path}（{size}）' },
    { pattern: /^\[\+\] website (?<name>.*?) removed$/, translation: '[+] 网站 {name} 已移除' },
    { pattern: /^(?<rows>(?:.* \d+ path\(s\)(?:\n|$))+)$/, translation: match => match.groups.rows.split('\n').map(line => { const suffix = / (\d+) path\(s\)$/.exec(line); return suffix ? line.slice(0, suffix.index) + ` ${suffix[1]} 个路径` : line; }).join('\n') },
    { pattern: /^DOMAIN                         IMPLANT              TRIGGERED  COUNT(?:\n(?<rows>[\s\S]*))?$/, translation: match => `域名                           植入体              已触发    次数${match.groups.rows == null ? '' : '\n' + match.groups.rows.split('\n').map(line => {
      const triggered = line.slice(52, 63).trim();
      if (triggered !== 'YES' && triggered !== 'no') return line;
      return line.slice(0, 52) + (triggered === 'YES' ? '是' : '否').padEnd(11) + line.slice(63);
    }).join('\n')}` },
    { pattern: /^\[\+\] TCP stager listener started on (?<address>.*?) \(job (?<id>.*)\)$/, translation: '[+] TCP stager 监听器已在 {address} 上启动（作业 {id}）' },
    { pattern: /^unknown server command: (?<cmd>.*?)  \(type 'help'\)$/, translation: "未知服务器命令：{cmd}（输入 'help' 查看帮助）" },
    { pattern: /^HTTP C2 Profile(?: — (?<name>.*))?$/, translation: match => `HTTP C2 配置${match.groups.name == null ? '' : ' — ' + match.groups.name}` },
    { pattern: /^load error: (?<error>[\s\S]*)$/, translation: '加载错误：{error}' },
    { pattern: /^Loot download failed: (?<error>[\s\S]*)$/, translation: '战利品下载失败：{error}' },
    { pattern: /^Delete loot (?<name>[\s\S]*)\?$/, translation: '删除战利品 {name}？' },
    { pattern: /^IOCs \((?<count>\d+)\)$/, translation: 'IOC（{count}）' },
    { pattern: /^Remove extension (?<name>[\s\S]*)\?$/, translation: '移除扩展 {name}？' },
    { pattern: /^Remove armory package (?<name>[\s\S]*)\?$/, translation: '移除 Armory 软件包 {name}？' },
    { pattern: /^Installed armory package: (?<name>[\s\S]*)$/, translation: '已安装 Armory 软件包：{name}' },
    { pattern: /^Removed armory package: (?<name>[\s\S]*)$/, translation: '已移除 Armory 软件包：{name}' },
    { pattern: /^Remove IOC from (?<host>[\s\S]*)\?$/, translation: '从 {host} 移除 IOC？' },
    { pattern: /^Delete host (?<host>[\s\S]*)\?$/, translation: '删除主机 {host}？' },
    { pattern: /^no host matches (?<id>[\s\S]*)$/, translation: '没有匹配的主机 {id}' },
    { pattern: /^Saved to (?<path>.*)$/, translation: '已保存到 {path}' },
    { pattern: /^Read — (?<name>[\s\S]*)$/, translation: '读取 — {name}' },
    { pattern: /^Content served by (?<name>[\s\S]*)$/, translation: '{name} 提供的内容' },
    { pattern: /^Select replacement for (?<path>[\s\S]*)$/, translation: '选择用于替换 {path} 的文件' },
    { pattern: /^Delete (?<path>[\s\S]*?) from (?<website>[\s\S]*?)\? This removes the served file from the teamserver\.$/, translation: '从 {website} 删除 {path}？这将从 teamserver 移除所提供的文件。' },
    { pattern: /^Delete website (?<website>[\s\S]*?) and all of its content\? This cannot be undone\.$/, translation: '删除网站 {website} 及其全部内容？此操作无法撤销。' },
    { pattern: /^Unable to create website: (?<error>[\s\S]*)$/, translation: match => `无法创建网站：${translateApplicationError(match.groups.error)}` },
    { pattern: /^Unable to add content: (?<error>[\s\S]*)$/, translation: match => `无法添加内容：${translateApplicationError(match.groups.error)}` },
    { pattern: /^Unable to replace content: (?<error>[\s\S]*)$/, translation: match => `无法替换内容：${translateApplicationError(match.groups.error)}` },
    { pattern: /^Unable to delete content: (?<error>[\s\S]*)$/, translation: match => `无法删除内容：${translateApplicationError(match.groups.error)}` },
    { pattern: /^Unable to delete website: (?<error>[\s\S]*)$/, translation: match => `无法删除网站：${translateApplicationError(match.groups.error)}` },
    { pattern: /^Remove (?<count>\d+) dead agents? from the server\?$/, translation: '从服务器移除 {count} 个失活主机？' },
    { pattern: /^Removed (?<count>\d+) dead agents?$/, translation: '已移除 {count} 个失活主机' },
    { pattern: /^(?<removed>\d+) removed; (?<failed>\d+) failed to remove$/, translation: '已移除 {removed} 个，{failed} 个移除失败' },
    { pattern: /^Delete build (?<name>[\s\S]*)\?$/, translation: '删除构建 {name}？' },
    { pattern: /^Deleted build (?<name>[\s\S]*)$/, translation: '已删除构建 {name}' },
    { pattern: /^Delete failed: (?<error>[\s\S]*)$/, translation: '删除失败：{error}' },
    { pattern: /^Regenerate failed: (?<error>[\s\S]*)$/, translation: '重新生成失败：{error}' },
    { pattern: /^(?<type>MTLS|HTTP|HTTPS|DNS) started on :(?<port>.*)$/, translation: '{type} 已在 :{port} 上启动' },
    { pattern: /^\[OK\] Build created: (?<name>.*)$/, translation: '[OK] 构建已创建：{name}' },
    { pattern: /^Built (?<date>.*)$/, translation: '构建时间：{date}' },
    { pattern: /^Sliver GUI(?<version>.*?) · Made by Raj Kumar Mullapudi$/, translation: 'Sliver GUI{version} · 作者：Raj Kumar Mullapudi' },
    { pattern: /^📁 Files: (?<id>.*)$/, translation: '📁 文件：{id}' },
    { pattern: /^(?<ext>[A-Z0-9+#]+) File$/, translation: '{ext} 文件' },
    { pattern: /^Downloaded: (?<path>[\s\S]*)$/, translation: '已下载：{path}' },
    { pattern: /^Download failed: (?<error>[\s\S]*)$/, translation: '下载失败：{error}' },
    { pattern: /^Copy failed: (?<error>[\s\S]*)$/, translation: '复制失败：{error}' },
    { pattern: /^Read failed: (?<error>[\s\S]*)$/, translation: '读取文件失败：{error}' },
    { pattern: /^Renamed: (?<name>[\s\S]*)$/, translation: '已重命名为：{name}' },
    { pattern: /^Uploaded: (?<name>[\s\S]*)$/, translation: '已上传：{name}' },
    { pattern: /^Upload failed: (?<error>[\s\S]*)$/, translation: '上传失败：{error}' },
    { pattern: /^Folder created: (?<name>[\s\S]*)$/, translation: '已创建文件夹：{name}' },
    { pattern: /^Create folder failed: (?<error>[\s\S]*)$/, translation: '创建文件夹失败：{error}' },
    { pattern: /^Text file created: (?<name>[\s\S]*)$/, translation: '已创建文本文件：{name}' },
    { pattern: /^Create text file failed: (?<error>[\s\S]*)$/, translation: '创建文本文件失败：{error}' },
    { pattern: /^Delete '(?<name>[\s\S]*)'\?$/, translation: "确定删除“{name}”吗？" },
    { pattern: /^Deleted: (?<name>[\s\S]*)$/, translation: '已删除：{name}' },
    { pattern: /^(?<count>\d+) items$/, translation: '{count} 项' },
    { pattern: /^(?<count>\d+) drives$/, translation: '{count} 个驱动器' },
    { pattern: /^(?<dirs>\d+) folders, (?<files>\d+) files$/, translation: '{dirs} 个文件夹，{files} 个文件' },
    { pattern: /^⚙️ Procs: (?<id>.*)$/, translation: '⚙️ 进程：{id}' },
    { pattern: /^(?<count>\d+) processes$/, translation: '{count} 个进程' },
    { pattern: /^(?<visible>\d+) \/ (?<total>\d+) processes$/, translation: '{visible} / {total} 个进程' },
    { pattern: /^Selected: PID (?<pid>.*?) — (?<executable>[\s\S]*)$/, translation: '已选择：PID {pid} — {executable}' },
    { pattern: /^Kill PID (?<pid>.*)\?$/, translation: '终止 PID {pid}？' },
    { pattern: /^Killed PID (?<pid>.*)$/, translation: '已终止 PID {pid}' },
    { pattern: /^Migrate into PID (?<pid>.*?) — use 'migrate (?<commandPid>.*?) <profile>' in console$/, translation: "迁移到 PID {pid} — 请在控制台中使用 'migrate {commandPid} <profile>'" },
    { pattern: /^(?<count>\d+) IOC\(s\) tracked$/, translation: '已跟踪 {count} 个 IOC' },
    { pattern: /^# Error generating report\n\n(?<error>[\s\S]*)$/, translation: '# 生成报告时出错\n\n{error}' },
    { pattern: /^Loaded: (?<name>[\s\S]*)$/, translation: '已加载：{name}' },
    appError(/^file dialog error: (?<error>[\s\S]*)$/, match => `文件对话框错误：${match.groups.error}`),
    appError(/^decode: (?<error>[\s\S]*)$/, match => `解码失败：${match.groups.error}`),
    appError(/^read local file: (?<error>[\s\S]*)$/, match => `读取本地文件失败：${match.groups.error}`),
    appError(/^write local file: (?<error>[\s\S]*)$/, match => `写入本地文件失败：${match.groups.error}`),
    appError(/^no stored build for (?<name>[\s\S]*)$/, match => `没有已保存的构建 ${match.groups.name}`),
    appError(/^(?<path>[\s\S]*?) is a directory — loot a single file$/, match => `${match.groups.path} 是目录，请仅收集单个文件`),
    appError(/^(?<path>[\s\S]*?) is a directory$/, match => `${match.groups.path} 是目录`),
    appError(/^profile (?<name>.*?) has no config$/, match => `配置 ${match.groups.name} 没有配置内容`),
    appError(/^profile (?<name>.*?) has no C2 URL$/, match => `配置 ${match.groups.name} 没有 C2 URL`),
    appError(/^implant profile (?<name>.*?) not found — create one in the Profiles panel first$/, match => `未找到植入体配置 ${match.groups.name}，请先在“配置”面板中创建`),
    appError(/^invalid profile JSON: (?<error>[\s\S]*)$/, match => `配置 JSON 无效：${translateApplicationError(match.groups.error)}`),
    appError(/^a C2 URL is required \(select a listener or enter one\)$/, () => 'C2 URL 不能为空（请选择监听器或手动输入）'),
    appError(/^a build named (?<name>.*?) already exists — delete it in the Builds panel or choose another name$/, match => `同名构建 ${match.groups.name} 已存在 — 请在“构建”面板中删除，或选择其他名称`),
    appError(/^build name keeps colliding after several tries — the teamserver may derive the build name from the config; delete old builds in the Builds panel and retry: (?<error>[\s\S]*)$/, match => `构建名称多次冲突，teamserver 可能根据配置生成名称；请在“构建”面板中删除旧构建后重试：${match.groups.error}`),

    // Application-owned binding errors. Optional console prefixes are handled
    // here before the generic raw-error wrappers below.
    appError(/^application context not initialized$/, () => '应用上下文尚未初始化'),
    appError(/^save cancelled$/, () => '已取消保存'),
    appError(/^upload cancelled$/, () => '已取消上传'),
    appError(/^selection cancelled$/, () => '已取消选择'),
    appError(/^not connected to a teamserver$/, () => '尚未连接到 teamserver'),
    appError(/^this loot item has no file content$/, () => '此战利品条目没有文件内容'),
    appError(/^server returned an empty build$/, () => '服务器返回了空构建'),
    appError(/^profile name is required$/, () => '配置名称不能为空'),
    appError(/^a C2 URL is required$/, () => 'C2 URL 不能为空'),
    appError(/^profile must have a "name"$/, () => '配置必须包含 "name" 字段'),
    appError(/^a SOCKS5 proxy is already running for this session$/, () => '此会话已在运行 SOCKS5 代理'),
    appError(/^no SOCKS5 proxy running for this session$/, () => '此会话没有正在运行的 SOCKS5 代理'),
    appError(/^listen on 127\.0\.0\.1:(?<port>\d+): (?<error>[\s\S]*)$/, match => `监听 127.0.0.1:${match.groups.port} 失败：${match.groups.error}`),
    appError(/^no port forward on local port (?<port>\d+)$/, match => `本地端口 ${match.groups.port} 上没有端口转发`),
    appError(/^task queued — will execute on next beacon check-in$/, () => '任务已排队，将在信标下次回连时执行'),
    appError(/^disconnected while waiting$/, () => '等待期间连接已断开'),
    appError(/^poll error: (?<error>[\s\S]*?) — task still queued$/, match => `轮询错误：${match.groups.error} — 任务仍在队列中`),
    appError(/^task (?<state>failed|canceled)$/, match => `任务${match.groups.state === 'failed' ? '失败' : '已取消'}`),
    appError(/^task still pending — beacon has not checked in yet\. It will execute on the next check-in\.$/, () => '任务仍在等待，信标尚未回连；将在下次回连时执行。'),
    appError(/^command queued - waiting for beacon check-in$/, () => '命令已排队，正在等待信标回连'),

    appError(/^package name is required$/, () => '软件包名称不能为空'),
    appError(/^package '(?<name>.*)' not found in armory \(no releases\)$/, match => `在 armory 中未找到软件包 '${match.groups.name}'（没有发布版本）`),
    appError(/^package '(?<name>.*)' is not installed$/, match => `软件包 '${match.groups.name}' 尚未安装`),
    appError(/^create request: (?<error>[\s\S]*)$/, match => `创建请求失败：${match.groups.error}`),
    appError(/^fetch armory index: (?<error>[\s\S]*)$/, match => `获取 armory 索引失败：${match.groups.error}`),
    appError(/^armory index returned HTTP (?<status>\d+)$/, match => `armory 索引返回 HTTP ${match.groups.status}`),
    appError(/^parse armory index: (?<error>[\s\S]*)$/, match => `解析 armory 索引失败：${match.groups.error}`),
    appError(/^create release request: (?<error>[\s\S]*)$/, match => `创建发布版本请求失败：${match.groups.error}`),
    appError(/^fetch release: (?<error>[\s\S]*)$/, match => `获取发布版本失败：${match.groups.error}`),
    appError(/^GitHub API returned HTTP (?<status>\d+) for (?<name>.*)$/, match => `GitHub API 为 ${match.groups.name} 返回 HTTP ${match.groups.status}`),
    appError(/^parse release: (?<error>[\s\S]*)$/, match => `解析发布版本失败：${match.groups.error}`),
    appError(/^no compatible asset found for (?<goos>[^/]+)\/(?<goarch>\S+) in (?<name>\S+) release (?<release>.*)$/, match => `在软件包 ${match.groups.name} 的发布版本 ${match.groups.release} 中，没有适用于 ${match.groups.goos}/${match.groups.goarch} 的兼容资产`),
    appError(/^create download request: (?<error>[\s\S]*)$/, match => `创建下载请求失败：${match.groups.error}`),
    appError(/^download asset: (?<error>[\s\S]*)$/, match => `下载资产失败：${match.groups.error}`),
    appError(/^asset download returned HTTP (?<status>\d+)$/, match => `资产下载返回 HTTP ${match.groups.status}`),
    appError(/^create install dir: (?<error>[\s\S]*)$/, match => `创建安装目录失败：${match.groups.error}`),
    appError(/^extract package: (?<error>[\s\S]*)$/, match => `解压软件包失败：${translateApplicationError(match.groups.error)}`),
    appError(/^gzip reader: (?<error>[\s\S]*)$/, match => `读取 gzip 失败：${match.groups.error}`, true),
    appError(/^tar read: (?<error>[\s\S]*)$/, match => `读取 tar 失败：${match.groups.error}`, true),
    appError(/^zip-slip detected: (?<path>[\s\S]*)$/, match => `检测到 zip-slip：${match.groups.path}`, true),
    appError(/^mkdir parent (?<details>[\s\S]*)$/, match => `创建父目录失败：${match.groups.details}`, true),
    appError(/^mkdir (?<details>[\s\S]*)$/, match => `创建目录失败：${match.groups.details}`, true),
    appError(/^create (?<details>[\s\S]*)$/, match => `创建失败：${match.groups.details}`, true),
    appError(/^write (?<details>[\s\S]*)$/, match => `写入失败：${match.groups.details}`, true),

    appError(/^parse manifest: (?<error>[\s\S]*)$/, match => `解析扩展清单失败：${match.groups.error}`, true),
    appError(/^read (?<details>[\s\S]*)$/, match => `读取文件失败：${match.groups.details}`, true),
    appError(/^extension file is empty: (?<path>[\s\S]*)$/, match => `扩展文件为空：${match.groups.path}`, true),
    appError(/^no extensions installed \((?<dir>[\s\S]*)\)$/, match => `尚未安装扩展（${match.groups.dir}）`),
    appError(/^extension command (?<command>.*?) not found in (?<dir>[\s\S]*)$/, match => `在 ${match.groups.dir} 中未找到扩展命令 ${match.groups.command}`),
    appError(/^missing required argument (?<name>.*?) \((?<type>[^)]*)\)$/, match => `缺少必需参数 ${match.groups.name}（${match.groups.type}）`),
    appError(/^arg (?<name>.*?) must be an integer$/, match => `参数 ${match.groups.name} 必须是整数`),
    appError(/^arg (?<name>.*?): read file (?<details>[\s\S]*)$/, match => `参数 ${match.groups.name}：读取文件失败：${match.groups.details}`),
    appError(/^unsupported argument type (?<type>[\s\S]*)$/, match => `不支持的参数类型 ${match.groups.type}`),
    appError(/^extension (?<name>.*?) has no binary for (?<goos>[^/]+)\/(?<goarch>[\s\S]*)$/, match => `扩展 ${match.groups.name} 没有适用于 ${match.groups.goos}/${match.groups.goarch} 的二进制文件`),
    appError(/^register extension: (?<error>[\s\S]*)$/, match => `注册扩展失败：${translateApplicationError(match.groups.error)}`),
    appError(/^BOF (?<name>.*?) has no depends_on \(coff-loader\) in its manifest$/, match => `BOF ${match.groups.name} 的清单中没有 depends_on（coff-loader）`),
    appError(/^load dependency (?<name>.*?): (?<error>[\s\S]*)$/, match => `加载依赖 ${match.groups.name} 失败：${translateApplicationError(match.groups.error)}`),
    appError(/^dependency (?<name>.*?) not installed \((?<path>[\s\S]*)\)$/, match => `依赖 ${match.groups.name} 尚未安装（${match.groups.path}）`, true),
    appError(/^dependency (?<name>.*?) has no commands$/, match => `依赖 ${match.groups.name} 没有命令`, true),
    appError(/^dependency (?<name>.*?) has no binary for (?<goos>[^/]+)\/(?<goarch>[\s\S]*)$/, match => `依赖 ${match.groups.name} 没有适用于 ${match.groups.goos}/${match.groups.goarch} 的二进制文件`, true),
    appError(/^session not found$/, () => '未找到会话'),
    appError(/^shell (?<id>[\s\S]*?) not found$/, match => `未找到 shell ${match.groups.id}`),

    // Generic GUI wrappers last: unmatched backend/server text stays verbatim.
    { pattern: /^Error: (?<error>[\s\S]*)$/, translation: '错误：{error}' },
    { pattern: /^\[error\] (?<error>[\s\S]*)$/, translation: '[错误] {error}' },
    { pattern: /^\[ERROR\] (?<error>[\s\S]*)$/, translation: '[错误] {error}' },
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
        if (!entry.nestedOnly) patterns.push(entry);
      }
    });
  }

  function isExcluded(element, selector) {
    return !!(element && element.nodeType === 1 &&
      ((element.closest && element.closest(selector)) ||
        (element.matches && element.matches(selector))));
  }

  function renderText(node) {
    if (!node || node.nodeType !== 3 || isExcluded(node.parentNode, excludedTextSelector)) return;
    const current = node.nodeValue;
    const cached = textCache.get(node);
    const source = cached && current === cached.emitted ? cached.source : current;
    const emitted = language === 'zh-CN' ? translate(source) : source;
    if (current !== emitted) node.nodeValue = emitted;
    textCache.set(node, { source, emitted });
  }

  function renderAttributes(element) {
    if (!element || element.nodeType !== 1 || isExcluded(element, excludedAttributeSelector)) return;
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
    if (root.nodeType === 1) renderAttributes(root);
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
      acceptNode(node) {
        if (node.nodeType === 3) return isExcluded(node.parentNode, excludedTextSelector) ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT;
        if (isExcluded(node, 'script,style,[data-no-i18n],.console-out .out,.console-out .cmd')) return NodeFilter.FILTER_REJECT;
        return NodeFilter.FILTER_ACCEPT;
      },
    });
    let node;
    while ((node = walker.nextNode())) {
      if (node.nodeType === 3) renderText(node);
      else renderAttributes(node);
    }
  }

  function syncBackendLanguage() {
    const requested = language;
    const version = ++backendSyncVersion;
    backendSyncQueue = backendSyncQueue.catch(() => {}).then(async () => {
      if (version !== backendSyncVersion) return;
      const setBackendLanguage = window.go?.main?.App?.SetLanguage;
      if (typeof setBackendLanguage !== 'function') return;
      await setBackendLanguage.call(window.go.main.App, requested);
    }).catch(() => {});
    return backendSyncQueue;
  }

  function setLanguage(next, options = {}) {
    if (next !== 'en' && next !== 'zh-CN') return backendSyncQueue;
    language = next;
    try { localStorage.setItem(STORAGE_KEY, next); } catch (e) {}
    const synced = options.syncBackend === false ? backendSyncQueue : syncBackendLanguage();
    if (document.documentElement) document.documentElement.lang = next;
    const selector = document.getElementById('language-selector');
    if (selector) selector.value = next;
    scan(document);
    return synced;
  }

  function init() {
    if (initialized) return;
    initialized = true;
    syncBackendLanguage();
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

  return { getLanguage: () => language, setLanguage, whenLanguageSynced: () => backendSyncQueue, translate, addTranslations, addPatterns };
})();
