// Package indicators wraps ta-lib.github.io/go (TA-Lib) with NaN-warmup and
// composition support (so indicators chain, e.g. EMA of Williams %R).
package indicators

import (
	"math"

	talib "ta-lib.github.io/go"
)

// core holds TA-Lib's default settings. It is never configured after creation,
// so parallel Optimize workers can share it.
var core = talib.NewCore()

// align moves the values TA-Lib wrote from the start of each output to the bars
// they belong to and sets the warmup bars before them to NaN. If TA-Lib rejected
// the call (e.g. an invalid period) every bar is NaN.
func align(r talib.OutRange, err error, outs ...[]float64) {
	for _, out := range outs {
		warmup := len(out)
		if err == nil && r.NBElement > 0 {
			copy(out[r.BegIdx:], out[:r.NBElement])
			warmup = r.BegIdx
		}
		for i := range warmup {
			out[i] = math.NaN()
		}
	}
}

type (
	periodFunc    func(start, end int, in []float64, period int, out []float64) (talib.OutRange, error)
	periodFuncHLC func(start, end int, h, l, c []float64, period int, out []float64) (talib.OutRange, error)
)

// series adapts a one-input TA-Lib function with a period to apply.
func series(fn periodFunc, period int) func([]float64) []float64 {
	return func(v []float64) []float64 {
		out := make([]float64, len(v))
		r, err := fn(0, len(v)-1, v, period, out)
		align(r, err, out)
		return out
	}
}

// seriesHLC adapts a high/low/close TA-Lib function with a period to applyHLC.
func seriesHLC(fn periodFuncHLC, period int) func(h, l, c []float64) []float64 {
	return func(h, l, c []float64) []float64 {
		out := make([]float64, len(c))
		r, err := fn(0, len(c)-1, h, l, c, period, out)
		align(r, err, out)
		return out
	}
}

// nanFromGap sets out to NaN from the first bar where an input is NaN or
// infinite. RSI and ADX carry every earlier bar forward, and TA-Lib's would go on
// with values that look valid.
func nanFromGap(out []float64, ins ...[]float64) []float64 {
	for _, in := range ins {
		for i, v := range in[:min(len(in), len(out))] {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				copy(out[i:], nanSlice(len(out)-i))
				break
			}
		}
	}
	return out
}

func nanSlice(n int) []float64 {
	s := make([]float64, n)
	for i := range s {
		s[i] = math.NaN()
	}
	return s
}

func leadingNaN(s []float64) int {
	n := 0
	for _, v := range s {
		if math.IsNaN(v) {
			n++
		} else {
			break
		}
	}
	return n
}

func maxLeadingNaN(cols ...[]float64) int {
	m := 0
	for _, c := range cols {
		if n := leadingNaN(c); n > m {
			m = n
		}
	}
	return m
}

// apply runs a single-input TA-Lib function with NaN-aware composition.
// `in` may carry leading NaN (output of another indicator). lookback is the
// indicator's warmup length; fn's first `lookback` outputs are dropped.
// Returns a full-length NaN-warmup series aligned to the input.
func apply(in []float64, lookback int, fn func([]float64) []float64) []float64 {
	out := nanSlice(len(in))
	if lookback < 0 { // invalid period (e.g. EMA(s, 0)) -> all NaN, never panic
		return out
	}
	start := leadingNaN(in)
	valid := in[start:]
	if len(valid) <= lookback {
		return out
	}
	res := fn(valid)
	for i := lookback; i < len(res); i++ {
		out[start+i] = res[i]
	}
	return out
}

// applyHLC is apply for triple-input (high/low/close) indicators. The three
// columns MUST be length-aligned (raw OHLC always is); if they carried different
// leading-NaN counts, the max offset would discard valid leading data.
func applyHLC(high, low, close []float64, lookback int, fn func(h, l, c []float64) []float64) []float64 {
	out := nanSlice(len(close))
	if lookback < 0 { // invalid period -> all NaN, never panic
		return out
	}
	start := maxLeadingNaN(high, low, close)
	if len(close)-start <= lookback {
		return out
	}
	res := fn(high[start:], low[start:], close[start:])
	for i := lookback; i < len(res); i++ {
		out[start+i] = res[i]
	}
	return out
}
