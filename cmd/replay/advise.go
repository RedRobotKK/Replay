package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/RedRobotKK/Replay/internal/advisor"
	"github.com/RedRobotKK/Replay/internal/analysis"
	"github.com/RedRobotKK/Replay/internal/transcript"
)

// adviceFileName is where advise records its suggestions under ~/.replay;
// adviceFileMode keeps it owner-only like the ledger.
const (
	adviceFileName = "advice.json"
	adviceFileMode = 0o600
)

// adviceFile is the on-disk record: every suggestion with its status.
type adviceFile struct {
	Schema    int       `json:"schema"`
	Generated time.Time `json:"generated"`
	// Sessions is how many sessions CALIBRATED, which is fewer than the
	// transcripts read — 1,246 of 1,738 on the machine this was written on.
	Sessions int `json:"sessions"`
	// Transcripts is how many files were read.
	//
	// Recorded so a reader of this file can tell whether it describes the
	// corpus in front of them. The TUI first compared Sessions against the
	// file count on disk and rejected every cache it had just written,
	// because those are different quantities — the same category error this
	// repository keeps finding, committed into the check written to prevent
	// a different one.
	//
	// Absent in files written before 2026-09-09, which read as 0 and fail the
	// coverage test, so an old cache is recomputed rather than trusted.
	Transcripts int                  `json:"transcripts,omitempty"`
	Suggestions []advisor.Suggestion `json:"suggestions"`
	// Decisions is what the reader said, keyed by suggestion id, and it is
	// the only part of this file a person authored.
	//
	// Kept here rather than on the suggestion because this array is rebuilt
	// from the corpus on every run: four of 21 tracked suggestions vanished
	// between two runs over the same corpus on 2026-09-23, and a decision
	// stored on a record that a run may not regenerate is a decision that
	// disappears with it. Statuses go the other way and are pure output. See
	// ADR-0027 for why the two cannot share a field.
	Decisions map[string]advisor.Decision `json:"decisions,omitempty"`
}

