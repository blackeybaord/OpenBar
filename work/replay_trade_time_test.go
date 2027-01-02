package main

import "testing"

func TestReplayFlattenAfterRepick(t *testing.T) {
	a := testApp()
	tt := newTester(a, true)
	a.cutAt(100)
	tt.Frame()
	tt.Frame()
	click(t, tt, "买入")
	sim := &a.replay.sim
	if len(sim.Positions) != 1 {
		t.Fatal("missing replay position")
	}
	entry, cash := sim.Positions[0].Time, sim.Cash
	a.startPicking()
	a.pickBar(90)
	tt.Frame()
	tt.Frame()
	if a.replayAt() >= entry {
		t.Fatal("expected a cut before entry")
	}
	click(t, tt, "全部平仓")
	if len(sim.Trades) != 0 || len(sim.Positions) != 1 || sim.Cash != cash {
		t.Fatalf("flatten before entry changed the account: %+v", sim)
	}
	a.replayStep(10)
	tt.Frame()
	tt.Frame()
	click(t, tt, "全部平仓")
	if len(sim.Trades) != 1 || sim.Trades[0].ExitTime != entry {
		t.Fatalf("cannot flatten on the entry bar: %+v", sim.Trades)
	}
}

func TestReplayStopAfterRepick(t *testing.T) {
	a := testApp()
	a.bars = fakeBars(50, 3600000)
	for i := range a.bars {
		b := &a.bars[i]
		b.O, b.H, b.L, b.C = 100, 101, 99, 100
	}
	a.bars[35].L, a.bars[41].L = 94, 94
	a.cutAt(40)
	a.replayOrder(1)
	sim := &a.replay.sim
	sim.Positions[0].SL = 95
	a.cutAt(30)
	a.replayStep(5)
	if len(sim.Trades) != 0 || len(sim.Positions) != 1 {
		t.Fatalf("stop triggered before entry: %+v", sim.Trades)
	}
	a.replayStep(6)
	if len(sim.Trades) != 1 || sim.Trades[0].Why != exitStop || sim.Trades[0].ExitTime != a.replayAt() {
		t.Fatalf("expected stop after entry: %+v", sim.Trades)
	}
}
