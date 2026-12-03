package app

import (
	"math"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The settings show one page at a time, chosen in the sidebar.
func TestSettingsPages(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tt := ui.NewTester(a.settingsView, 780, 720)
	tt.Frame()
	if !tt.HasText("未登录") {
		t.Fatalf("the account page shows nothing: %q", tt.Texts())
	}
	if err := tt.Click("外观"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("列表") {
		t.Errorf("the appearance page shows nothing: %q", tt.Texts())
	}
	if err := tt.Click("播放"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("音质") {
		t.Error("the playback page shows nothing")
	}
	if !tt.HasText("滚轮音量") {
		t.Error("the playback page has no wheel volume step")
	}
	if tt.HasText("列表") {
		t.Error("the appearance page stayed beside the playback page")
	}
	if err := tt.Click("侧栏"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("始终显示") || !tt.HasText("音乐云盘") {
		t.Fatalf("the sidebar page shows nothing: %q", tt.Texts())
	}
	if err := tt.Click("显示排行榜"); err != nil {
		t.Fatalf("the sidebar page cannot hide an item: %v", err)
	}
	tt.Frame()
	if a.settings.sideOn("charts") {
		t.Error("hiding 排行榜 did not hide it")
	}
	if err := tt.Click("歌词"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("原文下") || !tt.HasText("其他来源逐字歌词") || !tt.HasText("歌词字号") {
		t.Fatalf("the lyrics page shows nothing: %q", tt.Texts())
	}
	if err := tt.Click("音译"); err != nil {
		t.Fatalf("the lyrics page cannot choose the romanization: %v", err)
	}
	tt.Frame()
	if a.settings.LyricUnder != 1 {
		t.Error("choosing the romanization did not keep")
	}
	if err := tt.Click("缓存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("缓存位置") || !tt.HasText("其它缓存") {
		t.Error("the cache page shows nothing")
	}
	if err := tt.Click("通用"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("允许多开应用") {
		t.Error("the general page shows nothing")
	}
	if tt.HasText("缓存位置") {
		t.Error("the cache page stayed beside the general page")
	}
	if runtime.GOOS == "windows" {
		if !tt.HasText("底部预览窗控件") || !tt.HasText("隐藏") || !tt.HasText("极简") || !tt.HasText("完整") {
			t.Errorf("the general page has no choice of the preview's buttons: %q", tt.Texts())
		}
		if err := tt.Click("完整"); err != nil {
			t.Fatalf("cannot choose the full toolbar: %v", err)
		}
		tt.Frame()
		if a.settings.ThumbBar != thumbBarFull {
			t.Errorf("the full toolbar did not keep: %q", a.settings.ThumbBar)
		}
		if err := tt.Click("隐藏"); err != nil {
			t.Fatalf("cannot hide the toolbar: %v", err)
		}
		tt.Frame()
		if a.settings.ThumbBar != thumbBarHidden {
			t.Errorf("hiding the toolbar did not keep: %q", a.settings.ThumbBar)
		}
	}
}

// A notch of the wheel moves the volume by the step chosen, 10% by
// default.
func TestWheelVolumeStep(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.volume = 0.5
	a.settings.VolumeStep = 20
	if !a.scrollVolume(ui.InputEvent{Kind: ui.InputScroll, DY: 1}) {
		t.Fatal("the wheel was not taken as a volume change")
	}
	if math.Abs(a.volume-0.3) > 1e-6 {
		t.Errorf("a notch moved the volume to %v, want 0.3", a.volume)
	}
	a.volume = 0.5
	a.settings.VolumeStep = 0
	a.scrollVolume(ui.InputEvent{Kind: ui.InputScroll, DY: 1})
	if math.Abs(a.volume-0.4) > 1e-6 {
		t.Errorf("the default notch moved the volume to %v, want 0.4", a.volume)
	}
}
