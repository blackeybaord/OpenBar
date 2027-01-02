package main

import (
	"math"
	"strconv"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"candle/lang"
)

// A chartPoint is a point a script has picked on the chart: the places of
// its input.time among the kind's times and of its input.price among the
// params, -1 for none.
type chartPoint struct {
	name        string
	time, price int
}

// points are those of k's inputs with confirm = true, in the script's order.
// The only input.time and the only input.price of an inline are one point,
// as TradingView's.
func (k *indKind) points() (out []chartPoint) {
	type line struct{ group, inline string }
	input := func(j int) (pd paramDef, isTime bool) {
		if j >= len(k.params) {
			return k.times[j-len(k.params)], true
		}
		return k.params[j], false
	}
	times, prices := map[line]int{}, map[line]int{}
	for _, j := range k.order() {
		if pd, isTime := input(j); pd.confirm && pd.inline != "" {
			if isTime {
				times[line{pd.group, pd.inline}]++
			} else {
				prices[line{pd.group, pd.inline}]++
			}
		}
	}
	pairs := map[line]int{} // the places in out of those half made
	for _, j := range k.order() {
		pd, isTime := input(j)
		if !pd.confirm {
			continue
		}
		l := line{pd.group, pd.inline}
		i, half := pairs[l]
		if !half {
			i = len(out)
			out = append(out, chartPoint{pd.name, -1, -1})
			if times[l] == 1 && prices[l] == 1 {
				pairs[l] = i
			}
		} else if pd.name != "" {
			if out[i].name != "" {
				out[i].name += " · "
			}
			out[i].name += pd.name
		}
		if isTime {
			out[i].time = j - len(k.params)
		} else {
			out[i].price = j
		}
	}
	return out
}

// pointsLeft are the points still to be picked, the next one first, and
// whose they are; none when none are being picked.
func (a *application) pointsLeft() (*indicator, *indKind, []chartPoint) {
	ind := a.indicatorByID(a.pointInd)
	if ind == nil {
		return nil, nil, nil
	}
	kind, _ := kindOf(ind.Kind)
	pts := kind.points()
	return ind, kind, pts[min(a.pointN, len(pts)):]
}

func (a *application) picksPoints() bool {
	_, _, left := a.pointsLeft()
	return len(left) > 0
}

// addByHand adds k as the user does, who then picks its points if it has any.
func (a *application) addByHand(k *indKind) {
	a.addIndicator(k)
	a.startPoints(a.indicators[len(a.indicators)-1].ID)
}

// startPoints has the points of the indicator id picked on the chart, its
// values staying as they are till then.
func (a *application) startPoints(id int64) {
	kind, _ := kindOf(a.indicatorByID(id).Kind)
	if len(kind.points()) == 0 {
		return
	}
	if a.replay.picking {
		a.cancelPicking()
	}
	a.putDown()
	a.indList = false // it covers the chart
	a.cell.tracking = false
	a.pointInd, a.pointN = id, 0
	a.publishUI()
}

// endPoints leaves the points not picked yet as they are.
func (a *application) endPoints() {
	a.pointInd = 0
	a.publishUI()
}

// pointInput takes a click, or a finger's tap, as the next point: a drag
// pans the chart. A price is one of the indicator's own pane.
func (a *application) pointInput(ev ui.PointerEvent) bool {
	slop := 3.0
	if a.mobile {
		slop = 8
	}
	if ev.Kind != ui.PointerRelease || a.drag != dragChart || math.Hypot(float64(ev.X-a.pressX), float64(ev.Y-a.pressY)) > slop {
		return false
	}
	a.drag = dragNone
	ind, kind, left := a.pointsLeft()
	pt := left[0]
	if pt.price >= 0 {
		var pane int64
		if kind.pane {
			pane = ind.ID
		}
		m, ok := a.mapperAt(ev.Y)
		if !ok || m.pane != pane {
			return true
		}
		p := m.snap(ev.X, ev.Y-m.top, a.magnet(ev.Mods&ui.Cmd != 0)).P
		if pane == 0 {
			p = a.roundPrice(a.symbol, p)
		} else {
			p, _ = strconv.ParseFloat(strconv.FormatFloat(p, 'g', 6, 64), 64)
		}
		ind.Params[pt.price] = kind.params[pt.price].fit(p)
	}
	if pt.time >= 0 {
		_, ms := a.hoverSlot(ev.X)
		ind.setTime(kind, pt.time, ms)
	}
	a.pointN++
	a.save()
	return true
}

// pointHint says which point a click picks, "" while none is.
func (a *application) pointHint() string {
	_, kind, left := a.pointsLeft()
	if len(left) == 0 {
		return ""
	}
	n := len(kind.points())
	hint := "点击图表选点 %d/%d：%s"
	if kind.pane && left[0].price >= 0 {
		hint = "点击指标的副图选点 %d/%d：%s"
	}
	text := lang.F(hint, n-len(left)+1, n, kind.short)
	if name := left[0].name; name != "" {
		text += " · " + shorten(name, 40)
	}
	return text
}

// pointBar, over the time axis and a replay's bar, says what to click and stops the picking,
// for a finger has no Esc.
func (a *application) pointBar(k palette, hint string) {
	owner := a.cell
	bottom := timeH + 12 + a.phoneStepRoom()
	if a.replay.active && !a.phone {
		bottom += 48
	}
	ui.Row().Key("points").Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(owner.axisWidth), mygostyle.Bottom(bottom), mygostyle.Padding(0, 8), mygostyle.Justify(mygostyle.Center)).PassThrough(true).Children(func() {
		ui.Row().Key("point-bar").Style(mygostyle.Height(36), mygostyle.MinWidth(0), mygostyle.Padding(mygostyle.Pad(0, 4, 0, 14).Logical()), mygostyle.Gap(10), mygostyle.Align(mygostyle.Center), mygostyle.Radius(8), mygostyle.Background(k.field), mygostyle.BorderWidth(1), mygostyle.BorderColor(k.accent), mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: mygostyle.RGBA(0, 0, 0, 0.25)})).Children(func() {
			ui.Text(hint).Style(mygostyle.FontSize(13), mygostyle.SingleLine(true), mygostyle.MinWidth(0), mygostyle.Shrink(1))
			ui.Button(lang.T("取消")).Key("point-cancel").Label(lang.T("取消选点")).Style(mygostyle.NoShrink(true)).OnClick(func() {
				a.on(owner, a.endPoints)
			})
		})
	})
}
