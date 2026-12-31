package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/RedRobotKK/Replay/internal/facts"

	"github.com/RedRobotKK/Replay/internal/cachemodel"
	"github.com/RedRobotKK/Replay/internal/reference"
	"github.com/RedRobotKK/Replay/internal/transcript"
)

// surfaceBurn is one agent surface's consumption, on its own terms.
//
// The fields are deliberately not comparable across surfaces and this type
// does not offer a way to add them. A Claude Code token is billed or drawn
// against a subscription, a Codex token is drawn against a rate-limit window,
// and an Ollama token is compute on this machine drawn against nothing. Their
// headline figures do not even agree on whether the cached prefix is inside
// them. A grand total would be a number with no unit.
type surfaceBurn struct {
	name string
	// requests is the number of calls made to a provider.
	//
	// It used to be the number of FILES read, on two of the three surfaces,
	// under a column header that said "requests". Ollama counted requests
	// because its log has no file-per-session shape to confuse them with; the
	// Codex and Claude Code readers incremented once per transcript. So one
	// column held two different quantities and the reader had no way to tell:
	// a machine with 148 Codex rollouts covering thousands of turns reported
	// "148 requests", next to an Ollama row where the same column meant what
	// it said.
	//
	// A session is not a transcript is not a request. This project has
	// retracted a published figure over that conflation once already.
	requests int
	// sessions is how many transcripts or rollouts were read to get there. It
	// is reported separately rather than folded in, because a surface with no
	// per-session file (Ollama) genuinely has none and must say so rather than
	// borrow the request count.
	sessions    int
	hasSessions bool
	// tokens is the surface's own headline figure, and Unit says what it means.
	tokens int
	unit   string
	// cached is the share of the prompt that did not have to be paid for
	// again, where the surface reports enough to say.
	cached    float64
	hasCached bool
	// costUSD is what the priced part of this surface cost at list price, and
	// pricedReqs / unpricedReqs say how much of the surface that covers.
	//
	// The token columns beside it are famously not addable — Anthropic
	// partitions the cached share out of the prompt, Codex nests it inside,
	// Ollama excludes it. All true, and all about tokens. Dollars are a common
	// unit, and pricing is the thing that makes these surfaces comparable at
	// all, which is what a report headed "what your agents are consuming" is
	// for.
	//
	// Both counters are kept because a total over part of a surface is not a
	// total, and a column that shows one without saying so is the same defect
	// this file already fixed one column to the left.
	costUSD      float64
	pricedReqs   int
	unpricedReqs int
	// localOnly marks a surface nobody bills for. It is a different cell from
	// "no price installed": one is free, the other is unknown, and only one of
	// them has real money behind it.
	localOnly bool
	// quota is the live reading, where one exists at all.
	quota    string
	first    time.Time
	last     time.Time
	problems []string
}

// pricingNotes says what the cost column is not covering.
//
// Split out of the render loop so each branch can be reached from a test. It
// used to be two conditionals and a pair of counters inside the loop that
// prints the table, which meant the sentence a reader gets about missing spend
// was decided by code no test entered — reported by guard-reachability, on a
// column added specifically to stop unpriced spend being invisible.
//
// A surface nobody bills for is not unpriced. Ollama runs locally and its
// absence from the total is correct, so counting it as missing would send a
// reader looking for a rules document that would change nothing.
func pricingNotes(surfaces []surfaceBurn) []string {
	priced, unpriced := 0, 0
	for _, s := range surfaces {
		switch {
		case s.requests == 0:
		case s.pricedReqs > 0:
			priced++
		case !s.localOnly:
			unpriced++
		}
	}
	if unpriced == 0 {
		return nil
	}
	out := []string{
		"",
		fmt.Sprintf("  %d surface(s) were read and could not be priced. A rules document can", unpriced),
		"  carry rows for any provider - each row names its own - and none are",
		"  installed for these. Their spend is real and is not in any figure above.",
		"    next: replay rules --update <file|https URL>",
	}
	// Only worth saying when there is something to compare against. With one
	// priced surface and one unpriced, the column is a ranking of one.
	if priced > 0 {
		out = append(out, "",
			"  Until then the cost column compares one surface against nothing, which is",
			"  worth knowing before reading it as a ranking.")
	}
	return out
}

