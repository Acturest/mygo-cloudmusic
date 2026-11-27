package app

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The sidebar shows what the settings have it show, in their order, the
// home page always among them.
func TestSidebarCustomize(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if !tt.HasText("排行榜") || !tt.HasText("音乐云盘") {
		t.Fatalf("the sidebar shows nothing: %q", tt.Texts())
	}
	a.setSideShown("charts", false)
	tt.Frame()
	if tt.HasText("排行榜") {
		t.Error("the sidebar still lists the chart hidden")
	}
	a.setSideShown("home", false)
	if !a.settings.sideOn("home") {
		t.Error("为你推荐 was hidden")
	}
	order := a.settings.sideOrder()
	a.moveSide("cloud", true)
	moved := a.settings.sideOrder()
	if slices.Index(moved, "cloud") >= slices.Index(order, "cloud") {
		t.Error("moving 音乐云盘 up did not move it")
	}
	if a.settings.sideOrder()[0] != "home" {
		t.Errorf("the order starts with %q, want 为你推荐", a.settings.sideOrder()[0])
	}
}
