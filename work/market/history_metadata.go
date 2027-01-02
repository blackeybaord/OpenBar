package market

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"candle/lang"
)

// Instrument returns local history metadata, or the legacy CME default for
// directories that do not have an instrument.json. Metadata describes one
// continuous daytime session; it does not establish holidays or data rights.
func (h History) Instrument(symbol string) (Instrument, error) {
	in, ok := historyOf(symbol)
	if !ok {
		return Instrument{}, fmt.Errorf("history: %q is not a market", symbol)
	}
	if h.Dir == "" {
		return in, nil
	}
	path := filepath.Join(h.Dir, in.Code, "instrument.json")
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return in, nil
	}
	if err != nil {
		return Instrument{}, err
	}
	defer f.Close()
	bad := func(err error) (Instrument, error) { return Instrument{}, fmt.Errorf("%s: %w", path, err) }
	var meta struct {
		Version  int     `json:"version"`
		Timezone string  `json:"timezone"`
		Open     string  `json:"session_open"`
		Close    string  `json:"session_close"`
		Currency string  `json:"currency"`
		Tick     float64 `json:"tick"`
	}
	data, err := io.ReadAll(io.LimitReader(f, 16385))
	if err != nil {
		return bad(err)
	}
	if len(data) > 16384 {
		return bad(errors.New(lang.T("元数据超过 16 KiB")))
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&meta); err != nil {
		switch e := err.(type) {
		case *json.SyntaxError:
			return bad(errors.New(lang.F("JSON 第 %d 字节附近有语法错误", e.Offset)))
		case *json.UnmarshalTypeError:
			if e.Field == "" {
				return bad(errors.New(lang.T("JSON 根节点必须是对象")))
			}
			return bad(errors.New(lang.F("JSON 字段 %s 的值或类型不正确", e.Field)))
		}
		if err == io.ErrUnexpectedEOF || err == io.EOF {
			return bad(errors.New(lang.T("JSON 内容不完整")))
		}
		if field, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
			return bad(errors.New(lang.F("无法识别的 JSON 字段 %s", field)))
		}
		return bad(err)
	}
	if err = dec.Decode(new(any)); err != io.EOF {
		return bad(errors.New(lang.T("只能填写一个 JSON 对象")))
	}
	if meta.Version != 1 {
		return bad(errors.New(lang.T("不支持此元数据版本，请使用版本 1")))
	}
	if meta.Timezone == "" || meta.Timezone == "Local" || strings.HasPrefix(meta.Timezone, "/") {
		return bad(errors.New(lang.T("timezone 必须是有效的 IANA 时区名称")))
	}
	loc, err := time.LoadLocation(meta.Timezone)
	if err != nil {
		return bad(errors.New(lang.T("timezone 必须是有效的 IANA 时区名称")))
	}
	parse := func(s string) (time.Duration, error) {
		v, err := time.Parse("15:04", s)
		if err != nil || v.Format("15:04") != s {
			return 0, errors.New(lang.F("交易时段时间 %q 无效，请使用 HH:MM 格式", s))
		}
		return time.Duration(v.Hour())*time.Hour + time.Duration(v.Minute())*time.Minute, nil
	}
	opens, err := parse(meta.Open)
	if err != nil {
		return bad(err)
	}
	closes, err := parse(meta.Close)
	if err != nil {
		return bad(err)
	}
	if closes <= opens {
		return bad(errors.New(lang.T("session_close 必须晚于同一天的 session_open")))
	}
	if meta.Tick <= 0 {
		return bad(errors.New(lang.T("tick 必须大于 0")))
	}
	if len(meta.Currency) != 3 || strings.IndexFunc(meta.Currency, func(r rune) bool { return r < 'A' || r > 'Z' }) >= 0 {
		return bad(errors.New(lang.T("currency 必须是三个大写字母")))
	}
	in.Loc, in.Opens, in.Closes, in.Tick, in.Currency = loc, opens, closes, meta.Tick, meta.Currency
	// Local history has no execution semantics: do not infer a contract
	// multiplier from its trading session. Keep its existing history category.
	return in, nil
}

// historySessionKey depends on every aggregation-relevant metadata field,
// not on the metadata's modification time (which can be unchanged).
func historySessionKey(in Instrument) string {
	if in.Loc == nil {
		return "legacy-cme"
	}
	return fmt.Sprintf("%s:%d:%d", in.Loc.String(), in.Opens, in.Closes)
}

func historyMinuteInSession(in Instrument, t int64) bool {
	if in.Loc == nil {
		return true
	}
	n := time.UnixMilli(t).In(in.Loc)
	elapsed := time.Duration(n.Hour())*time.Hour + time.Duration(n.Minute())*time.Minute
	return elapsed >= in.Opens && elapsed < in.Closes
}

// HistorySessionClose returns the configured session's exclusive close for
// the local date of t. Legacy CME files have no explicit close metadata.
func (in Instrument) HistorySessionClose(t int64) (int64, bool) {
	if !IsHistory(in.ID) || in.Loc == nil {
		return 0, false
	}
	d := time.UnixMilli(t).In(in.Loc)
	return time.Date(d.Year(), d.Month(), d.Day(), int(in.Closes/time.Hour), int(in.Closes%time.Hour/time.Minute), 0, 0, in.Loc).UnixMilli(), true
}
