package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func tabCenter(t *testing.T, tt *ui.Tester, name string) ui.Point {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTab, name)
	if !ok {
		t.Fatalf("tab %q not found", name)
	}
	return ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
}

func tabOrder(list []*request) []string {
	out := make([]string, 0, len(list))
	for _, req := range list {
		out = append(out, req.name.Peek())
	}
	return out
}

func TestTabReorderMovesTabAndSelection(t *testing.T) {
	app, tt := newTestApp(t)
	before := tabOrder(app.httpTabs.Peek())
	if len(before) < 3 {
		t.Fatalf("need at least 3 tabs, got %v", before)
	}
	first := before[0]
	target := before[2]

	app.httpSelected.Set(0)
	tt.Frame()
	from := tabCenter(t, tt, first)
	to := tabCenter(t, tt, target)
	tt.Drag(from, ui.Point{X: to.X + 4, Y: to.Y})
	tt.Frame()

	after := tabOrder(app.httpTabs.Peek())
	moved := false
	for i, name := range after {
		if name == first {
			moved = i > 0
			break
		}
	}
	if !moved {
		t.Fatalf("tab %q did not move: before %v, after %v", first, before, after)
	}
	if got := app.httpTabs.Peek()[app.httpSelected.Peek()].name.Peek(); got != first {
		t.Fatalf("selected tab after drag = %q, want %q", got, first)
	}
}
