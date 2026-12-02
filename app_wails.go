package main

import gui "sliver-gui/internal/app"

func (a *App) AddIOC(host, iocType, path, detail string) IOCEntry {
	v0 := a.App.AddIOC(host, iocType, path, detail)
	return convertIOCEntryFromGUI(v0)
}

func (a *App) ArmoryList() ([]ArmoryPackage, error) {
	v0, v1 := a.App.ArmoryList()
	return convertArmoryPackageFromGUISlice(v0), v1
}

func (a *App) ConfirmAndStoreCredentials(creds []ParsedCredential) error {
	return a.App.ConfirmAndStoreCredentials(convertParsedCredentialToGUISlice(creds))
}

func (a *App) Connect(configPath string) ConnectResult {
	v0 := a.App.Connect(configPath)
	return convertConnectResultFromGUI(v0)
}

func (a *App) DownloadFile(sessionID, remotePath string) TransferResult {
	v0 := a.App.DownloadFile(sessionID, remotePath)
	return convertTransferResultFromGUI(v0)
}

func (a *App) DownloadFileTo(sessionID, remotePath, localPath string) TransferResult {
	v0 := a.App.DownloadFileTo(sessionID, remotePath, localPath)
	return convertTransferResultFromGUI(v0)
}

func (a *App) DownloadLoot(lootID string) TransferResult {
	v0 := a.App.DownloadLoot(lootID)
	return convertTransferResultFromGUI(v0)
}

func (a *App) ExecWasmExtension(sessionID, name string, args []string) ExecResult {
	v0 := a.App.ExecWasmExtension(sessionID, name, args)
	return convertExecResultFromGUI(v0)
}

func (a *App) ExecuteAssembly(sessionID, localPath, args string) AssemblyResult {
	v0 := a.App.ExecuteAssembly(sessionID, localPath, args)
	return convertAssemblyResultFromGUI(v0)
}

func (a *App) ExecuteBeaconCommand(beaconID, command string) BeaconTaskResult {
	v0 := a.App.ExecuteBeaconCommand(beaconID, command)
	return convertBeaconTaskResultFromGUI(v0)
}

func (a *App) ExecuteBeaconCommandAsync(beaconID, command string) BeaconTaskResult {
	v0 := a.App.ExecuteBeaconCommandAsync(beaconID, command)
	return convertBeaconTaskResultFromGUI(v0)
}

func (a *App) ExecuteCommand(sessionID, command string) ExecResult {
	v0 := a.App.ExecuteCommand(sessionID, command)
	return convertExecResultFromGUI(v0)
}

func (a *App) ExecuteShellcode(sessionID, localPath string, pid uint32) AssemblyResult {
	v0 := a.App.ExecuteShellcode(sessionID, localPath, pid)
	return convertAssemblyResultFromGUI(v0)
}

func (a *App) ExecuteWindowsAdvanced(sessionID, path string, args []string, useToken, hideWindow bool, ppid int) ExecResult {
	v0 := a.App.ExecuteWindowsAdvanced(sessionID, path, args, useToken, hideWindow, ppid)
	return convertExecResultFromGUI(v0)
}

func (a *App) FileBrowserList(sessionID, path string) FileBrowserResult {
	v0 := a.App.FileBrowserList(sessionID, path)
	return convertFileBrowserResultFromGUI(v0)
}

func (a *App) FileBrowserRoots(sessionID string) FileBrowserRootsResult {
	v0 := a.App.FileBrowserRoots(sessionID)
	return convertFileBrowserRootsResultFromGUI(v0)
}

func (a *App) GenerateImplant(req GenerateRequest) GenerateResult {
	v0 := a.App.GenerateImplant(convertGenerateRequestToGUI(req))
	return convertGenerateResultFromGUI(v0)
}

func (a *App) GenerateWGClientConfig() (WGClientConfigView, error) {
	v0, v1 := a.App.GenerateWGClientConfig()
	return convertWGClientConfigViewFromGUI(v0), v1
}

func (a *App) GeoIPStatus() GeoIPStatus {
	return convertGeoIPStatusFromGUI(a.App.GeoIPStatus())
}

func (a *App) GetAgentIPs(sessionID string) AgentIPs {
	v0 := a.App.GetAgentIPs(sessionID)
	return convertAgentIPsFromGUI(v0)
}

func (a *App) GetBeaconTaskResult(taskID string) (BeaconTaskView, error) {
	v0, v1 := a.App.GetBeaconTaskResult(taskID)
	return convertBeaconTaskViewFromGUI(v0), v1
}

func (a *App) GetBeaconTasks(beaconID string) ([]BeaconTaskView, error) {
	v0, v1 := a.App.GetBeaconTasks(beaconID)
	return convertBeaconTaskViewFromGUISlice(v0), v1
}

func (a *App) GetBuildHistory() ([]BuildView, error) {
	v0, v1 := a.App.GetBuildHistory()
	return convertBuildViewFromGUISlice(v0), v1
}

func (a *App) GetCompilerInfo() (CompilerView, error) {
	v0, v1 := a.App.GetCompilerInfo()
	return convertCompilerViewFromGUI(v0), v1
}

func (a *App) GetCredential(id string) (CredView, error) {
	v0, v1 := a.App.GetCredential(id)
	return convertCredViewFromGUI(v0), v1
}

func (a *App) GetEnvVars(sessionID string) ([]EnvVar, error) {
	v0, v1 := a.App.GetEnvVars(sessionID)
	return convertEnvVarFromGUISlice(v0), v1
}

func (a *App) GetIOCs() []IOCEntry {
	v0 := a.App.GetIOCs()
	return convertIOCEntryFromGUISlice(v0)
}

func (a *App) GetKillChain() KillChainState {
	v0 := a.App.GetKillChain()
	return convertKillChainStateFromGUI(v0)
}

func (a *App) GetLoot() ([]LootView, error) {
	v0, v1 := a.App.GetLoot()
	return convertLootViewFromGUISlice(v0), v1
}

func (a *App) FetchLoot(lootID string) (LootContentView, error) {
	v0, v1 := a.App.FetchLoot(lootID)
	return convertLootContentViewFromGUI(v0), v1
}

func (a *App) GetNetstat(sessionID string) ([]NetstatEntry, error) {
	v0, v1 := a.App.GetNetstat(sessionID)
	return convertNetstatEntryFromGUISlice(v0), v1
}

func (a *App) GetPivotGraph() ([]PivotNodeView, error) {
	v0, v1 := a.App.GetPivotGraph()
	return convertPivotNodeViewFromGUISlice(v0), v1
}

func (a *App) GetPrivs(sessionID string) (PrivsResult, error) {
	v0, v1 := a.App.GetPrivs(sessionID)
	return convertPrivsResultFromGUI(v0), v1
}

func (a *App) GetProcessList(sessionID string) ([]ProcessView, error) {
	v0, v1 := a.App.GetProcessList(sessionID)
	return convertProcessViewFromGUISlice(v0), v1
}

func (a *App) GetVersion() (VersionInfo, error) {
	v0, v1 := a.App.GetVersion()
	return convertVersionInfoFromGUI(v0), v1
}

