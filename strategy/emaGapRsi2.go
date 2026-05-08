package strategy

import (
	"math"
	"tradergo/db"
	"tradergo/ta"
)

type EMAGapRSIStrategy2 struct {
	Symbol          string
	Timeframe       string
	EmaFastLen      int
	EmaSlowLen      int
	GapPercent      float64
	PriceGapPercent float64
	RSILen          int
}

// Constructor
func NewEMAGapRSIStrategy2(
	symbol, timeframe string,
	emaFastLen, emaSlowLen int,
	gapPercent, priceGapPercent float64,
	rsiLen int,
) *EMAGapRSIStrategy2 {
	return &EMAGapRSIStrategy2{
		Symbol:          symbol,
		Timeframe:       timeframe,
		EmaFastLen:      emaFastLen,
		EmaSlowLen:      emaSlowLen,
		GapPercent:      gapPercent,
		PriceGapPercent: priceGapPercent,
		RSILen:          rsiLen,
	}
}

func (s *EMAGapRSIStrategy2) Name() string {
	return "EMA Gap + RSI Strategy 2 " + s.Symbol + " " + s.Timeframe
}

func (s *EMAGapRSIStrategy2) Process(candles []db.Candle) Signal {
	minCandles := max(s.EmaSlowLen, s.RSILen) + 2
	if len(candles) < minCandles {
		return Hold
	}

	closes := db.GetCloses(candles)

	// Indicators
	emaFast := ta.EMA(closes, s.EmaFastLen)
	emaSlow := ta.EMA(closes, s.EmaSlowLen)
	rsiValues := ta.RSI(closes, s.RSILen)

	i := len(closes) - 1

	// Latest values
	closePrice := closes[i]
	emaFastVal := emaFast[i]
	emaSlowVal := emaSlow[i]

	rsi := rsiValues[i]
	prevRSI := rsiValues[i-1]

	if isNaN(rsi) || isNaN(prevRSI) {
		return Hold
	}

	// ───── RSI Cross ─────
	rsiCrossUp := prevRSI < 30 && rsi > 30
	rsiCrossDown := prevRSI > 70 && rsi < 70

	// ───── EMA Gap ─────
	emaGapPercent := math.Abs(emaFastVal-emaSlowVal) / emaSlowVal * 100
	significantGap := emaGapPercent >= s.GapPercent

	// ───── Price ↔ EMA Fast Gap ─────
	priceGapPercent := math.Abs(closePrice-emaFastVal) / emaFastVal * 100
	priceFar := priceGapPercent >= s.PriceGapPercent

	// ───── Conditions ─────
	sellSignal :=
		emaFastVal < emaSlowVal &&
			significantGap &&
			priceFar &&
			rsiCrossDown

	buySignal :=
		emaFastVal > emaSlowVal &&
			significantGap &&
			priceFar &&
			rsiCrossUp

	if buySignal {
		return Buy
	}

	if sellSignal {
		return Sell
	}

	return Hold
}

func (s *EMAGapRSIStrategy2) GetSymbol() string {
	return s.Symbol
}

func (s *EMAGapRSIStrategy2) GetTimeframe() string {
	return s.Timeframe
}

func (s *EMAGapRSIStrategy2) GetMinRequiredCandles() int {
	return max(s.EmaSlowLen, s.RSILen) + 2
}
