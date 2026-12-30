package appui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/cli"
)

func TestSettingsDialogNavigation(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.settingsOpen.Peek() {
		t.Fatal("settings dialog did not open")
	}
	if app.settingsPage.Peek() != settingsPageAppearance {
		t.Fatalf("initial settings page = %q", app.settingsPage.Peek())
	}
	if err := tt.Click("通用"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.settingsPage.Peek() != settingsPageGeneral {
		t.Fatalf("settings page = %q", app.settingsPage.Peek())
	}
	for _, want := range []string{"请求", "Headers", "其他", "请求超时时间", "自动跟随重定向"} {
		if !tt.HasText(want) {
			t.Errorf("general page missing %q", want)
		}
	}
}

type savedAgentFile struct {
	name string
	data string
}

func TestAgentSettingsPage(t *testing.T) {
	const exe = `C:\Program Files\WireReq\WireReq.exe`
	saved := make(chan savedAgentFile, 2)
	var clipboard string
	app, err := New(Options{
		DataDir:    t.TempDir(),
		Secrets:    newMemorySecrets(),
		Executable: exe,
		WriteClipboard: func(text string) error {
			clipboard = text
			return nil
		},
		SaveFile: func(name string, data []byte) (string, error) {
			saved <- savedAgentFile{name: name, data: string(data)}
			return "saved/" + name, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(app.View, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Agent 集成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.settingsOpen.Peek() || app.settingsPage.Peek() != settingsPageAgent {
		t.Fatalf("settingsOpen=%v page=%q", app.settingsOpen.Peek(), app.settingsPage.Peek())
	}
	for _, want := range []string{exe, "命令速查", "复制路径", "复制规则", "保存规则文件"} {
		if !tt.HasText(want) {
			t.Errorf("agent page missing %q", want)
		}
	}

	if err := tt.Click("复制路径"); err != nil {
		t.Fatal(err)
	}
	if clipboard != exe {
		t.Errorf("clipboard = %q, want %q", clipboard, exe)
	}
	if err := tt.Click("复制规则"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(clipboard, exe) || !strings.Contains(clipboard, "可用子命令") ||
		!strings.Contains(clipboard, cli.PowerShellUTF8Setup) {
		t.Errorf("rule clipboard = %q", clipboard)
	}

	waitAgentFile := func(wantName, wantContent string) {
		t.Helper()
		for i := 0; i < 200; i++ {
			select {
			case got := <-saved:
				if got.name == wantName && strings.Contains(got.data, wantContent) {
					return
				}
				t.Fatalf("saved %q with %q, want %q containing %q", got.name, got.data, wantName, wantContent)
			default:
			}
			tt.Frame()
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for %q", wantName)
	}
	if err := tt.Click("保存规则文件"); err != nil {
		t.Fatal(err)
	}
	waitAgentFile(agentRuleFileName, exe)
}
