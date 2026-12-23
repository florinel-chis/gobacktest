package indicators

import (
	"math"
	"testing"

	backtest "github.com/florinel-chis/gobacktest"
)

func aapl(t *testing.T) (h, l, c, v []float64) {
	t.Helper()
	d, err := backtest.FromCSV("../testdata/AAPL_1d.csv")
	if err != nil {
		t.Fatal(err)
	}
	return d.High(), d.Low(), d.Close(), d.Volume()
}

func wantAllNaN(t *testing.T, name string, outs ...[]float64) {
	t.Helper()
	for k, out := range outs {
		for i, v := range out {
			if !math.IsNaN(v) {
				t.Errorf("%s: output %d bar %d = %v, want NaN", name, k, i, v)
				break
			}
		}
	}
}

// The first signal value is the average of the first `signal` MACD values, not
// an average that starts from zeros.
func TestMACDSignalStart(t *testing.T) {
	_, _, c, _ := aapl(t)
	line, _, _ := MACD(c, 12, 26, 1) // a signal period of 1 shows the line from bar 25
	macd, sig, hist := MACD(c, 12, 26, 9)
	sum := 0.0
	for _, v := range line[25:34] {
		sum += v
	}
	if want := sum / 9; math.Abs(sig[33]-want) > 1e-9 {
		t.Errorf("first signal = %v, want %v", sig[33], want)
	}
	if math.Abs(hist[33]-(macd[33]-sig[33])) > 1e-9 {
		t.Errorf("first histogram = %v, want %v", hist[33], macd[33]-sig[33])
	}
	if !math.IsNaN(sig[32]) {
		t.Errorf("signal bar 32 = %v, want NaN (warmup)", sig[32])
	}
}

// A period no value can be computed for gives NaN, never a panic and never a
// zero that reads as a value.
func TestInvalidPeriodAllNaN(t *testing.T) {
	h, l, c, _ := aapl(t)
	for _, p := range []int{0, -1} {
		wantAllNaN(t, "SMA", SMA(c, p))
		wantAllNaN(t, "EMA", EMA(c, p))
		wantAllNaN(t, "WMA", WMA(c, p))
		wantAllNaN(t, "RSI", RSI(c, p))
		wantAllNaN(t, "ROC", ROC(c, p))
		wantAllNaN(t, "ATR", ATR(h, l, c, p))
		wantAllNaN(t, "WilliamsR", WilliamsR(h, l, c, p))
		wantAllNaN(t, "ADX", ADX(h, l, c, p))
		wantAllNaN(t, "CCI", CCI(h, l, c, p))
		for name, f := range map[string]func() (a, b, c []float64){
			"MACD fast":   func() (_, _, _ []float64) { return MACD(c, p, 26, 9) },
			"MACD signal": func() (_, _, _ []float64) { return MACD(c, 12, 26, p) },
			"Bollinger":   func() (_, _, _ []float64) { return Bollinger(c, p, 2) },
			"Donchian":    func() (_, _, _ []float64) { return Donchian(h, l, p) },
		} {
			a, b, d := f()
			wantAllNaN(t, name, a, b, d)
		}
		k, d := Stochastic(h, l, c, p, 3, 3)
		wantAllNaN(t, "Stochastic fastK", k, d)
		k, d = Stochastic(h, l, c, 14, p, 3)
		wantAllNaN(t, "Stochastic slowK", k, d)
	}
	// These need at least two bars.
	wantAllNaN(t, "RSI(1)", RSI(c, 1))
	wantAllNaN(t, "CCI(1)", CCI(h, l, c, 1))
	wantAllNaN(t, "ADX(1)", ADX(h, l, c, 1))
	wantAllNaN(t, "WilliamsR(1)", WilliamsR(h, l, c, 1))
	for _, f := range []func() (a, b, c []float64){
		func() (_, _, _ []float64) { return Donchian(h, l, 1) },
		func() (_, _, _ []float64) { return Bollinger(c, 1, 2) },
		func() (_, _, _ []float64) { return MACD(c, 1, 26, 9) },
	} {
		a, b, d := f()
		wantAllNaN(t, "period 1", a, b, d)
	}
}

// An unchanged price is neutral, not oversold.
func TestRSIUnchangedPrice(t *testing.T) {
	c := make([]float64, 30)
	for i := range c {
		c[i] = 100
	}
	if got := RSI(c, 14)[29]; got != 50 {
		t.Errorf("RSI = %v, want 50", got)
	}
}

// The bands keep their width at the price of a very cheap token.
func TestBollingerSmallPrices(t *testing.T) {
	_, _, c, _ := aapl(t)
	const k = 1e-8
	small := make([]float64, len(c))
	for i := range c {
		small[i] = c[i] * k
	}
	up, _, lo := Bollinger(c, 20, 2)
	sup, _, slo := Bollinger(small, 20, 2)
	for i := 19; i < len(c); i++ {
		want, got := (up[i]-lo[i])*k, sup[i]-slo[i]
		if math.Abs(got-want) > 1e-6*want {
			t.Fatalf("bar %d: width %v, want %v", i, got, want)
		}
	}
}

// A NaN inside the input must not turn into a neutral-looking value.
func TestNaNInsideInput(t *testing.T) {
	h, l, c, _ := aapl(t)
	for _, bad := range []float64{math.NaN(), math.Inf(1)} {
		gap := func(s []float64) []float64 {
			s = append([]float64(nil), s...)
			s[500] = bad
			return s
		}
		rsi, adx := RSI(gap(c), 14), ADX(gap(h), l, c, 14)
		if math.IsNaN(rsi[499]) || math.IsNaN(adx[499]) {
			t.Fatal("want values before the gap")
		}
		wantAllNaN(t, "RSI", rsi[500:])
		wantAllNaN(t, "ADX", adx[500:])
		// ADX reads a close only for the next bar's true range.
		if v := ADX(h, l, gap(c), 14)[500]; math.IsNaN(v) {
			t.Error("ADX: NaN on the bar of a missing close")
		}
	}
}

// Leading NaN only shifts the multi-output indicators.
func TestMultiOutputNaNPrefix(t *testing.T) {
	const n = 7
	pad := func(s []float64) []float64 { return append(nanSlice(n), s...) }
	h, l, c, _ := aapl(t)
	ph, pl, pc := pad(h), pad(l), pad(c)
	for name, f := range map[string]func(h, l, c []float64) [][]float64{
		"MACD":       func(_, _, c []float64) [][]float64 { a, b, d := MACD(c, 12, 26, 9); return [][]float64{a, b, d} },
		"Bollinger":  func(_, _, c []float64) [][]float64 { a, b, d := Bollinger(c, 20, 2); return [][]float64{a, b, d} },
		"Stochastic": func(h, l, c []float64) [][]float64 { a, b := Stochastic(h, l, c, 14, 3, 3); return [][]float64{a, b} },
		"Donchian":   func(h, l, _ []float64) [][]float64 { a, b, d := Donchian(h, l, 20); return [][]float64{a, b, d} },
	} {
		want, got := f(h, l, c), f(ph, pl, pc)
		for k := range want {
			wantAllNaN(t, name, got[k][:n])
			for i, v := range want[k] {
				if g := got[k][i+n]; g != v && !(math.IsNaN(g) && math.IsNaN(v)) {
					t.Errorf("%s: output %d bar %d = %v, want %v", name, k, i, g, v)
					break
				}
			}
		}
	}
}