// runAdvise turns the largest token sources across all sessions into
// suggestions and prints them best first with their tracking status.
func runAdvise(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("advise", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "advice file to write (default ~/.replay/advice.json; \"-\" for none)")
	apply := fs.Bool("apply", false, "propose the one setting this can change for you, and show the diff")
	yes := fs.Bool("yes", false, "with --apply, write the change instead of only describing it")
	asJSON := fs.Bool("json", false, "with --apply, emit the plan as JSON for an agent to act on")
	// Print-only on purpose, and so not accepted alongside --apply: a spend
	// cap the tool wrote for you is a refusal you did not choose.
	guards := fs.Bool("guards", false, "suggest spend caps from your own session spread (print-only, never written)")
	if err := parseArgs(fs, args, stdout); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("one or more transcript or ledger directories are required: %w", errUsage)
	}
	if *guards && *apply {
		return fmt.Errorf("--guards is print-only and cannot be combined with --apply: %w", errUsage)
	}
	files, err := transcriptFiles(fs.Args())
	if err != nil {
		return err
	}
	var obs []advisor.Observation
	var reports []*analysis.LaneReport
	var sessionUSD, sessionTokens []float64
	unreadable := 0
	// The visitor never fails, so the walk cannot either.
	_ = forEachSession(files, func(_ string, session *transcript.Session, rep *analysis.LaneReport, err error) error {
		if err != nil {
			unreadable++ // counted and disclosed below: an unreadable transcript is not an empty one
			return nil
		}
		if ob, ok := advisor.Observe(session); ok {
			obs = append(obs, ob)
		}
		if rep != nil {
			reports = append(reports, rep)
			// policies[0] is the session as it actually ran, which is the
			// same as-run row the proxy scores live, so the cap suggested
			// here is measured against what the user really spent.
			if pols := rep.Policies(); len(pols) > 0 {
				sessionUSD = append(sessionUSD, pols[0].CostUSD)
				sessionTokens = append(sessionTokens, float64(pols[0].PromptTokens))
			}
		}
		return nil
	})

	if *guards {
		p := analysis.NewPrinter(stdout)
		for _, l := range guardAdviceLines(sessionUSD, sessionTokens) {
			p.Printf("%s\n", l)
		}
		return p.Err()
	}
	// The reader's own decisions, carried across runs. Without them nothing can
	// be verified, which is the point: a status inferred from the corpus moving
	// is not a status.
	suggestions, decisions := suggestForReader(obs)

	// How many findings this run put in front of somebody.
	//
	// Nothing recorded this before, so nobody could say whether a finding had
	// ever been read, and the roadmap proposed building more of them. Local
	// only, never transmitted, disclosed by `replay privacy` and removable by
	// `replay purge`. A failure here is ignored: a counter that can break the
	// command the reader actually asked for is worse than no counter.
	_ = recordSurfaceRun("advise", len(suggestions))

	// With --json, stdout belongs to the machine. The human report still gets
	// written — it is useful beside the JSON — but on stderr, so that
	// `advise --apply --json --out - | jq` works. Emitting 43KB of prose ahead
	// of the document on the same stream made --json unusable for the one
	// audience it exists for.
	prose := stdout
	if *asJSON {
		prose = stderr
	}
	p := analysis.NewPrinter(prose)
	p.Printf("Sessions: %d found, %d calibrated, %d set aside (attribution exceeded the provider's prompt total). Ranked by cache-write and cache-read dollars, not token share. Predictions assume the target is halved.\n\n", len(files), len(obs), advisor.SetAside(obs))
	if unreadable > 0 {
		p.Printf("%d transcript(s) could not be read at all: no provider request was found. They are not measured.\n", unreadable)
	}
	// "No token source above" is a finding about calibrated sessions; with none it would be a verdict on nothing.
	if len(suggestions) == 0 && len(obs)-advisor.SetAside(obs) == 0 {
		p.Printf("NOT MEASURED: no session could be calibrated, so no token source was assessed.\n")
	} else if len(suggestions) == 0 {
		p.Printf("No token source above %.0f%% of prompt tokens in any session.\n", advisor.MinShare*100)
	}
	for i, s := range suggestions {
		tier := ""
		if s.Estimated {
			tier = " *"
		}
		p.Printf("%d. [%s] %s\n", i+1, s.Status, s.Title)
		p.Printf("   %s\n", s.Action)
		p.Printf("   evidence: %d session(s), %s tokens in prompts%s ($%.2f cache traffic); predicted $%.2f (%.0f%% of that target, %s tokens)", s.Sessions, formatCount(s.PromptTokens), tier, s.WriteReadUSD, s.PredictedUSD, s.PredictedShare*100, formatCount(s.PredictedTokens))
		if s.Status == advisor.Verified || s.Status == advisor.NotVerified {
			p.Printf("; realized %.0f%%", s.RealizedShare*100)
		}
		p.Printf("\n\n")
	}
	if len(suggestions) > 0 {
		p.Printf("* = estimated via the byte-to-token fit. Statuses: pending, applied, verified, not verified, advice only.\n")
		// How much of this report the verifier cannot reach.
		//
		// advisor.track returns AdviceOnly for hot-file and cache-breaks
		// before any other logic runs: their target comes and goes with the
		// work rather than with a change somebody made, so there is nothing to
		// detect. That is an honest label and it was the whole story a reader
		// got.
		//
		// On this machine those two kinds were 118 of 141 suggestions. So a
		// reader looking at a list and a verifier had no way to learn that
		// five sixths of the list would never be marked verified however long
		// they waited — the footer named the statuses and stopped, and a list
		// of names is not a coverage figure.
		if n := countAdviceOnly(suggestions); n > 0 {
			p.Printf("%d of %d are advice only: their effect is not something Replay can "+
				"observe, so they will never be marked verified. The verifier covers the "+
				"other %d.\n", n, len(suggestions), len(suggestions)-n)
		}
	}
	if err := p.Err(); err != nil {
		return err
	}
	// "-" means do not write a file. It does not mean skip the work: this
	// return used to sit above the --apply dispatch below, so
	// `advise --apply --json --out -` printed prose, emitted no JSON and
	// exited 0. That is the obvious agent-safe invocation — do not touch my
	// disk, give me JSON — and it was the one combination that silently did
	// nothing.
	if *out == "-" {
		if *apply {
			return applySettings(reports, stdout, *yes, *asJSON)
		}
		return nil
	}
	path := *out
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("find home directory for the advice file: %w", err)
		}
		path = filepath.Join(home, ".replay", adviceFileName)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create advice directory: %w", err)
	}
	// Refuse to replace a file this build could not have written.
	//
	// ADR-0027 closes the read side: a file at another schema contributes no
	// decisions. This is the same rule facing the other way. Measured on
	// 2026-09-24, an older binary overwrote a schema-2 file and its
	// `decisions` object was simply absent from the result, because that
	// build's adviceFile struct has no such field. The reader's mark went
	// from applied back to pending with nothing printed.
	if err := refuseNewerAdviceFile(path); err != nil {
		return err
	}
	// decisions is carried forward, not recomputed. Every run rewrites this
	// file wholesale, so dropping it here would delete the reader's record on
	// the next advise and make the mark they were told was saved last exactly
	// until they used the tool again.
	data, err := json.MarshalIndent(adviceFile{Schema: advisor.AdviceFileSchema, Generated: time.Now().UTC(), Sessions: len(obs) - advisor.SetAside(obs), Transcripts: len(files), Suggestions: suggestions, Decisions: decisions}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode advice file: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), adviceFileMode); err != nil {
		return fmt.Errorf("write advice file: %w", err)
	}
	if _, err := fmt.Fprintf(prose, "Advice file: %s\n", path); err != nil {
		return err
	}
	if *apply {
		return applySettings(reports, stdout, *yes, *asJSON)
	}
	if !*asJSON {
		_, _ = io.WriteString(stdout, supportLine(describeResult("advise"), stdout))
	}
	return nil
}

