package model

type RSIConfig struct {
	Period     int
	Oversold   float64
	Overbought float64
}

type EMAConfig struct {
	Fast int
	Slow int
}

type MACDConfig struct {
	Fast   int
	Slow   int
	Signal int
}

type StochasticConfig struct {
	KPeriod int
	DPeriod int
	Slowing int
}

type BollingerConfig struct {
	Period int
	StdDev float64
}
