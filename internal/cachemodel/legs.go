package cachemodel

import (
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/RedRobotKK/Replay/internal/transcript"
)

// CostLegs is one request's list-price cost split the way the provider bills:
// uncached input, cache writes, cache reads, output.
//
// Token Reduction Is Not Cost Reduction (arXiv:2607.12161) is the reason this
// exists as a printed split rather than a comment on CostUSD. A cut that
// shrinks text already in the cached prefix saves at the read multiple, not
// at the input price. Ranking interventions by token share cannot see that.
type CostLegs struct {
	Uncached float64
	Write    float64
	Read     float64
	Output   float64
}

// Total is the four legs. CostUSD is this number.
func (l CostLegs) Total() float64 {
	return l.Uncached + l.Write + l.Read + l.Output
}

// CostLegsUSD prices one request's usage as four billed legs.
func CostLegsUSD(u transcript.Usage, p Price) CostLegs {
	in := p.InputPerMTok / tokensPerMillion
	return CostLegs{
		Uncached: float64(u.Input) * in,
		Write:    writeEquivalent(u) * in,
		Read:     float64(u.CacheRead) * p.ReadMult * in,
		Output:   float64(u.Output) * p.OutputPerMTok / tokensPerMillion,
	}
}

// CostMicrosExact prices a request in fractional microdollars. Sum requests before rounding.
// A nil result without error means the selected model has no price.
func CostMicrosExact(u transcript.Usage, model string, at time.Time) (*big.Rat, error) {
	price, rules, priced := quoteAt(model, at)
	if !priced {
		return nil, nil
	}
	discount := 1.0
	if rules != nil && !(rules.AccountDiscount <= 0 || rules.AccountDiscount >= 1) {
		discount = rules.AccountDiscount
	}
	short, long := writeCounts(u)
	if u.Input < 0 || u.CacheRead < 0 || u.Output < 0 || short < 0 || long < 0 {
		return nil, fmt.Errorf("negative token count")
	}
	var input, output, read, multiplier, shortRate, longRate big.Rat
	for _, rate := range []struct {
		value float64
		dest  *big.Rat
	}{
		{price.InputPerMTok, &input}, {price.OutputPerMTok, &output}, {price.ReadMult, &read},
		{discount, &multiplier}, {WriteMultiplierShort, &shortRate}, {WriteMultiplierLong, &longRate},
	} {
		// Use the same canonical decimals as PricingDigest.
		if _, ok := rate.dest.SetString(strconv.FormatFloat(rate.value, 'g', -1, 64)); !ok || rate.dest.Sign() < 0 {
			return nil, fmt.Errorf("invalid comparison rate %g", rate.value)
		}
	}
	var prompt, tokens, term big.Rat
	prompt.SetInt64(int64(u.Input))
	prompt.Add(&prompt, term.Mul(tokens.SetInt64(int64(short)), &shortRate))
	prompt.Add(&prompt, term.Mul(tokens.SetInt64(int64(long)), &longRate))
	prompt.Add(&prompt, term.Mul(tokens.SetInt64(int64(u.CacheRead)), &read))
	prompt.Mul(&prompt, &input)
	prompt.Add(&prompt, term.Mul(tokens.SetInt64(int64(u.Output)), &output))
	return prompt.Mul(&prompt, &multiplier), nil
}
