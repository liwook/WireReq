package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestView(t *testing.T) {
	tt := ui.NewTester(view, 480, 360)
	if !tt.HasText("WireReq") {
		t.Errorf("missing app title, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding, at %v", u)
	}
}
