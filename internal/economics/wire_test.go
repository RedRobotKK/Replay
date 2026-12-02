package economics

import (
	"encoding/json"
	"strings"
	"testing"
)

// Amounts travel as decimal strings. A JavaScript reader of a JSON number above 2^53 prints a wrong amount with no
// error: 8999999999900000000 parses back as 8999999999900000256 (found by Opus reviewing the receipt spec, R-M1).
func TestAmountsTravelAsDecimalStrings(t *testing.T) {
	var in Comparison
	if err := json.Unmarshal([]byte(`{"api_equivalent_micros":"9000000000000000000","comparator_micros":"100000000",
		"currency":"USD","comparator_currency":"USD","usage_period":"month","comparator_period":"month","coverage":"complete"}`), &in); err != nil {
		t.Fatalf("string amounts refused: %v", err)
	}
	r, err := Compare(in)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(r)
	if !strings.Contains(string(out), `"difference_micros":"8999999999900000000"`) {
		t.Fatalf("the difference is not a decimal string on the wire: %s", out)
	}
	var bare Comparison
	if json.Unmarshal([]byte(`{"api_equivalent_micros":403630000}`), &bare) == nil {
		t.Fatal("a bare JSON number was accepted as an amount")
	}
}