// costCell renders the cost column, and refuses to print a number it cannot
// stand behind.
//
// Four states, because there are four different things that can be true and
// collapsing any two of them misinforms: not read at all, read but nothing
// prices it, read and nobody bills for it, and priced. The third and second
// are the pair that matters — Ollama runs locally and nobody invoices for it,
// while Codex has a real bill Replay cannot read, and rendering both as "$0.00"
// or both as a dash says the same thing about opposite situations.
func costCell(s surfaceBurn) string {
	switch {
	case s.requests == 0:
		return "not read"
	case s.localOnly:
		return "no bill"
	case s.pricedReqs == 0:
		return "no price"
	case s.unpricedReqs > 0:
		// The share, not the counts: the counts are what a partial total needs
		// to be honest and they do not fit a column beside four others. What
		// fits is the fact that it IS partial, which is the part a reader must
		// not miss.
		// Floored. 60,370 of 60,402 is 99.95%, and %.0f prints that as "100%"
		// beside a total that is not complete — the same round-up-to-a-false-
		// claim the outlier note carries a comment about. A partial figure
		// reporting full coverage is worse than no figure, because the reader
		// stops looking for the missing part.
		cover := math.Floor(float64(s.pricedReqs) / float64(s.pricedReqs+s.unpricedReqs) * 100)
		return fmt.Sprintf("$%.2f (%.0f%%)", s.costUSD, cover)
	default:
		return fmt.Sprintf("$%.2f", s.costUSD)
	}
}

// cachedShareLine is the published cache hit rate, for the line under this
// surface's own. It returns "" when there is no local reading to place.
//
// The published half only: the caller has already printed the local share in
// its own precision, and restating it here put "99%" and "98.6% here" on
// consecutive rows — two renderings of one measurement, which is the failure
// this whole comparison exists to help a reader notice.
//
// A hit rate means little alone: 99% reads as excellent to anybody who has not
// seen another machine's and as unremarkable to anybody who has. TraceLab
// measured 4,265 sessions across Claude Code and Codex at 95.7%, which is the
// first thing that makes 99% mean anything.
//
// Zero is treated as no reading rather than as a measured zero, matching the
// caller: burn clears hasCached on Ollama deliberately, because every observed
// request there is a back-off case and averaging the unlabelled ones would look
// like a measurement of the cache instead of a measurement of the logging.
func cachedShareLine(share float64) string {
	if share <= 0 {
		return ""
	}
	return publishedShare("cachedShare", share)
}

// publishedShare is the published half of a comparison for one metric.
//
// The metric is a parameter so the not-found branch can be entered from a
// test. It is unreachable while Compiled() carries cachedShare, and a branch no
// test can enter is one this repository does not keep.
func publishedShare(metric string, share float64) string {
	ref, ok := reference.For(metric)
	if !ok {
		return ""
	}
	return ref.Compare(share).Against()
}

// perHour is the burn rate over the window actually observed, which is the
// only rate the data supports. A corpus spanning an afternoon says nothing
// about a month.
func (s surfaceBurn) perHour() (float64, bool) {
	if s.first.IsZero() || s.last.IsZero() {
		return 0, false
	}
	h := s.last.Sub(s.first).Hours()
	if h <= 0 {
		return 0, false
	}
	return float64(s.tokens) / h, true
}

