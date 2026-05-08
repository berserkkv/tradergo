package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"tradergo/calculator"
	con "tradergo/constants"
	"tradergo/db"
	"tradergo/strategy"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

type Result struct {
	Strategy    string
	Symbol      string
	Timeframe   string
	TP          float64
	SL          float64
	Balance     float64
	WinRate     float64
	MaxDrawdown float64
	TotalTrades int
	Wins        int
	Losses      int
}

func main() {
	database, err := db.New("price.db")
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
	symbol := con.SOLUSDT
	timeframe := con.ONE_HOUR
	totalCandles := 4000000

	// tps := []float64{} // Take Profit %
	// sls := []float64{} // Stop Loss %
	// for i := 1.0; i <= 5; i += 1 {
	// 	sls = append(sls, i)
	// 	tps = append(tps, i)
	// }

	tps := []float64{4, 2}   // Take Profit %
	sls := []float64{1, 0.5} // Stop Loss %

	// Fetch 200 candles for technical analysis
	candles, err := database.GetCandles(symbol, 0, totalCandles)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Fetched %d candles for analysis\n", len(candles))

	// Run backtest simulation
	log.Println("\n--- Backtest Simulation ---")

	totalRuns := len(tps) * len(sls)
	resultsChan := make(chan Result, totalRuns)
	var wg sync.WaitGroup

	log.Printf("Starting %d backtests in parallel...\n", totalRuns)

	currentRun := 0
	for _, tp := range tps {
		for _, sl := range sls {
			currentRun++
			wg.Add(1)
			go func(tpVal, slVal float64, runNum int) {
				defer wg.Done()
				//s := strategy.NewEMACross(symbol, timeframe, 12, 26)
				//s := strategy.NewStochasticStrategy(symbol, timeframe, 14, 3, 3, 80, 20)
				//s := strategy.NewRSIStrategy(symbol, timeframe, 14, 30, 70)
				//s := strategy.NewEMAGapRSIStrategy(symbol, timeframe, 50, 200, 0.3, 1, 14)
				// s := strategy.NewEMAGapRSIStrategy2(symbol, timeframe, 50, 200, 0.3, 1, 14)
				s := strategy.NewEMATouch(symbol, timeframe, 50, 200, 0.5)

				res := runBacktest(s, candles, tpVal, slVal)
				resultsChan <- res
				log.Printf("Completed backtest %d/%d: TP=%.2f%%, SL=%.2f%%\n", runNum, totalRuns, tpVal, slVal)
			}(tp, sl, currentRun)
		}
	}

	// Close channel when all goroutines finish
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Collect results
	var results []Result
	for res := range resultsChan {
		results = append(results, res)
	}

	log.Printf("All %d backtests completed. Saving results...\n", len(results))
	saveResultsCSV(results, "results.csv")
}

func runBacktest(s strategy.Strategy, candles []db.Candle, tpPercent, slPercent float64) Result {
	tfMinutes := timeframeToMinutes(s.GetTimeframe())
	minRequired := s.GetMinRequiredCandles() * tfMinutes
	if len(candles) < minRequired {
		log.Printf("Not enough data for backtest (need %d, have %d)", minRequired, len(candles))
		return Result{}
	}
	minBalanceToStop := 50.0
	wins := 0
	losses := 0
	totalTrades := 0

	balance := 100.0
	peakBalance := balance
	maxDrawdown := 0.0

	feePercent := 0.0005 // 0.1% per trade
	balanceHistory := []float64{balance}

	totalSteps := len(candles) - minRequired

	for i := minRequired; i <= len(candles); i += tfMinutes {

		if i%1000 == 0 {
			progress := float64(i-minRequired) / float64(totalSteps) * 100
			fmt.Printf("\rBacktest Progress (TP %.2f / SL %.2f): %.2f%%", tpPercent, slPercent, progress)
		}

		slice := candles[i-minRequired : i]
		slice, _ = convertTimeframe(slice, s.GetTimeframe())
		price := slice[len(slice)-1].Close
		sig := s.Process(slice)

		switch sig {
		case strategy.Buy:
			takeProfit := calculator.LongTakeProfit(price, tpPercent)
			stopLoss := calculator.LongStopLoss(price, slPercent)

			for j := i + 1; j < len(candles); j++ {
				if candles[j].High >= takeProfit {
					wins++
					totalTrades++
					balance *= (1 + tpPercent/100) * (1 - feePercent*2)
					balanceHistory = append(balanceHistory, balance)
					break
				}
				if candles[j].Low <= stopLoss {
					losses++
					totalTrades++
					balance *= (1 - slPercent/100) * (1 - feePercent*2)
					balanceHistory = append(balanceHistory, balance)
					break
				}
				// currentPnl := candles[j].Close - price
				// currentRoe := currentPnl * 100 / price

				// if currentRoe >= tpPercent/2 {
				// 	stopLoss = candles[j].Close
				// }
			}

		case strategy.Sell:
			takeProfit := calculator.ShortTakeProfit(price, tpPercent)
			stopLoss := calculator.ShortStopLoss(price, slPercent)

			for j := i + 1; j < len(candles); j++ {
				if candles[j].Close <= takeProfit || candles[j].Low <= takeProfit {
					wins++
					totalTrades++
					balance *= (1 + tpPercent/100) * (1 - feePercent*2)
					balanceHistory = append(balanceHistory, balance)
					break
				}
				if candles[j].Close >= stopLoss || candles[j].High >= stopLoss {
					losses++
					totalTrades++
					balance *= (1 - slPercent/100) * (1 - feePercent*2)
					balanceHistory = append(balanceHistory, balance)
					break
				}

				// currentPnl := price - candles[j].Close
				// currentRoe := currentPnl * 100 / price

				// if currentRoe >= tpPercent/2 {
				// 	stopLoss = candles[j].Close
				// }
			}
		}

		// --- Drawdown calculation ---
		if balance > peakBalance {
			peakBalance = balance
		}
		drawdown := (peakBalance - balance) / peakBalance
		if drawdown > maxDrawdown {
			maxDrawdown = drawdown
		}

		if balance < minBalanceToStop {
			break
		}
	}

	// --- Metrics ---
	winRate := 0.0
	if totalTrades > 0 {
		winRate = float64(wins) / float64(totalTrades) * 100
	}

	//visualize(s, balanceHistory, tpPercent, slPercent)

	return Result{
		Strategy:    s.Name(),
		Symbol:      s.GetSymbol(),
		Timeframe:   s.GetTimeframe(),
		TP:          tpPercent,
		SL:          slPercent,
		Balance:     balance,
		WinRate:     winRate,
		MaxDrawdown: maxDrawdown * 100,
		TotalTrades: totalTrades,
		Wins:        wins,
		Losses:      losses,
	}
}

