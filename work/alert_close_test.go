package main

import (
	"strings"
	"testing"
	"time"

	"candle/pine"
)

// Like Bitget, some live feeds signal a new bar without a separate close
// event for the old one. A Pine condition must still see the old bar close.
func TestPineAlertClosesOnStreamRollover(t *testing.T) {
	a, _ := customApp(t)
	a.bars = levelBars(hourMs)
	script, err := pine.Compile(`//@version=6
indicator("Close signal", overlay=true)
alertcondition(barstate.isconfirmed and close > 1010, "BUY", "BUY {{time}} {{close}}")`)
	if err != nil {
		t.Fatal(err)
	}
	kind := scriptKind("pine:Close signal", script, "", "")
	customs[kind.key] = &kind
	desk := deskOf(a)
	a.addAlert(priceAlert{Symbol: a.symbol, Interval: a.interval, Cond: "cond", IndKind: kind.key, NoSound: true})
	tt := newTester(a, true)
	start := a.bars[len(a.bars)-1].T
	stream(a, a.cell, a.bars, func(hear func(int, float64)) {
		hear(0, 1020)
		if len(*desk) != 0 {
			t.Fatalf("fired on open bar: %q", *desk)
		}
		hear(1, 1005)
		tt.Frame()
		if len(*desk) != 1 || !strings.Contains((*desk)[0], "BUY "+time.UnixMilli(start).UTC().Format(time.RFC3339)+" 1020.00") {
			t.Fatalf("expected one alert with the closed bar's time and price: %q", *desk)
		}
		hear(1, 1025)
		if len(*desk) != 1 {
			t.Fatalf("fired on open new bar: %q", *desk)
		}
		hear(2, 1000)
		if len(*desk) != 2 {
			t.Fatalf("second bar did not close exactly once: %q", *desk)
		}
	})
}
