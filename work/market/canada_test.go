package market

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCanadaTickers(t *testing.T) {
	cases := []struct{ id, ticker, currency string }{
		{"TSX:VFV", "VFV.TO", "CAD"}, {"TSX:XEC", "XEC.TO", "CAD"},
		{"TSX:SOLQ", "SOLQ.TO", "CAD"}, {"TSX:VEQT", "VEQT.TO", "CAD"},
		{"TSX:HHL.B", "HHL-B.TO", "CAD"}, {"NEO:IBIT", "IBIT.NE", "CAD"},
		{"TSX:XEC.U", "XEC-U.TO", "USD"}, {"TSX:BAM.PR.A", "BAM-PR-A.TO", ""},
	}
	for _, c := range cases {
		in, ok := InstrumentOf(c.id)
		if !ok || !IsYahoo(c.id) || !IsListed(c.id) || in.Ticker != c.ticker || in.Currency != c.currency {
			t.Errorf("%s: %+v, %v", c.id, in, ok)
		}
		for _, q := range []string{c.id, strings.ToLower(c.ticker), c.ticker} {
			if back, ok := CanadaShare(q); !ok || back.ID != c.id || back.Ticker != c.ticker {
				t.Errorf("%q: %+v, %v", q, back, ok)
			}
		}
		if _, ok := backupMarketOf(c.id); ok || IsUSStock(c.id) || TwelveServes(c.id) {
			t.Errorf("%s routed to a different source", c.id)
		}
	}
	for _, invalid := range []string{"IBIT", "US:IBIT", "CBOE:IBIT", "TSX:", "TSX:HHL..B", "TSX:..B", "NEO:IBIT.", "NEO:IBIT.U", "IBIT-U.NE", "IBIT.X", "^GSPTSE"} {
		if in, ok := CanadaShare(invalid); ok {
			t.Errorf("unexpected Canada match %q: %+v", invalid, in)
		}
	}
}

func TestCanadaRegularSession(t *testing.T) {
	for _, id := range []string{"TSX:VFV", "NEO:IBIT"} {
		in, _ := InstrumentOf(id)
		if in.Minutes() != 390 || in.Loc.String() != "America/Toronto" {
			t.Fatalf("%s: %+v", id, in)
		}
		for _, c := range []struct {
			month time.Month
			hour  int
		}{{time.January, 14}, {time.July, 13}} {
			day := time.Date(2026, c.month, 8, 19, 0, 0, 0, time.UTC)
			want := time.Date(2026, c.month, 8, c.hour, 30, 0, 0, time.UTC)
			if got := in.SessionStart(day.UnixMilli()); got != want.UnixMilli() {
				t.Errorf("%s: %s, want %s", id, time.UnixMilli(got), want)
			}
		}
		// The Canadian schedule is not affected by the extended-hours US toggle.
		fri := time.Date(2026, 7, 10, 15, 45, 0, 0, toronto)
		mon := time.Date(2026, 7, 13, 9, 30, 0, 0, toronto)
		for _, eth := range []bool{false, true} {
			s := ScheduleFor(id, "15m", eth, false)
			if !s.Active() || s.Step(fri.UnixMilli(), 1, 900_000) != mon.UnixMilli() {
				t.Errorf("%s: bad weekend projection", id)
			}
		}
	}
}

