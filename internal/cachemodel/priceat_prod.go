package cachemodel

import "time"

// PriceForAt is the production price lookup: the installed document at the
// request's timestamp, then the compiled table.
//
// PriceFor ignores dated windows. PriceAt honours them and had no production
// callers, so a promotion or a negotiated discount that was only wired through
// PriceAt could not reach a number a user sees. Every priced request in cost,
// burn, ceiling, trim, route, TTL replay, and as-run session totals goes
// through here.
//
// A zero timestamp means "no time was recorded": fall back to PriceFor rather
// than invent a clock.
func PriceForAt(model string, t time.Time) (Price, bool) {
	p, rules, priced := quoteAt(model, t)
	if rules != nil {
		p = rules.applyDiscount(p)
	}
	return p, priced
}

// quoteAt keeps the declared discount separate so exact costing can apply it without float multiplication.
func quoteAt(model string, t time.Time) (Price, *Rules, bool) {
	if t.IsZero() {
		if row, rules, ok := activeRow(model); ok {
			return priceOf(row), rules, row.Priced
		}
	} else {
		overrideMu.RLock()
		rules := override
		overrideMu.RUnlock()
		if row := rules.modelAt(model, t); row != nil && row.Priced {
			return priceOf(*row), rules, true
		}
	}
	row := lookup(model)
	return row.price, nil, row.priced
}
