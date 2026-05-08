package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Record struct {
	Strategy    string
	Symbol      string
	Timeframe   string
	TP          string
	SL          string
	Balance     float64
	WinRate     string
	MaxDrawdown string
	TotalTrades string
	Wins        string
	Losses      string
}

func main() {
	// 1. Open the file
	file, err := os.Open("results.csv")
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	// Defers closing the file until the main function finishes
	defer file.Close()

	// 2. Initialize CSV reader
	reader := csv.NewReader(file)

	// Read all records into a slice of slices
	lines, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("Error reading CSV: %v", err)
	}

	var records []Record

	// 3. Parse data (skipping the header row)
	for i, line := range lines {
		if i == 0 || len(line) < 11 {
			continue
		}

		balance, _ := strconv.ParseFloat(line[5], 64)

		records = append(records, Record{
			Strategy:    line[0],
			Symbol:      line[1],
			Timeframe:   line[2],
			TP:          line[3],
			SL:          line[4],
			Balance:     balance,
			WinRate:     line[6],
			MaxDrawdown: line[7],
			TotalTrades: line[8],
			Wins:        line[9],
			Losses:      line[10],
		})
	}

	// 4. Sort by Balance Descending
	sort.Slice(records, func(i, j int) bool {
		return records[i].Balance > records[j].Balance
	})

	// 5. Output the results
	fmt.Printf("%-10s | %-5s | %-5s | %-10s | %-10s | %-10s | %s\n", "Balance", "TP", "SL", "Max Drawdown", "Total Trades", "Symbol", "Strategy")
	fmt.Println(strings.Repeat("-", 80))
	for _, r := range records {
		fmt.Printf("%-10.2f | %-5s | %-5s | %-10s | %-10s | %-10s | %s\n",
			r.Balance, r.TP, r.SL, r.MaxDrawdown, r.TotalTrades, r.Symbol, r.Strategy)
	}
}
