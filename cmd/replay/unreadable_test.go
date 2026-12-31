package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An unreadable transcript is not an empty one.
//
// advise read a malformed-only corpus, calibrated nothing, and still said "No
// token source above 10% of prompt tokens in any session". trim said "No tool
// result exceeded the cap. Nothing to trim" over zero sessions. context exited
// 0 having printed nothing. Each turned "could not read it" into an answer, and
// with a readable transcript beside the unreadable one none of them said a
// file had been left out. cost already names it; these now do the same.
func TestAnUnreadableTranscriptIsDisclosedAndNeverAFinding(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "internal", "transcript", "testdata", "session-redacted.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		cmd     []string
		vacuous string // a finding that needs a measured session ("" when the command prints none)
		kept    string // what the readable transcript still yields beside the unreadable one
	}{
		{[]string{"advise", "--out", "-"}, "No token source above", "Bash inputs are"},
		{[]string{"trim"}, "No tool result exceeded the cap", "block(s) over the cap"},
		{[]string{"context"}, "", "tokens of content entered this context"},
	} {
		for _, mixed := range []bool{false, true} {
			name := c.cmd[0] + "/unreadable-only"
			if mixed {
				name = c.cmd[0] + "/mixed"
			}
			t.Run(name, func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("HOME", home)
				t.Setenv("USERPROFILE", home)
				dir := t.TempDir()
				args := append([]string{}, c.cmd...)
				if mixed {
					good := filepath.Join(dir, "0.jsonl")
					if err := os.WriteFile(good, fixture, 0o600); err != nil {
						t.Fatal(err)
					}
					args = append(args, good)
				}
				bad := filepath.Join(dir, "1.jsonl")
				if err := os.WriteFile(bad, []byte("{invalid test input\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				args = append(args, bad)

				var out, errb bytes.Buffer
				runErr := run(args, &out, &errb)
				msg := out.String() + errb.String()
				if runErr != nil {
					msg += runErr.Error()
				}
				if !strings.Contains(msg, "1 transcript(s) could not be read at all") {
					t.Errorf("the unreadable transcript is not disclosed:\n%s", msg)
				}
				if mixed && !strings.Contains(msg, c.kept) {
					t.Errorf("the readable transcript's result was lost:\n%s", msg)
				}
				if !mixed && c.vacuous != "" {
					if strings.Contains(msg, c.vacuous) {
						t.Errorf("a finding was made from no readable session:\n%s", msg)
					}
					if !strings.Contains(msg, "NOT MEASURED") {
						t.Errorf("nothing measured, and the output does not say so:\n%s", msg)
					}
				}
			})
		}
	}
}
