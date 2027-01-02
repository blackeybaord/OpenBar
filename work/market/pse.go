package market

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// PSE reads the Philippine Stock Exchange from DragonFi's api.dragonfi.ph,
// what the broker's own charts ask: no key, and days alone, a share's since it
// was listed and the PSEi's since 1994. It is no published API, so it may stop
// working. It answers all the days from fromTime on, whatever its count says.
//
// OpenBar names its markets PSE:NIKL, PSE:PSEI, as TradingView does. They
// trade Monday to Friday from 9:30 to 15:00 in Manila, with a break at noon.
// Holidays are not known: on one, the last day stands.
type PSE struct {
	HTTP  *http.Client
	Base  string        // the API, "" for DragonFi's; for the tests
	Every time.Duration // how often Stream and Watch ask while the PSE trades; 0, 5 minutes
}

var _ Feed = PSE{}

const pseBase = "https://api.dragonfi.ph/api/Dashboard/GetBars"

// pseKeep is how long a market's history is used again: a chart asks for it
// page by page.
const pseKeep = 10 * time.Minute

// pseRecent is how far back the newest days are asked for: some shares go
// weeks without a trade.
const pseRecent = 60 * 24 * time.Hour

var manila = zone("Asia/Manila", 8)

func pseStock(code string) Instrument {
	return Instrument{ID: "PSE:" + code, Code: code, Ticker: code, Tick: 0.01, Loc: manila, Opens: hm(9, 30), Closes: hm(15, 0),
		Currency: "PHP", Venue: "菲律宾证券交易所"}
}

func pseIndex(code, name, alias string) Instrument {
	in := pseStock(code)
	in.Name, in.Alias, in.Pinyin, in.Index = name, alias, "fei lv bin", true
	return in
}

// pseCode is whether code can be a PSE share's: capitals and digits (GMA7).
func pseCode(code string) bool {
	return code != "" && len(code) <= 8 && !strings.ContainsFunc(code, func(r rune) bool { return r > 0x7f || !isAlnumUpper(byte(r)) })
}

// IsPSE is whether OpenBar's name for a market is the PSE's.
func IsPSE(id string) bool { return strings.HasPrefix(id, "PSE:") }

// PSETick is the step that writes every price the PSE allows about last: its
// shares below 50 centavos move by tenths of one and less.
func PSETick(last float64) float64 {
	switch {
	case last <= 0 || last >= 0.5:
		return 0.01
	case last >= 0.01:
		return 0.001
	}
	return 0.0001
}

// pseList is TradingView's list of the PSE as code and name, a line each
// (2027-01-01): shares, preferred ones, depositary receipts and funds.
//
//go:embed pse_symbols.txt
var pseList string

// Manila are the PSE's shares and funds.
var Manila = func() []Instrument {
	var out []Instrument
	for line := range strings.Lines(pseList) {
		code, name, _ := strings.Cut(strings.TrimSpace(line), "\t")
		in := pseStock(code)
		in.Name = name
		out = append(out, in)
	}
	return out
}()

func (p PSE) market(symbol string) (Instrument, error) {
	in, ok := InstrumentOf(symbol)
	if !ok {
		return Instrument{}, fmt.Errorf("pse: no market %q", symbol)
	}
	return in, nil
}

var pseKept = struct {
	sync.Mutex
	by map[string]pseHistory // by the address asked
}{by: map[string]pseHistory{}}

type pseHistory struct {
	bars []Bar
	at   time.Time
}

