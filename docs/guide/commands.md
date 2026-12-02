# Commands

Every command, listed on more headings than there are commands because several have a form worth
showing separately. Most people use three of them.

No total is written here, and that is a repair rather than an omission. This page said **twenty**
until 2026-09-10, by which point `purge`, `privacy` and `upgrade` had shipped; it then said
**twenty-nine** while [`docs/CLI.md`](../CLI.md) — the file this page cited as its own proof — said
thirty. A page that claims to be checked against a source it contradicts is worse than one that
claims nothing. `docs/CLI.md` is generated from the binary and the build fails when it drifts, so it
is the one place a total can be read.

`replay --help` prints them in four groups — **start here**, **look closer**, **corpus and
calibration**, **setup and maintenance** — ordered by what they are worth rather than alphabetically.
The order is the point: a flat list put `probe` and `redact` in front of a reader who had not yet
found `diff`, and the list is what a person reads before they know which command answers their
question. This page keeps its own two headings, because a reference is read by someone who already
knows which command they want and a menu is read by someone who does not.

`replay <command> --help` prints that command's flags to stdout and exits 0, and is always the
authority on what your installed version actually has — this page can drift, the binary cannot. It
worked on none of them until 2026-09-05: every subcommand exited 1 with its usage on stderr, and
`redact --help` tried to open a file called `--help`.

## The three you will use

### `replay`

With no arguments at all, Replay reports cost per task across the transcripts it finds on this
machine — the same report as `replay cost`, over the directory `replay doctor` already discovers —
and then names the other commands underneath it. It falls back to the usage list only when there are
no transcripts to read, because a report over nothing is not a finding.

### `replay <path>`

Give it a transcript directory or a ledger directory and it reproduces the provider's
caching turn by turn, reports how well that reproduction matched the provider's own numbers, then
scores alternative context layouts against what actually ran.

```sh
replay ~/.claude/projects/your-project/     # estimated, from transcripts
replay ~/.replay/ledger/                    # measured, from the wire
```

Add `--dollars` for a list-price column. The output names the date of the price table it used.

### `replay doctor`

Tells you what Replay can see on this machine: transcript directories, whether a proxy variable is
set, whether a proxy is running, whether a ledger exists. It ends by naming the next command worth
running. Start here when something is not behaving.

**It opens by naming the build that is answering.** `build  v0.5.4 (e93a0ba), built 2026-09-08`, and
under it one line when that build is more than thirty days old: `This build is 96 days old. replay
upgrade checks for a newer release.` The age is arithmetic on the timestamp linked into the binary,
so it reaches nothing and needs no account — this command is not asking github what the newest
release is, it is telling you how old yours is, which are different claims and only one of them can
be made offline. Before this, the only way to learn a newer release had shipped was to type `replay
upgrade --check`, which is a command you run when you already suspect the answer.

Three states, never two. A source build says `from source` and is never called stale, because
`replay upgrade` refuses to overwrite one and advice the binary declines to take is not advice. A
timestamp this build cannot read says `build date unreadable`, and one dated after the machine's
clock says `ahead of this clock` — neither passes as current, because the silent reading is the one
that hides the problem.

It reports two transcript figures, because there are two: the number of **sessions**, and the number
of **transcript files** every other command will read. A session writes one transcript per agent
lane, so a session that spawned sub-agents contributes several — on the machine this was found on,
91 sessions and 1494 files. The second figure is printed only when it differs from the first.

### `replay cost`

The unit-economics view: what one task cost, and the share of it nobody chose.

**Your own currency, beside the dollars.** If your locale names a territory whose currency the
built-in rate table carries, the summary shows the local equivalent next to each figure and states
the rate once underneath. The locale comes from `LC_ALL`, then `LC_MONETARY`, then `LANG`, in that
order, because a developer commonly runs an English interface with a local monetary locale and
reading `LANG` alone would tell that person their money is dollars. A dollar locale sees exactly
what it saw before: no second column, no rate, no note.

The dollars are never replaced, and that is the whole design. The provider bills in US dollars;
your card issuer converts at its own rate on its own settlement date and usually adds a foreign
transaction fee of 1.5 to 3 percent. A figure converted at a reference rate is an indication of
size, not your bill, and the note under the block says so rather than leaving you to know it.

Rates are a dated snapshot of the European Central Bank's daily reference rates, compiled in and
regenerated by `scripts/fetch-rates.sh`, so the provenance of every number is its diff. Nothing
reaches the network at run time. A rate older than 30 days says its age; older than a year and the
conversion stops entirely, because exchange rates move faster than anything this tool measures and
a wrong number in your own currency is more convincing than a wrong number in a foreign one.

Set `REPLAY_FX_<CODE>` to use a rate you trust instead, for example `REPLAY_FX_JPY=152.4`. It wins
over the table and is attributed to you rather than to the ECB. Set to something unusable, it stops
the conversion and says so: a setting that looks applied and is not is worse than no setting.

Thousands separators are Western grouping for every currency. `de_DE` writes 1.234,56 and `hi_IN`
groups as 12,34,567; getting those right needs a locale database this binary will not carry.

```sh
replay cost                                          # the discovered transcript root, no argument needed
replay cost ~/.claude/projects/                      # the summary, over a directory you name
replay cost --per-task ~/.claude/projects/           # every session, most expensive first
replay cost --per-task --per-lane ~/.claude/projects/ # every agent lane, for fan-out analysis
replay cost --json ~/.claude/projects/               # for a dashboard, or an agent
```

**One row is one session, and `--per-lane` is how you get the lanes.** Claude Code writes one
transcript per agent *lane*: a session that spawned sub-agents writes
`<session>/subagents/agent-*.jsonl`, and every one of those files carries the parent's `sessionId`.
Until 2026-09-07 this command priced one file at a time and called each file a task, so on the
machine it was found on `--per-task --json` emitted 1614 rows over 114 distinct sessions, with one
session id on 1014 of them. A reader told "the top 22 of 1613 tasks are half your spend" was being
shown agent lanes and believed they were being shown work they did. This repository had already
retracted the same conflation once, in a published figure of "1363 sessions" that was a file count.

Rows are now sessions. A session row sums its lanes, and which fields may be summed was decided one
at a time: `requests`, `breaks`, `rebilledTokens`, `costUsd` and `rebilledUsd` are counts and
amounts within a lane, so they add; `at` is a point in time, so the session takes its *earliest*
lane; `model` is a category, so the row names the model that ran the largest share of the money.
Nothing that is a rate or a percentile is ever added — `rebilledShare`, the median and the p90 are
derived from the finished rows. The grand total is identical either way; only the row a figure
appears on changes.

`--per-lane` reports the lanes instead, because fan-out analysis needs them. It changes the **unit of
the whole report**, not just the rows: the summary, the median, the p90 and the `--compare` split all
follow it, so the report never counts one thing while naming another. In JSON the lane rows arrive
under a `lanes` key rather than `tasks`, and each carries `lane` (the agent id, or `main`) plus
`ofSession` — never a bare `session`, because several lanes share one session id and a field named
`session` on a row that is not one is the defect itself.

The headline names both counts — `across 114 sessions (1614 agent lanes)` — because the gap between
them is the fact that made the retracted figure wrong. `summary.tasks` counts the rows, whatever the
rows are, and `summary.unit` says which they are: `session` or `lane`. `summary.lanes` is always the
transcript count behind them. The JSON `schema` is `replay.cost.v2`; v1 emitted one row per lane
under `tasks`, and serving session rows under the same version string would have been the silent kind
of break, where nothing errors and every figure moves.

**The directory is optional.** With no argument, `cost` reads the root `doctor` discovers —
`$CLAUDE_CONFIG_DIR/projects`, or `~/.claude/projects` — after confirming it holds at least one
transcript, and prints which root that was on stderr. A command that demands a path the reader has not
found yet is a command they do not run, and `doctor` had printed exactly that path one command
earlier. An explicit argument still wins; a machine with nothing to find gets the usage error rather
than an invented default. `replay corpus` takes the same default for the same reason.

There is deliberately no mean. One very long session drags an average somewhere no real task lives,
so it reports the median and the p90, which is the spread you need before you can price a feature.
The re-billed figure prices tokens the provider re-billed after a cache break: money already spent
twice, not a projection of what a different layout might save. Sessions whose model is not in the
price table are excluded and counted, never treated as free.

**Re-billed is stated in tokens as well as dollars, and the report says who the dollars are for.**
Most people running this hold a flat seat — Claude Pro or Max, Copilot, Cursor — where a broken cache
costs no money at all, so a dollar-only finding is addressed to a minority and reads to everyone else
as a number that does not apply. The token figure applies to all of them: a re-billed token is context
the work did not get, on a window you are rate-limited against whether or not you are invoiced. The
report says both, and says which is which, rather than letting a subscriber assume the headline is
about them.

**It discloses the overlap rather than implying the total is exact.** A sub-agent lane re-renders its
parent's requests, so the same request is present in more than one transcript file and is priced once
per file. `cost` counts distinct request ids alongside the total and prints how many were duplicated,
with the direction of the error named — measured with the real parser over 1,484 files, 430 of 30,716
requests, 1.4%. Deduplicating quietly would have been the wrong fix: the overlap is a property of how
the client writes transcripts, and a reader who does not know it exists cannot judge any per-file
figure.

**It indexes rather than reparsing.** Over 1,483 transcripts the report cost 6.3s wall and 19.6s CPU,
nearly all of it spent reparsing files that had not changed. Priced units are cached in
`~/.replay/cost-index.json`, keyed by the price table and rules versions so that a rules change throws
the whole file away instead of serving figures computed under the old ones. An entry is reused only
when the file's size **and** modification time both match, because a restore from backup, a checkout
or clock skew each produce changed content under an unchanged timestamp. A corrupt or unreadable index
is a cache miss and never an error: an optimisation that can fail the command it accelerates costs
more than the work it saves.

`--share` prints a block designed to be posted:

```sh
replay cost ~/.claude/projects/ --share
```

It carries the re-billed rate, the median and p90 task cost, the session count and the break
count — and deliberately not the total. A total tells a reader your monthly burn and lets them infer team
size; it is also the least comparable number in the set, because $3,000 means nothing without
knowing how many engineers spent it. A rate reads the same from a solo developer and a team of
fifty. No paths, no project names. The card goes to stdout and its note to stderr, so
`replay cost <dir> --share | pbcopy` copies exactly what is safe to paste.

It also names the **route** the traffic took — `first-party API`, `Bedrock`, `Vertex`, `other`, or a
mix of them joined with ` + ` — derived from the model ids already on each request. The route is a category, not an identifier: a
real Vertex model id embeds the caller's GCP project and region and a real Bedrock ARN their account
number, and none of that reaches the card.

Bedrock and Vertex are labelled `metered`, because neither offers a flat seat, so that traffic is
billed per token by construction. A bare first-party id is **not** labelled, and the omission is the
point: the same id is emitted whether the caller holds an API key or a subscription, so claiming a
billing mode there would be inventing the one fact that decides whether a cache break cost the
reader anything. A mixed corpus reads `partly metered`. When no model id was observed the line is
omitted rather than printed empty, because a blank field reads as a measurement that returned
nothing rather than one that was never taken.

#### The picture form: `--png`

```sh
replay cost ~/.claude/projects/ --share --png card.png
replay cost ~/.claude/projects/ --share --png card.png --card b
```

`--png` writes the same figures as a 1200x630 image, the Open Graph size, because the places a
finding like this actually travels render an image and truncate a code block. It needs `--share`,
and it refuses on exactly the same condition: when nothing was measured well enough to stand behind,
no file is written at all. A zero-byte or half-finished PNG where you asked for a card reads as a
card that worked, and the next thing that happens to it is being posted.

It carries what the text card carries — the rate, the row count and its noun, the cache breaks, the
median and the p90 — plus one figure the text card does not: the tokens re-billed in the single
worst session, which design b uses as its headline. That is a peak, not a corpus sum, deliberately.
The corpus sum divided by the re-billed rate printed beside it would reconstruct an
order-of-magnitude spend total, which is the one number the share card refuses to carry; a peak
divides into nothing, because a reader cannot know how many sessions produced it.

No path and no project name can reach it, and that is structural rather than careful: the type the
renderer takes has no string field, so there is nowhere for one to arrive. The stronger property is
tested directly — the same transcripts under two different project names produce byte-identical
files.

`--card` chooses the design. **`c`** (the default) is the paper one: a statement in the first
person, with the figures under a rule. **`b`** is the dark one: the tool's own output as a receipt,
with the re-billed tokens as the headline. Both ship, neither is an experiment, and nothing about
your choice is reported anywhere.

`--tone` chooses the register. **`measured`** (the default) states what was found. **`rekt`** is
the register of cloud-bill horror screenshots: deadpan, very short lines, no adjectives, and the
figure printed exactly and comma-grouped — `32,635,820`, never `32.6M` and never "about 33
million", because the whole credibility of that genre is that the number is real. It is grievance
rather than self-deprecation: the loss was discovered, not chosen, and nobody posting under their
own name wants to be told they were an idiot. There is no call to action in it. The install line
stays on the card and reads as how the poster found out.

