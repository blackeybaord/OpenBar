package main

import (
	"path/filepath"
	"testing"

	mygostyle "github.com/egoist/mygo/style"
)

// 不重叠标签, from the price axis's menu, moves apart the labels of lines, an
// alert and the last price that lie on one another, each then whole, those at
// the axis's bottom edge too. Off, as it starts, they stay at their prices.
func TestSpreadLabels(t *testing.T) {
	a := testApp()
	a.file = filepath.Join(t.TempDir(), "settings.json")
	tt := newTester(a, true)
	defer tt.Close()
	tt.Frame()
	last, step := a.bars[len(a.bars)-1].C, (a.shown.hi-a.shown.lo)/300
	low := a.shown.at(a.plotH-1, a.axis)
	colors := []string{"#ff00ff", "#00ffff", "#ffff00", "#8000ff", "#ff8000"}
	var lines []drawing
	for i, price := range []float64{last - step, last, last + 2*step, low, low} {
		lines = append(lines, drawing{ID: int64(i + 1), Kind: "hline", Color: hx(colors[i]), Pts: []point{{T: a.bars[0].T, P: price}}})
	}
	a.set.Drawings = map[string][]drawing{a.symbol: lines}
	a.set.Alerts = []priceAlert{{ID: 1, Symbol: a.symbol, Cond: "cross", Price: last, Active: true}}
	a.publishUI()
	whole := func() (n int) {
		a.cell.repaintData()
		tt.Frame()
		tt.Frame()
		img, x := tt.Image(), int(a.bounds.X+a.bounds.W)-3 // right of the labels' text
		cols := []mygostyle.Color{paletteFor(true).amber, a.barInkColor(a.bars, len(a.bars)-1, paletteFor(true))}
		for _, c := range colors {
			cols = append(cols, mygostyle.Hex(c))
		}
		for _, c := range cols {
			rows := 0
			for y := int(a.bounds.Y); y < int(a.bounds.Y+a.plotH); y++ {
				if colorNear(img.At(x, y), c) {
					rows++
				}
			}
			if rows >= 18 {
				n++
			}
		}
		return n
	}
	before := whole()
	shot(t, tt, "labels-overlap")
	if before > 3 {
		t.Fatalf("%d of 7 labels whole with the switch off: they were to lie on one another", before)
	}
	tt.RightClickAt(testPoint(a.bounds.X+a.plotW+20, a.bounds.Y+100))
	if err := tt.ChooseMenuItem("不重叠标签"); err != nil {
		t.Fatalf("%v in %q", err, tt.Menu())
	}
	after := whole()
	shot(t, tt, "labels-spread")
	if after != 7 {
		t.Fatalf("%d of 7 labels whole, want all", after)
	}
	if !loadSettings(a.file).Chart.SpreadLabels {
		t.Fatal("the switch was not saved")
	}
}
