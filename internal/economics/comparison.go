// Package economics holds the purchasing-power contract (founder directive ECON-001, 2 December 2026): an estimated
// API-equivalent expenditure compared with a declared or actual comparator for an explicit scope and period.
//
// It never produces a saving, an infinity or a guessed value. An unknown input stays UNAVAILABLE (unknown is not
// zero); a zero comparator gives NO_MULTIPLIER with the estimate still shown; currencies are never converted; a
// period mismatch and partial coverage are reported, not hidden. The difference is an API-equivalent difference, not
// realised savings. Money is integer micro-units and ratios are exact fractions; testdata/comparisons.json is the
// shared corpus every surface must reproduce.
package economics

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// Status values.
const (
	Available    = "AVAILABLE"
	NoMultiplier = "NO_MULTIPLIER"
	Unavailable  = "UNAVAILABLE"
)

// Micros is an amount in millionths of a currency unit. On the wire it is a decimal string: a JSON number above
// 2^53 loses precision in JavaScript without any error (found by Opus reviewing the receipt spec, R-M1).
type Micros int64

// MarshalJSON writes the amount as a decimal string.
func (m Micros) MarshalJSON() ([]byte, error) {
	return []byte(`"` + strconv.FormatInt(int64(m), 10) + `"`), nil
}

// UnmarshalJSON accepts only a decimal string, so a precision-losing JSON number is refused, not silently read.
func (m *Micros) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("an amount must be a decimal string: %w", err)
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("amount %q: %w", s, err)
	}
	*m = Micros(v)
	return nil
}

// Comparison is the input. A nil amount is unknown, which is not zero.
type Comparison struct {
	APIEquivalentMicros *Micros `json:"api_equivalent_micros"`
	ComparatorMicros    *Micros `json:"comparator_micros"`
	Currency            string  `json:"currency"`
	ComparatorCurrency  string  `json:"comparator_currency"`
	UsagePeriod         string  `json:"usage_period"`
	ComparatorPeriod    string  `json:"comparator_period"`
	Coverage            string  `json:"coverage"` // "complete" or "partial"
}

// Result is the output. Ratio is the exact fraction; RatioDecimal and RatioDisplay round half away from zero.
type Result struct {
	Status           string  `json:"status"`
	Ratio            string  `json:"ratio"`
	RatioDecimal     string  `json:"ratio_decimal"`
	RatioDisplay     string  `json:"ratio_display"`
	DifferenceMicros *Micros `json:"difference_micros"`
	PeriodMismatch   bool    `json:"period_mismatch"`
	Partial          bool    `json:"partial"`
}

// Compare applies the contract.
func Compare(c Comparison) (Result, error) {
	if c.Coverage != "complete" && c.Coverage != "partial" {
		return Result{}, fmt.Errorf("coverage %q is neither complete nor partial", c.Coverage)
	}
	if c.Currency == "" || c.Currency != c.ComparatorCurrency {
		return Result{}, fmt.Errorf("currencies %q and %q differ; no conversion is applied", c.Currency, c.ComparatorCurrency)
	}
	for _, v := range []*Micros{c.APIEquivalentMicros, c.ComparatorMicros} {
		if v != nil && *v < 0 {
			return Result{}, fmt.Errorf("negative amount %d", *v)
		}
	}
	if strings.TrimSpace(c.UsagePeriod) == "" || strings.TrimSpace(c.ComparatorPeriod) == "" {
		return Result{}, fmt.Errorf("usage and comparator periods are required")
	}
	r := Result{Partial: c.Coverage == "partial", PeriodMismatch: c.UsagePeriod != c.ComparatorPeriod}
	if c.APIEquivalentMicros == nil || c.ComparatorMicros == nil {
		r.Status = Unavailable
		return r, nil
	}
	diff := *c.APIEquivalentMicros - *c.ComparatorMicros // both are non-negative int64, so this cannot overflow
	r.DifferenceMicros = &diff
	if *c.ComparatorMicros == 0 {
		r.Status = NoMultiplier // free tier: the estimate stands on its own; a ratio would be infinite
		return r, nil
	}
	q := new(big.Rat).SetFrac(big.NewInt(int64(*c.APIEquivalentMicros)), big.NewInt(int64(*c.ComparatorMicros)))
	r.Status, r.Ratio, r.RatioDecimal, r.RatioDisplay = Available, q.RatString(), q.FloatString(4), q.FloatString(2)+"×"
	return r, nil
}

// RoundMicros converts the exact total (from cachemodel.CostMicrosExact) to a comparable amount.
// Nil is unpriced. Round once, after totaling the scope, with ties away from zero.
func RoundMicros(cost *big.Rat) (*Micros, error) {
	if cost == nil {
		return nil, nil
	}
	if cost.Sign() < 0 {
		return nil, fmt.Errorf("negative estimated cost")
	}
	value, err := strconv.ParseInt(cost.FloatString(0), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("estimated cost exceeds the micro-unit range: %w", err)
	}
	micros := Micros(value)
	return &micros, nil
}
