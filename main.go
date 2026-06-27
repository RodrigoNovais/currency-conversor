package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

const RatesFileName = "rates.json"

var (
	ErrCurrencyNotFound = errors.New("currency not found")
	ErrUnmarshall       = errors.New("failed to unmarshal exchange rates data")
	ErrReadFile         = errors.New("failed to read exchange rates file")
)

type ExchangeRates struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

func main() {
	converted, err := Convert(10, "USD")
	if err != nil {
		fmt.Println("%w", err)
	}

	fmt.Println(converted)
}

func loadExchangeRates() (*ExchangeRates, error) {
	rates, err := os.ReadFile(RatesFileName)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrReadFile, err)
	}

	var data ExchangeRates
	if err := json.Unmarshal(rates, &data); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnmarshall, err)
	}

	return &data, nil
}

func Convert(amount float64, to string) (float64, error) {
	data, err := loadExchangeRates()
	if err != nil { return 0, err }

	rate, ok := data.Rates[strings.ToUpper(to)]
	if !ok { return 0, fmt.Errorf("%w: %s", ErrCurrencyNotFound, to) }

	return amount * rate, nil
}