```sh
replay cost ~/.claude/projects/ --share --png card.png --card b --tone rekt
```

**A tone changes words and cannot change a figure.** Both registers are handed the same numbers by
the same function, so there is nowhere for one of them to compute something the other would have
shown differently, and a test renders both from one set of figures and asserts it.

**A card carries an absolute or the rate, never both.** That is the constraint the rekt register
runs into, because it leads with a large exact number and the measured card leads with a
percentage. A token total divided by the re-billed rate printed beside it reconstructs an
order-of-magnitude spend total; neither half discloses it alone. So design **b** carries the peak
session's re-billed tokens and no percentage, and design **c** carries the rate in the measured
register and drops it entirely in the rekt one, where the absolute has moved into the headline.

The absolute is always the **peak session**, never the corpus sum, in both registers. A sum divides
by the rate into a spend total; a peak divides into nothing, because a reader cannot know how many
sessions produced it. Design b also prints the row count and the median beside it, so a corpus sum
there would reconstruct the same total by a second route even with the rate removed. The card says
which session the figure came from, because a large unqualified number reads as a corpus total and
would be a fabrication with a real figure in it.

Both registers handle a measured zero. A card saying "tokens I paid for twice" in the largest type
on the page, over a corpus where nothing was re-billed, is the card lying about its own figure.

The install line on the card is `curl -fsSL https://replay.doctor/<design> | sh` — no query string,
no quotes, no shell metacharacter but the pipe. The earlier form carried `?src=card&v=b`, which zsh
globs on the bare `?` and aborts with "no matches found" before curl runs, so it had to be quoted;
quoting fixes the shell and breaks the human, because people retype this from a photograph of a
phone screen. Attribution moved into the path, which needs no protecting. It is set at 47px, a 36px
cap height, which is about 11px once a 1200px card is rendered at 375px in a feed: readable without
tapping, which the 21px it started at was not.

A plain `replay cost` run also names the tip jar under the figures when the re-billed amount is over
$5 — at the one moment the tool has just shown you money you already spent twice. It prints a line;
it never opens a browser.

**It asks at most once every thirty days.** Printing it on every run turns a thank-you into a nag, and
teaches the reader to skip the last paragraph of a report whose last paragraph sometimes carries the
overlap disclosure. The last ask is remembered in `~/.replay/tip.json`. A finding at least three times
the amount at the last ask re-opens it early, because a number that has tripled is new information
rather than a repeat; a forty-percent rise is not. Two wordings are split by a random per-machine seed
stored in the same file — random and local, since a hostname or a hardware id would be an identifier
and this is a coin flip, not a cohort.

#### No transcript at all: `--usage`

```sh
replay cost --usage usage-export.json
replay cost --usage usage-export.json --per-task --json
```

`--usage` prices a **usage export**: token counts per request, and no conversation content
anywhere in the file. Three situations produce one. A regulated or enterprise operator often
cannot let a tool read prompt content at all and can still export a usage ledger — for that
reader this is the difference between an approval and a rejection in security review, and no
assurance about what the parser does with the bytes substitutes for not having the bytes. A
finance owner wants a reconciliation figure and the conversation is not evidence for anything
they are being asked. And transcripts get rotated away, which leaves the usage records as the
only surviving evidence that the spend happened.

The file is one JSON document:

```json
{
  "schema": "replay.usage.v1",
  "complete": true,
  "records": [
    {"session": "s1", "at": "2026-09-01T10:00:00Z", "model": "claude-sonnet-4-5",
     "prompt": 9000, "fresh": 1000, "cached_read": 0, "cached_write": 8000, "output": 100}
  ]
}
```

| Field | Required | What happens without it |
|---|---|---|
| `schema` | yes | the file is refused: a foreign shape decodes into zeros and reports a corpus that cost nothing |
| `session` | yes, per record | refused, by record index. The session is the unit of the report and a record that cannot be placed cannot be counted |
| `model` | yes, per record | refused. It is the key into the price table, and it is how a model change is told apart from a cache break |
| `prompt`, `fresh`, `cached_read`, `cached_write` | yes | refused unless `fresh + cached_read + cached_write == prompt`. Anthropic counts exclusively and OpenAI inclusively, and an exporter that copied an inclusive total has double-counted the cache — worst on exactly the sessions that cache best |
| `at` | for the break figures | the cost is still measured; **breaks and re-billed print NOT MEASURED**, because a break is defined against the request before it and undated records have no "before" |
| `complete` | for the break figures | same. A request missing from the export is indistinguishable from a cache break, and nothing in the file settles it, so the exporter declares it |
| `output`, `cached_write_5m`, `cached_write_1h`, `lane`, `id` | no | priced or labelled where present |

**The cost is Measured and the cause is not, in the same row.** That is not a hedge, it is where
the evidence actually divides. Cost is the provider's own token counts against a dated price
table. So is the break deficit: the expected read is the previous request's prompt minus its
uncached tail, both provider-reported, and the shortfall against it is arithmetic on measured
values. What needs the conversation is *why* the prefix stopped matching — and usage and timing
settle only three of those on their own: the cache expired, the model changed, or nothing was read
at all. Any other break is counted with its deficit and its cause marked NOT MEASURED. The
transcript path's fourth answer, which locates the divergence with the byte-to-token fit, is not
borrowed here: there is no fit, because there are no bytes.

The first of those three needs the provider's TTL, and this repository holds published cache rules
only for Anthropic's models and OpenAI's GPT-6 Astra tier. For any other model (gpt-5 or o4-mini,
say) a request that read nothing is counted as a break with its cause NOT MEASURED, because an
expired entry and a changed prefix look the same from the usage fields. A model change is still
named, since that needs no rules. The header's `caching rules` names what was applied: the
Anthropic version, `OpenAI Astra rules read 2026-09-15`, or `no published cache rules for <models>`.
A session with no priced record is not a row, and neither its breaks nor their causes are counted.

Five figures a transcript run prints are structurally absent, and the report names all five rather
than omitting them: repeated tool results, tool errors, per-block blame, alternative layouts, and
agent-lane fan-out. In `--json` they are `null`, never `0`.

`--max-rebilled-usd` still gates, and **refuses to pass when the re-billed figure was not
measured**. An export that could not support a break figure is not an export with no waste in it,
and a build going green there would be a clean bill of health nobody earned.

`--share`, `--png`, `--compare`, `--contribute` and `--per-lane` are refused on this path rather
than served with a blank. Each would carry a figure this run did not measure somewhere it cannot
be retracted from: a card that gets posted, a change that is the whole claim, or somebody else's
calibration corpus.

### `replay cost --compare <date>`

The only measurement here that a provider invoice could contradict, which is what makes it the one
worth running.

```sh
replay cost --compare 2026-08-25 ~/.claude/projects/
replay cost --compare 2026-08-25 --predicted -0.2 ~/.claude/projects/
```

It splits sessions at the date and reports cost **per task** on each side — sessions, or agent lanes
under `--per-lane`, in the same unit as the rest of the report. Per task, because total
spend also falls when you simply do less work, and that is how a report like this most easily
misleads. Task volume is printed on both sides so you can judge the mix yourself, and a swing beyond
40 percent warns that the two periods are not comparable work. Fewer than ten tasks on a side prints
no figure at all.

`--predicted` grades a forecast against what happened. The band is wide, because this is an estimate
compared against real spend, and symmetric, because badly beating a prediction is also a failed
prediction: it means the model does not understand the effect it claims.

This is list price against transcripts, not your invoice. It says so in its own output.

### `replay ceiling`

What a cache-blind budget ceiling actually halts your agents at.

Some agent platforms enforce a spend ceiling against their own accounting, and that accounting is
often cache-blind: it collapses the provider's four usage fields into one token count and prices
every cache **read** as fresh input, though the provider charges a fraction of the input price for a
read. Measured against this project's own corpus the arithmetic runs 7.94x high, so a ceiling set
under it halts execution far below where the operator thinks it will.

`replay ceiling` walks your transcripts, prices them both ways over the same reported usage, and
reports the ratio. It derives nothing of its own — both figures come from the same functions
`replay cost` uses — so it cannot disagree with the cost report.

It refuses to run without a billing basis, because the same number means opposite things to
different readers and nothing in a transcript settles which you are:

- `--metered` — you are billed per token. With `--day-ceiling <n>` it names the real spend a
  ceiling of `<n>` dollars halts you at: *"a $500 ceiling halts execution at $62.98 of real
  spend."*
- `--subscription` — a Pro, Max, Team or Enterprise seat. None of the dollar figures are yours;
  the report is in tokens, and it says plainly that how cache reads weigh against a usage allowance
  is **not measured** — the one parameter every quota percentage would turn on, and one this
  project has refused to guess.
- `--flat-rate <n>` sets the flat dollars-per-million-tokens the cache-blind arithmetic assumes
  (default 5). It is a knob because the finding is that the rate is *not* where the error lives:
  move it and the ratio barely changes, because the cache is the error.

An empty corpus reports **not measured**, never a ratio of one — nothing measured is not a clean
bill of health.

### `replay statusline`

Live spend, cache health, and what the misses are costing, in Claude Code's status line.

**Two currencies, and an account has one of them.** A metered account is billed per token and
Claude Code sends `cost`. A subscription seat is not billed per token at all: it sends
`rate_limits`, carrying used-percentage and a reset time for a five-hour window, a seven-day
window, and a spend limit where the account has one. Replay reports whichever window binds,
which is not always the one listed first, and says how long until it resets, because "83%" is a
number and "83%, resets in 40 minutes" is a decision.

A window whose reset has already passed is not reported at all. Claude Code shipped a fix for a
bug where a pre-reset percentage kept displaying on an idle session; reading that field back
afterwards would be the same defect moved downstream, so an expired window is treated as no
reading rather than as a full one. No attempt is made to convert a window into money: the
titration that tried returned a null result, and a rate invented here would be exactly the kind
of figure this tool refuses to state.

```sh
replay statusline --install   # prints the settings.json snippet
```

Claude Code already reports what a session has cost. What it cannot report is how much of that was
re-billed, because it counts cache misses in tokens and does not price them. This does, on the JSON
Claude Code already hands a status line, in about 6ms per render. It opens no files and makes no
network call.

It will not price a model that is not in the price table, and when its own figure exceeds what the
session actually cost, the two disagree and it shows the cause without the number.

`--no-color` never emits ANSI escape codes. Colour is already suppressed when the output is not a
terminal; this is for the case where it is a terminal and the escapes are still unwanted — a status
line rendered into a bar that shows them literally, or a log that keeps them.

### `replay rules`

Shows the provider rules in effect and where they came from, or installs a dated document.

```sh
replay rules                                  # what is in effect now
replay rules --update ./rules.json            # install from a file
replay rules --update https://... --dry-run   # validate without installing
```

Provider numbers change faster than release cycles. Compiled in, a change means a binary release and
every report is quietly wrong until it ships. Loaded from `~/.replay/rules.json`, the same correction
is a download, and every report names the rules that produced it.

Loading is strict, because a stale rules file announces itself in the version string and a wrong one
does not. It refuses an unknown schema, a missing version, an empty match that would match every
model, a negative price, a model marked priced with no price, or a read multiple outside 0 to 1.

There is no background refresh and no default source. A URL is a network request, and the promise
that Replay makes none except to your provider survives only because a person has to type it.

```sh
replay rules --check-prices                   # is the compiled table still right?
```

`--check-prices` answers the question the date alone cannot. Every dollar Replay prints comes from a
table compiled into the binary; before this, the only thing the tool could say was how old that
table was, and age is a prompt to worry rather than information.

It compares against an independent published price database and reports where the two differ. It
never installs anything. That source is a second observer, not an authority: it can be stale, wrong,
or describing a different SKU under a similar name, so a disagreement is a prompt to read the
provider's own page and update the table and its date deliberately — the same shape the rules
document uses for `documented` against `observed`, for the same reason.

Reseller keys are excluded on purpose. The same model appears under Bedrock and Vertex names at
different rates, and comparing a first-party table against a reseller's would report a difference
that is really a different product. A model the source does not name is reported as unchecked rather
than confirmed, separately from any disagreement, because absence of evidence is not evidence of a
difference.

This is the one command that reaches the network on your behalf, and it does so only when typed.

```sh
replay rules --export > rules.json             # the compiled table, as a document
```

`--export` writes the table compiled into this binary in the format `--update` installs. Two uses. An
air-gapped machine can be handed a document without running the binary that generates one. And it is
what makes "the free tier is complete" checkable rather than a claim: the free feed published at
`https://redrobot.jp/Replay/rules/free.json` is this output, so anyone can diff it against the paid
feed and see exactly what the money buys.

