package economics

import (
	"encoding/json"
	"os"
	"testing"
)

type corpus struct {
	Cases []struct {
		Name string     `json:"name"`
		In   Comparison `json:"in"`
		Out  struct {
			Status           string `json:"status"`
			Ratio            string `json:"ratio"`
			RatioDecimal     string `json:"ratio_decimal"`
			RatioDisplay     string `json:"ratio_display"`
			DifferenceMicros *Micros `json:"difference_micros"`
			PeriodMismatch   bool   `json:"period_mismatch"`
			Partial          bool   `json:"partial"`
		} `json:"out"`
	} `json:"cases"`
	Errors []struct {
		Name string     `json:"name"`
		In   Comparison `json:"in"`
	} `json:"errors"`
}

// The corpus is the contract: every surface that shows a comparison must reproduce it exactly.
func TestComparisonCorpus(t *testing.T) {
	raw, err := os.ReadFile("testdata/comparisons.json")
	if err != nil {
		t.Fatal(err)
	}
	var c corpus
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Cases) == 0 || len(c.Errors) == 0 {
		t.Fatal("empty corpus: nothing would be checked")
	}
	for _, tc := range c.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			got, err := Compare(tc.In)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Status != tc.Out.Status || got.Ratio != tc.Out.Ratio || got.RatioDecimal != tc.Out.RatioDecimal ||
				got.RatioDisplay != tc.Out.RatioDisplay || got.PeriodMismatch != tc.Out.PeriodMismatch || got.Partial != tc.Out.Partial {
				t.Fatalf("got %+v, want %+v", got, tc.Out)
			}
			if (got.DifferenceMicros == nil) != (tc.Out.DifferenceMicros == nil) ||
				(got.DifferenceMicros != nil && *got.DifferenceMicros != *tc.Out.DifferenceMicros) {
				t.Fatalf("difference: got %v, want %v", got.DifferenceMicros, tc.Out.DifferenceMicros)
			}
		})
	}
	for _, tc := range c.Errors {
		t.Run(tc.Name, func(t *testing.T) {
			if _, err := Compare(tc.In); err == nil {
				t.Fatal("accepted an input the contract refuses")
			}
		})
	}
}

// The engine reports dollars as float64; this is the one boundary where they become exact micro-units.
func TestMicrosFromUSD(t *testing.T) {
	for usd, want := range map[float64]int64{403.63: 403630000, 100: 100000000, 0.000001: 1, 0: 0} {
		if got := MicrosFromUSD(usd); got != want {
			t.Errorf("MicrosFromUSD(%v) = %d, want %d", usd, got, want)
		}
	}
}
