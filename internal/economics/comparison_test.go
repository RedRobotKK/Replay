package economics

import (
	"encoding/json"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/RedRobotKK/Replay/internal/cachemodel"
	"github.com/RedRobotKK/Replay/internal/transcript"
)

type corpus struct {
	Cases []struct {
		Name string     `json:"name"`
		In   Comparison `json:"in"`
		Out  struct {
			Status           string  `json:"status"`
			Ratio            string  `json:"ratio"`
			RatioDecimal     string  `json:"ratio_decimal"`
			RatioDisplay     string  `json:"ratio_display"`
			DifferenceMicros *Micros `json:"difference_micros"`
			PeriodMismatch   bool    `json:"period_mismatch"`
			Partial          bool    `json:"partial"`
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

func TestRoundMicros(t *testing.T) {
	for exact, want := range map[string]Micros{"403630000": 403630000, "100000000": 100000000, "1": 1, "0": 0, "7.5": 8} {
		amount, _ := new(big.Rat).SetString(exact)
		if got, err := RoundMicros(amount); err != nil || got == nil || *got != want {
			t.Errorf("RoundMicros(%s) = %v (%v), want %d", exact, got, err, want)
		}
	}
	for _, bad := range []string{"-0.1", "9223372036854775807.5"} {
		amount, _ := new(big.Rat).SetString(bad)
		if _, err := RoundMicros(amount); err == nil {
			t.Errorf("RoundMicros(%s) accepted an invalid amount", bad)
		}
	}
	if got, err := RoundMicros(nil); err != nil || got != nil {
		t.Errorf("unpriced round = %v (%v), want nil", got, err)
	}
}

func TestCacheReadHalfMicroRoundsUp(t *testing.T) {
	total := new(big.Rat)
	for _, reads := range []int{74, 1} {
		cost, err := cachemodel.CostMicrosExact(transcript.Usage{CacheRead: reads}, "claude-haiku-4-5", time.Time{})
		if err != nil || cost == nil {
			t.Fatalf("fixture must have a price: %v", err)
		}
		total.Add(total, cost)
	}
	got, err := RoundMicros(total)
	if err != nil || got == nil || *got != 8 {
		t.Fatalf("fractional cache-read total %s rounded to %v (%v), want 8", total, got, err)
	}
}

func TestDatedDiscountIsAppliedBeforeRounding(t *testing.T) {
	defer cachemodel.Override(&cachemodel.Rules{
		AccountDiscount: 0.15,
		Models: []cachemodel.ModelRule{
			{Match: "haiku-4-5", InputPerMTok: 5, Priced: true},
			{Match: "haiku-4-5", InputPerMTok: 3, Priced: true, EffectiveFrom: "2026-12-01", EffectiveUntil: "2026-12-03"},
		},
	})()
	for _, tc := range []struct {
		day  int
		want string
	}{
		{2, "9/2"},
		{4, "15/2"},
	} {
		at := time.Date(2026, 12, tc.day, 0, 0, 0, 0, time.UTC)
		cost, err := cachemodel.CostMicrosExact(transcript.Usage{Input: 10}, "claude-haiku-4-5", at)
		if err != nil || cost == nil || cost.RatString() != tc.want {
			t.Errorf("day %d: exact cost %v (%v), want %s", tc.day, cost, err, tc.want)
		}
	}
}
