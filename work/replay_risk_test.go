package main

import "testing"

func replayRiskFixture(t *testing.T) *application {
	t.Helper()
	a := testApp()
	a.bars = fakeBars(50, 3600000)
	for i := range a.bars {
		b := &a.bars[i]
		b.O, b.H, b.L, b.C = 100, 101, 99, 100
	}
	a.bars[33].H, a.bars[33].C = 106, 105
	a.bars[35].H, a.bars[35].C = 121, 120
	a.cutAt(30)
	a.replayOrder(1)
	if len(a.replay.sim.Positions) != 1 {
		t.Fatal("missing replay position")
	}
	return a
}

func TestReplayRewindPeak(t *testing.T) {
	a := replayRiskFixture(t)
	sim := &a.replay.sim
	a.replayStep(3)
	peak := sim.PeakEquity
	a.replayStep(4)
	if sim.PeakEquity <= peak {
		t.Fatal("did not reach a higher peak")
	}
	a.replayStep(-4)
	if sim.PeakEquity != peak || sim.Marks[""] != 105 {
		t.Fatalf("at bar 33 got peak %v and marks %v, want %v at 105", sim.PeakEquity, sim.Marks, peak)
	}
}

func TestReplayRewindDrawdown(t *testing.T) {
	for _, smaller := range []bool{false, true} {
		a := replayRiskFixture(t)
		r := &a.replay
		if smaller {
			r.step = "5m"
			r.sub = append(r.sub, r.full[30:38]...)
			for i := range r.sub {
				r.sub[i].T = r.full[30].T + int64(i)*300000
			}
			a.showSub()
		}
		a.replayStep(4)
		at, peak, dd := a.replayAt(), r.sim.PeakEquity, r.sim.MaxDDPct
		a.replayStep(3)
		later := r.sim.MaxDDPct
		if later <= dd {
			t.Fatal("expected a deeper drawdown")
		}
		for range 3 {
			if !a.replayStep(-3) || a.replayAt() != at || r.sim.PeakEquity != peak || r.sim.MaxDDPct != dd {
				t.Fatalf("sub=%v: got peak %v, DD %v, want %v, %v", smaller, r.sim.PeakEquity, r.sim.MaxDDPct, peak, dd)
			}
			if !a.replayStep(3) || r.sim.MaxDDPct != later {
				t.Fatal("forward replay changed the drawdown")
			}
		}
	}
}

func TestReplayRewindReset(t *testing.T) {
	a := replayRiskFixture(t)
	a.replayStep(7)
	tt := newTester(a, true)
	tt.Frame()
	click(t, tt, "回放统计")
	tt.Frame()
	tt.Frame()
	click(t, tt, "重置模拟账户")
	a.replayStep(-5)
	sim := &a.replay.sim
	if sim.PeakEquity != sim.Initial || sim.MaxDDPct != 0 || sim.busy() {
		t.Fatalf("rewind restored a previous account: %+v", sim)
	}
}
