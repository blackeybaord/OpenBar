package pine

import (
	"fmt"
	"testing"

	"candle/market"
)

// A buy stop-limit becomes a working limit only when price reaches the stop.
// Mirror each fixture around 100 to test the sell side, too.
func TestStrategyStopLimitActivation(t *testing.T) {
	for _, tc := range []struct {
		name        string
		stop, limit float64
		bars        [][4]float64
		entryBar    int
		entryPx     float64
	}{
		{"limit-before-stop", 105, 99, [][4]float64{{100, 110, 98, 108}, {98, 100, 97, 99}}, 2, 98},
		{"stop-without-limit", 105, 95, [][4]float64{{100, 110, 100, 108}, {96, 100, 94, 99}}, 2, 95},
		{"stop-then-limit", 105, 95, [][4]float64{{100, 106, 90, 101}}, 1, 95},
		{"marketable-at-stop", 105, 108, [][4]float64{{100, 110, 98, 108}}, 1, 105},
		{"gap-marketable", 105, 108, [][4]float64{{107, 112, 106, 111}}, 1, 107},
		{"gap-unmarketable", 105, 108, [][4]float64{{110, 112, 109, 111}, {105, 107, 104, 106}}, 2, 105},
		{"no-stop", 105, 95, [][4]float64{{100, 104, 90, 92}}, -1, 0},
		{"already-triggered-at-placement", 95, 96, [][4]float64{{94, 94, 92, 93}}, 1, 94},
	} {
		for _, side := range []int{1, -1} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, side), func(t *testing.T) {
				mirror := func(p float64) float64 { return 100 + float64(side)*(p-100) }
				dir := "long"
				if side < 0 {
					dir = "short"
				}
				src := fmt.Sprintf(`//@version=6
strategy("Stop-limit", default_qty_type=strategy.fixed, default_qty_value=1)
if bar_index == 0
    strategy.entry("A", strategy.%s, stop=%g, limit=%g)
plot(strategy.position_size)
`, dir, mirror(tc.stop), mirror(tc.limit))
				bars := []market.Bar{bar(0, 100, 101, 99, 100)}
				for i, b := range tc.bars {
					h, l := mirror(b[1]), mirror(b[2])
					bars = append(bars, bar(i+1, mirror(b[0]), max(h, l), min(h, l), mirror(b[3])))
				}
				_, m := run(t, src, bars)
				if tc.entryBar < 0 {
					if len(m.Strategy.Signals) != 0 || m.Strategy.PosSide != 0 {
						t.Fatalf("untriggered order filled: %+v", m.Strategy.Signals)
					}
					return
				}
				if sg := m.Strategy.Signals; len(sg) != 1 || sg[0].Kind != "entry" || sg[0].Bar != tc.entryBar || sg[0].Price != mirror(tc.entryPx) || sg[0].Side != side {
					t.Fatalf("signals = %+v, want one entry at bar %d price %g", sg, tc.entryBar, mirror(tc.entryPx))
				}
			})
		}
	}
}

// The placement bar's earlier range cannot activate or fill a newly
// submitted order. Even with process_orders_on_close, the engine's
// existing convention is that priced orders wait for the next bar.
func TestStrategyStopLimitPlacement(t *testing.T) {
	for _, onClose := range []bool{false, true} {
		for _, tc := range []struct {
			name   string
			stop   float64
			filled bool
		}{
			{"past-high", 105, false},
			{"marketable-stop", 95, true},
		} {
			t.Run(fmt.Sprintf("%s/on-close=%t", tc.name, onClose), func(t *testing.T) {
				src := fmt.Sprintf(`//@version=6
strategy("Placement", default_qty_type=strategy.fixed, default_qty_value=1, process_orders_on_close=%t)
if bar_index == 0
    strategy.entry("A", strategy.long, stop=%g, limit=96)
plot(strategy.position_size)
`, onClose, tc.stop)
				bars := []market.Bar{bar(0, 100, 120, 90, 100), bar(1, 94, 94, 92, 93)}
				_, m := run(t, src, bars)
				sg := m.Strategy.Signals
				if tc.filled {
					if len(sg) != 1 || sg[0].Bar != 1 || sg[0].Price != 94 {
						t.Fatalf("want fill next bar at 94, got %+v", sg)
					}
				} else if len(sg) != 0 {
					t.Fatalf("pre-placement price triggered order: %+v", sg)
				}
			})
		}
	}
}

