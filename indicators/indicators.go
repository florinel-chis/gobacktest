package indicators

import talib "ta-lib.github.io/go"

// RSI (warmup = period).
func RSI(s []float64, period int) []float64 {
	return apply(s, period, func(v []float64) []float64 {
		return nanFromGap(series(core.RSI, period)(v), v)
	})
}

// ATR (warmup = period).
func ATR(high, low, close []float64, period int) []float64 {
	return applyHLC(high, low, close, period, seriesHLC(core.ATR, period))
}

// WMA (warmup = period-1).
func WMA(s []float64, period int) []float64 {
	return apply(s, period-1, series(core.WMA, period))
}

// ROC rate-of-change percent (warmup = period).
func ROC(s []float64, period int) []float64 {
	return apply(s, period, series(core.ROC, period))
}

// MACD returns the MACD line, signal line, and histogram (warmup = slow+signal-2).
func MACD(s []float64, fast, slow, signal int) (macd, sig, hist []float64) {
	macd, sig, hist = nanSlice(len(s)), nanSlice(len(s)), nanSlice(len(s))
	start := leadingNaN(s)
	in, line, sl, h := s[start:], macd[start:], sig[start:], hist[start:]
	r, err := core.MACD(0, len(in)-1, in, fast, slow, signal, line, sl, h)
	align(r, err, line, sl, h)
	return
}

// Bollinger returns upper, middle, lower bands (warmup = period-1).
func Bollinger(s []float64, period int, dev float64) (upper, mid, lower []float64) {
	upper, mid, lower = nanSlice(len(s)), nanSlice(len(s)), nanSlice(len(s))
	start := leadingNaN(s)
	in, u, m, l := s[start:], upper[start:], mid[start:], lower[start:]
	r, err := core.BBANDS(0, len(in)-1, in, period, dev, dev, talib.MATypeSMA, u, m, l)
	align(r, err, u, m, l)
	return
}

// SMA is the simple moving average (warmup period-1).
func SMA(s []float64, period int) []float64 {
	return apply(s, period-1, series(core.SMA, period))
}

// EMA is the exponential moving average (warmup period-1). Accepts a NaN-prefixed
// input so it composes (e.g. EMA(WilliamsR(...), 9)).
func EMA(s []float64, period int) []float64 {
	return apply(s, period-1, series(core.EMA, period))
}

// WilliamsR is the Williams %R oscillator in [-100, 0] (warmup period-1).
func WilliamsR(high, low, close []float64, period int) []float64 {
	return applyHLC(high, low, close, period-1, seriesHLC(core.WILLR, period))
}

// Stochastic returns the slow %K and %D lines. Lookback = (fastK-1)+(slowK-1)+(slowD-1).
func Stochastic(high, low, close []float64, fastK, slowK, slowD int) (k, d []float64) {
	k, d = nanSlice(len(close)), nanSlice(len(close))
	start := maxLeadingNaN(high, low, close)
	h, l, c, sk, sd := high[start:], low[start:], close[start:], k[start:], d[start:]
	r, err := core.STOCH(0, len(c)-1, h, l, c, fastK, slowK, talib.MATypeSMA, slowD, talib.MATypeSMA, sk, sd)
	align(r, err, sk, sd)
	return
}

// ADX is the Average Directional Movement Index in [0, 100]. It is
// double-smoothed (DM smoothing, then DX smoothing), so its warmup is
// 2*period-1, not period-1 like a single-smoothed indicator.
func ADX(high, low, close []float64, period int) []float64 {
	return applyHLC(high, low, close, 2*period-1, func(h, l, c []float64) []float64 {
		return nanFromGap(seriesHLC(core.ADX, period)(h, l, c), h, l)
	})
}

// CCI is the Commodity Channel Index (warmup = period-1). Unbounded, so no
// range assertion applies to it.
func CCI(high, low, close []float64, period int) []float64 {
	return applyHLC(high, low, close, period-1, seriesHLC(core.CCI, period))
}

// OBV is On-Balance Volume, a cumulative running total defined from the
// first bar (lookback 0). close and volume MUST be length-aligned.
func OBV(close, volume []float64) []float64 {
	obv := nanSlice(len(close))
	start := maxLeadingNaN(close, volume)
	c, v, out := close[start:], volume[start:], obv[start:]
	r, err := core.OBV(0, len(c)-1, c, v, out)
	align(r, err, out)
	return obv
}

// Donchian returns the upper, mid, and lower Donchian channel bands
// (warmup = period-1). upper = highest high over period, lower = lowest low
// over period, mid = midpoint of the two.
func Donchian(high, low []float64, period int) (upper, mid, lower []float64) {
	upper, mid, lower = nanSlice(len(high)), nanSlice(len(high)), nanSlice(len(high))
	start := maxLeadingNaN(high, low)
	hi, lo, u, m, l := high[start:], low[start:], upper[start:], mid[start:], lower[start:]
	r, err := core.DONCHIAN(0, len(hi)-1, hi, lo, period, u, m, l)
	align(r, err, u, m, l)
	return
}
