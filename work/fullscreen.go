package main

import (
	"runtime"

	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"candle/lang"
)

// fullScreenKey toggles full screen. The Mac's F11 is the system's Show
// Desktop, so the Mac uses ⌃⌘F like its menu.
var fullScreenKey = func() fixedKey {
	if runtime.GOOS == "darwin" {
		return fixedKey{name: "全屏", keys: []ui.KeyShortcut{chord(ui.Ctrl|ui.Super, ui.KeyF)}}
	}
	return fixedKey{name: "全屏", keys: []ui.KeyShortcut{chord(0, ui.KeyF11)}}
}()

var (
	// fullScreenIcon is the four outer corners (⛶), exitFullIcon pulls them in.
	fullScreenIcon = svg("<path d='M2 5.5V2h3.5M10.5 2H14v3.5M14 10.5V14h-3.5M5.5 14H2v-3.5'/>")
	exitFullIcon   = svg("<path d='M5.5 2v3.5H2M14 5.5h-3.5V2M10.5 14v-3.5H14M2 10.5h3.5V14'/>")
)

// hideSystemBars is swapped out in tests.
var hideSystemBars = func(hide bool) { mygo.SystemBars.SetHidden(hide) }

// watchFullScreen keeps w.fullScreen as the OS has it: the Mac's green
// button, the menu and a window manager's own key change it too.
func (a *application) watchFullScreen(w *chartWindow) {
	if a.mobile { // its one window always fills the screen
		return
	}
	w.fullScreen = w.os.IsFullScreen()
	on := func(full bool) {
		a.post(func() {
			w.fullScreen = full
			if full && !a.fullHinted {
				a.fullHinted = true
				a.notify(lang.F("已进入全屏，按 %s 退出", fullScreenKey.String()), "")
			}
			if w == a.mainWindow() {
				a.setMenu()
			}
		})
	}
	w.os.OnEnterFullScreen(func() { on(true) })
	w.os.OnLeaveFullScreen(func() { on(false) })
}

// toggleFullScreen switches the window at hand on a desktop, and a phone's or
// a tablet's system bars.
func (a *application) toggleFullScreen() {
	w := a.chartWindow
	if !a.mobile {
		w.os.SetFullScreen(!w.fullScreen)
		return
	}
	w.fullScreen = !w.fullScreen
	hideSystemBars(w.fullScreen)
	a.publishUI()
}

// fullScreenShortcuts are the full-screen key and, on a desktop, Esc to leave.
func (a *application) fullScreenShortcuts() {
	w := a.chartWindow
	fullScreenKey.on(func() { a.in(w, a.toggleFullScreen) })
	if a.mobile { // Esc is Android's Back
		return
	}
	c := ui.Current()
	ui.Shortcut(0, ui.KeyEscape, func() {
		if w.fullScreen && !c.FocusTakesText() {
			w.os.SetFullScreen(false)
		}
	})
}

// fullscreenButton is the ⛶ button that enters and leaves full screen on
// every device. A narrow desktop window has it in the tools menu instead.
func (a *application) fullscreenButton(t *ui.Theme, k palette) {
	full := modelValue(a, func() bool { return a.chartWindow.fullScreen })
	ui.DynamicOn(full.Get, func(on bool) {
		label := "全屏"
		icon := fullScreenIcon
		if on {
			label, icon = "退出全屏", exitFullIcon
		}
		tip := lang.T(label)
		if !a.mobile {
			tip = withKey(tip, fullScreenKey.String())
		}
		b := ui.ButtonBase().Key("fullscreen-toggle").Style(mygostyle.Width(32), mygostyle.Height(32), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Radius(6), mygostyle.Cursor(mygostyle.CursorPointer)).Label(lang.T(label)).Tooltip(tip)
		if on {
			b.Style(mygostyle.Background(k.chosen))
		} else {
			b.Style(mygostyle.Hover(mygostyle.Background(k.hover)))
		}
		b.Children(func() {
			ink := t.TextMuted
			if a.phone {
				ink = t.Text
			}
			if on {
				ink = k.accent
			}
			ui.Icon(icon).Style(mygostyle.Width(19), mygostyle.Height(19), mygostyle.TextColor(ink))
		}).OnClick(a.toggleFullScreen)
	})
}

func fullScreenMenuLabel(full bool) string {
	if full {
		return "退出全屏幕"
	}
	return "进入全屏幕"
}
