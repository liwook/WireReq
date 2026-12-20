package appui

import "github.com/egoist/mygo/ui"

const (
	shellCornerRadius = 10
	shellInset        = 6
)

// WindowControls connects the custom title bar buttons to the native window.
type WindowControls struct {
	Minimize       func()
	ToggleMaximize func()
	Close          func()
	IsMaximized    func() bool
	OnMaximize     func(func())
	OnUnmaximize   func(func())
}

// SetWindowControls wires the native window operations into the title bar.
func (a *App) SetWindowControls(controls WindowControls) {
	a.windowControls = controls
	if controls.IsMaximized != nil {
		a.windowMaximized.Set(controls.IsMaximized())
	}
	if controls.OnMaximize != nil {
		controls.OnMaximize(func() { a.windowMaximized.Set(true) })
	}
	if controls.OnUnmaximize != nil {
		controls.OnUnmaximize(func() { a.windowMaximized.Set(false) })
	}
}

func (a *App) shellRadius() float32 {
	if a.windowMaximizedSignal().Peek() {
		return 0
	}
	return shellCornerRadius
}

func (a *App) shellPadding() float32 {
	if a.windowMaximizedSignal().Peek() {
		return 0
	}
	return shellInset
}

func (a *App) minimizeWindow() {
	if a.windowControls.Minimize != nil {
		a.windowControls.Minimize()
	}
}

func (a *App) toggleMaximizeWindow() {
	if a.windowControls.ToggleMaximize != nil {
		a.windowControls.ToggleMaximize()
	}
}

func (a *App) closeWindow() {
	if a.windowControls.Close != nil {
		a.windowControls.Close()
	}
}

func (a *App) windowMaximizedSignal() *ui.Signal[bool] {
	if a.windowMaximized == nil {
		a.windowMaximized = ui.NewSignal(false)
	}
	return a.windowMaximized
}
