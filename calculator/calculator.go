package calculator

// Calculate percentage change
func percent(value float64, percent float64) float64 {
	return value * percent / 100
}

// Long Position
func LongTakeProfit(entry float64, percentValue float64) float64 {
	return entry + percent(entry, percentValue)
}

func LongStopLoss(entry float64, percentValue float64) float64 {
	return entry - percent(entry, percentValue)
}

// Short Position
func ShortTakeProfit(entry float64, percentValue float64) float64 {
	return entry - percent(entry, percentValue)
}

func ShortStopLoss(entry float64, percentValue float64) float64 {
	return entry + percent(entry, percentValue)
}
