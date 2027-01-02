package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func fullTestKey(tt *ui.Tester) {
	press(tt, fullScreenKey.keys[0].Mods, fullScreenKey.keys[0].Key)
	tt.Frame()
}

// The key, the ⛶ button and the OS's own controls all change the same state.
func TestFullScreenFollowsTheWindow(t *testing.T) {
	a := testApp()
	w := &testWindow{}
	a.mainWindow().os = w
	a.watchFullScreen(a.mainWindow())
	tt := newTester(a, true)
	t.Cleanup(tt.Close)
	fullTestKey(tt)
	if !w.full {
		t.Fatal("the key did not enter full screen")
	}
	click(t, tt, "退出全屏")
	if w.full {
		t.Fatal("the button did not leave full screen")
	}
	w.SetFullScreen(true) // the Mac's green button
	tt.Frame()
	click(t, tt, "退出全屏")
	if w.full {
		t.Fatal("the button did not follow the OS into full screen")
	}
}

// Esc does what it did before, and leaves full screen once nothing else
// wants it.
func TestEscLeavesFullScreenOnlyWhenIdle(t *testing.T) {
	a := testApp()
	w := &testWindow{}
	a.mainWindow().os = w
	a.watchFullScreen(a.mainWindow())
	tt := newTester(a, false)
	t.Cleanup(tt.Close)
	fullTestKey(tt)
	for _, c := range []struct {
		name string
		open func()
		busy func() bool
	}{
		{"dialog", a.openSettings, a.modalOpen},
		{"drawing tool", func() { a.pickTool("trend") }, func() bool { return a.tool != "" }},
		{"popover", func() { click(t, tt, "工具") }, func() bool { return a.toolsMenu }},
		{"replay's start", func() { click(t, tt, "回放") }, func() bool { return a.replay.picking }},
	} {
		c.open()
		a.publishUI()
		tt.Frame()
		tt.Frame()
		if !c.busy() {
			t.Fatalf("%s did not open", c.name)
		}
		press(tt, 0, ui.KeyEscape)
		tt.Frame()
		if c.busy() || !w.full {
			t.Fatalf("Esc on the %s: still open %v, full screen %v", c.name, c.busy(), w.full)
		}
	}
	press(tt, 0, ui.KeyEscape)
	if w.full {
		t.Fatal("an idle Esc did not leave full screen")
	}
}

func TestFullScreenTargetsItsOwnWindow(t *testing.T) {
	a, main, opened := windowsApp(t, defaultSettings())
	t.Cleanup(main.Close)
	mainOS := &testWindow{}
	a.mainWindow().os = mainOS
	a.openChartInWindow(a.activeCell())
	child := opened["chart-1"]
	fullTestKey(child.Tester)
	if !child.full || mainOS.full || !a.windows[1].fullScreen {
		t.Fatal("the key in a second window did not fill the screen with it alone")
	}
}

func TestPhoneFullScreenHidesSystemBars(t *testing.T) {
	old, hidden := hideSystemBars, false
	hideSystemBars = func(hide bool) { hidden = hide }
	t.Cleanup(func() { hideSystemBars = old })
	a, tt := phoneApp(393, 759)
	t.Cleanup(tt.Close)
	click(t, tt, "全屏")
	if !hidden {
		t.Fatal("the button did not hide the system bars")
	}
	click(t, tt, "更多功能")
	click(t, tt, "全屏")
	if hidden || a.chartWindow.fullScreen {
		t.Fatal("更多功能 did not bring the system bars back")
	}
}
