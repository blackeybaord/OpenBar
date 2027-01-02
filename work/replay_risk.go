package main

import "candle/market"

// A replayRisk is the paper account's peak equity and deepest drawdown before
// a bar, open from at to end, that changed them.
type replayRisk struct {
	at, end int64
	peak    float64
	dd      float64
}

// barEnd is the exclusive end time of bar i: the next bar's open, or as long
// after its own as the one before.
func barEnd(bars []market.Bar, i int) int64 {
	switch {
	case i+1 < len(bars):
		return bars[i+1].T
	case i > 0:
		return bars[i].T + (bars[i].T - bars[i-1].T)
	}
	return bars[i].T + 1
}

// advanceAccount has the paper account trade through bar i of bars. What it
// did at that bar's time or later does not meet the bar's prices: an entry is
// at the close of its bar, or inside it.
func (r *replayState) advanceAccount(bars []market.Bar, i int) {
	r.keepRisk(bars, i, func() {
		r.sim.until = bars[i].T
		r.sim.onBar("", bars[i])
	})
}

// keepRisk has do trade bar i of bars, if it does, and values the account at
// the bar's close, keeping the risk before if that changed it.
func (r *replayState) keepRisk(bars []market.Bar, i int, do func()) {
	before := replayRisk{at: bars[i].T, end: barEnd(bars, i), peak: r.sim.PeakEquity, dd: r.sim.MaxDDPct}
	do()
	r.sim.until = before.end
	r.sim.mark("", bars[i].C)
	if r.sim.PeakEquity != before.peak || r.sim.MaxDDPct != before.dd {
		r.risk = append(r.risk, before)
	}
}

// placeAccount takes the paper account to the replay's newest bar, without
// trading there. The peak and the drawdown of the bars after it are taken
// back, as far as to the account's newest trade or order, which stays.
func (r *replayState) placeAccount() {
	bars, cut := r.newest()
	end, lock := barEnd(bars, cut), r.sim.lockedAt()
	for i := len(r.risk) - 1; i >= 0 && r.risk[i].end > end && r.risk[i].at > lock; i-- {
		r.sim.PeakEquity, r.sim.MaxDDPct = r.risk[i].peak, r.risk[i].dd
		r.risk = r.risk[:i]
	}
	r.keepRisk(bars, cut, func() {})
}