// applySettings prints what can be changed automatically and what cannot.
//
// The split is the honest part. One setting can be applied from evidence. The
// rest are changes to how somebody works, and the tool's job there is to name
// the largest one and get out of the way.
func applySettings(reports []*analysis.LaneReport, stdout io.Writer, commit, asJSON bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find home directory: %w", err)
	}
	settings, plan := settingsPlan(reports, home)

	// An agent asked to "optimise my settings" needs the decision, not prose it
	// has to parse back. Applicable and manual are separate lists on purpose: a
	// caller that applies the manual ones is doing something this tool refused
	// to do.
	if asJSON {
		out, err := applyDocument(plan, settings, commit)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "%s\n", b)
		return err
	}

	p := analysis.NewPrinter(stdout)
	p.Printf("\nWhat can be applied from evidence\n\n")
	if err := p.Err(); err != nil {
		return err
	}
	if err := plan.write(settings, stdout, commit); err != nil {
		// A refusal is the feature working, not the command failing.
		if _, e := fmt.Fprintf(stdout, "%v\n", err); e != nil {
			return e
		}
	}

	p.Printf("\nWhat only you can change\n\n")
	p.Printf("These are the 2026 habits that move prompt tokens most, in the order this corpus\n")
	p.Printf("supports. Replay will not edit them for you: they change what your agent reads,\n")
	p.Printf("and a tool that rewrites your instructions because it judged them long would be\n")
	p.Printf("worse than one that tells you.\n\n")
	for i, m := range manualSteps {
		p.Printf("  %d. %s\n     %s\n", i+1, m["title"], m["why"])
	}
	p.Printf("\nThe ranked list above this section is the same advice, measured against your own\nsessions rather than asserted.\n")
	return p.Err()
}

// settingsPlan names the settings file under this home, reads the value it
// holds today, and builds the plan with its record pointed at this home's
// intervention log. One function, so the production path and the test of
// it cannot drift apart.
func settingsPlan(reports []*analysis.LaneReport, home string) (string, applyPlan) {
	settings := filepath.Join(claudeConfigDir(home), "settings.json")
	have := ""
	if b, err := os.ReadFile(settings); err == nil {
		var m map[string]any
		if json.Unmarshal(b, &m) == nil {
			if v, ok := m["promptCacheTtl"].(string); ok {
				have = v
			}
		}
	}
	plan := ttlPlan(reports, have)
	plan.Log = interventionLogPath(home)
	return settings, plan
}

// formatCount renders a token count the way the reports do.
func formatCount(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.2fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.0fk", float64(n)/1_000)
	}
	return fmt.Sprint(n)
}

// manualSteps are the habits that move prompt tokens most, which Replay reports
// and refuses to perform. They change what the agent reads, and a tool that
// rewrote somebody's instruction files because it judged them long would be
// worse than one that told them.
var manualSteps = []map[string]string{
	{"id": "truncate-tool-output", "title": "Truncate tool output before it enters the conversation.",
		"why": "head, tail, grep with limits, or a wrapper that summarises. Tool results are the largest single source of prompt tokens in most sessions."},
	{"id": "split-instructions", "title": "Split the always-on instruction file.",
		"why": "Keep what every turn needs; move the rest into skills the agent loads when they are relevant."},
	{"id": "prune-connectors", "title": "Turn off connectors this task does not use.",
		"why": "Every connected MCP server puts its tool definitions in the prompt whether or not you call them."},
	{"id": "paths-not-contents", "title": "Pass paths, not contents.",
		"why": "Run scripts from files instead of inline heredocs."},
	{"id": "delegate-long-work", "title": "Give long work to subagents.",
		"why": "Their transcripts do not become your prefix."},
}

// countAdviceOnly is how many suggestions the verifier structurally cannot
// reach. Counted from the rendered status rather than from the kind list, so
// it cannot drift out of step with what the reader was shown.
func countAdviceOnly(ss []advisor.Suggestion) int {
	n := 0
	for _, s := range ss {
		if s.Status == advisor.AdviceOnly {
			n++
		}
	}
	return n
}

// refuseNewerAdviceFile reports an error when the advice file already on disk
// was written at a schema this build does not know.
//
// Only strictly newer. Equal is every ordinary run, and older is the upgrade
// path, where discarding the old statuses is the documented intent rather than
// a loss.
//
// A missing or unparseable file is not this guard's business and returns nil. A
// first run has no file, and a truncated one carries no schema to compare;
// refusing either would break the common case to defend the rare one.
//
// This cannot undo a downgrade that has already happened. The check lives in
// the writer, so it runs only in builds that carry it, and every binary already
// installed predates it. It bounds the next schema bump, not the last one.
func refuseNewerAdviceFile(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var probe struct {
		Schema int `json:"schema"`
	}
	if json.Unmarshal(b, &probe) != nil {
		return nil
	}
	if probe.Schema <= advisor.AdviceFileSchema {
		return nil
	}
	return fmt.Errorf("%s is schema %d and this build writes %d: refusing to replace it, "+
		"because a newer file holds decisions this build cannot carry forward and "+
		"rewriting it would delete them. Upgrade replay, or send this run somewhere "+
		"else with --out",
		path, probe.Schema, advisor.AdviceFileSchema)
}
