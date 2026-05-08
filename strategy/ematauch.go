package strategy

import (
	"tradergo/db"
	"tradergo/ta"
)

// EMACross implements EMA crossover strategy
// Buy when fast EMA crosses above slow EMA
// Sell when fast EMA crosses below slow EMA
type EMATouch struct {
	Symbol       string
	Timeframe    string
	FastPeriod   int
	SlowPeriod   int
	GapThreshold float64
}

// NewEMATouch creates a new EMA touch strategy
func NewEMATouch(symbol, timeframe string, fastPeriod, slowPeriod int, gap float64) *EMATouch {
	return &EMATouch{
		Symbol:       symbol,
		Timeframe:    timeframe,
		FastPeriod:   fastPeriod,
		SlowPeriod:   slowPeriod,
		GapThreshold: gap,
	}
}

func (e *EMATouch) Name() string {
	return "EMA Touch" + " " + e.Symbol + " " + e.Timeframe
}

func (e *EMATouch) Process(candles []db.Candle) Signal {
	if len(candles) < e.GetMinRequiredCandles() {
		return Hold
	}

	closes := db.GetCloses(candles)
	fastEMA := ta.EMA(closes, e.FastPeriod)
	slowEMA := ta.EMA(closes, e.SlowPeriod)

	latestFast := fastEMA[len(fastEMA)-1]
	latestSlow := slowEMA[len(slowEMA)-1]

	gap := (latestFast - latestSlow) / latestSlow

	// Check for valid values
	if isNaN(latestFast) || isNaN(latestSlow) {
		return Hold
	}

	// Bullish crossover: fast crosses above slow
	if latestFast > latestSlow && closes[len(closes)-1] > latestFast && closes[len(closes)-2] < latestFast && gap >= e.GapThreshold {
		return Buy
	}

	// Bearish crossover: fast crosses below slow
	if latestFast < latestSlow && closes[len(closes)-1] < latestFast && closes[len(closes)-2] > latestFast && gap <= -e.GapThreshold {
		return Sell
	}

	return Hold
}

func (e *EMATouch) GetSymbol() string {
	return e.Symbol
}

func (e *EMATouch) GetTimeframe() string {
	return e.Timeframe
}

func (e *EMATouch) GetMinRequiredCandles() int {
	return e.SlowPeriod + 1
}