func runBurn(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("burn", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "read surfaces from this directory instead of the machine's own")
	if err := parseArgs(fs, args, stdout); err != nil {
		return err
	}
	// burn reads whole surfaces off the machine, so it has no positional form
	// the way `replay cost <dir>` does. The flag set used to discard extra
	// arguments silently, which meant a path typed here was not read and not
	// mentioned: the report still printed, scoped to the machine, under a
	// heading the reader believed was scoped to their path. Refusing costs a
	// retype. Ignoring costs the reader a figure about the wrong population.
	if fs.NArg() > 0 {
		return fmt.Errorf("burn reads this machine's surfaces and takes no path argument, "+
			"so %q was not read: pass -dir %s to read a directory instead: %w",
			strings.Join(fs.Args(), " "), fs.Arg(0), errUsage)
	}

	home, _ := os.UserHomeDir()
	var surfaces []surfaceBurn
	surfaces = append(surfaces, burnCodex(home, *dir))
	surfaces = append(surfaces, burnOllama(home, *dir))
	surfaces = append(surfaces, burnClaudeCode(home, *dir))
	surfaces = append(surfaces, burnGrok(home, *dir))

	_, _ = fmt.Fprintf(stdout, "\n  %s\n\n", "What your agents are consuming, per surface")
	const hdr = "  %-14s %9s %14s %17s  %-22s %s\n"
	_, _ = fmt.Fprintf(stdout, hdr,
		"surface", "requests", "tokens", "cost", "what that counts", "quota")
	_, _ = fmt.Fprintf(stdout, hdr,
		strings.Repeat("-", 14), strings.Repeat("-", 9), strings.Repeat("-", 14),
		strings.Repeat("-", 17), strings.Repeat("-", 22), strings.Repeat("-", 12))
	for _, s := range surfaces {
		tok := "not read"
		if s.requests > 0 {
			tok = comma(s.tokens)
		}
		_, _ = fmt.Fprintf(stdout, hdr,
			s.name, commaOrDash(s.requests), tok, costCell(s), s.unit, s.quota)
	}

	_, _ = fmt.Fprintf(stdout, "\n  The token columns are not addable. Anthropic reports the prompt with the\n")
	_, _ = fmt.Fprintf(stdout, "  cached share partitioned out of it, Codex reports it nested inside, and\n")
	_, _ = fmt.Fprintf(stdout, "  Ollama reports the work it performed with the cached prefix excluded\n")
	_, _ = fmt.Fprintf(stdout, "  entirely. Summing them would produce a figure with no unit.\n\n")
	_, _ = fmt.Fprintf(stdout, "  The cost column is addable, and that is what it is for. It is also the\n")
	_, _ = fmt.Fprintf(stdout, "  column that is mostly empty.\n")
	for _, l := range pricingNotes(surfaces) {
		_, _ = fmt.Fprintln(stdout, l)
	}
	_, _ = fmt.Fprintln(stdout)

	for _, s := range surfaces {
		if s.requests == 0 {
			continue
		}
		_, _ = fmt.Fprintf(stdout, "  %s\n", s.name)
		if s.hasSessions {
			_, _ = fmt.Fprintf(stdout, "    %s request(s) across %s session transcript(s)\n",
				comma(s.requests), comma(s.sessions))
		}
		if r, ok := s.perHour(); ok {
			_, _ = fmt.Fprintf(stdout, "    %s tokens/hour over the %s observed\n",
				comma(int(r)), humanWindow(s.last.Sub(s.first)))
		}
		if s.hasCached {
			_, _ = fmt.Fprintf(stdout, "    %s of the prompt served from cache\n", sharePct(s.cached))
			if line := cachedShareLine(s.cached); line != "" {
				_, _ = fmt.Fprintf(stdout, "    %s\n", line)
			}
		}
		for _, p := range s.problems {
			_, _ = fmt.Fprintf(stdout, "    [NOTE] %s\n", p)
		}
		_, _ = fmt.Fprintf(stdout, "\n")
	}

	_, _ = fmt.Fprintf(stdout, "\n  ran   replay burn\n")
	// The behaviour table this surface's advice rests on is true of a version,
	// not of a date. Say so when the installed one differs.
	if n := facts.Ollama().Note(ollamaVersion()); n != "" {
		_, _ = fmt.Fprintf(stdout, "  %s\n\n", wrapAt(n, 74, "  "))
	}
	return nil
}

func humanWindow(d time.Duration) string {
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%.0f minutes", d.Minutes())
	case d < 48*time.Hour:
		return fmt.Sprintf("%.0f hours", d.Hours())
	default:
		return fmt.Sprintf("%.0f days", d.Hours()/24)
	}
}

func commaOrDash(n int) string {
	if n == 0 {
		return "-"
	}
	return comma(n)
}