// ask asks for in's days from from on, the zero time for them all, oldest
// first.
func (p PSE) ask(ctx context.Context, in Instrument, from time.Time) ([]Bar, error) {
	q := url.Values{"candleType": {"1D"}, "symbol": {in.Ticker}, "fromTime": {"0"}, "toTime": {fmt.Sprint(time.Now().Add(24 * time.Hour).Unix())},
		"count": {"300"}, "delayInMinutes": {"0"}}
	if !from.IsZero() {
		q.Set("fromTime", fmt.Sprint(from.Unix()))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cmp.Or(p.Base, pseBase)+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	// By its own name, not as the browser send would pass it off as.
	req.Header.Set("User-Agent", "OpenBar")
	req.Header.Set("Accept", "application/json")
	body, err := send(p.HTTP, req)
	if err != nil {
		return nil, fmt.Errorf("pse %s: %w", in.Code, err)
	}
	return in.pseDays(body)
}

// pseDays reads the API's days, each opening at in.Opens. It fills holidays and
// a share's days without a trade with the last close and no volume; they are
// left out. An index never has a volume: its filled days are those that do not
// move.
func (in Instrument) pseDays(body []byte) ([]Bar, error) {
	var r struct {
		Events []struct {
			Time                           time.Time
			Open, High, Low, Close, Volume float64
		}
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("pse %s: %w", in.Code, err)
	}
	var out []Bar
	var last float64
	for _, e := range r.Events {
		filled := e.Volume == 0 && (!in.Index || e.High == e.Low && e.Close == last)
		last = e.Close
		if filled {
			continue
		}
		y, m, d := e.Time.Date()
		out = append(out, Bar{T: time.Date(y, m, d, 0, 0, 0, 0, manila).Add(in.Opens).UnixMilli(), O: e.Open, H: e.High, L: e.Low, C: e.Close, V: e.Volume})
	}
	return out, nil
}

// days is in's whole history, asked for once in pseKeep; not to be written to.
func (p PSE) days(ctx context.Context, in Instrument) ([]Bar, error) {
	key := p.Base + " " + in.ID
	pseKept.Lock()
	h := pseKept.by[key]
	pseKept.Unlock()
	if time.Since(h.at) < pseKeep {
		return h.bars, nil
	}
	bars, err := p.ask(ctx, in, time.Time{})
	if err != nil {
		return nil, err
	}
	if len(bars) == 0 { // as it answers for a share it lacks
		return nil, fmt.Errorf("pse %s: no days", in.Code)
	}
	pseKept.Lock()
	pseKept.by[key] = pseHistory{bars, time.Now()}
	pseKept.Unlock()
	return bars, nil
}

func (p PSE) recent(ctx context.Context, in Instrument) ([]Bar, error) {
	return p.ask(ctx, in, time.Now().Add(-pseRecent))
}

// pseInterval is the bar size interval names, an error for one shorter than
// a day.
func pseInterval(interval string) (Interval, error) {
	iv, ok := ParseInterval(interval)
	if !ok || iv.Intraday() {
		return Interval{}, fmt.Errorf("pse: no bars of %q, days and longer only", interval)
	}
	return iv, nil
}

// pseGrouping is how days make the longer bars of iv: days counted on
// trading days, weeks from Monday, months.
func pseGrouping(iv Interval) (grouping, bool) {
	if iv == (Interval{1, 'd'}) {
		return grouping{}, false
	}
	return grouping{iv: iv, base: "1d", n: iv.N * map[byte]int{'d': 1, 'w': 5, 'M': 23}[iv.Unit], loc: manila, weekdays: true}, true
}

// Klines returns up to limit bars opening at or before end (Unix ms, 0 for
// now), oldest first: days, and weeks and months made of them.
func (p PSE) Klines(ctx context.Context, symbol, interval string, end int64, limit int) ([]Bar, error) {
	in, err := p.market(symbol)
	if err != nil {
		return nil, err
	}
	iv, err := pseInterval(interval)
	if err != nil {
		return nil, err
	}
	bars, err := p.days(ctx, in)
	if err != nil {
		return nil, err
	}
	if g, ok := pseGrouping(iv); ok {
		bars = g.group(bars)
	}
	if end > 0 {
		bars = bars[:upTo(bars, end)]
	}
	return slices.Clone(bars[max(len(bars)-limit, 0):]), nil
}

// pace is how long to wait before asking again: longer while the PSE is shut,
// from an hour after its close, for the day's last prices to come.
func (p PSE) pace(now time.Time) time.Duration {
	every := cmp.Or(p.Every, 5*time.Minute)
	n := now.In(manila)
	tod := n.Sub(time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, manila))
	if n.Weekday() != time.Saturday && n.Weekday() != time.Sunday && tod >= hm(9, 30) && tod < hm(16, 0) {
		return every
	}
	return 6 * every
}

// Stream asks for the newest days every 5 minutes while the PSE trades,
// every half hour otherwise. Longer bars are days grouped.
func (p PSE) Stream(ctx context.Context, symbol, interval string, fn func(bar Bar, closed bool, at int64)) error {
	in, err := p.market(symbol)
	if err != nil {
		return err
	}
	iv, err := pseInterval(interval)
	if err != nil {
		return err
	}
	if g, ok := pseGrouping(iv); ok {
		return g.stream(ctx, p, symbol, fn)
	}
	var delay pollDelay
	for {
		bars, err := p.recent(ctx, in)
		if err != nil {
			return err
		}
		now := time.Now()
		for _, b := range bars[max(len(bars)-2, 0):] {
			fn(b, false, now.UnixMilli())
		}
		if err := delay.wait(ctx, p.pace(now)); err != nil {
			return err
		}
	}
}

// Symbols are the markets of names as OpenBar lists them, each with the price
// step its last price has: a request each.
func (p PSE) Symbols(ctx context.Context, names ...string) ([]Symbol, error) {
	var out []Symbol
	for _, n := range names {
		in, err := p.market(n)
		if err != nil {
			return nil, err
		}
		tick := in.Tick
		if !in.Index {
			days, err := p.recent(ctx, in)
			if err != nil {
				return nil, err
			}
			if len(days) > 0 {
				tick = PSETick(days[len(days)-1].C)
			}
		}
		out = append(out, Symbol{Name: in.ID, Base: in.Code, Tick: tick, Desc: in.Name})
	}
	return out, nil
}

// Watch passes on the last prices of symbols, each moving from the close of the
// day before, as often as Stream asks but no more than one a minute, until ctx
// ends. A request that fails waits for its next turn like any other: an error
// would have the app ask for them all again in a second.
func (p PSE) Watch(ctx context.Context, symbols []string, fn func(Ticker)) error {
	var delay pollDelay
	for {
		for _, id := range symbols {
			in, err := p.market(id)
			if err != nil {
				continue
			}
			days, _ := p.recent(ctx, in)
			if n := len(days); n > 0 {
				last := days[n-1]
				fn(Ticker{Symbol: id, Open: days[max(n-2, 0)].C, Last: last.C, QuoteVolume: last.C * last.V})
			}
		}
		if err := delay.wait(ctx, max(p.pace(time.Now()), time.Duration(len(symbols))*cmp.Or(p.Every, 5*time.Minute)/5)); err != nil {
			return err
		}
	}
}
