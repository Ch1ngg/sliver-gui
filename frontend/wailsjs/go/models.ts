export namespace main {
	
	export class AgentIPs {
	    internalIP: string;
	    externalIP: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentIPs(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.internalIP = source["internalIP"];
	        this.externalIP = source["externalIP"];
	        this.error = source["error"];
	    }
	}
	export class ArmoryBundle {
	    id: string;
	    sourceId: string;
	    sourceName: string;
	    name: string;
	    packages: string[];
	    installed: number;
	    updateCount: number;
	
	    static createFrom(source: any = {}) {
	        return new ArmoryBundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.sourceId = source["sourceId"];
	        this.sourceName = source["sourceName"];
	        this.name = source["name"];
	        this.packages = source["packages"];
	        this.installed = source["installed"];
	        this.updateCount = source["updateCount"];
	    }
	}
	export class ArmoryTarget {
	    os: string;
	    arch: string;
	
	    static createFrom(source: any = {}) {
	        return new ArmoryTarget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.os = source["os"];
	        this.arch = source["arch"];
	    }
	}
	export class ArmoryInstalled {
	    id: string;
	    name: string;
	    directory: string;
	    kind: string;
	    version: string;
	    description: string;
	    originalAuthor?: string;
	    extensionAuthor?: string;
	    commandNames: string[];
	    targets: ArmoryTarget[];
	    repoUrl: string;
	    installPath: string;
	    packageId?: string;
	    updateAvailable: boolean;
	    sourceName?: string;
	
	    static createFrom(source: any = {}) {
	        return new ArmoryInstalled(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.directory = source["directory"];
	        this.kind = source["kind"];
	        this.version = source["version"];
	        this.description = source["description"];
	        this.originalAuthor = source["originalAuthor"];
	        this.extensionAuthor = source["extensionAuthor"];
	        this.commandNames = source["commandNames"];
	        this.targets = this.convertValues(source["targets"], ArmoryTarget);
	        this.repoUrl = source["repoUrl"];
	        this.installPath = source["installPath"];
	        this.packageId = source["packageId"];
	        this.updateAvailable = source["updateAvailable"];
	        this.sourceName = source["sourceName"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ArmoryPackage {
	    id: string;
	    sourceId: string;
	    sourceName: string;
	    name: string;
	    commandName: string;
	    commandNames: string[];
	    repoUrl: string;
	    publicKey: string;
	    kind: string;
	    version: string;
	    description: string;
	    originalAuthor?: string;
	    extensionAuthor?: string;
	    targets: ArmoryTarget[];
	    installed: boolean;
	    installedId?: string;
	    installedVersion?: string;
	    updateAvailable: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ArmoryPackage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.sourceId = source["sourceId"];
	        this.sourceName = source["sourceName"];
	        this.name = source["name"];
	        this.commandName = source["commandName"];
	        this.commandNames = source["commandNames"];
	        this.repoUrl = source["repoUrl"];
	        this.publicKey = source["publicKey"];
	        this.kind = source["kind"];
	        this.version = source["version"];
	        this.description = source["description"];
	        this.originalAuthor = source["originalAuthor"];
	        this.extensionAuthor = source["extensionAuthor"];
	        this.targets = this.convertValues(source["targets"], ArmoryTarget);
	        this.installed = source["installed"];
	        this.installedId = source["installedId"];
	        this.installedVersion = source["installedVersion"];
	        this.updateAvailable = source["updateAvailable"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ArmorySource {
	    id: string;
	    name: string;
	    repoUrl: string;
	    publicKey: string;
	    enabled: boolean;
	    hasAuthorization: boolean;
	    hasAuthorizationCommand: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ArmorySource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.repoUrl = source["repoUrl"];
	        this.publicKey = source["publicKey"];
	        this.enabled = source["enabled"];
	        this.hasAuthorization = source["hasAuthorization"];
	        this.hasAuthorizationCommand = source["hasAuthorizationCommand"];
	        this.error = source["error"];
	    }
	}
	export class ArmorySnapshot {
	    rootPath: string;
	    sources: ArmorySource[];
	    installed: ArmoryInstalled[];
	    packages: ArmoryPackage[];
	    bundles: ArmoryBundle[];
	    refreshedAt?: string;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new ArmorySnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rootPath = source["rootPath"];
	        this.sources = this.convertValues(source["sources"], ArmorySource);
	        this.installed = this.convertValues(source["installed"], ArmoryInstalled);
	        this.packages = this.convertValues(source["packages"], ArmoryPackage);
	        this.bundles = this.convertValues(source["bundles"], ArmoryBundle);
	        this.refreshedAt = source["refreshedAt"];
	        this.warnings = source["warnings"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ArmorySourceInput {
	    id: string;
	    name: string;
	    repoUrl: string;
	    publicKey: string;
	    enabled: boolean;
	    authorization: string;
	
	    static createFrom(source: any = {}) {
	        return new ArmorySourceInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.repoUrl = source["repoUrl"];
	        this.publicKey = source["publicKey"];
	        this.enabled = source["enabled"];
	        this.authorization = source["authorization"];
	    }
	}
	
	export class AssemblyResult {
	    output: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AssemblyResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.output = source["output"];
	        this.error = source["error"];
	    }
	}
	export class BeaconTaskResult {
	    taskId: string;
	    status: string;
	    stdout: string;
	    stderr: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new BeaconTaskResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.taskId = source["taskId"];
	        this.status = source["status"];
	        this.stdout = source["stdout"];
	        this.stderr = source["stderr"];
	        this.error = source["error"];
	    }
	}
	export class BeaconTaskView {
	    id: string;
	    state: string;
	    description: string;
	    createdAt: string;
	    completedAt: string;
	    response: string;
	
	    static createFrom(source: any = {}) {
	        return new BeaconTaskView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.state = source["state"];
	        this.description = source["description"];
	        this.createdAt = source["createdAt"];
	        this.completedAt = source["completedAt"];
	        this.response = source["response"];
	    }
	}
	export class BeaconView {
	    id: string;
	    name: string;
	    hostname: string;
	    username: string;
	    os: string;
	    arch: string;
	    transport: string;
	    remoteAddress: string;
	    pid: number;
	    interval: number;
	    jitter: number;
	    lastCheckin: string;
	    nextCheckin: string;
	    isDead: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BeaconView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.hostname = source["hostname"];
	        this.username = source["username"];
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.transport = source["transport"];
	        this.remoteAddress = source["remoteAddress"];
	        this.pid = source["pid"];
	        this.interval = source["interval"];
	        this.jitter = source["jitter"];
	        this.lastCheckin = source["lastCheckin"];
	        this.nextCheckin = source["nextCheckin"];
	        this.isDead = source["isDead"];
	    }
	}
	export class BuildInfo {
	    version: string;
	    gitCommit: string;
	    buildDate: string;
	
	    static createFrom(source: any = {}) {
	        return new BuildInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.gitCommit = source["gitCommit"];
	        this.buildDate = source["buildDate"];
	    }
	}
	export class BuildView {
	    name: string;
	    goos: string;
	    goarch: string;
	    format: string;
	    debug: boolean;
	    mode: string;
	    c2Urls: string[];
	    staged: boolean;
	    resourceId: number;
	
	    static createFrom(source: any = {}) {
	        return new BuildView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.format = source["format"];
	        this.debug = source["debug"];
	        this.mode = source["mode"];
	        this.c2Urls = source["c2Urls"];
	        this.staged = source["staged"];
	        this.resourceId = source["resourceId"];
	    }
	}
	export class BuilderView {
	    name: string;
	    operatorName: string;
	    goos: string;
	    goarch: string;
	    templates: string;
	
	    static createFrom(source: any = {}) {
	        return new BuilderView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.operatorName = source["operatorName"];
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.templates = source["templates"];
	    }
	}
	export class C2ProfileView {
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new C2ProfileView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	    }
	}
	export class CanaryView {
	    domain: string;
	    implantName: string;
	    triggered: boolean;
	    count: number;
	    latest: string;
	
	    static createFrom(source: any = {}) {
	        return new CanaryView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domain = source["domain"];
	        this.implantName = source["implantName"];
	        this.triggered = source["triggered"];
	        this.count = source["count"];
	        this.latest = source["latest"];
	    }
	}
	export class CertView {
	    cn: string;
	    type: string;
	    keyAlgorithm: string;
	    validStart: string;
	    validExpiry: string;
	    created: string;
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new CertView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cn = source["cn"];
	        this.type = source["type"];
	        this.keyAlgorithm = source["keyAlgorithm"];
	        this.validStart = source["validStart"];
	        this.validExpiry = source["validExpiry"];
	        this.created = source["created"];
	        this.id = source["id"];
	    }
	}
	export class CertificatePairSelection {
	    token: string;
	    certificateName: string;
	    keyName: string;
	
	    static createFrom(source: any = {}) {
	        return new CertificatePairSelection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.token = source["token"];
	        this.certificateName = source["certificateName"];
	        this.keyName = source["keyName"];
	    }
	}
	export class CompilerTargetView {
	    goos: string;
	    goarch: string;
	    format: string;
	
	    static createFrom(source: any = {}) {
	        return new CompilerTargetView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.format = source["format"];
	    }
	}
	export class CompilerView {
	    goos: string;
	    goarch: string;
	    targets: CompilerTargetView[];
	    crossCompilers: string[];
	
	    static createFrom(source: any = {}) {
	        return new CompilerView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.targets = this.convertValues(source["targets"], CompilerTargetView);
	        this.crossCompilers = source["crossCompilers"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ConnectResult {
	    connected: boolean;
	    operatorName: string;
	    teamserver: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.operatorName = source["operatorName"];
	        this.teamserver = source["teamserver"];
	        this.error = source["error"];
	    }
	}
	export class CredView {
	    id: string;
	    username: string;
	    plaintext: string;
	    hash: string;
	    cracked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CredView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.username = source["username"];
	        this.plaintext = source["plaintext"];
	        this.hash = source["hash"];
	        this.cracked = source["cracked"];
	    }
	}
	export class EnvVar {
	    key: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new EnvVar(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	    }
	}
	export class ExecResult {
	    stdout: string;
	    stderr: string;
	    status: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExecResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stdout = source["stdout"];
	        this.stderr = source["stderr"];
	        this.status = source["status"];
	        this.error = source["error"];
	    }
	}
	export class ExecuteChildView {
	    pid: number;
	    path: string;
	    args: string[];
	    state: string;
	    exitCode: number;
	    started: string;
	    stdout: string;
	    stderr: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExecuteChildView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.path = source["path"];
	        this.args = source["args"];
	        this.state = source["state"];
	        this.exitCode = source["exitCode"];
	        this.started = source["started"];
	        this.stdout = source["stdout"];
	        this.stderr = source["stderr"];
	        this.error = source["error"];
	    }
	}
	export class ExtCommandView {
	    command: string;
	    extension: string;
	    version: string;
	    author: string;
	    help: string;
	    isBof: boolean;
	    args: string;
	    manifestPath: string;
	
	    static createFrom(source: any = {}) {
	        return new ExtCommandView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.extension = source["extension"];
	        this.version = source["version"];
	        this.author = source["author"];
	        this.help = source["help"];
	        this.isBof = source["isBof"];
	        this.args = source["args"];
	        this.manifestPath = source["manifestPath"];
	    }
	}
	export class FileEntry {
	    name: string;
	    isDir: boolean;
	    size: number;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.mode = source["mode"];
	    }
	}
	export class FileBrowserResult {
	    path: string;
	    files: FileEntry[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new FileBrowserResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.files = this.convertValues(source["files"], FileEntry);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FileRoot {
	    name: string;
	    path: string;
	    label: string;
	    fileSystem: string;
	    freeSpace: number;
	
	    static createFrom(source: any = {}) {
	        return new FileRoot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.label = source["label"];
	        this.fileSystem = source["fileSystem"];
	        this.freeSpace = source["freeSpace"];
	    }
	}
	export class FileBrowserRootsResult {
	    os: string;
	    roots: FileRoot[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new FileBrowserRootsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.os = source["os"];
	        this.roots = this.convertValues(source["roots"], FileRoot);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class FileInfo {
	    name: string;
	    isDir: boolean;
	    size: number;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new FileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.mode = source["mode"];
	    }
	}
	
	export class ShellcodeOptions {
	    compress?: boolean;
	    entropy: number;
	    exitOption: number;
	    bypass: number;
	    headers: number;
	    runInThread: boolean;
	    unicode: boolean;
	    originalEntryPoint: number;
	
	    static createFrom(source: any = {}) {
	        return new ShellcodeOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.compress = source["compress"];
	        this.entropy = source["entropy"];
	        this.exitOption = source["exitOption"];
	        this.bypass = source["bypass"];
	        this.headers = source["headers"];
	        this.runInThread = source["runInThread"];
	        this.unicode = source["unicode"];
	        this.originalEntryPoint = source["originalEntryPoint"];
	    }
	}
	export class GenerateRequest {
	    name: string;
	    goos: string;
	    goarch: string;
	    format: string;
	    c2Url: string;
	    debug: boolean;
	    beacon: boolean;
	    interval: number;
	    jitter: number;
	    timingSet: boolean;
	    templateName: string;
	    connectionStrategy: string;
	    reconnectSeconds?: number;
	    pollTimeoutSeconds?: number;
	    maxConnectionErrors?: number;
	    evasion: boolean;
	    obfuscateSymbols?: boolean;
	    netGo?: boolean;
	    runAtLoad: boolean;
	    exports: string;
	    canaryDomains: string;
	    httpC2Profile: string;
	    wgPeerTunIp: string;
	    wgKeyExchangePort?: number;
	    wgTcpCommsPort?: number;
	    limitDomainJoined: boolean;
	    limitDatetime: string;
	    limitHostname: string;
	    limitUsername: string;
	    limitFileExists: string;
	    limitLocale: string;
	    shellcode?: ShellcodeOptions;
	
	    static createFrom(source: any = {}) {
	        return new GenerateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.format = source["format"];
	        this.c2Url = source["c2Url"];
	        this.debug = source["debug"];
	        this.beacon = source["beacon"];
	        this.interval = source["interval"];
	        this.jitter = source["jitter"];
	        this.timingSet = source["timingSet"];
	        this.templateName = source["templateName"];
	        this.connectionStrategy = source["connectionStrategy"];
	        this.reconnectSeconds = source["reconnectSeconds"];
	        this.pollTimeoutSeconds = source["pollTimeoutSeconds"];
	        this.maxConnectionErrors = source["maxConnectionErrors"];
	        this.evasion = source["evasion"];
	        this.obfuscateSymbols = source["obfuscateSymbols"];
	        this.netGo = source["netGo"];
	        this.runAtLoad = source["runAtLoad"];
	        this.exports = source["exports"];
	        this.canaryDomains = source["canaryDomains"];
	        this.httpC2Profile = source["httpC2Profile"];
	        this.wgPeerTunIp = source["wgPeerTunIp"];
	        this.wgKeyExchangePort = source["wgKeyExchangePort"];
	        this.wgTcpCommsPort = source["wgTcpCommsPort"];
	        this.limitDomainJoined = source["limitDomainJoined"];
	        this.limitDatetime = source["limitDatetime"];
	        this.limitHostname = source["limitHostname"];
	        this.limitUsername = source["limitUsername"];
	        this.limitFileExists = source["limitFileExists"];
	        this.limitLocale = source["limitLocale"];
	        this.shellcode = this.convertValues(source["shellcode"], ShellcodeOptions);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GenerateResult {
	    file: string;
	    name: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.name = source["name"];
	        this.error = source["error"];
	    }
	}
	export class GeoIPLocation {
	    ip: string;
	    kind: string;
	    found: boolean;
	    country?: string;
	    countryCode?: string;
	    region?: string;
	    regionCode?: string;
	    city?: string;
	    latitude?: number;
	    longitude?: number;
	    timezone?: string;
	
	    static createFrom(source: any = {}) {
	        return new GeoIPLocation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.kind = source["kind"];
	        this.found = source["found"];
	        this.country = source["country"];
	        this.countryCode = source["countryCode"];
	        this.region = source["region"];
	        this.regionCode = source["regionCode"];
	        this.city = source["city"];
	        this.latitude = source["latitude"];
	        this.longitude = source["longitude"];
	        this.timezone = source["timezone"];
	    }
	}
	export class GeoIPStatus {
	    configured: boolean;
	    available: boolean;
	    path?: string;
	    source: string;
	    databaseType?: string;
	    buildTime?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new GeoIPStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configured = source["configured"];
	        this.available = source["available"];
	        this.path = source["path"];
	        this.source = source["source"];
	        this.databaseType = source["databaseType"];
	        this.buildTime = source["buildTime"];
	        this.error = source["error"];
	    }
	}
	export class HTTPC2ProfileFile {
	    name: string;
	    profileJson: string;
	
	    static createFrom(source: any = {}) {
	        return new HTTPC2ProfileFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.profileJson = source["profileJson"];
	    }
	}
	export class HTTPC2View {
	    name: string;
	    id: string;
	    created: number;
	
	    static createFrom(source: any = {}) {
	        return new HTTPC2View(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.id = source["id"];
	        this.created = source["created"];
	    }
	}
	export class HTTPStagingView {
	    name: string;
	    resourceId: number;
	    urls: string[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new HTTPStagingView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.resourceId = source["resourceId"];
	        this.urls = source["urls"];
	        this.error = source["error"];
	    }
	}
	export class HostIOCView {
	    id: string;
	    path: string;
	    fileHash: string;
	
	    static createFrom(source: any = {}) {
	        return new HostIOCView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.path = source["path"];
	        this.fileHash = source["fileHash"];
	    }
	}
	export class HostView {
	    id: string;
	    hostname: string;
	    os: string;
	    uuid: string;
	    locale: string;
	    firstSeen: string;
	    iocs: HostIOCView[];
	
	    static createFrom(source: any = {}) {
	        return new HostView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.hostname = source["hostname"];
	        this.os = source["os"];
	        this.uuid = source["uuid"];
	        this.locale = source["locale"];
	        this.firstSeen = source["firstSeen"];
	        this.iocs = this.convertValues(source["iocs"], HostIOCView);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class IOCEntry {
	    id: number;
	    timestamp: string;
	    host: string;
	    type: string;
	    path: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new IOCEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.host = source["host"];
	        this.type = source["type"];
	        this.path = source["path"];
	        this.detail = source["detail"];
	    }
	}
	export class JobView {
	    id: number;
	    name: string;
	    description: string;
	    protocol: string;
	    port: number;
	    domains: string[];
	    profileName: string;
	
	    static createFrom(source: any = {}) {
	        return new JobView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.protocol = source["protocol"];
	        this.port = source["port"];
	        this.domains = source["domains"];
	        this.profileName = source["profileName"];
	    }
	}
	export class KillChainState {
	    recon: boolean;
	    access: boolean;
	    privesc: boolean;
	    lateral: boolean;
	    domainAdmin: boolean;
	    persistence: boolean;
	    lastUpdate: string;
	
	    static createFrom(source: any = {}) {
	        return new KillChainState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.recon = source["recon"];
	        this.access = source["access"];
	        this.privesc = source["privesc"];
	        this.lateral = source["lateral"];
	        this.domainAdmin = source["domainAdmin"];
	        this.persistence = source["persistence"];
	        this.lastUpdate = source["lastUpdate"];
	    }
	}
	export class ListenerRequest {
	    kind: string;
	    host: string;
	    port: number;
	    tunnelIp: string;
	    tcpCommsPort: number;
	    keyExchangePort: number;
	    domains: string;
	    canaries: boolean;
	    enforceOtp: boolean;
	    domain: string;
	    website: string;
	    longPollTimeoutSeconds: number;
	    longPollJitterSeconds: number;
	    acme: boolean;
	    randomizeJarm: boolean;
	    certificateToken: string;
	    profileName: string;
	    compression: string;
	    aesKey: string;
	    aesIv: string;
	    rc4Key: string;
	
	    static createFrom(source: any = {}) {
	        return new ListenerRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.tunnelIp = source["tunnelIp"];
	        this.tcpCommsPort = source["tcpCommsPort"];
	        this.keyExchangePort = source["keyExchangePort"];
	        this.domains = source["domains"];
	        this.canaries = source["canaries"];
	        this.enforceOtp = source["enforceOtp"];
	        this.domain = source["domain"];
	        this.website = source["website"];
	        this.longPollTimeoutSeconds = source["longPollTimeoutSeconds"];
	        this.longPollJitterSeconds = source["longPollJitterSeconds"];
	        this.acme = source["acme"];
	        this.randomizeJarm = source["randomizeJarm"];
	        this.certificateToken = source["certificateToken"];
	        this.profileName = source["profileName"];
	        this.compression = source["compression"];
	        this.aesKey = source["aesKey"];
	        this.aesIv = source["aesIv"];
	        this.rc4Key = source["rc4Key"];
	    }
	}
	export class LootContentView {
	    id: string;
	    name: string;
	    fileName: string;
	    type: string;
	    size: number;
	    text: string;
	    binary: boolean;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LootContentView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.fileName = source["fileName"];
	        this.type = source["type"];
	        this.size = source["size"];
	        this.text = source["text"];
	        this.binary = source["binary"];
	        this.truncated = source["truncated"];
	    }
	}
	export class LootView {
	    id: string;
	    name: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new LootView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	    }
	}
	export class LsResult {
	    path: string;
	    files: FileInfo[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new LsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.files = this.convertValues(source["files"], FileInfo);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MonitorProviderView {
	    id: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new MonitorProviderView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	    }
	}
	export class MountView {
	    volume: string;
	    type: string;
	    mountPoint: string;
	    label: string;
	    fileSystem: string;
	    usedSpace: number;
	    freeSpace: number;
	    totalSpace: number;
	
	    static createFrom(source: any = {}) {
	        return new MountView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.volume = source["volume"];
	        this.type = source["type"];
	        this.mountPoint = source["mountPoint"];
	        this.label = source["label"];
	        this.fileSystem = source["fileSystem"];
	        this.usedSpace = source["usedSpace"];
	        this.freeSpace = source["freeSpace"];
	        this.totalSpace = source["totalSpace"];
	    }
	}
	export class NetInterfaceView {
	    name: string;
	    mac: string;
	    ips: string[];
	
	    static createFrom(source: any = {}) {
	        return new NetInterfaceView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.mac = source["mac"];
	        this.ips = source["ips"];
	    }
	}
	export class NetstatEntry {
	    localAddr: string;
	    remoteAddr: string;
	    protocol: string;
	    state: string;
	    pid: number;
	    process: string;
	
	    static createFrom(source: any = {}) {
	        return new NetstatEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.localAddr = source["localAddr"];
	        this.remoteAddr = source["remoteAddr"];
	        this.protocol = source["protocol"];
	        this.state = source["state"];
	        this.pid = source["pid"];
	        this.process = source["process"];
	    }
	}
	export class OperatorView {
	    name: string;
	    online: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OperatorView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.online = source["online"];
	    }
	}
	export class ParsedCredential {
	    username: string;
	    password: string;
	    hash: string;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new ParsedCredential(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.username = source["username"];
	        this.password = source["password"];
	        this.hash = source["hash"];
	        this.source = source["source"];
	    }
	}
	export class PivotNodeView {
	    peerId: number;
	    sessionId: string;
	    name: string;
	    hostname: string;
	    children: PivotNodeView[];
	
	    static createFrom(source: any = {}) {
	        return new PivotNodeView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.peerId = source["peerId"];
	        this.sessionId = source["sessionId"];
	        this.name = source["name"];
	        this.hostname = source["hostname"];
	        this.children = this.convertValues(source["children"], PivotNodeView);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PivotView {
	    id: string;
	    type: string;
	    bindAddress: string;
	
	    static createFrom(source: any = {}) {
	        return new PivotView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.bindAddress = source["bindAddress"];
	    }
	}
	export class PortForwardView {
	    localPort: number;
	    remote: string;
	
	    static createFrom(source: any = {}) {
	        return new PortForwardView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.localPort = source["localPort"];
	        this.remote = source["remote"];
	    }
	}
	export class PrivEntry {
	    name: string;
	    description: string;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PrivEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.enabled = source["enabled"];
	    }
	}
	export class PrivsResult {
	    integrity: string;
	    processName: string;
	    privs: PrivEntry[];
	
	    static createFrom(source: any = {}) {
	        return new PrivsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.integrity = source["integrity"];
	        this.processName = source["processName"];
	        this.privs = this.convertValues(source["privs"], PrivEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProcessEntry {
	    pid: number;
	    ppid: number;
	    executable: string;
	    owner: string;
	    arch: string;
	    sessionID: string;
	
	    static createFrom(source: any = {}) {
	        return new ProcessEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.ppid = source["ppid"];
	        this.executable = source["executable"];
	        this.owner = source["owner"];
	        this.arch = source["arch"];
	        this.sessionID = source["sessionID"];
	    }
	}
	export class ProcessBrowserResult {
	    processes: ProcessEntry[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProcessBrowserResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.processes = this.convertValues(source["processes"], ProcessEntry);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ProcessView {
	    pid: number;
	    ppid: number;
	    executable: string;
	    owner: string;
	    arch: string;
	    cmdLine: string;
	
	    static createFrom(source: any = {}) {
	        return new ProcessView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.ppid = source["ppid"];
	        this.executable = source["executable"];
	        this.owner = source["owner"];
	        this.arch = source["arch"];
	        this.cmdLine = source["cmdLine"];
	    }
	}
	export class ProfileView {
	    name: string;
	    goos: string;
	    goarch: string;
	    format: string;
	    c2Url: string;
	    debug: boolean;
	    beacon: boolean;
	    interval: number;
	    jitter: number;
	    timingSet: boolean;
	    templateName: string;
	    connectionStrategy: string;
	    reconnectSeconds?: number;
	    pollTimeoutSeconds?: number;
	    maxConnectionErrors?: number;
	    evasion: boolean;
	    obfuscateSymbols?: boolean;
	    netGo?: boolean;
	    runAtLoad: boolean;
	    exports: string;
	    canaryDomains: string;
	    httpC2Profile: string;
	    wgPeerTunIp: string;
	    wgKeyExchangePort?: number;
	    wgTcpCommsPort?: number;
	    limitDomainJoined: boolean;
	    limitDatetime: string;
	    limitHostname: string;
	    limitUsername: string;
	    limitFileExists: string;
	    limitLocale: string;
	    shellcode?: ShellcodeOptions;
	
	    static createFrom(source: any = {}) {
	        return new ProfileView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.format = source["format"];
	        this.c2Url = source["c2Url"];
	        this.debug = source["debug"];
	        this.beacon = source["beacon"];
	        this.interval = source["interval"];
	        this.jitter = source["jitter"];
	        this.timingSet = source["timingSet"];
	        this.templateName = source["templateName"];
	        this.connectionStrategy = source["connectionStrategy"];
	        this.reconnectSeconds = source["reconnectSeconds"];
	        this.pollTimeoutSeconds = source["pollTimeoutSeconds"];
	        this.maxConnectionErrors = source["maxConnectionErrors"];
	        this.evasion = source["evasion"];
	        this.obfuscateSymbols = source["obfuscateSymbols"];
	        this.netGo = source["netGo"];
	        this.runAtLoad = source["runAtLoad"];
	        this.exports = source["exports"];
	        this.canaryDomains = source["canaryDomains"];
	        this.httpC2Profile = source["httpC2Profile"];
	        this.wgPeerTunIp = source["wgPeerTunIp"];
	        this.wgKeyExchangePort = source["wgKeyExchangePort"];
	        this.wgTcpCommsPort = source["wgTcpCommsPort"];
	        this.limitDomainJoined = source["limitDomainJoined"];
	        this.limitDatetime = source["limitDatetime"];
	        this.limitHostname = source["limitHostname"];
	        this.limitUsername = source["limitUsername"];
	        this.limitFileExists = source["limitFileExists"];
	        this.limitLocale = source["limitLocale"];
	        this.shellcode = this.convertValues(source["shellcode"], ShellcodeOptions);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RegistryValue {
	    name: string;
	    type: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new RegistryValue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.value = source["value"];
	    }
	}
	export class RportFwdView {
	    id: number;
	    bind: string;
	    forward: string;
	
	    static createFrom(source: any = {}) {
	        return new RportFwdView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.bind = source["bind"];
	        this.forward = source["forward"];
	    }
	}
	export class SSHResult {
	    stdout: string;
	    stderr: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new SSHResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stdout = source["stdout"];
	        this.stderr = source["stderr"];
	        this.error = source["error"];
	    }
	}
	export class SavedConfig {
	    name: string;
	    path: string;
	    operator: string;
	    teamserver: string;
	
	    static createFrom(source: any = {}) {
	        return new SavedConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.operator = source["operator"];
	        this.teamserver = source["teamserver"];
	    }
	}
	export class ScriptParam {
	    name: string;
	    label: string;
	    type: string;
	    required: boolean;
	    default: string;
	    options?: string[];
	    placeholder: string;
	
	    static createFrom(source: any = {}) {
	        return new ScriptParam(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.label = source["label"];
	        this.type = source["type"];
	        this.required = source["required"];
	        this.default = source["default"];
	        this.options = source["options"];
	        this.placeholder = source["placeholder"];
	    }
	}
	export class ScriptInfo {
	    name: string;
	    category: string;
	    description: string;
	    method: string;
	    attck: string;
	    opsec: string;
	    targetOS: string;
	    params: ScriptParam[];
	
	    static createFrom(source: any = {}) {
	        return new ScriptInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.category = source["category"];
	        this.description = source["description"];
	        this.method = source["method"];
	        this.attck = source["attck"];
	        this.opsec = source["opsec"];
	        this.targetOS = source["targetOS"];
	        this.params = this.convertValues(source["params"], ScriptParam);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ScriptResult {
	    success: boolean;
	    output: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ScriptResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.output = source["output"];
	        this.error = source["error"];
	    }
	}
	export class ServiceView {
	    name: string;
	    displayName: string;
	    status: string;
	    startupType: string;
	    binPath: string;
	    account: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new ServiceView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.displayName = source["displayName"];
	        this.status = source["status"];
	        this.startupType = source["startupType"];
	        this.binPath = source["binPath"];
	        this.account = source["account"];
	        this.description = source["description"];
	    }
	}
	export class SessionView {
	    id: string;
	    name: string;
	    hostname: string;
	    username: string;
	    os: string;
	    arch: string;
	    transport: string;
	    remoteAddress: string;
	    lastCheckin: string;
	    pid: number;
	    isDead: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SessionView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.hostname = source["hostname"];
	        this.username = source["username"];
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.transport = source["transport"];
	        this.remoteAddress = source["remoteAddress"];
	        this.lastCheckin = source["lastCheckin"];
	        this.pid = source["pid"];
	        this.isDead = source["isDead"];
	    }
	}
	
	export class StartDNSReq {
	    domains: string[];
	
	    static createFrom(source: any = {}) {
	        return new StartDNSReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domains = source["domains"];
	    }
	}
	export class StartHTTPReq {
	    host: string;
	    port: number;
	    secure: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StartHTTPReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.port = source["port"];
	        this.secure = source["secure"];
	    }
	}
	export class StartListenerResult {
	    job: JobView;
	
	    static createFrom(source: any = {}) {
	        return new StartListenerResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.job = this.convertValues(source["job"], JobView);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StartMTLSReq {
	    host: string;
	    port: number;
	
	    static createFrom(source: any = {}) {
	        return new StartMTLSReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.port = source["port"];
	    }
	}
	export class StartWGReq {
	    port: number;
	    nPort: number;
	    keyPort: number;
	
	    static createFrom(source: any = {}) {
	        return new StartWGReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	        this.nPort = source["nPort"];
	        this.keyPort = source["keyPort"];
	    }
	}
	export class TransferResult {
	    path: string;
	    bytes: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new TransferResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.bytes = source["bytes"];
	        this.error = source["error"];
	    }
	}
	export class VersionInfo {
	    major: number;
	    minor: number;
	    patch: number;
	    commit: string;
	    os: string;
	    arch: string;
	    compiled: string;
	
	    static createFrom(source: any = {}) {
	        return new VersionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.major = source["major"];
	        this.minor = source["minor"];
	        this.patch = source["patch"];
	        this.commit = source["commit"];
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.compiled = source["compiled"];
	    }
	}
	export class WGClientConfigView {
	    serverPubKey: string;
	    clientPrivateKey: string;
	    clientPubKey: string;
	    clientIP: string;
	
	    static createFrom(source: any = {}) {
	        return new WGClientConfigView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverPubKey = source["serverPubKey"];
	        this.clientPrivateKey = source["clientPrivateKey"];
	        this.clientPubKey = source["clientPubKey"];
	        this.clientIP = source["clientIP"];
	    }
	}
	export class WGForwarderView {
	    id: number;
	    localAddr: string;
	    remoteAddr: string;
	
	    static createFrom(source: any = {}) {
	        return new WGForwarderView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.localAddr = source["localAddr"];
	        this.remoteAddr = source["remoteAddr"];
	    }
	}
	export class WGSocksView {
	    id: number;
	    localAddr: string;
	
	    static createFrom(source: any = {}) {
	        return new WGSocksView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.localAddr = source["localAddr"];
	    }
	}
	export class WebsiteContentView {
	    path: string;
	    contentType: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new WebsiteContentView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.contentType = source["contentType"];
	        this.size = source["size"];
	    }
	}
	export class WebsiteDetail {
	    id: string;
	    name: string;
	    contents: WebsiteContentView[];
	
	    static createFrom(source: any = {}) {
	        return new WebsiteDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.contents = this.convertValues(source["contents"], WebsiteContentView);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WebsiteView {
	    id: string;
	    name: string;
	    paths: number;
	
	    static createFrom(source: any = {}) {
	        return new WebsiteView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.paths = source["paths"];
	    }
	}
	export class auditEntry {
	    time: string;
	    operator: string;
	    server: string;
	    action: string;
	    target: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new auditEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.operator = source["operator"];
	        this.server = source["server"];
	        this.action = source["action"];
	        this.target = source["target"];
	        this.detail = source["detail"];
	    }
	}

}