// The order's limit equals the bar's open, but its fill occurs after the
// stop. An exit then cannot be priced from the open-to-stop movement.
func TestStrategyStopLimitExitAfterActivation(t *testing.T) {
	for _, tc := range []struct {
		dir          string
		stop, target float64
		bar          market.Bar
	}{
		{"long", 105, 104, bar(1, 100, 105, 90, 95)},
		{"short", 95, 96, bar(1, 100, 110, 95, 105)},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			src := fmt.Sprintf(`//@version=6
strategy("Stop-limit exit", default_qty_type=strategy.fixed, default_qty_value=1)
if bar_index == 0
    strategy.entry("A", strategy.%s, stop=%g, limit=100)
    strategy.exit("X", from_entry="A", limit=%g)
plot(strategy.position_size)
`, tc.dir, tc.stop, tc.target)
			_, m := run(t, src, []market.Bar{bar(0, 100, 101, 99, 100), tc.bar})
			if len(m.Strategy.Signals) != 1 || m.Strategy.Signals[0].Bar != 1 || m.Strategy.Signals[0].Price != 100 || len(m.Strategy.Trades) != 0 || m.Strategy.PosSide == 0 {
				t.Fatalf("exit used price before entry: %+v", m.Strategy)
			}
		})
	}
}

func TestStrategyStopLimitWorkingOrder(t *testing.T) {
	bars := []market.Bar{bar(0, 100, 101, 99, 100), bar(1, 100, 110, 100, 102), bar(2, 95, 100, 94, 99)}
	for _, tc := range []struct {
		name, action string
		filled       bool
	}{
		{"cancel", `strategy.cancel("A")`, false},
		{"cancel-all", `strategy.cancel_all()`, false},
		{"repeat", `strategy.entry("A", strategy.long, stop=105, limit=95)`, true},
		{"amend-limit", `strategy.entry("A", strategy.long, stop=105, limit=97)`, true},
		{"replace-trigger", `strategy.entry("A", strategy.long, stop=120, limit=95)`, false},
		{"cancel-replace", `strategy.cancel("A")
    strategy.entry("A", strategy.long, stop=105, limit=95)`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := `//@version=6
strategy("Working stop-limit", default_qty_type=strategy.fixed, default_qty_value=1)
if bar_index == 0
    strategy.entry("A", strategy.long, stop=105, limit=95)
if bar_index == 1
    ` + tc.action + `
plot(strategy.position_size)
`
			_, m := run(t, src, bars)
			if sg := m.Strategy.Signals; tc.filled {
				if len(sg) != 1 || sg[0].Bar != 2 || sg[0].Price != 95 {
					t.Fatalf("working order lost: %+v", sg)
				}
			} else if len(sg) != 0 {
				t.Fatalf("cancelled or replaced order filled: %+v", sg)
			}
		})
	}
}

// Check the saved pending state as the engine rolls back and re-evaluates
// the last bar. A stop hit on a partial candle must not contaminate a rerun
// of that candle, whereas an activated order on a finalized bar persists.
func TestStrategyStopLimitIncremental(t *testing.T) {
	src := `//@version=6
strategy("Stop-limit incremental", default_qty_type=strategy.fixed, default_qty_value=1)
if bar_index == 0
    strategy.entry("A", strategy.long, stop=105, limit=95)
plot(strategy.position_size)
`
	s, err := Compile(src)
	if err != nil {
		t.Fatal(err)
	}
	env := Env{IntervalMs: 3_600_000}
	bars := []market.Bar{bar(0, 100, 101, 99, 100), bar(1, 100, 110, 99, 108), bar(2, 99, 103, 98, 101), bar(3, 94, 100, 93, 99)}
	m := s.Run(nil, bars[:3], nil, 0, env)
	if m.Err != nil || len(m.Strategy.Signals) != 0 {
		t.Fatalf("partial activation: %v", m.Err)
	}
	m = s.Run(m, bars, nil, 2, env)
	full := s.Run(nil, bars, nil, 0, env)
	if m.Err != nil || full.Err != nil {
		t.Fatalf("incremental=%v full=%v", m.Err, full.Err)
	}
	if m.lastFrom != 2 {
		t.Fatalf("expected incremental start at 2, got %d", m.lastFrom)
	}
	if sg := m.Strategy.Signals; len(sg) != 1 || sg[0].Bar != 3 || sg[0].Price != 94 || len(full.Strategy.Signals) != 1 || full.Strategy.Signals[0].Price != 94 {
		t.Fatalf("activation lost: incremental=%+v full=%+v", sg, full.Strategy.Signals)
	}
	// Same last candle revised to remove its stop touch.
	m = s.Run(nil, bars[:2], nil, 0, env)
	bars[1] = bar(1, 100, 104, 99, 103)
	m = s.Run(m, bars, nil, 1, env)
	if m.Err != nil || len(m.Strategy.Signals) != 0 {
		t.Fatalf("stale activation survived rollback: %v %+v", m.Err, m.Strategy.Signals)
	}
}
