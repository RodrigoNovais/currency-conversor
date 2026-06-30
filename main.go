package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const RatesFileName = "rates.json"

var (
	ErrCurrencyNotFound = errors.New("currency not found")
	ErrUnmarshall       = errors.New("failed to unmarshal exchange rates data")
	ErrReadFile         = errors.New("failed to read exchange rates file")

	ErrMissingTarget    = errors.New("missing target currency argument")
	ErrValueMissing     = errors.New("missing value argument")
	ErrInvalidArguments = errors.New("invalid number of arguments")

	ErrInvalidValue     = errors.New("invalid current value")
)

type ExchangeRates struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

type ParsedArgs struct {
	Amount string
	Target string
}

func main() {
	args := os.Args[1:]
	if err := run(os.Stdout, args); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}

func run(w io.Writer, args []string) error {
	parsedArgs, err := parseArgs(args)
	if errors.Is(err, ErrMissingTarget) || errors.Is(err, ErrValueMissing) || errors.Is(err, ErrInvalidArguments) {
		fmt.Fprintf(w, "usage: convert <amount_in_brl> <target_currency_code>\n")
		return nil
	}
	if err != nil { return err }

	var value float64
	_, err = fmt.Sscanf(parsedArgs.Amount, "%f", &value)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return strconv.ErrRange
		}
		return ErrInvalidValue
	}

	converted, err := convert(value, parsedArgs.Target)
	if err != nil { return err }

	fmt.Fprintf(w, "%.2f", converted)
	return nil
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

func parseArgs(args []string) (*ParsedArgs, error) {
	switch len(args) {
	case 0:
		return nil, ErrValueMissing
	case 1:
		return nil, ErrMissingTarget
	case 2:
		return &ParsedArgs{
			Amount: args[0],
			Target: strings.ToUpper(args[1]),
		}, nil
	default:
		return nil, ErrInvalidArguments
	}
}

func convert(amount float64, to string) (float64, error) {
	data, err := loadExchangeRates()
	if err != nil { return 0, err }

	rate, ok := data.Rates[strings.ToUpper(to)]
	if !ok { return 0, fmt.Errorf("%w: %s", ErrCurrencyNotFound, to) }

	return amount * rate, nil
}