func (a *App) GetWebsite(name string) (WebsiteDetail, error) {
	v0, v1 := a.App.GetWebsite(name)
	return convertWebsiteDetailFromGUI(v0), v1
}

func (a *App) Ifconfig(sessionID string) ([]NetInterfaceView, error) {
	v0, v1 := a.App.Ifconfig(sessionID)
	return convertNetInterfaceViewFromGUISlice(v0), v1
}

func (a *App) ImportConfig(srcPath string) (SavedConfig, error) {
	v0, v1 := a.App.ImportConfig(srcPath)
	return convertSavedConfigFromGUI(v0), v1
}

func (a *App) ListBeacons() ([]BeaconView, error) {
	v0, v1 := a.App.ListBeacons()
	return convertBeaconViewFromGUISlice(v0), v1
}

func (a *App) ListBuilders() ([]BuilderView, error) {
	v0, v1 := a.App.ListBuilders()
	return convertBuilderViewFromGUISlice(v0), v1
}

func (a *App) ListC2Profiles() ([]C2ProfileView, error) {
	v0, v1 := a.App.ListC2Profiles()
	return convertC2ProfileViewFromGUISlice(v0), v1
}

func (a *App) ListCAInfo() ([]CertView, error) {
	v0, v1 := a.App.ListCAInfo()
	return convertCertViewFromGUISlice(v0), v1
}

func (a *App) ListCanaries() ([]CanaryView, error) {
	v0, v1 := a.App.ListCanaries()
	return convertCanaryViewFromGUISlice(v0), v1
}

func (a *App) ListCertificates() ([]CertView, error) {
	v0, v1 := a.App.ListCertificates()
	return convertCertViewFromGUISlice(v0), v1
}

func (a *App) ListCreds() ([]CredView, error) {
	v0, v1 := a.App.ListCreds()
	return convertCredViewFromGUISlice(v0), v1
}

func (a *App) ListFiles(sessionID, path string) LsResult {
	v0 := a.App.ListFiles(sessionID, path)
	return convertLsResultFromGUI(v0)
}

func (a *App) ListHTTPC2Profiles() ([]HTTPC2View, error) {
	v0, v1 := a.App.ListHTTPC2Profiles()
	return convertHTTPC2ViewFromGUISlice(v0), v1
}

func (a *App) ReadHTTPC2ProfileFile(path string) (HTTPC2ProfileFile, error) {
	v0, v1 := a.App.ReadHTTPC2ProfileFile(path)
	return convertHTTPC2ProfileFileFromGUI(v0), v1
}

func (a *App) ExecuteChildren(targetID string, beacon bool) ([]ExecuteChildView, error) {
	v0, v1 := a.App.ExecuteChildren(targetID, beacon)
	return convertExecuteChildViewFromGUISlice(v0), v1
}

func (a *App) ListHosts() ([]HostView, error) {
	v0, v1 := a.App.ListHosts()
	return convertHostViewFromGUISlice(v0), v1
}

func (a *App) ListImplantProfiles() ([]ProfileView, error) {
	v0, v1 := a.App.ListImplantProfiles()
	return convertProfileViewFromGUISlice(v0), v1
}

func (a *App) ListInstalledExtensions() ([]ExtCommandView, error) {
	v0, v1 := a.App.ListInstalledExtensions()
	return convertExtCommandViewFromGUISlice(v0), v1
}

func (a *App) ListHTTPStaging() ([]HTTPStagingView, error) {
	v0, v1 := a.App.ListHTTPStaging()
	return convertHTTPStagingViewFromGUISlice(v0), v1
}

func (a *App) ListJobs() ([]JobView, error) {
	v0, v1 := a.App.ListJobs()
	return convertJobViewFromGUISlice(v0), v1
}

func (a *App) ListMonitorConfig() ([]MonitorProviderView, error) {
	v0, v1 := a.App.ListMonitorConfig()
	return convertMonitorProviderViewFromGUISlice(v0), v1
}

func (a *App) ListMounts(sessionID string) ([]MountView, error) {
	v0, v1 := a.App.ListMounts(sessionID)
	return convertMountViewFromGUISlice(v0), v1
}

func (a *App) ListOperators() ([]OperatorView, error) {
	v0, v1 := a.App.ListOperators()
	return convertOperatorViewFromGUISlice(v0), v1
}

func (a *App) ListPivots(sessionID string) ([]PivotView, error) {
	v0, v1 := a.App.ListPivots(sessionID)
	return convertPivotViewFromGUISlice(v0), v1
}

func (a *App) ListPortForwards(sessionID string) ([]PortForwardView, error) {
	v0, v1 := a.App.ListPortForwards(sessionID)
	return convertPortForwardViewFromGUISlice(v0), v1
}

func (a *App) ListRportFwds(sessionID string) ([]RportFwdView, error) {
	v0, v1 := a.App.ListRportFwds(sessionID)
	return convertRportFwdViewFromGUISlice(v0), v1
}

func (a *App) ListSavedConfigs() []SavedConfig {
	v0 := a.App.ListSavedConfigs()
	return convertSavedConfigFromGUISlice(v0)
}

func (a *App) ListScripts() []ScriptInfo {
	v0 := a.App.ListScripts()
	return convertScriptInfoFromGUISlice(v0)
}

func (a *App) ListServices(sessionID string) ([]ServiceView, error) {
	v0, v1 := a.App.ListServices(sessionID)
	return convertServiceViewFromGUISlice(v0), v1
}

func (a *App) ListSessions() ([]SessionView, error) {
	v0, v1 := a.App.ListSessions()
	return convertSessionViewFromGUISlice(v0), v1
}

func (a *App) ListWGForwarders(sessionID string) ([]WGForwarderView, error) {
	v0, v1 := a.App.ListWGForwarders(sessionID)
	return convertWGForwarderViewFromGUISlice(v0), v1
}

func (a *App) ListWGSocks(sessionID string) ([]WGSocksView, error) {
	v0, v1 := a.App.ListWGSocks(sessionID)
	return convertWGSocksViewFromGUISlice(v0), v1
}

func (a *App) ListWebsites() ([]WebsiteView, error) {
	v0, v1 := a.App.ListWebsites()
	return convertWebsiteViewFromGUISlice(v0), v1
}

func (a *App) ParseAndStoreCredentials(output, source string) []ParsedCredential {
	v0 := a.App.ParseAndStoreCredentials(output, source)
	return convertParsedCredentialFromGUISlice(v0)
}

func (a *App) ProcessBrowserList(sessionID string) ProcessBrowserResult {
	v0 := a.App.ProcessBrowserList(sessionID)
	return convertProcessBrowserResultFromGUI(v0)
}

func (a *App) ProcessDump(sessionID string, pid int32) TransferResult {
	v0 := a.App.ProcessDump(sessionID, pid)
	return convertTransferResultFromGUI(v0)
}

func (a *App) RegenerateBuild(name string) TransferResult {
	v0 := a.App.RegenerateBuild(name)
	return convertTransferResultFromGUI(v0)
}

func (a *App) RegistryListValues(sessionID, hive, path string) ([]RegistryValue, error) {
	v0, v1 := a.App.RegistryListValues(sessionID, hive, path)
	return convertRegistryValueFromGUISlice(v0), v1
}

