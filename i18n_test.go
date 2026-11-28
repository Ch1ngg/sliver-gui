package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppLanguageAndDialogLabels(t *testing.T) {
	app := &App{}
	if got := app.currentLanguage(); got != "en" {
		t.Fatalf("zero-value language = %q, want en", got)
	}
	if err := app.SetLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	for en, zh := range dialogTranslations {
		if got := app.dialogText(en); got != zh {
			t.Errorf("dialogText(%q) = %q, want %q", en, got, zh)
		}
	}
	if err := app.SetLanguage("fr"); err == nil {
		t.Fatal("SetLanguage accepted an unsupported language")
	}
	if got := app.currentLanguage(); got != "zh-CN" {
		t.Fatalf("invalid language changed state to %q", got)
	}
	if err := app.SetLanguage("en"); err != nil {
		t.Fatal(err)
	}
	for en := range dialogTranslations {
		if got := app.dialogText(en); got != en {
			t.Errorf("English dialogText(%q) = %q", en, got)
		}
	}
}

func TestConfigStoreErrorsFollowLanguage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	app := &App{}
	outside := filepath.Join(home, "outside.cfg")
	if err := os.WriteFile(outside, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		lang       string
		wantConfig string
		wantRemove string
	}{
		{lang: "en", wantConfig: "invalid operator config: parse config:", wantRemove: "refusing to remove a config outside the known stores"},
		{lang: "zh-CN", wantConfig: "操作员配置无效: parse config:", wantRemove: "拒绝删除已知配置目录之外的配置"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			if err := app.SetLanguage(tc.lang); err != nil {
				t.Fatal(err)
			}
			_, err := app.ImportConfig(outside)
			if err == nil || !strings.Contains(err.Error(), tc.wantConfig) {
				t.Fatalf("ImportConfig error = %v, want prefix/detail %q", err, tc.wantConfig)
			}
			if tc.lang == "zh-CN" && strings.Contains(err.Error(), "invalid operator config") {
				t.Fatalf("application prefix was not localized: %v", err)
			}
			if err := app.RemoveSavedConfig(outside); err == nil || err.Error() != tc.wantRemove {
				t.Fatalf("RemoveSavedConfig error = %v, want %q", err, tc.wantRemove)
			}
		})
	}

	if err := app.SetLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	if err := app.RemoveSavedConfig(filepath.Join(home, "notes.txt")); err == nil || err.Error() != "拒绝删除非配置文件" {
		t.Fatalf("non-config error = %v", err)
	}
}

func preserveReportState(t *testing.T) {
	t.Helper()
	stateMu.Lock()
	oldChain, oldIOCs, oldCounter, oldStart := killChain, iocList, iocCounter, engagementStart
	stateMu.Unlock()
	t.Cleanup(func() {
		stateMu.Lock()
		killChain, iocList, iocCounter, engagementStart = oldChain, oldIOCs, oldCounter, oldStart
		stateMu.Unlock()
	})
}

func TestGenerateReportLabelsAndRawData(t *testing.T) {
	preserveReportState(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	stateMu.Lock()
	killChain = KillChainState{Access: true}
	iocList = []IOCEntry{{ID: 1, Timestamp: "12:34:56", Host: "RawHost", Type: "file", Path: `C:\Windows\Temp\implant.exe`, Detail: "Keep This Detail"}}
	iocCounter = 1
	engagementStart = nil
	stateMu.Unlock()

	if err := os.MkdirAll(configDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	entry := auditEntry{Time: "2026-01-02T03:04:05Z", Action: "raw-action", Target: "RawTarget", Detail: "Keep Audit Detail"}
	data, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir(), "audit.log"), append(data, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}

	app := &App{}
	if err := app.SetLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	report := app.GenerateReport()
	for _, want := range []string{
		"# 行动报告", "**持续时间：**", "**生成时间：**", "## 攻击链进度",
		"| 阶段 | 状态 |", "| 初始访问 | [完成] |", "| 侦察 | [未完成] |",
		"## 失陷指标", "| 时间 | 主机 | 类型 | 路径 | 详情 |",
		"## 操作员操作（最近 50 条）", "| 时间 | 操作 | 目标 | 详情 |", "## 清理脚本",
		"12:34:56 | RawHost | file | `C:\\Windows\\Temp\\implant.exe` | Keep This Detail",
		"2026-01-02T03:04:05Z | raw-action | RawTarget | Keep Audit Detail",
		`del /f "C:\Windows\Temp\implant.exe"`, `rm -f "C:\Windows\Temp\implant.exe"`,
	} {
		if !strings.Contains(report, want) {
			t.Errorf("Chinese report missing %q\n%s", want, report)
		}
	}
	for _, unwanted := range []string{"# Engagement Report", "## Kill Chain Progress", "No IOCs tracked.", "No audit entries."} {
		if strings.Contains(report, unwanted) {
			t.Errorf("Chinese report contains untranslated label %q", unwanted)
		}
	}

	if err := app.SetLanguage("en"); err != nil {
		t.Fatal(err)
	}
	report = app.GenerateReport()
	for _, want := range []string{"# Engagement Report", "**Duration:**", "## Kill Chain Progress", "| Initial Access | [DONE] |", "## Indicators of Compromise", "## Operator Actions (Last 50)", "## Cleanup Script", "RawHost", "Keep Audit Detail"} {
		if !strings.Contains(report, want) {
			t.Errorf("English report missing %q", want)
		}
	}
}

func TestGenerateReportEmptyStatesAndLanguageSnapshot(t *testing.T) {
	preserveReportState(t)
	t.Setenv("HOME", t.TempDir())
	stateMu.Lock()
	killChain = KillChainState{}
	iocList = nil
	iocCounter = 0
	engagementStart = nil
	stateMu.Unlock()
	app := &App{}
	if err := app.SetLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	report := app.GenerateReport()
	for _, want := range []string{"暂无 IOC 记录。", "暂无审计记录。", "# No IOCs tracked"} {
		if !strings.Contains(report, want) {
			t.Errorf("empty Chinese report missing %q", want)
		}
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 40 {
			_ = app.SetLanguage("en")
			_ = app.SetLanguage("zh-CN")
		}
	}()
	for range 20 {
		report = app.GenerateReport()
		chinese := strings.Contains(report, "# 行动报告")
		english := strings.Contains(report, "# Engagement Report")
		if chinese == english {
			t.Fatalf("report has mixed or missing title language: chinese=%v english=%v", chinese, english)
		}
		if chinese && (strings.Contains(report, "## Kill Chain Progress") || strings.Contains(report, "## Operator Actions (Last 50)")) {
			t.Fatal("Chinese report contains English section labels")
		}
		if english && (strings.Contains(report, "## 攻击链进度") || strings.Contains(report, "## 操作员操作（最近 50 条）")) {
			t.Fatal("English report contains Chinese section labels")
		}
	}
	<-done
}
