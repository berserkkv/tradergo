package strategy

import (
	"tradergo/db"
	"tradergo/ta"
)

// RSIStrategy implements RSI-based strategy
// Buy when RSI is oversold (< 30)
// Sell when RSI is overbought (> 70)
type RSIStrategy struct {
	Symbol     string
	Timeframe  string
	Period     int
	Oversold   float64
	Overbought float64
}

// NewRSIStrategy creates a new RSI strategy
func NewRSIStrategy(symbol, timeframe string, period int, oversold, overbought float64) *RSIStrategy {
	return &RSIStrategy{
		Symbol:     symbol,
		Timeframe:  timeframe,
		Period:     period,
		Oversold:   oversold,
		Overbought: overbought,
	}
}

func (r *RSIStrategy) Name() string {
	return "RSI Strategy"
}

func (r *RSIStrategy) Process(candles []db.Candle) Signal {
	if len(candles) < r.Period+1 {
		return Hold
	}

	closes := db.GetCloses(candles)
	rsiValues := ta.RSI(closes, r.Period)
	latestRSI := rsiValues[len(rsiValues)-1]
	prevRSI := rsiValues[len(rsiValues)-2]

	if isNaN(latestRSI) {
		return Hold
	}

	if prevRSI < r.Oversold && latestRSI > r.Oversold {
		return Buy
	}

	if prevRSI > r.Overbought && latestRSI < r.Overbought {
		return Sell
	}

	return Hold
}

func (r *RSIStrategy) GetSymbol() string {
	return r.Symbol
}

func (r *RSIStrategy) GetTimeframe() string {
	return r.Timeframe
}

func (r *RSIStrategy) GetMinRequiredCandles() int {
	return r.Period + 1
}