func (a *App) ResetKillChain() KillChainState {
	v0 := a.App.ResetKillChain()
	return convertKillChainStateFromGUI(v0)
}

func (a *App) RunExecute(sessionID, path string, args []string) ExecResult {
	v0 := a.App.RunExecute(sessionID, path, args)
	return convertExecResultFromGUI(v0)
}

func (a *App) SSHExec(sessionID, host string, port int, user, pass, command string) SSHResult {
	v0 := a.App.SSHExec(sessionID, host, port, user, pass, command)
	return convertSSHResultFromGUI(v0)
}

func (a *App) SaveImplantProfile(req GenerateRequest) error {
	return a.App.SaveImplantProfile(convertGenerateRequestToGUI(req))
}

func (a *App) ScriptADEnum(sessionID string) ScriptResult {
	v0 := a.App.ScriptADEnum(sessionID)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptDCSync(sessionID string) ScriptResult {
	v0 := a.App.ScriptDCSync(sessionID)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptGetSystem(sessionID, profile string) ScriptResult {
	v0 := a.App.ScriptGetSystem(sessionID, profile)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptHarvestCreds(sessionID string) ScriptResult {
	v0 := a.App.ScriptHarvestCreds(sessionID)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptKerberoast(sessionID string) ScriptResult {
	v0 := a.App.ScriptKerberoast(sessionID)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptNetworkScan(sessionID, subnet string, ports string) ScriptResult {
	v0 := a.App.ScriptNetworkScan(sessionID, subnet, ports)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPersistCron(sessionID, cronLine string) ScriptResult {
	v0 := a.App.ScriptPersistCron(sessionID, cronLine)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPersistRegRun(sessionID, beaconPath, name string) ScriptResult {
	v0 := a.App.ScriptPersistRegRun(sessionID, beaconPath, name)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPersistSSHKey(sessionID, pubKey, targetUser string) ScriptResult {
	v0 := a.App.ScriptPersistSSHKey(sessionID, pubKey, targetUser)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPersistSchedTask(sessionID, beaconPath, taskName string) ScriptResult {
	v0 := a.App.ScriptPersistSchedTask(sessionID, beaconPath, taskName)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPersistService(sessionID, beaconPath, svcName string) ScriptResult {
	v0 := a.App.ScriptPersistService(sessionID, beaconPath, svcName)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPersistStartup(sessionID, beaconPath string) ScriptResult {
	v0 := a.App.ScriptPersistStartup(sessionID, beaconPath)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPersistSystemd(sessionID, serviceName, execPath string) ScriptResult {
	v0 := a.App.ScriptPersistSystemd(sessionID, serviceName, execPath)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPersistWMI(sessionID, beaconPath string) ScriptResult {
	v0 := a.App.ScriptPersistWMI(sessionID, beaconPath)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPreview(sessionID, method string, params map[string]string) ScriptResult {
	v0 := a.App.ScriptPreview(sessionID, method, params)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPrivescCheck(sessionID string) ScriptResult {
	v0 := a.App.ScriptPrivescCheck(sessionID)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptPsExec(sessionID, targetHost string, targetPort int, user, pass, beaconPath string) ScriptResult {
	v0 := a.App.ScriptPsExec(sessionID, targetHost, targetPort, user, pass, beaconPath)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptSCDeploy(sessionID, targetHost string, targetPort int, user, pass, beaconPath string) ScriptResult {
	v0 := a.App.ScriptSCDeploy(sessionID, targetHost, targetPort, user, pass, beaconPath)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptSMBUploadExec(sessionID, targetHost string, targetPort int, user, pass, beaconPath string) ScriptResult {
	v0 := a.App.ScriptSMBUploadExec(sessionID, targetHost, targetPort, user, pass, beaconPath)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptSSHCheck(sessionID, targetHost string, targetPort int, user, pass string) ScriptResult {
	v0 := a.App.ScriptSSHCheck(sessionID, targetHost, targetPort, user, pass)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptSSHDeploy(sessionID, targetHost string, targetPort int, user, pass, beaconPath string) ScriptResult {
	v0 := a.App.ScriptSSHDeploy(sessionID, targetHost, targetPort, user, pass, beaconPath)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptSSHExecSimple(sessionID, targetHost string, targetPort int, user, pass, command string) ScriptResult {
	v0 := a.App.ScriptSSHExecSimple(sessionID, targetHost, targetPort, user, pass, command)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptSpawnLinux(sessionID, targetHost string, targetPort int, user, pass, listenerURL string) ScriptResult {
	v0 := a.App.ScriptSpawnLinux(sessionID, targetHost, targetPort, user, pass, listenerURL)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptSpawnLocal(sessionID, targetOS, arch, profileName string) ScriptResult {
	v0 := a.App.ScriptSpawnLocal(sessionID, targetOS, arch, profileName)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptSpawnWindows(sessionID, targetHost string, targetPort int, user, pass, listenerURL string) ScriptResult {
	v0 := a.App.ScriptSpawnWindows(sessionID, targetHost, targetPort, user, pass, listenerURL)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptSudoExploit(sessionID, method string) ScriptResult {
	v0 := a.App.ScriptSudoExploit(sessionID, method)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptTokenImpersonate(sessionID, targetUser string) ScriptResult {
	v0 := a.App.ScriptTokenImpersonate(sessionID, targetUser)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptUACBypass(sessionID, beaconPath string) ScriptResult {
	v0 := a.App.ScriptUACBypass(sessionID, beaconPath)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptWMIExec(sessionID, targetHost string, targetPort int, user, pass, command string) ScriptResult {
	v0 := a.App.ScriptWMIExec(sessionID, targetHost, targetPort, user, pass, command)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptWinHarvestCreds(sessionID string) ScriptResult {
	v0 := a.App.ScriptWinHarvestCreds(sessionID)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptWinLocalEnum(sessionID string) ScriptResult {
	v0 := a.App.ScriptWinLocalEnum(sessionID)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptWinPrivescCheck(sessionID string) ScriptResult {
	v0 := a.App.ScriptWinPrivescCheck(sessionID)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ScriptWinRMExec(sessionID, targetHost string, targetPort int, user, pass, command string) ScriptResult {
	v0 := a.App.ScriptWinRMExec(sessionID, targetHost, targetPort, user, pass, command)
	return convertScriptResultFromGUI(v0)
}

func (a *App) ServiceDetail(sessionID, hostname, name string) (ServiceView, error) {
	v0, v1 := a.App.ServiceDetail(sessionID, hostname, name)
	return convertServiceViewFromGUI(v0), v1
}

func (a *App) Sideload(sessionID, localPath, args, entryPoint string) AssemblyResult {
	v0 := a.App.Sideload(sessionID, localPath, args, entryPoint)
	return convertAssemblyResultFromGUI(v0)
}

func (a *App) SpawnDll(sessionID, localPath, args, entryPoint string) AssemblyResult {
	v0 := a.App.SpawnDll(sessionID, localPath, args, entryPoint)
	return convertAssemblyResultFromGUI(v0)
}

func (a *App) ChooseCertificatePair() (CertificatePairSelection, error) {
	selection, err := a.App.ChooseCertificatePair()
	return CertificatePairSelection(selection), err
}

func (a *App) ChooseGeoIPDatabase() (GeoIPStatus, error) {
	status, err := a.App.ChooseGeoIPDatabase()
	return convertGeoIPStatusFromGUI(status), err
}

func (a *App) LookupIPLocation(ip string) (GeoIPLocation, error) {
	location, err := a.App.LookupIPLocation(ip)
	return convertGeoIPLocationFromGUI(location), err
}

func (a *App) SetStagedBuilds(names []string) error {
	return a.App.SetStagedBuilds(names)
}

func (a *App) StopJobs(ids []uint32) error {
	return a.App.StopJobs(ids)
}

func (a *App) StartListener(req ListenerRequest) (StartListenerResult, error) {
	result, err := a.App.StartListener(gui.ListenerRequest(req))
	return StartListenerResult{Job: JobView(result.Job)}, err
}

func (a *App) StartDNSListener(req StartDNSReq) error {
	return a.App.StartDNSListener(convertStartDNSReqToGUI(req))
}

func (a *App) StartHTTPListener(req StartHTTPReq) error {
	return a.App.StartHTTPListener(convertStartHTTPReqToGUI(req))
}

func (a *App) StartMTLSListener(req StartMTLSReq) error {
	return a.App.StartMTLSListener(convertStartMTLSReqToGUI(req))
}

func (a *App) StartWGListener(req StartWGReq) error {
	return a.App.StartWGListener(convertStartWGReqToGUI(req))
}

func (a *App) UpdateKillChain(stage string) KillChainState {
	v0 := a.App.UpdateKillChain(stage)
	return convertKillChainStateFromGUI(v0)
}

func (a *App) UploadFile(sessionID, remotePath string) TransferResult {
	v0 := a.App.UploadFile(sessionID, remotePath)
	return convertTransferResultFromGUI(v0)
}

func (a *App) UploadFileFrom(sessionID, localPath, remotePath string) TransferResult {
	v0 := a.App.UploadFileFrom(sessionID, localPath, remotePath)
	return convertTransferResultFromGUI(v0)
}

func (a *App) RecentAudit(limit int) ([]auditEntry, error) {
	entries, err := a.App.RecentAudit(limit)
	if entries == nil {
		return nil, err
	}
	out := make([]auditEntry, len(entries))
	for i, entry := range entries {
		out[i] = auditEntry{
			Time: entry.Time, Operator: entry.Operator, Server: entry.Server,
			Action: entry.Action, Target: entry.Target, Detail: entry.Detail,
		}
	}
	return out, err
}

func convertIOCEntryFromGUI(v gui.IOCEntry) IOCEntry {
	return IOCEntry(v)
}

func convertParsedCredentialToGUI(v ParsedCredential) gui.ParsedCredential {
	return gui.ParsedCredential(v)
}

func convertParsedCredentialToGUISlice(v []ParsedCredential) []gui.ParsedCredential {
	if v == nil {
		return nil
	}
	out := make([]gui.ParsedCredential, len(v))
	for i := range v {
		out[i] = convertParsedCredentialToGUI(v[i])
	}
	return out
}

func convertConnectResultFromGUI(v gui.ConnectResult) ConnectResult {
	return ConnectResult(v)
}

func convertTransferResultFromGUI(v gui.TransferResult) TransferResult {
	return TransferResult(v)
}

func convertExecResultFromGUI(v gui.ExecResult) ExecResult {
	return ExecResult(v)
}

func convertAssemblyResultFromGUI(v gui.AssemblyResult) AssemblyResult {
	return AssemblyResult(v)
}

func convertBeaconTaskResultFromGUI(v gui.BeaconTaskResult) BeaconTaskResult {
	return BeaconTaskResult(v)
}

func convertFileEntryFromGUI(v gui.FileEntry) FileEntry {
	return FileEntry(v)
}

func convertFileEntryFromGUISlice(v []gui.FileEntry) []FileEntry {
	if v == nil {
		return nil
	}
	out := make([]FileEntry, len(v))
	for i := range v {
		out[i] = convertFileEntryFromGUI(v[i])
	}
	return out
}

func convertFileBrowserResultFromGUI(v gui.FileBrowserResult) FileBrowserResult {
	return FileBrowserResult{Path: v.Path, Files: convertFileEntryFromGUISlice(v.Files), Error: v.Error}
}

func convertFileRootFromGUI(v gui.FileRoot) FileRoot {
	return FileRoot(v)
}

func convertFileRootFromGUISlice(v []gui.FileRoot) []FileRoot {
	if v == nil {
		return nil
	}
	out := make([]FileRoot, len(v))
	for i := range v {
		out[i] = convertFileRootFromGUI(v[i])
	}
	return out
}

func convertFileBrowserRootsResultFromGUI(v gui.FileBrowserRootsResult) FileBrowserRootsResult {
	return FileBrowserRootsResult{OS: v.OS, Roots: convertFileRootFromGUISlice(v.Roots), Error: v.Error}
}

func convertGenerateRequestToGUI(v GenerateRequest) gui.GenerateRequest {
	converted := gui.GenerateRequest{
		Name:                v.Name,
		GOOS:                v.GOOS,
		GOARCH:              v.GOARCH,
		Format:              v.Format,
		C2URL:               v.C2URL,
		Debug:               v.Debug,
		Beacon:              v.Beacon,
		Interval:            v.Interval,
		Jitter:              v.Jitter,
		TimingSet:           v.TimingSet,
		TemplateName:        v.TemplateName,
		ConnectionStrategy:  v.ConnectionStrategy,
		ReconnectSeconds:    v.ReconnectSeconds,
		PollTimeoutSeconds:  v.PollTimeoutSeconds,
		MaxConnectionErrors: v.MaxConnectionErrors,
		Evasion:             v.Evasion,
		ObfuscateSymbols:    v.ObfuscateSymbols,
		NetGo:               v.NetGo,
		RunAtLoad:           v.RunAtLoad,
		Exports:             v.Exports,
		CanaryDomains:       v.CanaryDomains,
		HTTPC2Profile:       v.HTTPC2Profile,
		WGPeerTunIP:         v.WGPeerTunIP,
		WGKeyExchangePort:   v.WGKeyExchangePort,
		WGTcpCommsPort:      v.WGTcpCommsPort,
		LimitDomainJoined:   v.LimitDomainJoined,
		LimitDatetime:       v.LimitDatetime,
		LimitHostname:       v.LimitHostname,
		LimitUsername:       v.LimitUsername,
		LimitFileExists:     v.LimitFileExists,
		LimitLocale:         v.LimitLocale,
	}
	if v.Shellcode != nil {
		converted.Shellcode = &gui.ShellcodeOptions{
			Compress:           v.Shellcode.Compress,
			Entropy:            v.Shellcode.Entropy,
			ExitOption:         v.Shellcode.ExitOption,
			Bypass:             v.Shellcode.Bypass,
			Headers:            v.Shellcode.Headers,
			RunInThread:        v.Shellcode.RunInThread,
			Unicode:            v.Shellcode.Unicode,
			OriginalEntryPoint: v.Shellcode.OriginalEntryPoint,
		}
	}
	return converted
}

func convertGenerateRequestFromGUI(v gui.GenerateRequest) GenerateRequest {
	converted := GenerateRequest{
		Name: v.Name, GOOS: v.GOOS, GOARCH: v.GOARCH, Format: v.Format, C2URL: v.C2URL,
		Debug: v.Debug, Beacon: v.Beacon, Interval: v.Interval, Jitter: v.Jitter, TimingSet: v.TimingSet,
		TemplateName: v.TemplateName, ConnectionStrategy: v.ConnectionStrategy,
		ReconnectSeconds: v.ReconnectSeconds, PollTimeoutSeconds: v.PollTimeoutSeconds,
		MaxConnectionErrors: v.MaxConnectionErrors, Evasion: v.Evasion,
		ObfuscateSymbols: v.ObfuscateSymbols, NetGo: v.NetGo, RunAtLoad: v.RunAtLoad,
		Exports: v.Exports, CanaryDomains: v.CanaryDomains, HTTPC2Profile: v.HTTPC2Profile,
		WGPeerTunIP: v.WGPeerTunIP, WGKeyExchangePort: v.WGKeyExchangePort,
		WGTcpCommsPort: v.WGTcpCommsPort, LimitDomainJoined: v.LimitDomainJoined,
		LimitDatetime: v.LimitDatetime, LimitHostname: v.LimitHostname, LimitUsername: v.LimitUsername,
		LimitFileExists: v.LimitFileExists, LimitLocale: v.LimitLocale,
	}
	if v.Shellcode != nil {
		converted.Shellcode = &ShellcodeOptions{
			Compress: v.Shellcode.Compress, Entropy: v.Shellcode.Entropy, ExitOption: v.Shellcode.ExitOption,
			Bypass: v.Shellcode.Bypass, Headers: v.Shellcode.Headers, RunInThread: v.Shellcode.RunInThread,
			Unicode: v.Shellcode.Unicode, OriginalEntryPoint: v.Shellcode.OriginalEntryPoint,
		}
	}
	return converted
}

func convertGenerateResultFromGUI(v gui.GenerateResult) GenerateResult {
	return GenerateResult(v)
}

func convertWGClientConfigViewFromGUI(v gui.WGClientConfigView) WGClientConfigView {
	return WGClientConfigView(v)
}

func convertGeoIPLocationFromGUI(v gui.GeoIPLocation) GeoIPLocation {
	return GeoIPLocation(v)
}

func convertGeoIPStatusFromGUI(v gui.GeoIPStatus) GeoIPStatus {
	return GeoIPStatus(v)
}

func convertAgentIPsFromGUI(v gui.AgentIPs) AgentIPs {
	return AgentIPs(v)
}

func convertBeaconTaskViewFromGUI(v gui.BeaconTaskView) BeaconTaskView {
	return BeaconTaskView(v)
}

func convertBeaconTaskViewFromGUISlice(v []gui.BeaconTaskView) []BeaconTaskView {
	if v == nil {
		return nil
	}
	out := make([]BeaconTaskView, len(v))
	for i := range v {
		out[i] = convertBeaconTaskViewFromGUI(v[i])
	}
	return out
}

func convertBuildViewFromGUI(v gui.BuildView) BuildView {
	return BuildView(v)
}

func convertBuildViewFromGUISlice(v []gui.BuildView) []BuildView {
	if v == nil {
		return nil
	}
	out := make([]BuildView, len(v))
	for i := range v {
		out[i] = convertBuildViewFromGUI(v[i])
	}
	return out
}

func convertHTTPStagingViewFromGUI(v gui.HTTPStagingView) HTTPStagingView {
	return HTTPStagingView(v)
}

func convertHTTPStagingViewFromGUISlice(v []gui.HTTPStagingView) []HTTPStagingView {
	if v == nil {
		return nil
	}
	out := make([]HTTPStagingView, len(v))
	for i := range v {
		out[i] = convertHTTPStagingViewFromGUI(v[i])
	}
	return out
}

func convertCompilerTargetViewFromGUI(v gui.CompilerTargetView) CompilerTargetView {
	return CompilerTargetView(v)
}

func convertCompilerTargetViewFromGUISlice(v []gui.CompilerTargetView) []CompilerTargetView {
	if v == nil {
		return nil
	}
	out := make([]CompilerTargetView, len(v))
	for i := range v {
		out[i] = convertCompilerTargetViewFromGUI(v[i])
	}
	return out
}

func convertCompilerViewFromGUI(v gui.CompilerView) CompilerView {
	return CompilerView{GOOS: v.GOOS, GOARCH: v.GOARCH, Targets: convertCompilerTargetViewFromGUISlice(v.Targets), CrossCompilers: v.CrossCompilers}
}

func convertCredViewFromGUI(v gui.CredView) CredView {
	return CredView(v)
}

func convertLootContentViewFromGUI(v gui.LootContentView) LootContentView {
	return LootContentView(v)
}

func convertEnvVarFromGUI(v gui.EnvVar) EnvVar {
	return EnvVar(v)
}

func convertEnvVarFromGUISlice(v []gui.EnvVar) []EnvVar {
	if v == nil {
		return nil
	}
	out := make([]EnvVar, len(v))
	for i := range v {
		out[i] = convertEnvVarFromGUI(v[i])
	}
	return out
}

func convertIOCEntryFromGUISlice(v []gui.IOCEntry) []IOCEntry {
	if v == nil {
		return nil
	}
	out := make([]IOCEntry, len(v))
	for i := range v {
		out[i] = convertIOCEntryFromGUI(v[i])
	}
	return out
}

func convertKillChainStateFromGUI(v gui.KillChainState) KillChainState {
	return KillChainState(v)
}

func convertLootViewFromGUI(v gui.LootView) LootView {
	return LootView(v)
}

func convertLootViewFromGUISlice(v []gui.LootView) []LootView {
	if v == nil {
		return nil
	}
	out := make([]LootView, len(v))
	for i := range v {
		out[i] = convertLootViewFromGUI(v[i])
	}
	return out
}

func convertNetstatEntryFromGUI(v gui.NetstatEntry) NetstatEntry {
	return NetstatEntry(v)
}

func convertNetstatEntryFromGUISlice(v []gui.NetstatEntry) []NetstatEntry {
	if v == nil {
		return nil
	}
	out := make([]NetstatEntry, len(v))
	for i := range v {
		out[i] = convertNetstatEntryFromGUI(v[i])
	}
	return out
}

func convertPivotNodeViewFromGUI(v gui.PivotNodeView) PivotNodeView {
	return PivotNodeView{PeerID: v.PeerID, SessionID: v.SessionID, Name: v.Name, Hostname: v.Hostname, Children: convertPivotNodeViewFromGUISlice(v.Children)}
}

func convertPivotNodeViewFromGUISlice(v []gui.PivotNodeView) []PivotNodeView {
	if v == nil {
		return nil
	}
	out := make([]PivotNodeView, len(v))
	for i := range v {
		out[i] = convertPivotNodeViewFromGUI(v[i])
	}
	return out
}

func convertPrivEntryFromGUI(v gui.PrivEntry) PrivEntry {
	return PrivEntry(v)
}

func convertPrivEntryFromGUISlice(v []gui.PrivEntry) []PrivEntry {
	if v == nil {
		return nil
	}
	out := make([]PrivEntry, len(v))
	for i := range v {
		out[i] = convertPrivEntryFromGUI(v[i])
	}
	return out
}

func convertPrivsResultFromGUI(v gui.PrivsResult) PrivsResult {
	return PrivsResult{Integrity: v.Integrity, ProcessName: v.ProcessName, Privs: convertPrivEntryFromGUISlice(v.Privs)}
}

func convertProcessViewFromGUI(v gui.ProcessView) ProcessView {
	return ProcessView(v)
}

func convertProcessViewFromGUISlice(v []gui.ProcessView) []ProcessView {
	if v == nil {
		return nil
	}
	out := make([]ProcessView, len(v))
	for i := range v {
		out[i] = convertProcessViewFromGUI(v[i])
	}
	return out
}

func convertVersionInfoFromGUI(v gui.VersionInfo) VersionInfo {
	return VersionInfo(v)
}

func convertNetInterfaceViewFromGUI(v gui.NetInterfaceView) NetInterfaceView {
	return NetInterfaceView(v)
}

func convertNetInterfaceViewFromGUISlice(v []gui.NetInterfaceView) []NetInterfaceView {
	if v == nil {
		return nil
	}
	out := make([]NetInterfaceView, len(v))
	for i := range v {
		out[i] = convertNetInterfaceViewFromGUI(v[i])
	}
	return out
}

func convertSavedConfigFromGUI(v gui.SavedConfig) SavedConfig {
	return SavedConfig(v)
}

func convertBeaconViewFromGUI(v gui.BeaconView) BeaconView {
	return BeaconView(v)
}

func convertBeaconViewFromGUISlice(v []gui.BeaconView) []BeaconView {
	if v == nil {
		return nil
	}
	out := make([]BeaconView, len(v))
	for i := range v {
		out[i] = convertBeaconViewFromGUI(v[i])
	}
	return out
}

func convertBuilderViewFromGUI(v gui.BuilderView) BuilderView {
	return BuilderView(v)
}

func convertBuilderViewFromGUISlice(v []gui.BuilderView) []BuilderView {
	if v == nil {
		return nil
	}
	out := make([]BuilderView, len(v))
	for i := range v {
		out[i] = convertBuilderViewFromGUI(v[i])
	}
	return out
}

func convertC2ProfileViewFromGUI(v gui.C2ProfileView) C2ProfileView {
	return C2ProfileView(v)
}

func convertC2ProfileViewFromGUISlice(v []gui.C2ProfileView) []C2ProfileView {
	if v == nil {
		return nil
	}
	out := make([]C2ProfileView, len(v))
	for i := range v {
		out[i] = convertC2ProfileViewFromGUI(v[i])
	}
	return out
}

func convertCertViewFromGUI(v gui.CertView) CertView {
	return CertView(v)
}

func convertCertViewFromGUISlice(v []gui.CertView) []CertView {
	if v == nil {
		return nil
	}
	out := make([]CertView, len(v))
	for i := range v {
		out[i] = convertCertViewFromGUI(v[i])
	}
	return out
}

func convertCanaryViewFromGUI(v gui.CanaryView) CanaryView {
	return CanaryView(v)
}

func convertCanaryViewFromGUISlice(v []gui.CanaryView) []CanaryView {
	if v == nil {
		return nil
	}
	out := make([]CanaryView, len(v))
	for i := range v {
		out[i] = convertCanaryViewFromGUI(v[i])
	}
	return out
}

func convertCredViewFromGUISlice(v []gui.CredView) []CredView {
	if v == nil {
		return nil
	}
	out := make([]CredView, len(v))
	for i := range v {
		out[i] = convertCredViewFromGUI(v[i])
	}
	return out
}

func convertFileInfoFromGUI(v gui.FileInfo) FileInfo {
	return FileInfo(v)
}

func convertFileInfoFromGUISlice(v []gui.FileInfo) []FileInfo {
	if v == nil {
		return nil
	}
	out := make([]FileInfo, len(v))
	for i := range v {
		out[i] = convertFileInfoFromGUI(v[i])
	}
	return out
}

func convertLsResultFromGUI(v gui.LsResult) LsResult {
	return LsResult{Path: v.Path, Files: convertFileInfoFromGUISlice(v.Files), Error: v.Error}
}

func convertHTTPC2ViewFromGUI(v gui.HTTPC2View) HTTPC2View {
	return HTTPC2View(v)
}

func convertHTTPC2ProfileFileFromGUI(v gui.HTTPC2ProfileFile) HTTPC2ProfileFile {
	return HTTPC2ProfileFile(v)
}

func convertExecuteChildViewFromGUI(v gui.ExecuteChildView) ExecuteChildView {
	return ExecuteChildView(v)
}

func convertExecuteChildViewFromGUISlice(v []gui.ExecuteChildView) []ExecuteChildView {
	if v == nil {
		return nil
	}
	out := make([]ExecuteChildView, len(v))
	for i := range v {
		out[i] = convertExecuteChildViewFromGUI(v[i])
	}
	return out
}

func convertHTTPC2ViewFromGUISlice(v []gui.HTTPC2View) []HTTPC2View {
	if v == nil {
		return nil
	}
	out := make([]HTTPC2View, len(v))
	for i := range v {
		out[i] = convertHTTPC2ViewFromGUI(v[i])
	}
	return out
}

func convertHostViewFromGUI(v gui.HostView) HostView {
	out := HostView{
		ID: v.ID, Hostname: v.Hostname, OS: v.OS, UUID: v.UUID, Locale: v.Locale, FirstSeen: v.FirstSeen,
	}
	if v.IOCs != nil {
		out.IOCs = make([]HostIOCView, len(v.IOCs))
		for i := range v.IOCs {
			out.IOCs[i] = HostIOCView(v.IOCs[i])
		}
	}
	return out
}

func convertHostViewFromGUISlice(v []gui.HostView) []HostView {
	if v == nil {
		return nil
	}
	out := make([]HostView, len(v))
	for i := range v {
		out[i] = convertHostViewFromGUI(v[i])
	}
	return out
}

func convertProfileViewFromGUI(v gui.ProfileView) ProfileView {
	return ProfileView(convertGenerateRequestFromGUI(gui.GenerateRequest(v)))
}

func convertProfileViewFromGUISlice(v []gui.ProfileView) []ProfileView {
	if v == nil {
		return nil
	}
	out := make([]ProfileView, len(v))
	for i := range v {
		out[i] = convertProfileViewFromGUI(v[i])
	}
	return out
}

func convertExtCommandViewFromGUI(v gui.ExtCommandView) ExtCommandView {
	return ExtCommandView(v)
}

func convertExtCommandViewFromGUISlice(v []gui.ExtCommandView) []ExtCommandView {
	if v == nil {
		return nil
	}
	out := make([]ExtCommandView, len(v))
	for i := range v {
		out[i] = convertExtCommandViewFromGUI(v[i])
	}
	return out
}

func convertJobViewFromGUI(v gui.JobView) JobView {
	return JobView(v)
}

func convertJobViewFromGUISlice(v []gui.JobView) []JobView {
	if v == nil {
		return nil
	}
	out := make([]JobView, len(v))
	for i := range v {
		out[i] = convertJobViewFromGUI(v[i])
	}
	return out
}

func convertMonitorProviderViewFromGUI(v gui.MonitorProviderView) MonitorProviderView {
	return MonitorProviderView(v)
}

func convertMonitorProviderViewFromGUISlice(v []gui.MonitorProviderView) []MonitorProviderView {
	if v == nil {
		return nil
	}
	out := make([]MonitorProviderView, len(v))
	for i := range v {
		out[i] = convertMonitorProviderViewFromGUI(v[i])
	}
	return out
}

func convertMountViewFromGUI(v gui.MountView) MountView {
	return MountView(v)
}

func convertMountViewFromGUISlice(v []gui.MountView) []MountView {
	if v == nil {
		return nil
	}
	out := make([]MountView, len(v))
	for i := range v {
		out[i] = convertMountViewFromGUI(v[i])
	}
	return out
}

func convertOperatorViewFromGUI(v gui.OperatorView) OperatorView {
	return OperatorView(v)
}

func convertOperatorViewFromGUISlice(v []gui.OperatorView) []OperatorView {
	if v == nil {
		return nil
	}
	out := make([]OperatorView, len(v))
	for i := range v {
		out[i] = convertOperatorViewFromGUI(v[i])
	}
	return out
}

func convertPivotViewFromGUI(v gui.PivotView) PivotView {
	return PivotView(v)
}

func convertPivotViewFromGUISlice(v []gui.PivotView) []PivotView {
	if v == nil {
		return nil
	}
	out := make([]PivotView, len(v))
	for i := range v {
		out[i] = convertPivotViewFromGUI(v[i])
	}
	return out
}

func convertPortForwardViewFromGUI(v gui.PortForwardView) PortForwardView {
	return PortForwardView(v)
}

func convertPortForwardViewFromGUISlice(v []gui.PortForwardView) []PortForwardView {
	if v == nil {
		return nil
	}
	out := make([]PortForwardView, len(v))
	for i := range v {
		out[i] = convertPortForwardViewFromGUI(v[i])
	}
	return out
}

func convertRportFwdViewFromGUI(v gui.RportFwdView) RportFwdView {
	return RportFwdView(v)
}

func convertRportFwdViewFromGUISlice(v []gui.RportFwdView) []RportFwdView {
	if v == nil {
		return nil
	}
	out := make([]RportFwdView, len(v))
	for i := range v {
		out[i] = convertRportFwdViewFromGUI(v[i])
	}
	return out
}

func convertSavedConfigFromGUISlice(v []gui.SavedConfig) []SavedConfig {
	if v == nil {
		return nil
	}
	out := make([]SavedConfig, len(v))
	for i := range v {
		out[i] = convertSavedConfigFromGUI(v[i])
	}
	return out
}

func convertScriptParamFromGUI(v gui.ScriptParam) ScriptParam {
	return ScriptParam(v)
}

func convertScriptParamFromGUISlice(v []gui.ScriptParam) []ScriptParam {
	if v == nil {
		return nil
	}
	out := make([]ScriptParam, len(v))
	for i := range v {
		out[i] = convertScriptParamFromGUI(v[i])
	}
	return out
}

func convertScriptInfoFromGUI(v gui.ScriptInfo) ScriptInfo {
	return ScriptInfo{Name: v.Name, Category: v.Category, Description: v.Description, Method: v.Method, AttckID: v.AttckID, OpsecNoise: v.OpsecNoise, TargetOS: v.TargetOS, Params: convertScriptParamFromGUISlice(v.Params)}
}

func convertScriptInfoFromGUISlice(v []gui.ScriptInfo) []ScriptInfo {
	if v == nil {
		return nil
	}
	out := make([]ScriptInfo, len(v))
	for i := range v {
		out[i] = convertScriptInfoFromGUI(v[i])
	}
	return out
}

func convertServiceViewFromGUI(v gui.ServiceView) ServiceView {
	return ServiceView(v)
}

func convertServiceViewFromGUISlice(v []gui.ServiceView) []ServiceView {
	if v == nil {
		return nil
	}
	out := make([]ServiceView, len(v))
	for i := range v {
		out[i] = convertServiceViewFromGUI(v[i])
	}
	return out
}

func convertSessionViewFromGUI(v gui.SessionView) SessionView {
	return SessionView(v)
}

func convertSessionViewFromGUISlice(v []gui.SessionView) []SessionView {
	if v == nil {
		return nil
	}
	out := make([]SessionView, len(v))
	for i := range v {
		out[i] = convertSessionViewFromGUI(v[i])
	}
	return out
}

func convertWGForwarderViewFromGUI(v gui.WGForwarderView) WGForwarderView {
	return WGForwarderView(v)
}

func convertWGForwarderViewFromGUISlice(v []gui.WGForwarderView) []WGForwarderView {
	if v == nil {
		return nil
	}
	out := make([]WGForwarderView, len(v))
	for i := range v {
		out[i] = convertWGForwarderViewFromGUI(v[i])
	}
	return out
}

func convertWGSocksViewFromGUI(v gui.WGSocksView) WGSocksView {
	return WGSocksView(v)
}

func convertWGSocksViewFromGUISlice(v []gui.WGSocksView) []WGSocksView {
	if v == nil {
		return nil
	}
	out := make([]WGSocksView, len(v))
	for i := range v {
		out[i] = convertWGSocksViewFromGUI(v[i])
	}
	return out
}

func convertWebsiteContentViewFromGUI(v gui.WebsiteContentView) WebsiteContentView {
	return WebsiteContentView(v)
}

func convertWebsiteContentViewFromGUISlice(v []gui.WebsiteContentView) []WebsiteContentView {
	if v == nil {
		return nil
	}
	out := make([]WebsiteContentView, len(v))
	for i := range v {
		out[i] = convertWebsiteContentViewFromGUI(v[i])
	}
	return out
}

func convertWebsiteDetailFromGUI(v gui.WebsiteDetail) WebsiteDetail {
	return WebsiteDetail{ID: v.ID, Name: v.Name, Contents: convertWebsiteContentViewFromGUISlice(v.Contents)}
}

func convertWebsiteViewFromGUI(v gui.WebsiteView) WebsiteView {
	return WebsiteView(v)
}

func convertWebsiteViewFromGUISlice(v []gui.WebsiteView) []WebsiteView {
	if v == nil {
		return nil
	}
	out := make([]WebsiteView, len(v))
	for i := range v {
		out[i] = convertWebsiteViewFromGUI(v[i])
	}
	return out
}

func convertParsedCredentialFromGUI(v gui.ParsedCredential) ParsedCredential {
	return ParsedCredential(v)
}

func convertParsedCredentialFromGUISlice(v []gui.ParsedCredential) []ParsedCredential {
	if v == nil {
		return nil
	}
	out := make([]ParsedCredential, len(v))
	for i := range v {
		out[i] = convertParsedCredentialFromGUI(v[i])
	}
	return out
}

func convertProcessEntryFromGUI(v gui.ProcessEntry) ProcessEntry {
	return ProcessEntry(v)
}

func convertProcessEntryFromGUISlice(v []gui.ProcessEntry) []ProcessEntry {
	if v == nil {
		return nil
	}
	out := make([]ProcessEntry, len(v))
	for i := range v {
		out[i] = convertProcessEntryFromGUI(v[i])
	}
	return out
}

func convertProcessBrowserResultFromGUI(v gui.ProcessBrowserResult) ProcessBrowserResult {
	return ProcessBrowserResult{Processes: convertProcessEntryFromGUISlice(v.Processes), Error: v.Error}
}

func convertRegistryValueFromGUI(v gui.RegistryValue) RegistryValue {
	return RegistryValue(v)
}

func convertRegistryValueFromGUISlice(v []gui.RegistryValue) []RegistryValue {
	if v == nil {
		return nil
	}
	out := make([]RegistryValue, len(v))
	for i := range v {
		out[i] = convertRegistryValueFromGUI(v[i])
	}
	return out
}

func convertSSHResultFromGUI(v gui.SSHResult) SSHResult {
	return SSHResult(v)
}

func convertScriptResultFromGUI(v gui.ScriptResult) ScriptResult {
	return ScriptResult(v)
}

func convertStartDNSReqToGUI(v StartDNSReq) gui.StartDNSReq {
	return gui.StartDNSReq(v)
}

func convertStartHTTPReqToGUI(v StartHTTPReq) gui.StartHTTPReq {
	return gui.StartHTTPReq(v)
}

func convertStartMTLSReqToGUI(v StartMTLSReq) gui.StartMTLSReq {
	return gui.StartMTLSReq(v)
}

func convertStartWGReqToGUI(v StartWGReq) gui.StartWGReq {
	return gui.StartWGReq(v)
}

func (a *App) ArmorySnapshot(forceRefresh bool) (ArmorySnapshot, error) {
	v0, v1 := a.App.ArmorySnapshot(forceRefresh)
	return convertArmorySnapshotFromGUI(v0), v1
}

func (a *App) RefreshArmory() (ArmorySnapshot, error) {
	v0, v1 := a.App.RefreshArmory()
	return convertArmorySnapshotFromGUI(v0), v1
}

func (a *App) ArmorySources() ([]ArmorySource, error) {
	v0, v1 := a.App.ArmorySources()
	return convertArmorySourcesFromGUI(v0), v1
}

func (a *App) SaveArmorySource(input ArmorySourceInput) error {
	return a.App.SaveArmorySource(gui.ArmorySourceInput(input))
}

func (a *App) RemoveArmorySource(id string) error {
	return a.App.RemoveArmorySource(id)
}

func (a *App) ArmoryInstallPackage(packageRef string, replace bool) error {
	return a.App.ArmoryInstallPackage(packageRef, replace)
}

func (a *App) ArmoryInstallBundle(bundleID string) error {
	return a.App.ArmoryInstallBundle(bundleID)
}

func convertArmoryPackageFromGUI(v gui.ArmoryPackage) ArmoryPackage {
	out := ArmoryPackage{
		ID: v.ID, SourceID: v.SourceID, SourceName: v.SourceName, Name: v.Name,
		CommandName: v.CommandName, CommandNames: v.CommandNames, RepoURL: v.RepoURL,
		PublicKey: v.PublicKey, Kind: v.Kind, Version: v.Version, Description: v.Description,
		OriginalAuthor: v.OriginalAuthor, ExtensionAuthor: v.ExtensionAuthor,
		Targets: convertArmoryTargetsFromGUI(v.Targets), Installed: v.Installed,
		InstalledID: v.InstalledID, InstalledVersion: v.InstalledVersion,
		UpdateAvailable: v.UpdateAvailable, Error: v.Error,
	}
	return out
}

func convertArmoryTargetsFromGUI(v []gui.ArmoryTarget) []ArmoryTarget {
	if v == nil {
		return nil
	}
	out := make([]ArmoryTarget, len(v))
	for i := range v {
		out[i] = ArmoryTarget{OS: v[i].OS, Arch: v[i].Arch}
	}
	return out
}

func convertArmorySnapshotFromGUI(v gui.ArmorySnapshot) ArmorySnapshot {
	out := ArmorySnapshot{
		RootPath: v.RootPath, RefreshedAt: v.RefreshedAt, Warnings: v.Warnings,
	}
	if v.Sources != nil {
		out.Sources = make([]ArmorySource, len(v.Sources))
		for i := range v.Sources {
			s := v.Sources[i]
			out.Sources[i] = ArmorySource{
				ID: s.ID, Name: s.Name, RepoURL: s.RepoURL, PublicKey: s.PublicKey,
				Enabled: s.Enabled, HasAuthorization: s.HasAuthorization,
				HasAuthorizationCommand: s.HasAuthorizationCommand, Error: s.Error,
			}
		}
	}
	if v.Installed != nil {
		out.Installed = make([]ArmoryInstalled, len(v.Installed))
		for i := range v.Installed {
			item := v.Installed[i]
			out.Installed[i] = ArmoryInstalled{
				ID: item.ID, Name: item.Name, Directory: item.Directory, Kind: item.Kind,
				Version: item.Version, Description: item.Description,
				OriginalAuthor: item.OriginalAuthor, ExtensionAuthor: item.ExtensionAuthor,
				CommandNames: item.CommandNames, Targets: convertArmoryTargetsFromGUI(item.Targets),
				RepoURL: item.RepoURL, InstallPath: item.InstallPath, PackageID: item.PackageID,
				UpdateAvailable: item.UpdateAvailable, SourceName: item.SourceName,
			}
		}
	}
	if v.Packages != nil {
		out.Packages = make([]ArmoryPackage, len(v.Packages))
		for i := range v.Packages {
			out.Packages[i] = convertArmoryPackageFromGUI(v.Packages[i])
		}
	}
	if v.Bundles != nil {
		out.Bundles = make([]ArmoryBundle, len(v.Bundles))
		for i := range v.Bundles {
			b := v.Bundles[i]
			out.Bundles[i] = ArmoryBundle{
				ID: b.ID, SourceID: b.SourceID, SourceName: b.SourceName, Name: b.Name,
				Packages: b.Packages, Installed: b.Installed, UpdateCount: b.UpdateCount,
			}
		}
	}
	return out
}

func convertArmorySourcesFromGUI(v []gui.ArmorySource) []ArmorySource {
	if v == nil {
		return nil
	}
	out := make([]ArmorySource, len(v))
	for i := range v {
		s := v[i]
		out[i] = ArmorySource{
			ID: s.ID, Name: s.Name, RepoURL: s.RepoURL, PublicKey: s.PublicKey,
			Enabled: s.Enabled, HasAuthorization: s.HasAuthorization,
			HasAuthorizationCommand: s.HasAuthorizationCommand, Error: s.Error,
		}
	}
	return out
}

func convertArmoryPackageFromGUISlice(v []gui.ArmoryPackage) []ArmoryPackage {
	if v == nil {
		return nil
	}
	out := make([]ArmoryPackage, len(v))
	for i := range v {
		out[i] = convertArmoryPackageFromGUI(v[i])
	}
	return out
}