func burnCodex(home, dir string) surfaceBurn {
	s := surfaceBurn{
		name: "codex", unit: "context, cached inside",
		quota: "reported",
	}
	roots := codexRoots(home)
	if dir != "" {
		roots = []string{filepath.Join(dir, "codex")}
	}
	files := findCodexRollouts(roots)
	if dir != "" && len(files) == 0 {
		files, _ = filepath.Glob(filepath.Join(dir, "codex", "*.jsonl"))
	}
	var billed, breaks, rebased int
	// Cumulative cache counters, kept so the surface can be judged on whether
	// its own numbers are possible. See cachemodel.ClassifyCounters.
	var cacheRead, cacheWrite int64
	var q *transcript.CodexQuota
	for _, f := range files {
		r, err := transcript.ParseCodexFile(f)
		if err != nil {
			continue
		}
		s.sessions++
		s.hasSessions = true
		s.requests += r.Turns
		billed += r.Billed.Total()
		cacheRead += int64(r.Billed.CacheRead)
		cacheWrite += int64(r.Billed.CacheCreation)
		// Price it, which nothing did until 2026-09-15.
		//
		// This surface reported "no price" on 610,551,532 tokens and the
		// footer advised installing a rules document. A dated OpenAI document
		// was installed and the column did not move, because the advice could
		// not work: CodexSession carried no model, so there was nothing to
		// look up and PriceForAt was never called at all. Telling an operator
		// to do a thing that cannot help is worse than saying nothing, because
		// they do it, see no change, and conclude the prices are broken.
		//
		// A session with no model stays unpriced rather than being priced
		// against a default. A guessed model is a wrong figure with no way for
		// a reader to see it is wrong.
		//
		// NOT a `continue`. The first version of this block skipped the rest
		// of the loop body for a session with no model, and the rest of the
		// loop body is where the quota reading, the break count and the
		// rebase count are taken. A session that did not name a model still
		// reported a live rate-limit window, and burn stopped showing it:
		// TestBG3 caught it, after this had been committed.
		if p, ok := cachemodel.PriceFor(r.Model); ok && r.Model != "" {
			s.costUSD += cachemodel.CostUSD(r.Billed, p)
			s.pricedReqs += r.Turns
		} else {
			s.unpricedReqs += r.Turns
		}
		breaks += len(r.Breaks)
		if r.Quota != nil {
			q = r.Quota
		}
		if r.Rebased {
			rebased++
		}
	}
	s.tokens = billed
	// A read serves a prefix an earlier request wrote. Reads above zero beside
	// writes of exactly zero cannot have happened, so the zero is a field the
	// client does not send, rendered as a number.
	//
	// Said on the report rather than left to an evidence file, because the
	// cost column above is computed from this same usage: short the write half
	// and the figure is short by the expensive half. Measured on this machine
	// 2026-09-15, Codex reported 571,720,960 cached reads and 0 writes across
	// 158 rollouts, and exactly one of those files contains the field at all.
	if v := cachemodel.ClassifyCounters(cacheRead, cacheWrite); v.Impossible() {
		s.problems = append(s.problems, fmt.Sprintf(
			"%s cached read(s) reported and no cache writes at all: %s. "+
				"Something wrote the prefix being read, so any cost above is short by the write half",
			comma(int(cacheRead)), v))
	}
	if q != nil {
		if q.HasWindow {
			s.quota = fmt.Sprintf("%.0f%% of %s", q.PrimaryUsedPercent, minutes(q.PrimaryWindowMinutes))
		} else {
			s.quota = fmt.Sprintf("no window reported (limit %s)", plainOr(q.LimitID, "unknown"))
		}
	}
	if rebased > 0 {
		s.problems = append(s.problems, fmt.Sprintf(
			"%d session(s) compacted; Codex rebases its own counter there, so its total is not the bill", rebased))
	}
	if breaks > 0 {
		s.problems = append(s.problems, fmt.Sprintf("%d cache break(s)", breaks))
	}
	return s
}

