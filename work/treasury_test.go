package main

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"candle/market"
)

func TestTreasuryYield(t *testing.T) {
	a := testApp()
	const id = "FRED:DGS10"
	for _, q := range []string{id, "DGS10", "美债", "美国 10 年期国债", "US10Y"} {
		if !slices.ContainsFunc(a.findings(q, 12), func(h market.Ticker) bool { return h.Symbol == id }) {
			t.Errorf("%s: missing %s", q, id)
		}
	}
	a.barType = "renko"
	a.importWatch(id)
	a.open(id, "1h")
	if a.interval != "1d" || !a.watched(id) || len(byFeed([]string{id})) != 1 {
		t.Fatalf("opened on %s, watch %v", a.interval, a.set.Watch)
	}
	a.fred.HTTP = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "fred.stlouisfed.org" || r.URL.Query().Get("id") != "DGS10" {
			t.Fatal(r.URL)
		}
		const body = "observation_date,DGS10\n1962-01-02,4.06\n1962-01-03,\n1962-01-05,4.03\n1962-01-08,4.05\n1962-01-09,4.08\n"
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	feed := a.barFeed(id)
	days, err := feed.Klines(t.Context(), id, "1d", 0, 10)
	if err != nil || len(days) != 4 {
		t.Fatalf("days %v: %v", days, err)
	}
	weeks, err := feed.Klines(t.Context(), id, "1w", days[3].T, 10)
	if err != nil || len(weeks) != 2 || weeks[0].C != 4.03 || weeks[1].C != 4.08 || time.UnixMilli(weeks[1].T).UTC().Format(time.DateOnly) != "1962-01-08" {
		t.Fatalf("weeks %v: %v", weeks, err)
	}
	a.loading, a.bars, a.atStart, a.stream = false, days, true, live
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	feed.Watch(ctx, []string{id}, func(q market.Ticker) { a.quotes[q.Symbol] = q; cancel() })
	tt := newTester(a, true)
	shot(t, tt, "treasury")
	_, spans := a.legendSpans(a.pal, -1)
	if !tt.HasText("4.08%") || a.shareSnapshot().Type != "line" || a.chartType() != "line" || len(spans) != 2 || strings.TrimSpace(spans[0].Text) != "4.08%" || spans[1].Text != "+3 bp" {
		t.Fatalf("%s: %v", a.chartType(), spans)
	}
}
