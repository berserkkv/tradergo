package strategy

import (
	"tradergo/db"
	"tradergo/ta"
)

// EMACross implements EMA crossover strategy
// Buy when fast EMA crosses above slow EMA
// Sell when fast EMA crosses below slow EMA
type EMACross struct {
	Symbol     string
	Timeframe  string
	FastPeriod int
	SlowPeriod int
}

// NewEMACross creates a new EMA crossover strategy
func NewEMACross(symbol, timeframe string, fastPeriod, slowPeriod int) *EMACross {
	return &EMACross{
		Symbol:     symbol,
		Timeframe:  timeframe,
		FastPeriod: fastPeriod,
		SlowPeriod: slowPeriod,
	}
}

func (e *EMACross) Name() string {
	return "EMA Crossover" + " " + e.Symbol + " " + e.Timeframe
}

func (e *EMACross) Process(candles []db.Candle) Signal {
	if len(candles) < e.GetMinRequiredCandles() {
		return Hold
	}

	closes := db.GetCloses(candles)
	fastEMA := ta.EMA(closes, e.FastPeriod)
	slowEMA := ta.EMA(closes, e.SlowPeriod)

	latestFast := fastEMA[len(fastEMA)-1]
	latestSlow := slowEMA[len(slowEMA)-1]
	prevFast := fastEMA[len(fastEMA)-2]
	prevSlow := slowEMA[len(slowEMA)-2]

	// Check for valid values
	if isNaN(latestFast) || isNaN(latestSlow) || isNaN(prevFast) || isNaN(prevSlow) {
		return Hold
	}

	// Bullish crossover: fast crosses above slow
	if prevFast <= prevSlow && latestFast > latestSlow {
		return Buy
	}

	// Bearish crossover: fast crosses below slow
	if prevFast >= prevSlow && latestFast < latestSlow {
		return Sell
	}

	return Hold
}

func (e *EMACross) GetSymbol() string {
	return e.Symbol
}

func (e *EMACross) GetTimeframe() string {
	return e.Timeframe
}

func (e *EMACross) GetMinRequiredCandles() int {
	return e.SlowPeriod + 1
}
