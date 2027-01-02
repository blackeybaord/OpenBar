package market

import (
	"fmt"
	"slices"
	"strings"
)

// Canadian listings use their TradingView IDs and Yahoo's venue suffixes.
// A share class keeps the dot in the ID (HHL.B) and a dash in Yahoo's ticker.
// NEO is the historical exchange prefix for Cboe Canada, not US Cboe.
var toronto = zone("America/Toronto", -5)

type canadaVenue struct{ prefix, suffix, name, exchange string }

var canadaVenues = []canadaVenue{
	{"TSX", ".TO", "多伦多证券交易所", "TOR"},
	{"NEO", ".NE", "Cboe Canada", "NEO"},
}

func canadaCode(code string) bool {
	if code == "" || len(code) > 20 {
		return false
	}
	for _, part := range strings.Split(code, ".") {
		if part == "" || strings.ContainsFunc(part, func(r rune) bool { return r > 0x7f || !isAlnumUpper(byte(r)) }) {
			return false
		}
	}
	return true
}

func (v canadaVenue) stock(code string) Instrument {
	return Instrument{ID: v.prefix + ":" + code, Code: code, Ticker: strings.ReplaceAll(code, ".", "-") + v.suffix,
		Tick: 0.01, Loc: toronto, Opens: hm(9, 30), Closes: hm(16, 0), Venue: v.name}
}

func canadaOf(id string) (Instrument, bool) {
	prefix, code, _ := strings.Cut(id, ":")
	// Yahoo currently labels IBIT-U.NE as CAD even though the issuer lists
	// IBIT.U in USD. Until its metadata is corrected, do not expose that unit
	// or substitute the CAD unit.
	if id == "NEO:IBIT.U" || !canadaCode(code) {
		return Instrument{}, false
	}
	for _, v := range canadaVenues {
		if prefix != v.prefix {
			continue
		}
		if i := slices.IndexFunc(Canada, func(in Instrument) bool { return in.ID == id }); i >= 0 {
			return Canada[i], true
		}
		return v.stock(code), true
	}
	return Instrument{}, false
}

// IsCanada is whether id names a listing on one of the supported Canadian venues.
func IsCanada(id string) bool {
	prefix, _, _ := strings.Cut(id, ":")
	return prefix == "TSX" || prefix == "NEO"
}

// CanadaShare accepts an explicitly qualified market or a Yahoo ticker. It
// never guesses a Canadian exchange from an unqualified code like IBIT.
func CanadaShare(q string) (Instrument, bool) {
	q = strings.ToUpper(strings.TrimSpace(q))
	if prefix, code, ok := strings.Cut(q, ":"); ok {
		return canadaOf(prefix + ":" + strings.ReplaceAll(code, "-", "."))
	}
	for _, v := range canadaVenues {
		if code, ok := strings.CutSuffix(q, v.suffix); ok {
			return canadaOf(v.prefix + ":" + strings.ReplaceAll(code, "-", "."))
		}
	}
	return Instrument{}, false
}

// canadaSearch accepts Yahoo's exchange code as well as its exact suffix.
func canadaSearch(ticker, exchange string) (Instrument, bool) {
	for _, v := range canadaVenues {
		if v.exchange == exchange && strings.HasSuffix(ticker, v.suffix) {
			return CanadaShare(ticker)
		}
	}
	return Instrument{}, false
}

// Canada is a small offline catalogue. Other listings are discoverable by
// exchange-qualified ID, Yahoo ticker or name. Currency for other listings
// comes from Yahoo's symbol metadata, not from their country.
var Canada = func() []Instrument {
	var out []Instrument
	for _, c := range []struct{ id, name, currency string }{
		{"TSX:RY", "Royal Bank of Canada", "CAD"}, {"TSX:TD", "Toronto-Dominion Bank", "CAD"},
		{"TSX:SHOP", "Shopify", "CAD"}, {"TSX:ENB", "Enbridge", "CAD"},
		{"TSX:VFV", "Vanguard S&P 500 Index ETF", "CAD"}, {"TSX:VEQT", "Vanguard All-Equity ETF Portfolio", "CAD"},
		{"TSX:XEQT", "iShares Core Equity ETF Portfolio", "CAD"}, {"TSX:XEC", "iShares Core MSCI Emerging Markets IMI Index ETF", "CAD"},
		{"TSX:SOLQ", "3iQ Solana Staking ETF", "CAD"}, {"TSX:HHL.B", "Harvest Healthcare Leaders Income ETF Class B", "CAD"},
		{"NEO:IBIT", "iShares Bitcoin ETF", "CAD"}, {"TSX:XEC.U", "iShares Core MSCI Emerging Markets IMI Index ETF USD Share Class", "USD"},
	} {
		prefix, code, _ := strings.Cut(c.id, ":")
		for _, v := range canadaVenues {
			if prefix == v.prefix {
				in := v.stock(code)
				in.Name, in.Currency = c.name, c.currency
				out = append(out, in)
			}
		}
	}
	return out
}()

// Reject a provider response for a different listing or known denomination.
func checkCanadaMeta(in Instrument, m yahooMeta) error {
	for _, v := range canadaVenues {
		if !strings.HasPrefix(in.ID, v.prefix+":") {
			continue
		}
		if m.Symbol != in.Ticker || m.Exchange != v.exchange ||
			len(m.Currency) != 3 || strings.IndexFunc(m.Currency, func(r rune) bool { return r < 'A' || r > 'Z' }) >= 0 ||
			in.Currency != "" && m.Currency != in.Currency {
			return fmt.Errorf("yahoo %s: unexpected listing or currency (%s, %s, %s)", in.ID, m.Symbol, m.Exchange, m.Currency)
		}
	}
	return nil
}
