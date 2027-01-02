package main

import (
	"math"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"

	"candle/lang"
)

// A chart's price-to-bar ratio, locked from its menu, holds through a zoom of
// either axis, is its own unless the layout syncs the price scale, and is
// taken anew on a log scale and on another market, where it would flatten the
// bars. The settings type it, and 取消 puts it back.
func TestRatioLock(t *testing.T) {
	a := layoutApp("2v", [2]string{"ETHUSDT", "1h"})
	a.file = filepath.Join(t.TempDir(), "settings.json")
	tt := newTester(a, true)
	defer tt.Close()
	tt.Frame()
	c, other := a.cells[0], a.cells[1]
	shows := func(c *cell, want float64, when string) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		if got := c.shown.ratio(c.axis, c.view.spacing); math.Abs(got-want) > want*1e-6 {
			t.Fatalf("%s: the chart shows %v a bar, want %v", when, got, want)
		}
	}
	free := c.shown.ratio(c.axis, c.view.spacing)
	at := testPoint(c.bounds.X+300, c.bounds.Y+200)
	tt.RightClickAt(at)
	if err := tt.ChooseMenuItem(lang.F("锁定价格/K 线比率（%s）", scaleRatioText(free))); err != nil {
		t.Fatalf("%v in %q", err, tt.Menu())
	}
	shows(c, free, "locked")
	if other.lock.On || !loadSettings(a.file).Charts[0].RatioLock.On {
		t.Fatalf("the other chart's lock %+v, saved %+v", other.lock, loadSettings(a.file).Charts[0].RatioLock)
	}

	a.on(c, func() { a.onChartView(c, func(n int) { a.zoomTime(2, 300, 200, n) }) })
	shows(c, free, "bars zoomed")
	was := c.view.spacing
	axis := testPoint(c.bounds.X+c.plotW+20, c.bounds.Y+100)
	tt.Drag(axis, testPoint(axis.X, axis.Y+60))
	shows(c, free, "price axis dragged")
	if c.view.spacing >= was {
		t.Fatalf("the price axis dragged left the bars %v wide, from %v", c.view.spacing, was)
	}

	a.set.Chart.Scale = "log"
	a.publishUI()
	tt.Frame()
	tt.Frame()
	if lo, hi := priceRange(c.bars); !c.lock.Log || c.shown.hi < lo || c.shown.lo > hi || c.shown.hi/c.shown.lo > 10 {
		t.Fatalf("on a log scale the lock is %+v, the prices %+v", c.lock, c.shown)
	}
	a.set.Chart.Scale = ""
	a.publishUI()
	tt.Frame()
	tt.Frame()

	shot(t, tt, "ratio-lock-charts")
	a.set.Sync.PriceScale = true
	kept := c.lock
	a.openSettingsPage("坐标")
	tt.Frame()
	tt.Frame()
	shot(t, tt, "ratio-lock-settings")
	field, ok := tt.AccessByRole(ui.RoleTextField, "价格/K 线比率")
	if !ok {
		t.Fatal("the settings lack the ratio")
	}
	tt.ClickAt(field.Bounds.Center())
	press(tt, ui.Cmd, ui.KeyA)
	tt.Type(strconv.FormatFloat(kept.Ratio*1.5, 'f', -1, 64))
	shows(c, kept.Ratio*1.5, "typed")
	shows(other, kept.Ratio*1.5, "typed, synced")
	if c.saved().RatioLock != kept {
		t.Fatalf("a preview would be saved: %+v", c.saved().RatioLock)
	}
	click(t, tt, "取消")
	if c.lock != kept || other.lock.On {
		t.Fatalf("取消 left %+v and %+v, want %+v and none", c.lock, other.lock, kept)
	}

	a.on(c, func() { a.open("DOGEUSDT", "1h") })
	c.loading, c.bars, c.atStart = false, fakeBars(600, 3600_000), true
	for i := range c.bars {
		b := &c.bars[i]
		b.O, b.H, b.L, b.C = b.O/1e5, b.H/1e5, b.L/1e5, b.C/1e5
	}
	a.publishUI()
	tt.Frame()
	tt.Frame()
	if lo, hi := priceRange(c.bars); !c.lock.On || c.shown.hi-c.shown.lo > 2*(hi-lo) {
		t.Fatalf("another market, its bars at %v to %v, shows %+v", lo, hi, c.shown)
	}
}