Any installed override is deliberately ignored — exporting whatever happened to be installed would
publish one machine's local state as though it were the product.

```sh
replay rules --measure ~/.replay/ledger > measured.json
```

`--measure` reads a ledger and emits a rules document carrying what the wire
actually showed about each model's caching floor, alongside what the provider
documents. It is the content of a maintained feed, and it answers a question no
price page does.

The evidence is asymmetric, and only one direction is sound from what the
ledger records today. A **cold** cache write — one with no cache read — proves
the floor is at or below the number of tokens written, because with no prior
entry what was written is what was cached. That figure is exact.

A **warm** write proves nothing about the floor. `cache_creation_input_tokens`
counts the tokens written by that request, not the size of the cached prefix, so
a turn that reads 20,000 cached tokens and writes 118 more has a 20,118-token
prefix. Reading the 118 as a prefix size errs downward every time, which is the
direction that manufactures contradictions: on this repository's own ledger it
reported opus-5 caching a 118-token prefix and therefore refuting a documented
floor of 512. Warm writes are discarded.

A **lower** bound is not derivable at all yet. It would need the prompt size at
the breakpoint for a marked request that cached nothing, and the proxy records
how many `cache_control` markers a request carried but never where they sat. So
claims come back `unverified` rather than `consistent`: an upper bound over an
open interval agrees with the documented figure without confirming it.

Only the proxy can answer this. Transcripts do not record what the provider
cached, so `--measure` needs sessions that went through `replay serve`.

#### Promotions, and rates only you can see

A vendor promotion is a pricing event, not a fact about traffic. The ledger
records tokens, cache reads and writes, and timings — none of which change
because someone ran a sale — so **a promotion never rewrites the ledger.** It is
a dated row in a rules document, and each request is priced by the rules in
effect at *its own* timestamp:

```json
{ "match": "opus-5", "inputPerMTok": 2.5, "outputPerMTok": 12.5,
  "effectiveFrom": "2026-09-01", "effectiveUntil": "2026-09-30" }
```

A dated row wins over an undated one while it is in effect, and the base rate
returns afterwards. Dates are inclusive and interpreted in UTC, so a promotion
ending on the 30th covers the whole of the 30th. Without this, a report
spanning the end of a promotion prices the entire period at one rate and is
wrong on one side of the boundary whichever rate it picks.

Two windows covering the same dates for the same model are **refused at load**,
not resolved. It would make the price depend on which line came first, and a
figure that depends on file order is not one to act on.

A negotiated account rate is different again: it is private, never appears on
the wire, and Replay cannot observe it. Ignoring it overstates every figure for
anyone who has one, so it can be stated instead:

```json
{ "accountDiscount": 0.85 }
```

The document's price tier then becomes **`declared`** rather than `documented`.
The discount is applied because you asked for it, and labelled because nobody
else can verify it. A multiplier outside 0 to 1 is refused — a negative one
would turn spend into savings, and both are far more likely to be a typo than a
deal.

#### When a feed asks to be paid

