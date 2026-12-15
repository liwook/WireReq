package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func assertControlsNamed(t *testing.T, tt *ui.Tester, view string) {
	t.Helper()
	roles := []ui.AccessRole{
		ui.RoleButton,
		ui.RoleLink,
		ui.RoleCheckBox,
		ui.RoleSwitch,
		ui.RoleRadio,
		ui.RoleTextField,
		ui.RolePopUpButton,
		ui.RoleComboBox,
		ui.RoleTab,
		ui.RoleTreeItem,
		ui.RoleMenuItem,
		ui.RoleDisclosure,
	}
	named := make(map[ui.AccessRole]bool, len(roles))
	for _, role := range roles {
		named[role] = true
	}
	for _, info := range tt.AccessAll() {
		if named[info.Role] && info.Name == "" {
			t.Errorf("%s: %v control at %+v has no accessible name (value %q)", view, info.Role, info.Bounds, info.Value)
		}
	}
}

func TestInteractiveControlsHaveAccessibleNames(t *testing.T) {
	t.Run("http workspace", func(t *testing.T) {
		_, tt := newTestApp(t)
		assertControlsNamed(t, tt, "http workspace")
	})
	t.Run("websocket workspace", func(t *testing.T) {
		_, tt := newTestApp(t)
		if err := tt.Click("WebSocket 连接"); err != nil {
			t.Fatal(err)
		}
		assertControlsNamed(t, tt, "websocket workspace")
	})
	t.Run("environment manager", func(t *testing.T) {
		_, tt := newTestApp(t)
		if err := tt.Click("管理环境"); err != nil {
			t.Fatal(err)
		}
		assertControlsNamed(t, tt, "environment manager")
	})
	t.Run("import dialog", func(t *testing.T) {
		_, tt := newTestApp(t)
		if err := tt.Click("导入集合"); err != nil {
			t.Fatal(err)
		}
		assertControlsNamed(t, tt, "import dialog")
	})
}
