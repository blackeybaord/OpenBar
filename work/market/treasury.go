package market

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

func treasury(code, name, alias string) Instrument {
	return Instrument{ID: "FRED:" + code, Code: code, Name: name, Alias: alias + " 美债 Treasury FRED:" + code, Index: true, Tick: 0.01, Currency: "%", Venue: "FRED", Loc: newYork, Opens: hm(9, 30), Closes: hm(16, 0)}
}

func IsTreasury(id string) bool { return strings.HasPrefix(id, "FRED:DGS") }

// Treasury reads the yields from FRED's public CSV, a whole history per
// maturity, new once a day: kept an hour for the chart's pages and the
// watchlist.
type Treasury struct {
	HTTP    *http.Client
	mu      sync.Mutex
	history map[string]yieldHistory
}

type yieldHistory struct {
	bars []Bar
	at   time.Time
}

func (f *Treasury) days(ctx context.Context, in Instrument) ([]Bar, error) {
	f.mu.Lock()
	h := f.history[in.Code]
	f.mu.Unlock()
	if time.Since(h.at) < time.Hour {
		return h.bars, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://fred.stlouisfed.org/graph/fredgraph.csv?id="+in.Code, nil)
	if err != nil {
		return nil, err
	}
	// FRED drops connections that call themselves Mozilla/5.0, send's default.
	req.Header.Set("User-Agent", "Go-http-client/1.1")
	body, err := send(f.HTTP, req)
	if err != nil {
		return nil, err
	}
	var bars []Bar
	for line := range strings.Lines(string(body)) {
		date, text, _ := strings.Cut(strings.TrimSpace(line), ",")
		day, err := time.ParseInLocation(time.DateOnly, date, in.Loc)
		value, bad := strconv.ParseFloat(text, 64)
		if err != nil || bad != nil { // the header, or a holiday without a value
			continue
		}
		bars = append(bars, Bar{T: day.Add(in.Opens).UnixMilli(), O: value, H: value, L: value, C: value})
	}
	if len(bars) == 0 {
		return nil, fmt.Errorf("FRED %s: no observations", in.Code)
	}
	f.mu.Lock()
	if f.history == nil {
		f.history = make(map[string]yieldHistory)
	}
	f.history[in.Code] = yieldHistory{bars, time.Now()}
	f.mu.Unlock()
	return bars, nil
}

func (f *Treasury) Klines(ctx context.Context, symbol, interval string, end int64, limit int) ([]Bar, error) {
	in, ok := InstrumentOf(symbol)
	if !ok || !IsTreasury(symbol) {
		return nil, fmt.Errorf("FRED: unknown series %q", symbol)
	}
	iv, ok := ParseInterval(interval)
	if !ok || iv.Intraday() {
		return nil, fmt.Errorf("FRED: unsupported interval %q", interval)
	}
	bars, err := f.days(ctx, in)
	if err != nil {
		return nil, err
	}
	if interval != "1d" {
		g := grouping{iv: iv, loc: in.Loc, weekdays: true}
		bars = g.group(bars)
		for i, b := range bars {
			bars[i].O, bars[i].H, bars[i].L = b.C, b.C, b.C
		}
	}
	if end != 0 {
		bars = bars[:upTo(bars, end)]
	}
	return slices.Clone(bars[max(len(bars)-limit, 0):]), nil
}

func (f *Treasury) Symbols(_ context.Context, names ...string) ([]Symbol, error) {
	var out []Symbol
	for _, id := range names {
		in, ok := InstrumentOf(id)
		if !ok || !IsTreasury(id) {
			return nil, fmt.Errorf("FRED: unknown series %q", id)
		}
		out = append(out, Symbol{Name: id, Base: in.Code, Tick: in.Tick, Desc: in.Name})
	}
	return out, nil
}

func (f *Treasury) Stream(ctx context.Context, symbol, interval string, fn func(Bar, bool, int64)) error {
	var delay pollDelay
	for {
		bars, err := f.Klines(ctx, symbol, interval, 0, 2)
		if err != nil {
			return err
		}
		for _, b := range bars {
			fn(b, false, time.Now().UnixMilli())
		}
		if err := delay.wait(ctx, time.Hour); err != nil {
			return err
		}
	}
}

func (f *Treasury) Watch(ctx context.Context, symbols []string, fn func(Ticker)) error {
	var delay pollDelay
	for {
		for _, id := range symbols {
			bars, err := f.Klines(ctx, id, "1d", 0, 2)
			if err != nil {
				return err
			}
			fn(Ticker{Symbol: id, Open: bars[0].C, Last: bars[len(bars)-1].C})
		}
		if err := delay.wait(ctx, time.Hour); err != nil {
			return err
		}
	}
}
