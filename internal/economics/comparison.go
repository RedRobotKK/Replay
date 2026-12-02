package economics

// Comparison is the input to the purchasing-power contract (RED stub).
type Comparison struct {
	APIEquivalentMicros *int64 `json:"api_equivalent_micros"`
	ComparatorMicros    *int64 `json:"comparator_micros"`
	Currency            string `json:"currency"`
	ComparatorCurrency  string `json:"comparator_currency"`
	UsagePeriod         string `json:"usage_period"`
	ComparatorPeriod    string `json:"comparator_period"`
	Coverage            string `json:"coverage"`
}

// Result is the contract's output (RED stub).
type Result struct {
	Status, Ratio, RatioDecimal, RatioDisplay string
	DifferenceMicros                          *int64
	PeriodMismatch, Partial                   bool
}

func Compare(c Comparison) (Result, error) { return Result{}, nil }

func MicrosFromUSD(usd float64) int64 { return 0 }