func saveResultsCSV(results []Result, filename string) error {
	// Open file in append mode (create if doesn't exist)
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Check if file is new (size 0) to write header
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		writer.Write([]string{"Strategy", "Symbol", "Timeframe", "TP", "SL", "Balance", "WinRate", "MaxDrawdown", "TotalTrades", "Wins", "Losses"})
	}

	for _, r := range results {
		writer.Write([]string{
			r.Strategy,
			r.Symbol,
			r.Timeframe,
			fmt.Sprintf("%.2f", r.TP),
			fmt.Sprintf("%.2f", r.SL),
			fmt.Sprintf("%.2f", r.Balance),
			fmt.Sprintf("%.2f", r.WinRate),
			fmt.Sprintf("%.2f", r.MaxDrawdown),
			fmt.Sprintf("%d", r.TotalTrades),
			fmt.Sprintf("%d", r.Wins),
			fmt.Sprintf("%d", r.Losses),
		})
	}

	return nil
}

func convertTimeframe(slice []db.Candle, timeframe string) ([]db.Candle, error) {
	tfMinutes := timeframeToMinutes(timeframe)

	if len(slice) == 0 {
		return []db.Candle{}, nil
	}

	var result []db.Candle

	var current db.Candle
	var bucketStart time.Time

	for i, c := range slice {
		// Convert int64 (ms) -> time.Time and truncate to timeframe
		t := time.Unix(0, c.OpenTime*int64(time.Millisecond)).
			Truncate(time.Duration(tfMinutes) * time.Minute)

		if i == 0 || !t.Equal(bucketStart) {
			// Save previous bucket
			if i != 0 {
				result = append(result, current)
			}

			// Start new bucket
			bucketStart = t
			current = db.Candle{
				OpenTime: t.UnixMilli(),
				Open:     c.Open,
				High:     c.High,
				Low:      c.Low,
				Close:    c.Close,
				Volume:   c.Volume,
			}
			continue
		}

		// Update current aggregated candle
		if c.High > current.High {
			current.High = c.High
		}
		if c.Low < current.Low {
			current.Low = c.Low
		}

		current.Close = c.Close
		current.Volume += c.Volume
	}

	// Append last bucket
	result = append(result, current)

	return result, nil
}

func timeframeToMinutes(timeframe string) int {
	switch timeframe {
	case "5m":
		return 5
	case "15m":
		return 15
	case "30m":
		return 30
	case "1h":
		return 60
	case "4h":
		return 240
	default:
		return 1
	}
}

func visualize(s strategy.Strategy, data []float64, tpPercent, slPercent float64) {

	name := s.Name() + " TP=" + fmt.Sprintf("%.2f", tpPercent) + "% SL=" + fmt.Sprintf("%.2f", slPercent) + "%"
	p := plot.New()
	p.Title.Text = name
	p.X.Label.Text = "Index"
	p.Y.Label.Text = "Value"

	p.X.LineStyle.Width = vg.Points(1) // thicker X axis
	p.Y.LineStyle.Width = vg.Points(1) // thicker Y axis

	pts := make(plotter.XYs, len(data))
	for i, v := range data {
		pts[i].X = float64(i)
		pts[i].Y = v
	}

	line, err := plotter.NewLine(pts)
	if err != nil {
		log.Fatal(err)
	}

	p.Add(line)

	// Ensure folder exists
	if err := os.MkdirAll("charts", os.ModePerm); err != nil {
		log.Fatal(err)
	}

	filePath := filepath.Join("charts", name+".png")

	if err := p.Save(6*vg.Inch, 4*vg.Inch, filePath); err != nil {
		log.Fatal(err)
	}

	log.Println("Chart saved as " + name + ".png")
}