func TestCanadaYahooSearch(t *testing.T) {
	got, err := parseSearch([]byte(`{"quotes":[{"symbol":"IBIT","exchange":"NMS","quoteType":"ETF","shortname":"US Bitcoin ETF"},{"symbol":"IBIT.NE","exchange":"NEO","quoteType":"ETF","shortname":"Canadian Bitcoin ETF"},{"symbol":"IBIT-U.NE","exchange":"NEO","quoteType":"ETF","shortname":"USD units"},{"symbol":"HHL-B.TO","exchange":"TOR","quoteType":"ETF"},{"symbol":"VFV.TO","exchange":"TOR","quoteType":"ETF"},{"symbol":"BMO.TO","exchange":"TOR","quoteType":"EQUITY","shortname":"Bank of Montreal"},{"symbol":"BAD.TO","exchange":"NMS","quoteType":"ETF"},{"symbol":"^GSPTSE","exchange":"TOR","quoteType":"INDEX"},{"symbol":"BAD.NE","exchange":"TOR","quoteType":"ETF"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, in := range got {
		ids = append(ids, in.ID)
	}
	if want := []string{"US:IBIT", "NEO:IBIT", "TSX:HHL.B", "TSX:VFV", "TSX:BMO"}; !slices.Equal(ids, want) {
		t.Fatalf("%v, want %v", ids, want)
	}
}

func TestCanadaYahooHistoryAndQuotes(t *testing.T) {
	// All fixture prices are invented; no vendor data or account information.
	for _, tc := range []struct{ id, ticker, currency string }{{"TSX:HHL.B", "HHL-B.TO", "CAD"}, {"NEO:IBIT", "IBIT.NE", "CAD"}, {"TSX:XEC.U", "XEC-U.TO", "USD"}} {
		t.Run(tc.id, func(t *testing.T) {
			// Keep the fixture in Yahoo's rolling intraday history window.
			now := time.Now().In(toronto).AddDate(0, 0, -1)
			for now.Weekday() == time.Saturday || now.Weekday() == time.Sunday {
				now = now.AddDate(0, 0, -1)
			}
			start := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, toronto)
			client := backupClient(t, func(r *http.Request) (*http.Response, error) {
				q := r.URL.Query()
				if strings.HasSuffix(r.URL.Path, "/spark") {
					if q.Get("symbols") != tc.ticker {
						t.Fatalf("spark requested %s", q.Get("symbols"))
					}
					return backupReply(200, []byte(fmt.Sprintf(`{%q:{"close":[20],"chartPreviousClose":19},"IBIT":{"close":[999]}}`, tc.ticker))), nil
				}
				if r.URL.Path != "/v8/finance/chart/"+tc.ticker {
					t.Fatalf("wrong ticker %s", r.URL)
				}
				iv := q.Get("interval")
				exchange := "TOR"
				if strings.HasPrefix(tc.id, "NEO:") {
					exchange = "NEO"
				}
				return backupReply(200, []byte(fmt.Sprintf(`{"chart":{"result":[{"meta":{"symbol":%q,"exchangeName":%q,"currency":%q,"priceHint":2,"instrumentType":"ETF","exchangeTimezoneName":"America/Toronto","dataGranularity":%q},"timestamp":[%d],"indicators":{"quote":[{"open":[10],"high":[12],"low":[8],"close":[10],"volume":[100]}],"adjclose":[{"adjclose":[5]}]}}],"error":null}}`, tc.ticker, exchange, tc.currency, iv, start.Unix()))), nil
			})
			y := Yahoo{HTTP: client, Base: "https://yahoo.test"}
			ctx := context.Background()
			for _, iv := range []string{"1d", "15m"} {
				bars, err := y.Klines(ctx, tc.id, iv, start.UnixMilli(), 1)
				if err != nil || len(bars) != 1 || bars[0].C != 5 || bars[0].V != 100 {
					t.Fatalf("%s: %v %v", iv, bars, err)
				}
			}
			syms, err := y.Symbols(ctx, tc.id)
			if err != nil || len(syms) != 1 || syms[0].Name != tc.id || syms[0].Quote != tc.currency {
				t.Fatalf("symbols %v, %v", syms, err)
			}
			quotes, err := y.Quotes(ctx, []string{tc.id})
			if err != nil || len(quotes) != 1 || quotes[0].Symbol != tc.id || quotes[0].Last != 20 {
				t.Fatalf("quotes %v, %v", quotes, err)
			}
		})
	}
}

func TestCanadaYahooFailureDoesNotSubstitute(t *testing.T) {
	client := backupClient(t, func(r *http.Request) (*http.Response, error) {
		if !strings.Contains(r.URL.String(), "IBIT.NE") {
			t.Fatalf("substituted Canadian symbol: %s", r.URL)
		}
		return backupReply(503, []byte("unavailable")), nil
	})
	y := NewYahoo(client)
	y.Base = "https://yahoo.test"
	if bars, err := y.Klines(context.Background(), "NEO:IBIT", "1d", 0, 1); err == nil || len(bars) > 0 {
		t.Fatalf("unexpected bars %v, %v", bars, err)
	}
}

func TestCanadaRejectsWrongListingOrCurrency(t *testing.T) {
	in, _ := InstrumentOf("NEO:IBIT")
	for _, m := range []yahooMeta{
		{},
		{Symbol: "IBIT", Exchange: "NMS", Currency: "USD"},
		{Symbol: "IBIT-U.NE", Exchange: "NEO", Currency: "USD"},
		{Symbol: "IBIT.NE", Exchange: "TOR", Currency: "CAD"},
		{Symbol: "IBIT.NE", Exchange: "NEO", Currency: "USD"},
	} {
		if checkCanadaMeta(in, m) == nil {
			t.Errorf("accepted wrong listing %+v", m)
		}
	}
	if err := checkCanadaMeta(in, yahooMeta{Symbol: "IBIT.NE", Exchange: "NEO", Currency: "CAD"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := InstrumentOf("NEO:IBIT.U"); ok {
		t.Fatal("advertised a Yahoo listing whose currency contradicts the issuer")
	}
}

func TestCanadaRejectsImpossibleCandle(t *testing.T) {
	client := backupClient(t, func(r *http.Request) (*http.Response, error) {
		return backupReply(200, []byte(`{"chart":{"result":[{"meta":{"dataGranularity":"1d","symbol":"IBIT.NE","exchangeName":"NEO","currency":"CAD"},"timestamp":[8553600,8640000],"indicators":{"quote":[{"open":[10,10],"high":[12,12],"low":[8,8],"close":[13,11],"volume":[100,100]}]}}],"error":null}}`)), nil
	})
	y := Yahoo{HTTP: client, Base: "https://yahoo.test"}
	bars, err := y.Klines(context.Background(), "NEO:IBIT", "1d", 8640000000, 2)
	if err != nil || len(bars) != 1 || bars[0].C != 11 {
		t.Fatalf("invalid candle accepted: %v, %v", bars, err)
	}
}