func burnOllama(home, dir string) surfaceBurn {
	s := surfaceBurn{
		name: "ollama", unit: "work done, no bill",
		quota: "none exists",
		// Nobody invoices for a local model. That is a different cell from a
		// surface whose price is merely unknown, and the difference is the
		// whole reason costCell has four states.
		localOnly: true,
	}
	pat := filepath.Join(home, ".ollama", "logs", "server*.log")
	if dir != "" {
		pat = filepath.Join(dir, "ollama", "server*.log")
	}
	logs, _ := filepath.Glob(pat)
	var measured, unmeasured int
	for _, p := range logs {
		rs, err := transcript.ParseOllamaLogFile(p)
		if err != nil {
			continue
		}
		for _, r := range rs {
			s.requests++
			s.tokens += r.Total
			// Ollama's prompt_eval_count excludes the reused prefix, so the
			// n_past line is the only place it appears, and a block without
			// one has an unknown prefix rather than a zero.
			//
			// The two are counted and neither is divided by the other. The
			// share this used to compute is disqualified below, and the
			// division was the thing that leaked it.
			if _, ok := r.ContextTokens(); ok {
				measured++
			} else {
				unmeasured++
			}
		}
	}
	// Say what the share is a share of, and on this surface that turns out to
	// disqualify the share entirely.
	//
	// n_past appears in an Ollama log ONLY when the whole prompt was already
	// cached: on this machine's corpus all 586 requests carrying one are
	// back-off cases, where llama.cpp finds every token resident and then
	// re-evaluates one because it must evaluate at least one per active slot.
	// So a cached share computed over those requests is not an estimate of
	// cache performance. It is a measurement of a population defined by having
	// been fully cached, pinned near (n-1)/n by the back-off rule.
	//
	// The honest report is two counts and no average. See
	// docs/evidence/ollama-cache-ceiling-2026-09-08.md.
	//
	// The suppression used to be conditional on unmeasured > 0 — on some OTHER
	// request in the same log lacking an n_past line. That is not the reason
	// written above it. On the corpus this was built against, 2,682 of 3,294
	// requests lacked one, so the condition happened to hold and the share
	// stayed hidden; a log where every block carries n_past satisfied neither
	// the condition nor the reason, and printed a 99.98% cached share. Not an
	// exotic log — that is what a few turns on a single slot look like.
	//
	// So the share is never reported on this surface, and s.hasCached is never
	// set. What is reported is the two counts, which is what the log supports.
	if s.requests > 0 {
		s.problems = append(s.problems, fmt.Sprintf(
			"%d of %d requests were served entirely from cache apart from the one token the server re-evaluates by rule; the other %d log no reuse figure. No cache hit rate is reported: a share over the first group measures a population selected for having been cached",
			measured, s.requests, unmeasured))
	}
	return s
}

// burnGrok reports the Grok CLI's local session store.
//
// It reuses readGrok rather than re-walking the directory, for the reason
// knownStores gives about Codex: a second reader of the same disk is a second
// answer about the same disk, and this project has already shipped a report
// disagreeing with the command printed on the next line of it.
//
// What this surface can and cannot say:
//
//   - Prompt tokens are Grok's inputTokens, which are INCLUSIVE of the cached
//     read, so the share below divides by the prompt. That is the same family
//     as Codex and not the same as Claude Code, which partitions the cache out.
//   - requests is modelCalls, which is what the column means. A turn can make
//     several model calls, so the turn count is a different quantity and is
//     not substituted for it.
//   - No dollars. The tick scale in Grok's own records is unreconciled against
//     any statement of account, and no xAI rules document is installed, so
//     there is no rate table to price the tokens with either. The surface is
//     therefore UNPRICED, which is a different cell from the local-only one
//     Ollama occupies: xAI does bill for this.
func burnGrok(home, dir string) surfaceBurn {
	s := surfaceBurn{
		name: "grok", unit: "prompt, cached inside",
		// wire-families-2026-09-06.md: the x-ratelimit-remaining-* headers did
		// not move across 8 model calls, and no live quota state was found on
		// any endpoint, /settings included.
		quota: "none exists",
	}
	root := filepath.Join(home, ".grok", "sessions")
	if dir != "" {
		root = filepath.Join(dir, "grok")
	}
	r, err := readGrok(root)
	if err != nil {
		// An unreadable store is not an empty one. Saying so here keeps the
		// row from reading as a machine that has never run Grok.
		s.problems = append(s.problems, fmt.Sprintf("the Grok session store under %s could not be read: %v", scrubPath(root), err))
		return s
	}
	s.sessions, s.hasSessions = r.Sessions, r.Sessions > 0
	s.requests = r.Reconstructed.ModelCalls + r.NoStreamVendor.ModelCalls
	// When the stream is absent, use the vendor's own prompt assertion rather
	// than the zero-valued reconstruction. Keep it separate from reconstructed
	// sessions so the report never claims that a comparison occurred.
	s.tokens = r.Reconstructed.Prompt + r.NoStreamVendor.Prompt
	if s.tokens > 0 {
		s.cached = float64(r.Reconstructed.CachedRead+r.NoStreamVendor.CachedRead) / float64(s.tokens)
		s.hasCached = true
	}
	// Every request is unpriced, and the report's own notice depends on this
	// being counted rather than left at zero.
	s.unpricedReqs = s.requests

	if r.Sessions == 0 {
		return s
	}
	// The reconciliation standing travels with the figure. A prompt total that
	// the vendor's own ledger disagrees with is not the same number as one it
	// confirms, and the two are never added.
	s.problems = append(s.problems, fmt.Sprintf(
		"%d session(s) agree with Grok's own usage.json, %d disagree by %d prompt tokens, %d have no updates.jsonl stream (vendor ledger retained, not compared), and %d carry no ledger at all (%d tokens reconstructed but unconfirmed, which is UNAVAILABLE and not zero)",
		r.Matched, r.Diverged, r.DivergedTokens, r.NoStream, r.NoLedger, r.NoLedgerTokens))
	// ADR-0018 at the reporting boundary. surface.XAIContract is deliberately
	// ContractUnknown: xAI's cache-write pricing was not found, so a
	// cacheCreationTokens of zero is observationally identical to a client
	// dropping a counter the provider bills for. That is the Codex defect, and
	// the column must not let the zeros read as an answer.
	s.problems = append(s.problems, fmt.Sprintf(
		"%d of %d session(s) stated a cache-creation figure, and every one observed so far states zero. xAI's cache-write pricing was NOT FOUND, so whether a write is billed here is UNKNOWN, not zero",
		r.WritesReported, r.Sessions))
	if r.Unreadable > 0 {
		s.problems = append(s.problems, fmt.Sprintf("%d line(s) or entries did not parse and are counted nowhere", r.Unreadable))
	}
	if r.Inconsistent > 0 {
		s.problems = append(s.problems, fmt.Sprintf("%d turn(s) whose parts did not add back to their own prompt were excluded", r.Inconsistent))
	}
	return s
}

