package strategy

import (
	"tradergo/db"
	"tradergo/ta"
)

type StochasticStrategy struct {
	Symbol     string
	Timeframe  string
	KPeriod    int
	DPeriod    int
	Slowing    int
	UpperBound float64
	LowerBound float64
}

func NewStochasticStrategy(symbol, timeframe string, kPeriod, dPeriod, slowing int, upperBound, lowerBound float64) *StochasticStrategy {
	return &StochasticStrategy{
		Symbol:     symbol,
		Timeframe:  timeframe,
		KPeriod:    kPeriod,
		DPeriod:    dPeriod,
		Slowing:    slowing,
		UpperBound: upperBound,
		LowerBound: lowerBound,
	}
}

func (s *StochasticStrategy) Name() string {
	return "Stochastic " + s.Symbol + " " + s.Timeframe
}

func (s *StochasticStrategy) Process(candles []db.Candle) Signal {
	if len(candles) < s.GetMinRequiredCandles() {
		return Hold
	}

	k, d := ta.Stochastic(candles, s.KPeriod, s.DPeriod)

	_latestK := k[len(k)-1]
	latestD := d[len(d)-1]
	_prevK := k[len(k)-2]
	prevD := d[len(d)-2]

	if isNaN(_latestK) || isNaN(latestD) || isNaN(_prevK) || isNaN(prevD) {
		return Hold
	}

	if prevD < s.LowerBound && latestD >= s.LowerBound {
		return Buy
	}

	if prevD > s.UpperBound && latestD < s.UpperBound {
		return Sell
	}

	return Hold
}

func (s *StochasticStrategy) GetSymbol() string {
	return s.Symbol
}

func (s *StochasticStrategy) GetTimeframe() string {
	return s.Timeframe
}

func (s *StochasticStrategy) GetMinRequiredCandles() int {
	return s.KPeriod + s.DPeriod + 1
}
