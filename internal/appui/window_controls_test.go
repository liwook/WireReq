package appui

import "testing"

func TestWindowControlButtonsCallNativeActions(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	var minimized, toggled, closed int
	var onMaximize, onUnmaximize func()
	app.SetWindowControls(WindowControls{
		Minimize:       func() { minimized++ },
		ToggleMaximize: func() { toggled++ },
		Close:          func() { closed++ },
		IsMaximized:    func() bool { return false },
		OnMaximize:     func(fn func()) { onMaximize = fn },
		OnUnmaximize:   func(fn func()) { onUnmaximize = fn },
	})
	tt.Frame()

	if err := tt.Click("最小化"); err != nil {
		t.Fatal(err)
	}
	if minimized != 1 {
		t.Fatalf("minimize calls = %d", minimized)
	}
	if err := tt.Click("最大化"); err != nil {
		t.Fatal(err)
	}
	if toggled != 1 {
		t.Fatalf("maximize calls = %d", toggled)
	}
	onMaximize()
	tt.Frame()
	if !tt.HasText("还原") {
		t.Fatal("restore button was not shown after maximize")
	}
	if err := tt.Click("还原"); err != nil {
		t.Fatal(err)
	}
	if toggled != 2 {
		t.Fatalf("restore calls = %d", toggled)
	}
	onUnmaximize()
	tt.Frame()
	if !tt.HasText("最大化") {
		t.Fatal("maximize button was not shown after unmaximize")
	}
	if err := tt.Click("关闭窗口"); err != nil {
		t.Fatal(err)
	}
	if closed != 1 {
		t.Fatalf("close calls = %d", closed)
	}
}

func TestWindowControlsStartInRestoreStateWhenMaximized(t *testing.T) {
	app, tt := newEmptyTestApp(t)
	app.SetWindowControls(WindowControls{IsMaximized: func() bool { return true }})
	tt.Frame()
	if !tt.HasText("还原") {
		t.Fatal("restore button was not shown for a maximized window")
	}
}

func TestShellInsetResetsWhenMaximized(t *testing.T) {
	app, _ := newEmptyTestApp(t)
	var onMaximize, onUnmaximize func()
	app.SetWindowControls(WindowControls{
		IsMaximized:  func() bool { return false },
		OnMaximize:   func(fn func()) { onMaximize = fn },
		OnUnmaximize: func(fn func()) { onUnmaximize = fn },
	})
	if app.shellRadius() != shellCornerRadius || app.shellPadding() != shellInset {
		t.Fatalf("normal shell = %v/%v", app.shellRadius(), app.shellPadding())
	}
	onMaximize()
	if app.shellRadius() != 0 || app.shellPadding() != 0 {
		t.Fatalf("maximized shell = %v/%v", app.shellRadius(), app.shellPadding())
	}
	onUnmaximize()
	if app.shellRadius() != shellCornerRadius || app.shellPadding() != shellInset {
		t.Fatalf("restored shell = %v/%v", app.shellRadius(), app.shellPadding())
	}
}