func burnClaudeCode(home, dir string) surfaceBurn {
	s := surfaceBurn{
		name: "claude-code", unit: "prompt, cache separate",
		quota: "not reported",
	}
	if dir != "" {
		return s // the fixture carries no Claude Code corpus
	}
	roots := defaultTranscriptRoots(home)
	var input, cacheRead, cacheWrite int
	for _, root := range roots {
		_ = filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() || !strings.HasSuffix(p, ".jsonl") {
				return nil //nolint:nilerr // an unreadable subtree is not fatal
			}
			sess, err := transcript.ParseClaudeCodeFile(p)
			if err != nil || sess == nil {
				return nil //nolint:nilerr // a file that will not parse is counted nowhere
			}
			s.sessions++
			s.hasSessions = true
			s.requests += sess.RequestCount()
			for _, lane := range sess.Lanes {
				for _, r := range lane.Requests {
					// Priced per request, at the row in force for its model
					// at the time it ran. A request whose model nothing
					// prices is counted as unpriced rather than as free:
					// excluded and disclosed is the rule this report already
					// keeps for tokens.
					if p, ok := cachemodel.PriceForAt(r.Model, r.Timestamp); ok {
						s.costUSD += cachemodel.CostUSD(r.Usage, p)
						s.pricedReqs++
					} else {
						s.unpricedReqs++
					}
					input += r.Usage.Input
					cacheRead += r.Usage.CacheRead
					cacheWrite += r.Usage.CacheCreation
					if r.Timestamp.After(s.last) {
						s.last = r.Timestamp
					}
					if s.first.IsZero() || r.Timestamp.Before(s.first) {
						s.first = r.Timestamp
					}
				}
			}
			return nil
		})
	}
	s.tokens = input + cacheRead + cacheWrite
	if total := input + cacheRead + cacheWrite; total > 0 {
		s.cached, s.hasCached = float64(cacheRead)/float64(total), true
	}
	return s
}

// sharePct formats a cached share without rounding it into a claim.
//
// %.0f printed the operator's real Ollama corpus as "100% of the prompt served
// from cache" when the measured share was 99.7318%. Those are different
// statements: 100% says nothing was ever recomputed, and 586 tokens were.
// A whole number is fine everywhere else, so the rule is narrow: a share only
// prints as 100% when it IS 100%, and only as 0% when it is 0%. Everything
// that merely rounds to an extreme gains a decimal place instead.
func sharePct(f float64) string {
	pct := 100 * f
	switch {
	case pct >= 100:
		return "100%"
	case pct > 99.5:
		return fmt.Sprintf("%.1f%%", pct)
	case pct <= 0:
		return "0%"
	case pct < 0.5:
		return fmt.Sprintf("%.1f%%", pct)
	default:
		return fmt.Sprintf("%.0f%%", pct)
	}
}