A rules feed may answer `402 Payment Required` with machine-readable terms
([x402](https://x402.org)). Replay reads those terms, prints them, and installs nothing:

```sh
replay rules --update https://redrobot.jp/Replay/rules/latest.json
replay rules --update https://... --x402-json   # the same terms, as JSON
```

**Replay will not pay, and cannot.** It holds no key and contains no code that can sign a
transaction; a test fails the build if any appears. Two reasons. A binary people install with
`curl | sh` onto machines holding provider credentials must not also be a wallet, because that turns
every supply-chain risk into a wallet compromise. And paying is a decision rather than a step: an
agent pays from a wallet its operator funded and budgeted, and that operator authorised the agent,
not this tool.

So the flow for an agent with a wallet is to fetch the document itself and install it from a file:

```sh
replay rules --update ./rules.json
```

`--x402-json` prints the seller's terms as JSON — amount, network, payee, asset — alongside an
explicit `"paid": false`, so a spending policy can decide. The command exits **2**, distinct from
`1`, so a script can tell "this resource costs money" from "this is broken" without parsing prose.
Nothing is blocked either way: the compiled rules are complete and every command works on them.

`--update`, `--export` and `--check-prices` each do a different thing and are
refused together rather than silently preferring one. `replay rules --update
<url> --export` used to exit 0 with a price table on stdout, having fetched and
installed nothing — a script reading that as a successful update would be wrong
and never find out.

A redirect from `https` to plain `http` is refused mid-chain, not just on the
URL you typed, and the provenance recorded in the installed document names the
address the bytes actually came from rather than the one you asked for.

The reasoning is [ADR-0013](../adr/0013-x402-rules-feed.md).

### `replay serve`

Starts the local proxy on `127.0.0.1:4000` and every figure moves from estimated to measured.
Point your agent at it with the variable its SDK reads:

- Claude Code and the Anthropic SDKs: `export ANTHROPIC_BASE_URL=http://127.0.0.1:4000`
- OpenAI SDKs and other chat-completions clients: `export OPENAI_BASE_URL=http://127.0.0.1:4000/v1`
- Aider: `export OPENAI_API_BASE=http://127.0.0.1:4000/v1`

This build reads, guards and records three request shapes: `/v1/messages`,
`/v1/chat/completions` and the OpenAI Responses API, `/v1/responses`, which Codex CLI and
GPT-6 Astra speak. On the Responses path usage is read from `response.usage`, on the
non-streaming reply and on the `response.completed` or `response.incomplete` event of a
stream; the cached share is split out of the inclusive input figure and reasoning tokens are
carried as thinking. The session is the client's own `prompt_cache_key`, hashed, when the
client sends one. One figure is not taken there: cache-break causes are not classified,
because that provider's cache is keyed by the client and the expectation the live classifier
uses is not established for it; the proxy says so once on stderr. OpenAI models are priced
when the dated OpenAI rules document is installed, `replay rules --update
docs/rules/openai-2026-09-15.json`; without it an OpenAI model is charged at the dearest known
row as an upper bound and `replay doctor` says so. A Codex user also has the offline path,
`replay codex`, which reads the rollout logs Codex writes. Flags are below.

Every response's rate-limit headers are recorded on the ledger entry — the `anthropic-ratelimit-*` and
`x-ratelimit-*` families, plus `retry-after` — kept **verbatim**, as the strings the provider sent. The
formats disagree between providers and between header families, and a parser that guesses wrong fails
silently, so the ledger's job here is to preserve the reading rather than interpret it. For a flat-seat
user this is the only spend figure that exists: there is no invoice to check the dollars against. It
is deliberately not on `/replay/status` or `/replay/metrics` yet, because nothing has established what
a movement in those counters means — see [the titration](../evidence/quota-titration-2026-09-06.md),
which came back null.

One documentation fact came out of live traffic and is worth knowing before you go looking. A
**subscription** session returns none of the documented `anthropic-ratelimit-tokens-remaining` headers.
It returns `anthropic-ratelimit-unified-5h-utilization` and `-7d-utilization`, two windows at once,
with a companion `-representative-claim` naming which one currently binds. The population that cannot
see a bill is visible only through that second family.

## The rest

### `replay blame`

Ranks what is eating your prompt tokens **within one session**: which files, and which blocks.
Run it per session; `replay advise` is the one that aggregates. Useful when the bill is high and you do not know which part of your setup is
responsible.

### `replay diff`

Points at the exact turn where the cached prefix diverged, and classifies why. Use it when `replay`
reports cache breaks and you want to know what broke them.

### `replay corpus <dir>`

Produces a calibration summary across every session in a directory, as Markdown, with no paths, no
project names and no message content. It is designed to be safe to share, and it is how you would
contribute a calibration report without handing over your work.

```sh
replay corpus > corpus-report.md                        # the discovered transcript root
replay corpus ~/.claude/projects > corpus-report.md     # or a directory you name
```

Open it and check that nothing in it identifies your projects before you share it. It judges
calibration per model with the newest sessions separated, so a provider changing its behaviour shows
up as a provider change rather than as silent drift.

A model with no published cache rules in this repository (every OpenAI id except the Astra tier) is
never marked `calibrated`, whatever its match rate: its verdict reads `not calibrated: no published
cache rules for this model`, and its rates are still printed. A high match rate there says the
engine's arithmetic predicted the reads; it does not test any provider rule, and it is not the
second-provider calibration the release criteria ask for.

| Flag | What it does |
|------|--------------|
| `--contribute <campaign>` | write a calibration report for this campaign: what the provider's caching did, not what it cost you. Opt-in, and it writes a file rather than sending one |
| `--contribute-dir <dir>` | directory to write the report into. Defaults to the working directory |

The report is the unit of contribution ADR-0007 specified and that did not ship.
Per model it carries sessions and turns compared, how many the engine
reproduced, the bounds your usage puts on the minimum cacheable prefix, and the
counts of why caches broke. It carries no spend, no paths, no project names, no
session ids and no content — it is a measurement of the provider that you
happened to observe, rather than a measurement of you.

The prefix bounds are the point. Your usage says the floor for a model lies
between the largest prompt that was never cached and the smallest prefix that
was, and one machine reports a wide interval. A hundred machines close it.

### `replay pool <submission.json...>`

```sh
replay pool <submission.json...> [--json] [--pooled-at <date>]
```

Aggregates the submissions `replay cost --contribute` writes into one figure,
printed above its own roster. Reads local files and sends nothing: pooling
happens where the submissions were collected — a pull request, a directory of
checked-in files — never over a wire.

| Flag | What it does |
|------|--------------|
| `--json` | emit the pooled document rather than the table |
| `--pooled-at <date>` | the date this pool was assembled, recorded in the document. Defaults to today. A flag rather than a clock read, so a regenerated document can be diffed against the one that was published |

The roster is the point. Every row names a tag, a content digest and the file it
came from, so a total can be walked back to its parts by anyone who disagrees
with it. The totals are computed from the roster each time they are shown rather
than stored, so the claim and its evidence cannot come apart.

It refuses rather than rounds. An empty pool prints no figure, because $0.00
across 0 submissions renders exactly like a measured one. A submission whose
content no longer matches its own digest is named on stderr and left out, and so
is one scored under a different rules version — an aggregate of totals computed
against different price tables is not an aggregate of anything.

### `replay context <transcript|dir>`

What entered a session's context, by tool, ranked by share of content bytes.

```sh
replay context ~/.claude/projects/some-project/     # ranked attribution
replay context <transcript> --top 30                # more than the default 12
replay context <transcript> --json                  # for a script
```

```text
Session facfd32e  998k tokens of content entered this context

  mcp__claude-in-chrome__javascript_tool     31.2%   311k  x814  *
  mcp__claude-in-chrome__computer            27.6%   275k  x634  *
  assistant                                  21.6%   216k  x643
  Bash                                        3.6%    36k   x64  *
```

`blame` ranks what is eating prompt tokens across a whole lane and is the one to reach for when the
bill is the question. `context` answers a narrower one: for this session, where did the content come
from. The columns are share of content bytes, the bytes themselves, and how many times that source
appeared. A `*` marks a figure estimated through the byte-to-token fit rather than measured on the
wire.

**`--top` truncates silently, including under `--json`.** The default is 12, so a script reading the
JSON gets twelve rows and no indication that more existed. Pass a larger `--top` when the output is
being parsed rather than read.

**It says when the attribution is overstated, and by how much.** Content leaves a context as well as
entering it: the provider clears old tool results under a context-edit policy, and Claude Code
compacts the history and writes a record carrying the prompt size before and after. Ranking everything
that ever entered, without subtracting what left, describes a context that no longer exists. The
closing note says whether anything was cleared or compacted, how many tokens the client recorded as
dropped, and the share by which the table above therefore overstates — and when the dropped share
exceeds what is attributed, it says that outright, because the honest reading is that the table
describes what remains rather than everything that passed through. A compaction that recorded no size
is reported as unmeasurable rather than treated as zero. Across this corpus the client wrote 39 such
records, at a median of 999,029 tokens before against 23,218 after: a retention of 2.55%, which is the
scale of the error this note exists to declare.

**It accounts for each compaction the client recorded.** Under the note, one line per compaction:
the prompt size before the boundary and what the client kept, both from the client's own record,
then what the first prompt after the boundary carried, from the transcript's usage, and the part of
that prompt which was not the kept summary, marked calculated. On the machine this was built on the
kept share is 2.8% at the median and the first prompt after a boundary is 79k tokens against 27k
kept, so about 52k tokens re-enter on the first turn that the summary did not carry. A boundary with
no request after it says so, a rewrite recorded without sizes says so, and a record that kept more
than it had is printed as recorded with no share derived. Nothing here is forward-looking: the line
appears after the client records a compaction, never before, and `context` does not say how near a
session is to one, because the window is not in the record.

**A compaction segment is named as a segment, not a sub-agent.** Through v0.8.0 the note on a
compacted session called every segment after a boundary a sub-agent lane, because the client starts
a compaction with a parentless boundary and lanes were keyed on the chain root. On one real session
with 46 compactions and no sub-agent at all, `context` reported "one lane of 46, 45 sub-agent lanes,
carrying 24,666 requests, are not counted above". The note now reads "one segment of 46: the history
was compacted between them", with the other segments' request count, and a true sub-agent lane keeps
its own sentence. The report still covers one segment, by design: each segment is a different
context, and a share computed across all of them would set content from every context against the
prompts of one.

### `replay learn`

Scores candidate context layouts from your own history and selects one. It refuses to score
alternatives for any model whose calibration looks unreliable, which is the point: a recommendation
built on a session the engine does not understand is worse than no recommendation.

`--min-sessions` is how many sessions with evidence a candidate needs before it can be selected
(default 5). Raising it is the conservative direction: fewer selections, each on more evidence.
Lowering it lets a layout be chosen on a handful of sessions, which is how a recommendation ends up
describing last Tuesday rather than how you work.

`--out` names the policy file written on selection (default `~/.replay/policy.json`); `--out -`
writes none and prints only.

#### `--max-rebilled-usd <n>` — fail the build on re-billed spend

```sh
replay cost --max-rebilled-usd 5      # exit 3 when more than $5 was re-billed
```

Compares the re-billed figure this command already measures against a ceiling you
type, and exits non-zero when it is breached, so CI can gate on it without
parsing prose. Re-billed is the part nobody chose: context billed twice because
a prompt cache broke.

It derives nothing of its own. A governance check whose numbers come from
anywhere but the measurement can be confidently right about a corpus nobody ran.

**It will not pass on a corpus that priced nothing.** `replay cost` exits 0 with
no transcripts, because a machine that never ran an agent has nothing to report
and that is a fact about the machine. But passing a ceiling is a request to
assert spend is *under* a number, and that cannot be asserted over nothing — so
with the flag set, an empty corpus prints `NOT MEASURED` and fails. A CI runner
has no transcripts, and a green check that measured nothing is worse than a red
one.

When unpriced transcripts were excluded, the failure says how many, because the
total the ceiling was compared against has holes in it and the real figure is
higher.

`0` means off, the same convention `serve --max-day-usd` uses. A negative
ceiling is refused.

### `replay since [--peek]`

What ran, and what it cost, since you last looked.

```sh
replay since           # report, and advance the marker
replay since --peek    # report without consuming the window
```

This is the return surface: the cheapest useful answer to *what did I miss*. It needs **no account,
no network, no phone number and no pairing**, because the answer is already on disk. A push
notification answers the same question and costs a server, a PII store and a first-run prompt — so
this comes first, and it also measures whether anyone wants the notification at all. If nobody reads
the digest, nobody wanted the buzz.

It is a filter over `replay cost --per-task --json` rather than a second derivation, so the two can
never disagree about what a session cost.

Two things it will not do. **A first run says it has no previous look** rather than reporting "0
sessions since" a window that does not exist. **A quiet window says nothing happened** rather than
printing `$0.00`, because a quiet window and no spend are different claims and the second states a
measurement of money that nobody made.

The marker lives at `~/.replay/seen.json` and holds one timestamp.

### `replay simulate --policy <file> <ledger-dir...> [--json]`

Which of the requests a ledger recorded would have been refused under a spend cap
that was not in force when they ran. The cap is a JSON document in the proxy's own
terms, and the replay runs the proxy's own guard over the records in the order they
happened:

```sh
echo '{"maxSessionUsd": 5}' > policy.json
replay simulate --policy policy.json ~/.replay/ledger
replay simulate --policy policy.json ~/.replay/ledger --json > simulated.json
```

```text
SIMULATED: policy 4f1c0a9e2b7d (session $5.00) replayed over 2,431 requests in 61 sessions from ~/.replay/ledger,
at list prices dated 2026-09-07 (caching rules anthropic-2026-09-01).

  admitted   2,219
  refused    212   in 9 session(s)
  list price of the refused requests: $37.1020. That is what they cost at list when
  they ran; what the agent would have done instead is not recorded.
```

| Flag | What it does |
|---|---|
| `--policy <file>` | Required. JSON with any of `maxSessionTokens`, `maxDayTokens`, `maxSessionUsd`, `maxDayUsd`, the four caps `replay serve` takes as flags. An unknown key is refused rather than ignored, because a misspelled cap would silently evaluate as off; a document that enables no cap is refused for the same reason |
| `--json` | Every simulated decision: session, request id, timestamp, model, list price, whether it was priced at the dearest known rate, admitted or refused, and the guard's reason. Deterministic: the same ledger and the same policy produce the same bytes |

**Every result is SIMULATED, and the word is on the first line.** It is a replay of
requests that were recorded, under a cap they did not run under. It says nothing
about requests that have not happened, and the list price of the refused requests is
what those requests cost when they ran, not a saving: what the agent would have done
when refused is not recorded anywhere.

Three kinds of record are counted and not replayed, and the report says how many: a
request the proxy refused at the time (its usage was never observed), a request with
no usage in its response, and a file that could not be read. A request on a model the
price table does not carry is counted at the dearest known rate, which is what the
proxy does to it, and is reported as such. The policy hash on the first line is the
SHA-256 of the cap's canonical form, so a result can always be tied to the exact cap
that produced it without any registry.

Reads the ledger and the policy file. Writes nothing and reaches no network.

### `replay outcome <run-dir...> [--json]`

> **Unreleased (CANDIDATE).** Not in the 0.9.0 release: 0.9.0 does not dispatch this command. It ships with the next release.

Scores run directories against the one task this binary pins, `count-b-tests-v1`: how many
lines start with `func Test` across `cmd/replay/b*_test.go` at commit `6871022`. A run
directory holds `run.json`, the run's record, and `tree/`, the working copy the run left:

```sh
replay outcome runs/control-01 runs/control-02
replay outcome runs/* --json > scored.json
```

```text
replay outcome: task count-b-tests-v1, manifest sha256 9e16facfe421
substrate 6871022, tree 188abd5

  PASS         runs/control-01  answer 60, truth 60 derived from the verified tree
  UNAVAILABLE  runs/control-02  usage_missing: no truth derived

1 PASS, 0 FAIL, 1 UNAVAILABLE
UNAVAILABLE is missing or unverifiable evidence, not a failed run.
```

| Flag | What it does |
|---|---|
| `--json` | The manifest's task id, digest, commit and tree, then each run's directory, verdict, reasons, arm, answer, truth and tree id. `answer` and `truth` are `null` when none was read or derived |

**The truth comes from the tree, never from the run record.** `tree/` is accepted only if
its git tree id, computed from the bytes on disk, equals the pinned tree; the answer is then
counted from those bytes. A run record carrying any field the schema lacks, such as a
verdict or a truth, is refused. A tree that differs from the substrate is a `FAIL`
(`result_tree_modified`) whatever the reply said. `run.json` and `tree/` must be the run
directory's own: either one being a symlink is `UNAVAILABLE` (`run_record_symlink`,
`result_tree_symlink`) and is not followed. A symlink inside `tree/` is content, hashed the way
git hashes a link. These are checks made once by path; they do not protect a run directory
that is changed while it is being scored.

**Missing evidence is `UNAVAILABLE`, never `FAIL`.** A missing or malformed `run.json`, a
missing exit code, usage, reply or tree, a nonzero exit, or provenance naming another task,
manifest or commit, is reported with every reason that applies and is not scored.

The manifest is embedded in the binary and nothing replaces it. The exit status is 0
whenever every directory was scored, whatever the verdicts, so read the verdicts from the
output. It does not compare arms or estimate any effect.

**Each run directory is scored once.** Naming the same directory twice, directly, with a
trailing separator, by a relative and an absolute path, or through a symbolic link, is refused
before anything is scored (exit 1), because it would count one run's evidence twice. This is
identity by path: two directories holding copies of one run are two directories.

Reads the run directories. Writes nothing, runs no agent and reaches no network.

### `replay outcome-compare --control <arm> --treatment <arm> [--json] <run-dir...>`

> **Unreleased (CANDIDATE).** Not in the 0.9.0 release: 0.9.0 does not dispatch this command. It ships with the next release.

Compares two arms of run directories by PASS count. Every directory is scored as
`replay outcome` scores it, listed, and placed in the control arm, the treatment arm, or
excluded with a reason: `arm_not_compared` for a run of another arm, `arm_unknown` when its
record could not be read. The arm of a run is the `arm` field of its `run.json`, which whoever
produced the run supplied.

```sh
replay outcome-compare --control control --treatment terse runs/*
```

```text
replay outcome-compare: task count-b-tests-v1, manifest sha256 9e16facfe421
terse against control; at least 5 eligible runs an arm, predeclared, not a significance threshold

  control  3 of 5 PASS, 1 UNAVAILABLE not counted
  terse  4 of 5 PASS

COMPARABLE: counts only; no effect is estimated
A description of the runs supplied, by count. It is not a statistical test, ...
cost: NOT MEASURED
time: NOT MEASURED
tokens: NOT MEASURED
```

| Flag | What it does |
|---|---|
| `--control` | The arm label of the baseline runs. Required |
| `--treatment` | The arm label compared with it. Required, and different from `--control` |
| `--json` | The minimum, both labels, the status and its note, the claim, what is not measured, each arm's PASS, eligible and UNAVAILABLE counts, and every run with its verdict, reasons, role and exclusion |

**What it counts.** The metric is fixed before any run is seen: PASS over eligible runs, an
eligible run being one the scorer judged PASS or FAIL. An UNAVAILABLE run is evidence that
could not be judged, so it is counted apart and never in n.

**When it compares.** Each arm needs at least **5** eligible runs. That minimum was set in
advance as an operational floor; it is not a significance threshold, and five runs an arm
cannot show that a difference would hold elsewhere. Below it the status is `INSUFFICIENT`. A
control arm at 0 of n or n of n PASS is `REFUSED_CEILING`: a ceiling cannot show an effect in
either direction, and is not evidence of no effect. Otherwise the status is `COMPARABLE`, which
means the counts may be read side by side, and nothing more. No effect is estimated and
neither arm is called better.

**What it does not measure.** Cost, time and tokens are `NOT MEASURED`. `run.json` carries usage
figures, but they are attested by whoever produced the run and are not compared.

The same run directory named twice is refused, as with `replay outcome`. It exits 0 whenever
every directory was scored, whatever the status. Reads the run directories. Writes nothing,
runs no agent and reaches no network.

### `replay outcome-record --task <id> --reply-file <file> --exit-code <n> ...`

> **Unreleased (CANDIDATE).** Not in the 0.9.0 release: 0.9.0 does not dispatch this command. It ships with the next release.

Writes a run directory `replay outcome` can score, from values you supply. It is for a run
you made yourself: you checked out the substrate, ran your agent on the pinned prompt, and
kept its reply, its exit status and its token counts.

```sh
replay outcome-record --task count-b-tests-v1 --reply-file reply.txt --exit-code 0 \
  --usage-in 1200 --usage-out 4 --arm control --tree substrate --out run-01
replay outcome run-01
```

```text
recorded run-01
  run.json, provenance.json, tree/ (tree 188abd59a95d, the substrate)
Every value was supplied by the operator. A PASS from supplied inputs means only that ...
Score it: replay outcome run-01
```

**A PASS from supplied inputs means only that the supplied answer is correct under the
scorer's comparison conditions.** It does not prove that an agent executed the task, that the
supplied answer came from that execution, or that the captured post-run tree was the tree the
execution ran in. The recorder reads no transcript and cannot tell.

| Flag | What it does |
|---|---|
| `--task` | The task id of the manifest embedded in this binary, `count-b-tests-v1`. Any other is refused |
| `--reply-file` | The agent's reply, verbatim. A regular file of at most 1 MiB of UTF-8; a link is refused |
| `--exit-code` | The run's exit status, 0 to 255. Required: an exit status is never assumed. A nonzero status is recorded as given, and the scorer then reports the run `UNAVAILABLE` (`execution_failed`), not `FAIL`: a failed execution is evidence it cannot judge, not a wrong answer |
| `--usage-in`, `--usage-out` | The input and output tokens the run reported |
| `--arm` | A label for the run's arm, 1 to 64 of `A-Z a-z 0-9 . _ -` |
| `--tree` | The working copy the run left. Copied into `tree/`; links are copied as links and never followed, and a top-level `.git` is left out |
| `--out` | The run directory to create. It must not exist, and it may not be inside `--tree` |
| `--allow-modified-tree` | Record a tree that is not the pinned substrate. Without it such a tree is refused, so an `.env` or build output in a working copy is not copied by accident. The scorer then FAILs the run (`result_tree_modified`); that says the tree changed, not who changed it or why |

Every flag but `--allow-modified-tree` is required and none has a default. A refusal prints
`outcome-record refused: <code>`, exits 1, and removes anything it created; `run.json` is
written last, so a recording that stops part way leaves nothing the scorer can admit. The
codes are listed in [the recorder's contract](../design/outcome-record.md#refusals).

`provenance.json` labels every field: the reply, exit code, usage and arm as
`operator_attested`, the task, manifest digest and commit as `reconstructed_from_manifest`,
and the tree as a `post_run_copy` whose `execution_tree` is `not_established`. It records the
source tree's id before and after the copy and the copy's own id; a recording whose three ids
differ is refused. That comparison detects a change that lands between the hashes; it is not
isolation. The sidecar holds no path, host name or user name, and the scorer never reads it.

Reads the reply file and the tree. Writes only `--out`, runs no agent and reaches no network.

### `replay privacy [--json]`

Everything Replay has written to this machine, and what each store holds.

```sh
replay privacy          # the list, with sizes and what each one contains
replay privacy --json   # the same, for a script or an auditor
```

The question a subject access request asks, and one this tool could not answer until it existed. A
local-first tool is unusually well placed to: nothing has to be requested from anyone, because the
whole answer is a directory on your own disk.

Fourteen stores sit under `~/.replay`, and the report says what each holds in plain terms — including
what it does **not** hold. The ledger carries timings, token counts, cache outcomes, a request path
and a session id, and never message content.

Two are marked with `!`. The **masking vault** holds the real values behind placeholders sent to a
provider, and `contributor-secret` holds the machine-local secret your contributor tag is derived
from — anyone who can read it can compute this machine's tag for any campaign, which is the one
thing the per-campaign tag exists to prevent. Both are owner-only and neither is removed by a
retention window. The vault is the only store with an automatic expiry, and has been since
2026-09-10: entries are evicted after 24 hours (`serve --mask-ttl`, `0` to keep them). This
paragraph used to say the vault is never removed by a retention window, "because deleting it breaks
rehydration for every transcript that referenced it". That reason turned out not to hold: the
placeholder is derived from the secret, so a client re-sending a secret whose entry lapsed gets the
same placeholder and the entry comes back. What was being paid for was an unbounded store of
credentials on disk with its key file beside it.

It reports and never removes. Every path it names is one `replay purge` can act on, and keeping the
two commands apart means reading what you hold is never one keystroke from destroying it.

### `replay purge <dir> --older-than <window> | --session <id> [--export <file>] [--yes]`

Remove records you no longer want kept.

```sh
replay purge ~/.replay/ledger --older-than 30d              # what it would remove
replay purge ~/.replay/ledger --older-than 30d --yes        # remove it
replay purge ~/.replay --session <id> --export out.jsonl --yes
```

Two different questions, and the command refuses to guess which you meant if you give both.
`--older-than` is a **retention policy**: what is old enough to go. `--session` is an **erasure
request**: what is about one session, whatever its age.

**`--older-than` acts on ledger directories only.** The registry decides what those are: the ledger,
a `ledger-<name>` sibling for a named upstream, or the archive of rotated records. Any other directory
is refused by name before anything is read. Until 2026-10-05 the command removed every `.jsonl` older
than the window wherever it was pointed, and pointed at `~/.replay` itself it took the probe
measurements and the record of every change `advise --apply --yes` made to your settings, both of
which the registry marks as evidence no retention window removes.

Three decisions, all because this is the one command whose mistake cannot be undone by running it
again:

- **`--dry-run` is the default.** It reports and changes nothing until `--yes`.
- **There is no default window.** A default would decide what to delete for somebody who never
  chose one, and the person who most needs a retention policy is the one who has not thought about
  it yet.
- **A window removes whole session files; an erasure edits inside them.** Taking the whole file for
  a session request would erase the requester and everybody who shared the file with them.

`--export` writes what is about to be removed, first. Under GDPR that is the portability half of an
erasure request; in practice it is what you want before any irreversible command.

### `replay upgrade [--check] [--dry-run]`

Replace this binary with the latest published release.

```sh
replay upgrade --check     # what is installed, what is latest, nothing else
replay upgrade --dry-run   # download and verify, touch nothing
replay upgrade             # verify, then replace the running binary
```

This is the one command that reaches the network without being asked to proxy anything, and the one
that writes to the binary you invoked. Both facts are in `docs/CLI.md` under the same two columns
every other command is classified by, because a command that rewrites itself should not be
discovered by running it.

**What it verifies, and what it does not.** The archive is fetched over HTTPS from
`github.com/RedRobotKK/Replay`, `checksums.txt` is fetched from the same release, and the download is
rejected unless its SHA-256 matches. There is deliberately no `--no-verify`: a checksum you can skip
is a checksum. That defends against a corrupted download or a mangled CDN copy.

It does **not** defend against a compromised release. The checksums come from the same origin as the
archive, so anyone who could replace one could replace the other. Closing that needs a signature over
the checksums with a key that is not stored beside them, and this repository does not publish one
yet. The limit is stated here rather than left for a reader to infer from the absence of the word
"signature".

`--check` asks the network and installs nothing. `--dry-run` downloads and verifies and still
installs nothing, which is the honest way to see what an upgrade would fetch. Neither writes to the
binary.

The target is `os.Executable()` with symlinks resolved — the file that is running, not where an
installer would have put one, so an upgrade cannot quietly install beside the copy you actually
invoke.

### `replay prefix --before <file> --after <file>`

Answers one question about a diff before it merges: **does this change void the cached prefix?**
Exits non-zero when it does, so CI can gate on it without parsing anything.

```sh
replay prefix --before /tmp/base-mcp.json --after .mcp.json
replay prefix --before /tmp/base-mcp.json --after .mcp.json --json
```

A prefix change is the rarest break cause in the corpus and the most expensive per event: 5 breaks,
1,807,000 tokens, a mean of **361,400** — higher than a TTL expiry. Rare and enormous is the shape a
gate is for, because nobody catches it by watching.

**It watches the tool set, not the system prompt**, and that is measured rather than assumed. Across
the 30-lane trial of 2026-09-06 the system prompt never moved once; every real prefix change was the
tool set changing, usually an MCP connector finishing its handshake and appending its whole block. A
gate pointed at system prompts would be pointed at the half that did not move.

**It reads only the two files you name.** Replay does not go looking through your configuration, and
this command does not change that: it discovers nothing, and it refuses `settings.json` outright,
because that is where environment variables and credentials live and no prefix question needs it.
Only server names are read — never a command, argument or environment value.

**It will not tell you what the change costs your team.** It knows that every session holding a warm
prefix re-bills it in full on its next request. How many sessions that is cannot be read from a diff,
so it prints `NOT MEASURED` rather than multiplying a per-session figure by a guessed headcount. For
the size of one such break on your own history, use `replay diff`.

### `replay redact <transcript.jsonl>`

Writes a redacted copy of a transcript to standard output. Use it before attaching a transcript to a
bug report.

```sh
replay redact session.jsonl > redacted.jsonl
```

### `replay advise`

Aggregates across sessions and suggests changes worth making, then tracks whether a suggestion was
later borne out. Each suggestion is `pending`, `verified` or `not verified` on a subsequent run.
Unlike `blame`, this one does look across sessions.

`replay advise <dir> --guards` suggests spend caps from your own session spread using Tukey's upper
fence, `Q3 + 1.5*IQR`. It prints the quartiles, the median and the session count behind them, refuses
below ten sessions rather than dressing up a guess, and refuses a sample with no spread, because a
fence over identical sessions sits on the typical session and would refuse ordinary work. Print-only:
it cannot be combined with `--apply`, because a spend cap the tool set for you is a refusal you did
not choose.

`--apply` proposes the one setting the evidence can decide and shows the diff; on its own it only
describes the change, and `--yes` is what actually writes it. Two steps rather than one because a
tool editing your settings unasked is a different thing from a tool suggesting an edit.

**It decides on main-thread lanes only, weighed by their tokens.** `promptCacheTtl` governs the
main conversation's requests; sub-agent requests are governed by `subagentPromptCacheTtl`, so a
sub-agent lane is not an input to this decision however well it reproduced. The decision is
token-weighted: it answers "which TTL lowers the simulated bill", and the margin it states is the
share of the dearer TTL's total that the cheaper one avoids. `replay learn` answers a different
question about the same setting, "which TTL helps the typical session", weighing every session
equally; on a corpus whose largest sessions prefer one TTL and whose many small sessions prefer
the other, the two can disagree, and both are right about what they measure.

**`--apply --json` says `applied` only for a change read back from the file.** The
`replay.apply.v1` document carries the same transition as the record: `applied` is true only with
`state_change: VERIFIED`; an unconfirmed write reports `APPLY_ATTEMPTED`, `UNVERIFIED` and the value
the file holds; without `--yes` the entry says `NOT_REQUESTED`. Until 2026-10-05 the field was set
from the `--yes` flag before the write ran.

**A request to apply leaves a record, as it ended.** Each `--apply --yes` appends one line to
`~/.replay/interventions.jsonl`. The event is `INTERVENTION_APPLIED` only when the value was read
back from the settings file after the write (`state_change=VERIFIED`); `APPLY_ATTEMPTED` with
`state_change=UNVERIFIED` when the file then read something else or could not be read; and
`INTERVENTION_REFUSED` with the predictor's reason when the plan refused, which is what happens on
the machine this was built on. Every record carries the prior value (or `UNSET`), the intended,
applied and actual values, the instant, the backup made (or `NONE`), and the predicted effect as
the simulator's number with `predicted_effect_basis=SIMULATOR`. The realized effect is
`UNAVAILABLE` and the outcome `NOT_YET_MEASURED` at the instant of the request, and the record
never fills them in. A dry run and a no-op write nothing. Until 2026-10-05 a write left no trace
beyond the backup file, and a write returning without error was the only sense in which anything
was known to have changed.

**It sets aside a session whose attribution exceeds the provider's bill.** A share is a source's
estimated tokens over the provider's prompt total for the lane, and a share above one hundred percent
is not a large share: it is an instrument that disagrees with the bill. Such a session is counted in
the header ("3216 found, 2646 calibrated, 4 set aside") and ranked nowhere. The case that forced the
bound was a lane that joined 46 compaction segments and led the ranking with "Bash inputs are 155% of
prompt tokens" while every test was green.

`--out` names the advice file that tracks whether a suggestion was later borne out
(default `~/.replay/advice.json`). Pass `--out -` to keep no state, which makes each run independent
and gives up the `verified` / `not verified` follow-up that the tracking exists for.

### `replay route <dir> --to <model>`

What switching models would change, in two halves, only one of which it will answer without evidence.

The structural half prints unconditionally: break-even trim thresholds and the cache-read inversion
boundary, built from read multiples, write penalties and a price ratio. No token count enters them,
so no tokenizer can move them. Above the inversion boundary a model that costs more per input token
can be cheaper per turn, because its cache-read multiple is better.

The dollar half needs sigma, the ratio between two tokenizers on the same content, and sigma is
measured from both sides of your ledger or the figure is suppressed. There is no fallback of 1.0 and
no constant on a rate card: at a 99% cached share a comparison can break even at sigma = 1.0627, so a
plausible-looking 1.15 would not be a safety margin, it would be the deciding vote cast by a number
nobody measured.

**When it does answer in dollars, it charges for the move itself.** The destination model starts with
a cold cache and writes the shared prefix again before it reads any of it, so the comparison is not
between two per-turn rates — it is between staying put and paying a one-time cost that a per-turn
saving then has to repay. The report prints the switch cost, the saving per turn, and the turn on
which those cross, and it says whether that turn falls inside the run it measured. Cheaper per turn
and still the wrong move for a session this short is the answer a price-only comparison cannot
produce, and it is the common case for short tasks.

Three refusals hold the figure honest. With no turns to divide by it prints the switch cost and no
per-turn figure, because dividing there would manufacture one. With no saving per turn it reports no
payback rather than a negative or enormous turn count. And the payback turn is rounded up and floored
at one, since a partial turn repays nothing and a payback reported a turn early is advice to switch on
a task that loses money.

### `replay trim <dir> --cap <bytes>`

What a per-block byte cap on tool output would have saved, and what it would have cost you.

Savings are priced as cache reads, which is what a resent byte is, with the fresh-input figure printed
beside it and the ratio between them, because a token-share report implies the larger number and it is
about ten times too big. The harm probe then asks, for every region the cap would remove, whether the
agent later depended on it: a later `Edit` whose `old_string` sat only in the removed part, a re-read
of the same path, a quote of a removed line.

The probe is a **lower bound** and prints its own blind spots. `Write` has no `old_string`, line
numbers carried into a later `Read` are invisible to it, and removing test failures produces *fewer*
later edits, which it would score as a saving rather than as damage.

Nothing is trimmed and no request is touched. The live trimmer does not exist, and this command is
how that was decided: on the development corpus the whole prize was $4.70.

### `replay probe --model <id>`

Measures where a model's prompt cache actually starts, by sending requests
designed to find out.

This is the only command that originates a billable request. Everything else
reads files or forwards what an agent already sent; this creates traffic with
your credential and spends your money. So it **plans by default and sends
nothing**, and `--execute` is what makes it run:

```sh
replay probe --model claude-opus-5                 # what it would do, and what it would cost
replay probe --model claude-opus-5 --execute       # actually send them
replay probe --model claude-opus-5 --vary tools    # two-request plan: does tools sit in the cache key?
```

The key is read from `ANTHROPIC_API_KEY` in the environment and is never a
flag. A credential on a command line is recorded in shell history and visible
in the process table to every other user on the machine. `ANTHROPIC_BASE_URL`
is honoured, so probes can be sent through `replay serve` and land in the
ledger.

**Why this exists.** Ordinary traffic never sends a small prompt with a cache
breakpoint on it — nobody caches a 600-token prefix by accident. Passive
measurement across a real ledger produced one loose bound from four sessions:
floor at most 36,635, which agrees with a documented 512 and confirms nothing.
The evidence that would tighten it has to be made on purpose.

**How it works.** A probe is one request carrying a cache breakpoint at a known
prefix size. If the provider writes a cache entry the floor is at or below that
size; if it writes nothing the floor is above it. Bisect. Each probe's content
is unique, because repeated content caches on the first probe and is then
*read* by every later one — and a read tests nothing, so the run would cost
full price and learn nothing.

| Flag | What it does |
|---|---|
| `--model` | The model to measure. Required |
| `--min`, `--max` | Bracket where the floor could be. Defaults 0 and 65536 |
| `--resolution` | How narrow a bracket is narrow enough, in tokens. Default 512 |
| `--relative` | Stop within this fraction of the answer instead of a fixed width. `--relative 0.1` is "within ten percent", which is the same statement at every scale — 128 tokens is a quarter of 512 and two thousandths of 65,536 |
| `--max-probes` | How many billable requests the run may make. Default 16 |
| `--confirm` | Agreeing answers required before a boundary is believed. Default 2 |
| `--candidates` | Plausible floors to test before searching between them. Defaults to `512,1024,2048,4096`; empty disables it |
| `--prior` | A documented floor to test before searching. Defaults to the compiled table's figure for the model; `-1` disables it |
| `--execute` | Actually send them. Without it, only the plan is printed |
| `--vary` | Three-request experiment: change one prefix term (`tools`, `system`, `effort`) and watch `cache_read`. Request 3 repeats the baseline as a control. Plans unless `--execute` |
| `--trend` | Read the recorded series and report what has provably changed. Sends nothing |
| `--max-age` | Skip probing when a reading for this model is younger than this, and print it instead. `--max-age 24h` makes a daily schedule idempotent |
| `--record` | Append the reading to a measurement series. Defaults to `~/.replay/measurements.jsonl`; `-` disables it |
| `--contribute` | Build a submission file for this campaign from the recorded reading. Writes a file and sends nothing |
| `--contribute-dir` | Where `--contribute` writes it. Defaults to the working directory |

**`--contribute` sends nothing, and the binary cannot.** A floor measured on one
account, in one region, at one hour is one account's floor; whether there is a
single global floor needs several vantage points. So `--contribute` builds a
file, prints its path, and stops. You read it and decide whether to move it —
attached to a pull request, or an issue.

The contribution path has no way to send it. `internal/observation` has no
transport and a test enforces its import allowlist, which is a stronger promise
than a consent flow because it does not depend on reasoning about a gate — there
is no transmitting code for a future change to reach.

That is a claim about the contribution path, not about the binary. The proxy
reaches the network by definition, and `probe --execute` originates billable
requests on your own key. Both are in [SURFACES.md](../SURFACES.md).

It is off until you turn it on. `--contribute` reads
`${XDG_CONFIG_HOME:-~/.config}/replay/corpus-consent.toml` and refuses unless it
contains `corpus_opt_in = true`. A recorded `false` is remembered and not argued
with. A file that is a symlink, or writable by group or other, is refused rather
than believed — it stops the build instead of quietly becoming a decision.

What the file carries: the bracket, the method version, the documented figure,
the provenance (model answered, service tier, geography), the probe and confirm
counts, any anomalies with their evidence, and a contributor tag. The timestamp
is truncated to the hour, because second resolution is a correlation handle
against the provider's own logs and a campaign window is hours wide. The tag is
`HMAC-SHA256(campaign, secret)`, so it deduplicates submissions within one
campaign and cannot be linked across campaigns — it is not a persistent install
id. It is labelled `local`, meaning it was minted on this machine: it
deduplicates and nothing more, since anyone can mint unlimited local secrets, so
a count of distinct tags is not a count of people.

What it does not carry: prompts, responses, file paths, project names, session
ids, spend, request volume, credentials or anything derived from them. The
payload is built field by field rather than by embedding the stored reading, so
a field added later cannot become a disclosure by accident, and the field list
is asserted in a test that says why it is short.

**`--confirm` multiplies against `--max-probes`.** Every confirmation is a
billable request, so 16 probes at 2 confirmations buys 8 bisection decisions,
not 16. The plan says how many decisions the budget affords, and warns before
anything is sent if that cannot reach the resolution asked for.

**What it reports is a bracket, not a value.** The floor is above one size and
at or below another; the exact value inside that gap was never tested, and
naming it would claim precision the probes did not buy. Two results are not
brackets at all and are reported as findings in their own right: a prefix that
cached at one size and failed at a larger one, and a prefix that cached on one
request and not the next. Neither is averaged away — a floor that holds
sometimes is not a floor, and that is the most interesting thing a run can
find.

It also infers **block granularity** from the greatest common divisor of the
sizes actually cached, and stops bisecting below it: if writes land on
1024-token blocks then no floor between multiples of 1024 is observable, and
probing for it spends money distinguishing sizes the provider treats as the
same. Probe points are deliberately offset from the power-of-two grid, because
a clean bisection proposes 32768, 16384, 8192, whose divisor is an artifact of
the search rather than a fact about the provider.

**It tests the plausible answers before the space between them.** Every
documented floor in the table is a power of two, and a new model almost
certainly lands on one too. Testing that list directly is O(1) in the size of
the range where bisection is O(log n) — which matters most for an undocumented
model, where the search window has to be wide. Candidates are tried nearest the
middle of the remaining bracket first, so one that is refuted still halves the
space rather than shaving an end off it, and the answers they give narrow the
bracket like any other. A model that breaks the pattern is still measured
correctly; it costs the few probes spent finding that out.

**It tests the documented figure first.** A published minimum is a hypothesis,
and the cheapest experiment tests the hypothesis rather than bisecting the space
that contains it. The run probes the documented size, then the size just below
it — because "the floor is exactly 512" predicts both that 512 caches and that
511 does not. When the documentation is right that settles it in two decisions,
where a blind bisection of 0–2048 needs nine. When it is wrong, the prior is
refuted by its own probe and the bisection continues from the bracket those
answers established, having spent one probe to find out.

**Probe content is varied CJK, and both words matter.** Measured on this API,
English `filler` repeated with a trailing space is about 3.4 characters per token, so a character is
a blunt dial and the reachable token counts are sparse. Varied Han ideographs
count at almost exactly 2 tokens each — 200 runes to 420 tokens, 201 to 422,
202 to 424 — perfectly linear, which is what makes a three-token bracket
reachable at all. *Varied* is load-bearing: a repeated character compresses, so
`あ` a hundred times counts 60 tokens and the hundred-and-first adds nothing,
because the tokenizer merges the run.

The ratio is learned from the first probe rather than assumed, so a model whose
tokenizer differs corrects itself, and every probe still verifies its own size.

**Every run is recorded, and that is the point.** A caching floor is a fact
anyone can copy the day it is published. *"The floor changed on this date"* can
only be produced by someone who was measuring before the change, and it cannot
be backfilled at any price. The series is append-only JSON Lines, owner-only,
oldest first, and never rewritten.

Each line carries what was asked for, what actually answered, the service tier
and geography, the bracket, the documented figure at the time, and a **method
version**. That last field matters more than it looks: the method changed four
times on 2026-09-05 and every change moved the numbers — sizing the prefix by
estimate rather than by the provider's own count, measuring the whole request
rather than the cacheable prefix, English filler rather than varied CJK, and
reading a warm cache write as a prefix size. Readings taken either side of any
of those are not comparable, and a bare number does not say so. A series that
silently mixes methods cannot tell a change in the world from a change in the
instrument, which is the one question it exists to answer.

`replay probe --trend` reads it back:

```sh
replay probe --trend
```

**A change is reported only when two brackets cannot both be true.** Brackets
that merely differ are both consistent with one unchanged floor, and calling
that movement is how a series manufactures news. The date given is when a
change was first *observed*, never when it happened — the series can only bound
that from above.

**Readings taken with different methods are never compared,** and the break is
printed instead. A difference across a method change says something about the
instrument, not the provider, and that is the one confusion a series exists to
prevent.

`--max-age` is the other half. Probing costs real money, so a scheduled daily
run with `--max-age 24h` measures once and then reports the stored reading
rather than paying again. The conditions for reuse are deliberately narrow —
same model, same method version, a clean bracket, inside the window — because a
reading that does not meet all four would silently freeze the series at
whatever it last saw, which is worse than paying for the probe.

A run that did not establish a bracket records its outcome —
`non-deterministic`, `contradicted`, `stalled`, `budget-exhausted`,
`mixed-provenance` — and no bounds. Storing an untouched search range as though
it were a measurement is how a series stops being able to tell a result from a
failure.

Feed the result into a rules document with `replay rules --measure`.

### `replay tui`

Every question as a screen you move between, instead of a command you have to know the name of.
The set is the `-screen` table below and nothing restates its size. Every screen prints the command
it ran, so the surface teaches the CLI rather than replacing it.

| Flag | What it does |
|------|--------------|
| `-screen <name>` | Open on one of `cost`, `why`, `context`, `advise`, `guards`, `model`, `safe`, `doctor`, `share`, `live`. Default `cost`. |
| `-once` | Render one frame and exit, for a pipe or a screenshot. |
| `-color <when>` | `auto` (colour only when stdout is a terminal), `always`, `never`. Default `auto`. `NO_COLOR` in the environment beats all three. |

**Every screen reads this machine, and none of them carries an example-data notice.** They were
wired one at a time, each landing as a change that named the source it had started reading, and the
last five landed on 2026-09-08 — [the run is
recorded](../evidence/tui-example-screens-2026-09-08.md). The illustrative renderer they used to
fall through to is now unreachable: every key has its own case in the dispatch.

A screen with nothing to read still does not invent a figure. It says `not measured here` and names
what it could not find — no ledger, no running proxy, no transcripts — because a screen that
quietly showed a plausible number instead would be worth less than no screen.

`share` previews the card `replay cost --share --png` would write, as text, before anything reaches
the disk. `t` switches the register, `d` switches the design, and `w` writes the PNG and then
states the absolute path it wrote — a key with a filesystem side effect has to say what it did. The
preview and the file come from one set of figures through one renderer, so the screen cannot show a
number the file does not have. It obeys the same guard the command does: with nothing measured well
enough to post, the screen says so and `w` refuses rather than writing a card of zeros.

`d` and `w` are the `doctor` and `why` questions everywhere else on this surface. While the share
screen is open they belong to it, and the screen says so; the other seven questions are still one
keystroke away, and `c` then `w` or `d` reaches those two.

`-once` right-trims every line, because that path is the pipe and the screenshot. A live terminal
pads a row to the column width so the row underneath disappears; down a pipe that padding is
invisible junk that lands in a document and in every diff of it afterwards.

Colour is the semantic layer and it never carries meaning alone. The total is bold because it is the
answer; the re-billed figure is red because it is the only number on the screen that is money
already spent twice; headings and rules are dimmed so the figures rise without anything shouting.
Every one of those distinctions is also in the words, because roughly one man in twelve cannot
separate red from green and because this output gets piped into files where colour does not exist.

An escape sequence occupies no cells, so a field coloured before it is padded shifts every column
after it, and the machine that wrote it cannot see the damage. The rule is to paint after padding,
and it is checked rather than remembered: `TestCL1` strips the escapes from every screen and
requires the uncoloured render back byte for byte. It has already earned its keep, catching a
painted header row whose trailing padding stopped being trimmed once the line ended in a reset
sequence instead of a space.

Every screen is ASCII and fits 80 columns. That is enforced by a test, not by convention: box
drawing characters are Unicode width class Ambiguous, one cell in a Latin locale and two in
`ja_JP`, `zh_CN` and `ko_KR`, so a frame drawn with them shears for the reader and not for the
author.

### `replay codex`

The same reading, for OpenAI Codex rollout logs rather than Claude Code transcripts. Takes
directories; with no argument it looks where Codex writes by default.

Codex reports cache differently and the difference is not cosmetic. `cached_input_tokens` is a
**subset** of `input_tokens`, where Anthropic's `input_tokens` counts only what follows the last
cache breakpoint. Adding the two the way Anthropic's shape requires would double-count every
cached token here. Compaction rebases `total_token_usage` but not `last_token_usage`, so the two
disagree by design after a compaction and only one of them is a bill.

The reader keeps billed and reported figures apart for that reason, and refuses a total it was
given without a breakdown rather than presenting a sum it cannot defend.

A token-count record is a broadcast of Codex's usage state, not a receipt for a turn. Codex emits
one when a turn finishes, and also when nothing was spent at all, and a record that follows no new
response repeats the previous one unchanged. What separates the two is the running total: Replay
bills a usage contribution when Codex's own cumulative has advanced, and treats an unchanged
cumulative as the same usage reported again, which is not billed a second time.

The test is the running total rather than the numbers in the record, because two consecutive turns
can genuinely cost the same. Both of those are billed, because the cumulative moved for each of
them. Summing every record instead would double the turns that were only reported twice, and
comparing the records to each other would drop the ones that were really identical.

### `replay jev <capture...>`

Prints what a Jev capture holds. Takes one or more capture files and reads them all before it
prints anything, so a malformed record fails the whole invocation rather than producing a report
that covers whichever files happened to parse.

A Jev capture is Replay's own artifact rather than something a vendor leaves on disk, which is why
there is no default location to search and a path is required. The capture arrives on a stream and
this command does not make it durable: it reads a file you name and writes nothing.

For each evaluation it shows the Replay-minted evaluation id, the model that was requested, the
model that answered, and every attempt with its ordinal and HTTP status. The provider's own request
id appears only on attempts whose response actually carried one, because the header is optional and
a blank column would read as an observation rather than an absence. An evaluation whose every
attempt failed is a valid record and is shown as `no response`, never as a response with zero
tokens.

Answers are printed in the three forms Jev returns them: `noul`, `choice` and `score`. Provider
probabilities are shown one by one exactly as they arrived. Nothing here sums, renormalises or
rounds them, and a score is not read as an index into its legend.

What this command deliberately does not do is as much the point as what it does. It builds no
session, so no truth tier is printed and no figure from a capture enters the analysis, corpus or
contribution paths. It prints no cost, no savings and no cache figures, because a Jev capture
reports input and output tokens and no cache fields at all. A surface that cannot distinguish a
cache write from a cache read cannot answer the question the rest of Replay exists to answer, and
printing a zero there would be a measurement nobody made.

### `replay burn`

What each agent surface on this machine is consuming: Codex, Ollama and Claude Code, side by side.

| Flag | What it does |
|------|--------------|
| `-dir <path>` | Read surfaces from this directory instead of the machine's own. |

**It prints no cross-surface total, and that is the point.** The three do not count the same thing.
Codex counts tokens against a rolling quota window, where it reports one: the credits-based
limit Codex 0.154 reports carries no window, and `replay codex` and `replay burn` say so rather
than print a zero. `replay codex` prints each window's reset instant beside its percentage, and
marks a reset that has already passed. Claude Code counts tokens billed. Ollama's
total *excludes* the cached prefix entirely, because it reports work done rather than context
held, so an Ollama figure and a Codex figure are not the same unit and adding them produces a
number with no meaning. Each row says what it counts, in its own words, and the sum is left
undrawn.

### `replay agents`

Writes a block naming where this project keeps its records, for the file coding agents
read at boot. `AGENTS.md` is where several of them look now, `CLAUDE.md` is where one
of them looks, and neither is a place to put a fact nobody can check.

| Flag | What it does |
|------|--------------|
| `--write <file>` | Splice the block into that file between its markers, leaving everything else alone. Without it the block goes to stdout. |

Takes a directory, defaulting to the working directory.

**What it puts there is not what the project costs. It is where the records are.** The
failure this prevents is a question answered confidently from one directory: five files
read, all under the same tree, every one agreeing, and the authoritative record
somewhere else entirely. Sources drawn from one directory agree by construction, and
that agreement carries no information about completeness.

The block is delimited by `<!-- replay:sources:begin -->` and `:end`, replaced in place
on each run and idempotent, so regenerating produces no diff when nothing moved. Content
outside the markers is never touched, and a file with no markers is appended to rather
than rewritten. It closes with the same scope paragraph `replay agents` prints, naming
the three rules it matched on and the trees it skipped, because a list of sources read
without its limits is a claim of completeness that this scan cannot make.

### `replay mcp`

A Model Context Protocol server on stdio, so an agent can ask Replay a question
**during** the work rather than being told afterwards what it cost. JSON-RPC 2.0,
line delimited, standard library only.

**One server, not two.** It serves the whole vocabulary the hosted endpoint
advertises, so a user configures one thing:

| Tool | Answers | Needs the network |
|------|---------|---|
| `replay_surfaces` | which agents leave readable state here, and how much Replay reads | no |
| `replay_price_check` | one model's rates, cache read multiple and minimum prefix, with the table's date | no |
| `replay_rules_free` | the complete free rules table, generated from the compiled one | no |
| `replay_mcp_overhead` | what a client's tool definitions cost to carry, per request and across many | no |
| `replay_quota` | the rate-limit window closest to binding, and time to reset | no |
| `replay_rules_latest` | says where the maintained feed is and that Replay never pays | yes, and it says so |
| `replay_installer_release` | names its source rather than answering from a stale compiled value | yes, and it says so |

Five answer from the compiled table with no network at all. The two that cannot
say so rather than returning a figure that looks compiled-in, because where a
number came from is the product.

**None of them return message text.** The whole surface runs over the user's own
transcripts, and a tool that hands an agent back the content of an earlier
conversation is an exfiltration path with a friendly name. Counts, rates and
causes only.

This is the second of two MCP servers and they answer different questions. The
hosted one at `redrobot.jp/mcp.json` answers about the WORLD: what a model costs,
what a tool set weighs. It needs no user data, which is why it can be hosted.
This one answers about THIS MACHINE, and that data never leaves it, which is why
it cannot be.

An unknown model returns a refusal rather than a default rate, and a stored quota
reading states its own age. A notification, which carries no id, gets no reply,
because a server that answers one corrupts every client that batches.

### `replay version`

Version and build commit.

## Flags on `serve`

All guards are off unless you turn them on. Nothing below changes a single byte on the wire; they
decide whether a request goes out at all.

### Spend

| Flag | What it does |
|---|---|
| `--max-session-tokens`, `--max-day-tokens` | Refuse the *next* request once the cap is reached. Never a response already in flight |
| `--max-session-usd`, `--max-day-usd` | The same, priced from a dated table. A model not in the table is charged at the dearest known rate, as an upper bound, so the cap fires early on it rather than never |

A refusal arrives as a provider-shaped error your agent will show you. Send
`x-replay-override: <reason>` to proceed once.

**A day-cap refusal names the session that spent the budget.** "Daily spend cap reached" tells an
operator that something stopped, not that the indexing lane did it, and the second is the only version
with an action attached. The reason names the largest session still accounted for and its share,
attributed on **today's** spend rather than the lifetime total — a lane that ran all of yesterday has a
large lifetime figure and may have touched nothing today. The guard's session table is bounded and
evicts, so when enough has been dropped that the largest survivor cannot be the largest spender, the
refusal says the attribution is partial instead of blaming a small lane for someone else's overrun.
When no live session accounts for the day's spend at all, it says that too. This is SP-7 in
[the requirements](../requirements.md); SP-5, SP-6 and SP-8 — a real tenant key, per-tenant caps, and
accounting that eviction cannot widen — are specified and not built, and
[ADR-0015](../adr/0015-single-tenant-state-is-a-boundary.md) says why they gate any shared deployment.

### Failure

| Flag | What it does |
|---|---|
| `--error-budget 0.3` | Refuse the next request once that share of a session's prompt tokens carried error content: failed tools, failed edits, repeated identical calls, overflow notices |
| `--loop-warn`, `--loop-block` | Count how many times in a row the agent has made the same tool call with the same input, then warn or refuse |
| `--breaker-failures`, `--breaker-cooldown` | Open a circuit after consecutive provider failures and answer locally with `Retry-After` until the cooldown passes (default 30s) |
| `--retries`, `--retry-base`, `--retry-max` | Resend on rate limit, overload, server error or connection failure, with doubling jittered backoff |
| `--preflight N` | Refuse a request whose changed system prompt or tool definitions would re-lay more than `N` tokens, estimated from the prefix bytes. `N` is the ceiling you accept, and supplying it is what turns the guard on: with no `--preflight` it never refuses. A deficit whose estimate band straddles the ceiling is passed with a warning header instead, because the estimate cannot say which side it falls on, and a single request can be let through with the override header and a reason |

The error budget is designed to catch a stuck agent long before a spend cap would, because an agent
looping on failures wastes money before it has spent much. Note that when both would refuse the same
request, the spend cap is evaluated first and its message is the one you see. Sessions under ten thousand prompt tokens are never judged.

Retries have two rules worth knowing. A rate limit, overload or server error is retried, because the
provider answered and said to try again. A **transport** failure is only retried when the connection
never opened: if any byte of the request has already gone out it may already have been billed, so it
is not resent. And nothing is ever retried once a byte of the *response* has reached the client.

### Secrets

| Flag | What it does |
|---|---|
| `--freeze-prefix` | Off by default. Pin same-length `cc_version` hashes in the system prompt and label a tool-set epoch from the exact tools JSON on the wire. A new epoch is a set change, not a miss claim. `REPLAY_NO_POLICY=1` forces off |
| `--mask`, `--mask-patterns`, `--mask-entropy` | Detect and mask secrets in traffic, using a maintained pattern set, your own patterns, and an optional entropy heuristic |
| `--mask-ttl` | With `--mask`, how long a masked secret stays in the vault before it is evicted. Default 24h. Masking turns a transient secret into one at rest, and the vault key file sits next to the ciphertext, so this is the window a compromised host hands over. `0` keeps entries forever. Eviction is close to free: the placeholder is derived from the secret, so re-sending a secret whose entry lapsed restores it and the placeholder does not change |
| `--rehydrate` | With `--mask`, restore placeholders in responses. On by default. Turning it **off** leaves the placeholders in place, which is how you evaluate coverage: whatever the agent then trips over was masked, and whatever still works was not |
| `--project` | With `--mask`, the directory under which file-edit tool inputs may receive real secrets. Defaults to the current directory. It is the boundary that stops a rehydrated secret being written into a file outside the project you are working in |
| `--rehydrate-scope` | With `--mask`, where a pattern's secrets may be restored, as `name=dest[,dest]` with `dest` one of `text`, `edit`, `tool:NAME` or `none`. `name=*` sets the default (`text,edit`). Repeatable. Narrowing a scope keeps a secret out of destinations that persist it — a file write, a named tool — while still letting the agent read it in conversation |

The README names the patterns covered and has a section on what masking does **not** catch. Three
things worth knowing before you rely on it: bare hex and lowercase secrets are invisible to the
entropy test by design, because a 32-character Twilio token and a git SHA are the same shape and
masking every hex run would corrupt the diffs your agent reads; those are caught only when a name
like `TOKEN=` or `"api_key":` sits beside the value; and if the vault cannot be written, the request
is forwarded **unmasked** with a `MASKING FAILED` log line that is easy to miss in a backgrounded
proxy.

### Access

| Flag | What it does |
|---|---|
| `--listen` | Address to bind. A loopback `host:port`, or `unix:///path/to/socket` |
| `--metrics-listen` | Bind a second, read-only listener for the three read endpoints. Off by default. It never proxies |

**The socket transport is opt-in, and it is not a drop-in replacement.** A
loopback port is bound to an address, and an address is not an authorization:
every user and process on the machine can connect to `127.0.0.1:4000`, and the
proxy holds the API key it was configured with. On a personal laptop that is
nobody. On a shared build box or a jump host it is anyone, and whatever can
dial the proxy can spend against that key.

`--listen unix:///path/to/socket` moves that decision to the filesystem, where
the kernel enforces it and you can read the answer with `ls`. The socket is
created `0600`, and Replay refuses to bind at all when it cannot deliver the
guarantee: a directory writable by group or other (anyone who can write there
can replace the socket and receive your key), a symlink at the socket path, a
socket a live proxy is still serving, a path that is not a socket, or a path
longer than the kernel's `sun_path` field — 104 bytes on macOS, 108 on Linux,
which a deep home directory reaches in ordinary use. A socket left by a killed
proxy is cleaned up; one that is still answering is never taken over.

It cannot be the default. `ANTHROPIC_BASE_URL` takes an `http://` URL and the
provider SDKs cannot dial a socket path from one, so a socket needs a client
that can — `curl --unix-socket`, or a scraper configured for it.

**`--metrics-listen` exists because Prometheus cannot scrape a Unix socket.**
Without it the two features cancel: move the proxy to a socket and you cannot
be scraped; stay scrapable and every local process can reach the proxy. The
second listener serves only `/replay/metrics`, `/replay/status` and
`/replay/healthz`, and it takes the same address forms as `--listen`, so it can
be a socket too.

It never proxies, and that is structural rather than guarded. It runs on its
own mux with three routes and no `/` catch-all, so there is no path through it
to the provider — not a check somebody could remove, but a route that does not
exist. If it could proxy, the port would be a complete bypass of the transport
it exists to complement.

It is off unless you ask for it, and it binds loopback only: the counters name
repositories and token spend, which is not something to publish to a network.
| `--upstream` | Provider base URL. Default `https://api.anthropic.com`. This is how the proxy is pointed at an OpenAI-compatible provider, or at another proxy, and it is the only setting that changes where your traffic goes, so it is worth reading twice. Pointing it at an OpenAI-compatible provider routes `/v1/chat/completions`, which is **EXPERIMENTAL, UNMASKED**: see below |
| `--token`, or `REPLAY_TOKEN` | Require `x-replay-token` on every request |
| `--ledger` | Where ledger files are written. Default `~/.replay/ledger`, owner-only |

Browser-originated requests are refused regardless.

### The OpenAI-compatible path is EXPERIMENTAL, UNMASKED

`serve` reads two request shapes. `/v1/messages` is the one everything was built for.
`/v1/chat/completions`, which DeepSeek, OpenAI and OpenAI-compatible gateways all speak, is
read, guarded and ledgered, and it is labelled **EXPERIMENTAL, UNMASKED** everywhere it is
offered. Both halves of that label mean something specific.

**UNMASKED means `--mask` never runs on this traffic.** The masker walks the Messages body
shape and this family's body is a different shape, so an API key or token pasted into a
prompt on this path is forwarded to the provider exactly as typed. Turning `--mask` on does
not change that, and the startup banner now says so under the `masking: on` line. The proxy
also prints the label on stderr the first time it sees each such path. That disclosure is
unconditional: it does not require `--mask`, and `REPLAY_NO_POLICY=1` does not silence it,
because the operator who has turned every rewrite off is the last person who should lose the
warning.

**EXPERIMENTAL means the coverage is real but narrow.** This path has been driven against
live DeepSeek (2026-09-05, four surfaces, where it caught a defect no stub could have shown)
and against a local Ollama (2026-09-09). It has never been driven against OpenAI itself, nor
against any third implementation of the same API, and no cache write has ever been observed
in that response shape. No policy is applied to it either, deliberately: the family caches
automatically, so there is no breakpoint to place and no TTL to choose.

If you are deliberately running this path, the thing to do is keep credentials out of prompts
on it rather than rely on `--mask`. Alert on `replay_unmasked_requests_total` if you want to
know when that traffic starts.

### Live policy, experimental

| Flag | What it does |
|---|---|
| `--context-edit-trigger`, `--context-edit-keep` | Ask the provider to clear old tool results once the prompt passes the trigger, keeping the most recent N |
| `--policy-file` | Apply the candidate `replay learn` selected, read at each session's first request |
| `--trial-share`, `--guardrail-reread`, `--revert-after` | Run a learned policy as a bounded trial: a share of new sessions get it, the rest are controls, and it reverts automatically if the re-read rate crosses the guardrail |
| `--hold-siblings` | Make a request whose prefix is already in flight wait for the first response to begin, so parallel sub-agents read the cache entry instead of all paying to write it |

`REPLAY_NO_POLICY=1` forces every policy off. `REPLAY_DISABLED=1` refuses to start at all.

## Endpoints

While `serve` is running:

- `GET /replay/status` returns per-session totals as JSON: requests, prompt tokens, cached share,
  breaks, prefix changes, list cost, and what each alternative layout would have done. It
  also reports `caps`, which spend limits are configured, as booleans rather than values, so a
  diagnostic that cannot see `serve`'s flags can tell whether a blind dollar cap is already
  covered by a token one.
- `GET /replay/metrics` exposes aggregate totals as Prometheus text. It has no per-session rows.

Both honour the token when one is set, and both refuse browser origins.

### The metrics

Twenty-one series. Thirteen carry no label; the eight that do are labelled by a bounded
operational category. **None is labelled by session or by model**, deliberately: a session
label is an unbounded, short-lived identifier, which multiplies cardinality in the scraper
and puts session ids in front of anything that can read the endpoint. The per-session view
is `/replay/status`, which you ask for.

| Metric | Type | Label | Counts |
|---|---|---|---|
| `replay_requests_total` | counter | `class` | Requests handled, by outcome class |
| `replay_prompt_tokens_total` | counter | — | Prompt tokens the provider processed |
| `replay_cache_read_tokens_total` | counter | — | Prompt tokens served from cache |
| `replay_cache_write_tokens_total` | counter | — | Prompt tokens written to cache |
| `replay_cached_share` | gauge | — | Cache reads over prompt tokens |
| `replay_cache_break_total` | counter | `cause` | Cache reads that fell short, by cause |
| `replay_cost_usd_total` | counter | — | List-price cost since start |
| `replay_cost_usd_day` | gauge | — | List-price cost for the current UTC day. A gauge because it resets at midnight, and a counter that resets makes every `rate()` wrong |
| `replay_cost_unpriced_requests_total` | counter | — | Requests the rules could not price. Independent of the doctor's unenforced-cap warning, which also needs a dollar cap configured |
| `replay_responses_without_usage_total` | counter | — | 2xx responses on a readable path that parsed as a response and carried no usage object. Nothing was priced or counted for them, so no cap saw them; `replay doctor` warns when a dollar cap is set. Distinct from unpriced (usage present, model unknown), from a measured zero, and from the unreadable bodies below |
| `replay_responses_unparsed_total` | counter | — | 2xx response bodies on a readable path that could not be read as a response: not JSON, not a message, dropped past the size cap, or cut short. Nothing was counted for them either, and the fix is different: this is a defect between client, proxy and provider, not a provider that omitted usage. **Not** `replay_unparsed_requests_total`, which counts paths this build cannot read |
| `replay_unparsed_requests_total` | counter | — | Requests on a path this build cannot read. **Excludes** `/v1/chat/completions` and `/v1/responses`, which are read |
| `replay_unmasked_requests_total` | counter | — | Requests on a path the masker cannot cover. This is what `/v1/chat/completions` increments, and it counts them whether or not `--mask` was passed, because the question the counter answers is how much traffic took the unmaskable path |
| `replay_refused_total` | counter | `guard` | Requests refused locally, by guard |
| `replay_upstream_errors_total` | counter | `status` | Provider responses with an error status |
| `replay_retries_total` | counter | — | Requests resent after a retryable failure |
| `replay_held_total` | counter | — | Requests held behind a sibling with the same prefix |
| `replay_held_milliseconds_total` | counter | — | Time spent in that hold |
| `replay_masked_total` | counter | `pattern` | Secrets replaced, by pattern name. Never a secret or a placeholder |
| `replay_rehydrated_total` | counter | `destination` | Placeholders restored, by destination |
| `replay_rehydration_denied_total` | counter | `destination` | Placeholders left in place, by destination |
| `replay_policy_applied_total` | counter | `policy` | Requests carrying a Replay-added parameter |
| `replay_request_latency_seconds` | summary | — | Request received to response finished |

Expressions for alerting on these are in [alerting.md](alerting.md).

The token, cache and break counters are lifetime totals. They were once summed over the
live session map, which evicts past 256 sessions, so they under-reported by whatever had
been dropped and could fall between two scrapes; a falling counter reads to Prometheus as
a reset, which makes every `rate()` over it wrong on a busy machine and right on an idle
one. Fixed 2026-09-05.

### `replay budget <ledger-dir...> [--json]`

What this configuration costs on **every** request before anybody types anything: the
system prompt, plus every tool definition the session offers whether or not it calls
them. It is the figure that moves when somebody adds an MCP server, and it moves for
everyone who commits to the repository.

```sh
replay budget ~/.replay/ledger
replay budget ~/.replay/ledger --json > .replay-budget.json
```

```text
Standing cost of this setup, on every request:
  system prompt + instructions   1,050 tokens
  tool definitions (4 tools)     2,800 tokens
  total, before any work         3,850 tokens

By server:
  playwright               1,625 tokens/request
  jira                       725 tokens/request
  built-in                   450 tokens/request
```

**It needs a ledger, and refuses without one.** A transcript records what was *called*;
only the proxy sees what was *offered*. Deriving the standing cost from called tools
would report a budget that **falls** when somebody uses fewer tools, which is backwards —
the definitions were sent either way. So a transcript-only corpus is refused with
`NOT MEASURED` rather than answered from the wrong quantity.

**It reads no agent configuration.** The whole figure comes from the ledger. It would be
easier to parse `.mcp.json` and count definitions, and that is the design this one avoids:
that file can hold credentials, and the artefact exists to be compared inside CI, which is
where secrets are most exposed. Comparing two measurements crosses nothing.

**The newest session wins**, rather than an average across the corpus. The question is
what the setup costs *now*, and a mean over a fortnight of edits describes a configuration
nobody has.

**The per-server breakdown is the point of committing it.** A later run that only said
"the standing cost grew" would send the reader back to the configuration this command was
designed not to read.

## Exit codes, frozen

A shell branches on these, so they are part of what the version number covers
and they will not change inside a major version.

| Code | Meaning | Should it block a merge |
|---|---|---|
| `0` | Success | no |
| `1` | Usage error, or a failure nobody classified | no |
| `2` | Payment required. A resource wants paying, which is a decision for whoever holds the wallet rather than a fault | no |
| `3` | **A measured breach.** Spend crossed a ceiling you set | **yes, and only this one** |
| `4` | Cannot evaluate. Nothing priced, a corpus that could not be read, a price table too old to trust | no |

**Only 3 may fail a build**, and the reason is worth stating rather than
assuming. A tool that blocks a merge because it could not measure anything has
substituted its opinion for a measurement, which is the one thing this tool is
built not to do. A CI runner with no transcripts is usually a wrong path, not an
expensive month.

**This was wrong until 2026-09-13 and it was wrong in the free gate.** Both a
ceiling breach and the NOT MEASURED refusal exited 1, so a pipeline could not
tell "your agents wasted money" from "there is no data here and I declined to
bless it". Those are opposite situations and only one of them is a finding.

In a shell:

```sh
replay cost --max-rebilled-usd 5 ~/.claude/projects
case $? in
  0) ;;                                  # under the ceiling
  3) echo "over the ceiling"; exit 1 ;;  # the only blocking case
  4) echo "could not measure; not failing the build" ;;
  *) echo "replay itself failed"; exit 1 ;;
esac
```

---

[Guide](README.md) · [Documentation index](../README.md) · [Repository README](../../README.md)

### `replay grok [dir]`

Grok's own usage ledger, against Replay's reading of the turns beside it.

```sh
replay grok
replay grok ~/.grok/sessions
```

A Grok session directory under `~/.grok/sessions/<project>/<session>/` holds up
to two records of the same work, and `replay grok` keeps them apart.

| artifact | what it is |
|---|---|
| `updates.jsonl` | the per-turn stream Replay reconstructs from |
| `usage.json` | Grok's own ledger, which `grok usage` reads |

**The records are per turn, and they are summed.** They are not a running
total. The Grok CLI's own output settles it: on session `01a0e417` the six turns
sum to 7,142,396 while the largest turn is 3,716,413 and the last is 2,363,388,
and the file states the session total as the sum. On a 131-turn session the sum
is 222,856,819, the largest turn is 21,452,883 and the last turn is 0. Those
captures are committed under `cmd/replay/testdata/grok/vendor-usage` so a reader
that regressed to the maximum or the last turn would have to disagree with the
provider about the provider's own totals.

**The two records are compared, never added.** Measured over 48 local sessions
on 2026-09-27, 35 carry both artifacts and 13 carry `updates.jsonl` with no
`usage.json`. `grok usage` succeeds on all 35 and reports no usage at all for
the 13. So each session reconciles to one of three standings:

| standing | meaning |
|---|---|
| `MATCH` | the reconstruction equals the ledger |
| `DIFFERS` | they disagree, and the report states by how much |
| `UNAVAILABLE` | there is no ledger for this session |

`UNAVAILABLE` is a third value, not a vendor total of zero. The reconstruction
for those sessions is still shown, because the records are on disk, and it is
reported as reconstructed rather than confirmed. It is never folded into the
vendor column.

**The cache sits inside the prompt.** `cachedReadTokens` is a share of
`inputTokens`, not a figure beside it, so the fresh count is the prompt less the
cache. Conversion goes through the same inclusive normaliser the Codex reader
uses, and a turn whose parts do not add back to its prompt is excluded and
counted rather than quietly included.

**No dollar figure is printed.** The Grok 1.0.41 user guide states the scale of
`costUsdTicks` as 10^10 ticks per USD. Nobody has reconciled that scale against
a statement of account. Documented and checked are different claims, and the
second one is what a dollar figure on the screen would be asserting.

A cache write of zero and an absent cache-write field are reported as different
facts, per ADR-0018. Lines that parse but carry no usage are ordinary message
and tool records, and are not counted as unreadable.
