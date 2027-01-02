package main

import (
	"candle/lang"
	"candle/market"
	"slices"
	"strings"
	"testing"
)

func TestCanadianETFSearchAndWatchImport(t *testing.T) {
	a := testApp()
	for q, want := range map[string]string{"vfv.to": "TSX:VFV", "NEO:IBIT": "NEO:IBIT", "HHL-B.TO": "TSX:HHL.B", "TSX:HHL.B": "TSX:HHL.B", "XEC-U.TO": "TSX:XEC.U", "TSX:BMO": "TSX:BMO"} {
		if hits := a.findings(q, 5); len(hits) == 0 || hits[0].Symbol != want {
			t.Errorf("%s: %v, want %s first", q, hits, want)
		}
		if sectionOf(want) != "ca" {
			t.Errorf("%s filed under %s", want, sectionOf(want))
		}
		if _, ok := a.feedOf(want).(market.Yahoo); !ok {
			t.Errorf("%s not routed to Yahoo", want)
		}
	}
	a.set.Watch = []string{"BTCUSDT"}
	a.importWatch("TSX:VFV, XEC.TO, TSX:SOLQ, TSX:VEQT, TSX:HHL.B, HHL-B.TO, NEO:IBIT, IBIT.NE, NASDAQ:IBIT, TSX:XEC.U, NEO:IBIT.U, TSX:HHL..B")
	want := []string{"BTCUSDT", "TSX:VFV", "TSX:XEC", "TSX:SOLQ", "TSX:VEQT", "TSX:HHL.B", "NEO:IBIT", "US:IBIT", "TSX:XEC.U"}
	if !slices.Equal(a.set.Watch, want) {
		t.Fatalf("import %v, want %v", a.set.Watch, want)
	}
	if said := a.notices[len(a.notices)-1].text; !strings.Contains(said, "2 个没认出：NEO:IBIT.U TSX:HHL..B") {
		t.Fatalf("import notice %q", said)
	}
	lang.Set("en")
	t.Cleanup(func() { lang.Set("") })
	if got := a.venue("NEO:IBIT"); got != "Cboe Canada · CAD" {
		t.Fatalf("venue %q", got)
	}
	if got := a.venue("TSX:XEC.U"); got != "Toronto Stock Exchange · USD" {
		t.Fatalf("USD venue %q", got)
	}
	a.infos["TSX:OTHER"] = market.Symbol{Name: "TSX:OTHER", Base: "OTHER", Quote: "USD"}
	if got := a.venue("TSX:OTHER"); got != "Toronto Stock Exchange · USD" {
		t.Fatalf("metadata venue %q", got)
	}
}

func TestCanadianETFOffscreen(t *testing.T) {
	a := testApp()
	tt := newTester(a, true)
	a.openSymSearch("IBIT.NE")
	tt.Frame()
	tt.Frame()
	if !symbolRowShown(t, a, tt, "NEO:IBIT") {
		t.Fatal("Canadian IBIT missing from symbol search")
	}
	click(t, tt, "IBIT iShares Bitcoin ETF")
	if a.symbol != "NEO:IBIT" {
		t.Fatalf("picked %s", a.symbol)
	}
	a.loading, a.bars, a.atStart, a.stream = false, fakeBars(300, 3_600_000), true, live
	a.cell.repaintData()
	a.publishUI()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("  ·  1小时  ·  Cboe Canada · CAD") {
		t.Fatal("missing Canadian exchange and currency in chart")
	}
	if tt.HasText("实时") {
		t.Fatal("unverified quote freshness claimed live")
	}
}
