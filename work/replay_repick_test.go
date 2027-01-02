package main

import "testing"

// repickFixture is a replay at bar 40 of a flat market at 100, half price on
// bars 30 to 35, before a long is bought there.
func repickFixture(t *testing.T) *application {
	t.Helper()
	a := testApp()
	a.set.Paper.Acct.Leverage = 5
	a.bars = fakeBars(60, hourMs)
	for i := range a.bars {
		b := &a.bars[i]
		b.O, b.H, b.L, b.C = 100, 101, 99, 100
		if i >= 30 && i <= 35 {
			b.O, b.H, b.L, b.C = 50, 51, 49, 50
		}
	}
	a.bars[43].H, a.bars[43].C = 121, 120
	a.bars[46].L, a.bars[46].C = 94, 95
	a.cutAt(40)
	a.replayOrder(1)
	if len(a.replay.sim.Positions) != 1 {
		t.Fatal("missing replay position")
	}
	return a
}

// Taken to a bar before its position's entry and on again, the account has
// at each bar the figures it had there the first time.
func TestReplayRepickKeepsRisk(t *testing.T) {
	a := repickFixture(t)
	sim := &a.replay.sim
	type risk struct{ peak, dd, equity float64 }
	now := func() risk {
		return risk{sim.PeakEquity, sim.MaxDDPct, sim.equity("", a.bars[len(a.bars)-1].C)}
	}
	entry := now()
	a.replayStep(6)
	later := now()
	if later.peak <= entry.peak || later.dd <= entry.dd {
		t.Fatalf("expected a peak and a drawdown after %+v, got %+v", entry, later)
	}
	a.cutAt(30)
	if got := now(); got != entry {
		t.Fatalf("before the entry: %+v, want %+v", got, entry)
	}
	a.replayStep(10)
	if got := now(); got != entry {
		t.Fatalf("back on the entry bar: %+v, want %+v", got, entry)
	}
	a.replayStep(6)
	if got := now(); got != later || len(sim.Trades) != 0 {
		t.Fatalf("after it: %+v, want %+v, trades %+v", got, later, sim.Trades)
	}
}

// A position bought at a bar's close is not stopped out by that bar.
func TestReplayRepickEntryBarStop(t *testing.T) {
	a := repickFixture(t)
	a.replay.full[40].L = 94
	sim := &a.replay.sim
	sim.Positions[0].SL = 95
	a.cutAt(38)
	a.replayStep(2)
	if len(sim.Trades) != 0 {
		t.Fatalf("stopped out by the bar it was bought at the close of: %+v", sim.Trades)
	}
	a.replayStep(6)
	if len(sim.Trades) != 1 || sim.Trades[0].ExitTime != a.replayAt() {
		t.Fatalf("expected the stop after the entry: %+v", sim.Trades)
	}
}

// A position bought inside a bar closes once the replay shows that bar whole,
// stepping by the chart's bars again.
func TestReplayFlattenAfterSmallerSteps(t *testing.T) {
	a := repickFixture(t)
	r := &a.replay
	r.sim.reset()
	r.step = "15m"
	for i := range 8 {
		b := r.full[40]
		b.T += int64(i) * hourMs / 4
		r.sub = append(r.sub, b)
	}
	r.subCut = 0
	a.showSub()
	a.replayStep(2)
	a.replayOrder(1)
	entry := r.sim.Positions[0].Time
	a.setReplayStep("")
	if r.cut != 40 || a.replayAt() >= entry {
		t.Fatalf("at bar %d, %d, entry %d", r.cut, a.replayAt(), entry)
	}
	a.replayFlatten()
	if len(r.sim.Trades) != 1 || r.sim.Trades[0].ExitTime < entry {
		t.Fatalf("entry %d, trades %+v, positions %+v", entry, r.sim.Trades, r.sim.Positions)
	}
}
