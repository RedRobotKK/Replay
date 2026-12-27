package regression

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// FC-TC. Every workflow takes its Go from go.mod's toolchain line, so moving
// that one line moves CI, the release build and the reproduce job together.
//
// Security advisories have raised the toolchain floor repeatedly. The setup-go
// jobs continue to use go.mod; the manual snapshot additionally pins a container digest.
// That is only true while no workflow names a version of its own. A
// setup-go step with `go-version: 1.27.2` would keep building and scanning
// with the old compiler after go.mod moved, and govulncheck in that job would
// go on reporting what the pinned toolchain fixed, or worse, the release job
// would ship a binary built by the compiler the advisory was about.
//
// The one exception is the go-latest job, which exists to run the newest Go
// release and says so with `go-version: stable`.
//
// PASS: every actions/setup-go step reads `go-version-file: go.mod` and names
// no version, except go-latest, which reads `go-version: stable` only.
// FAIL: any other version source on any setup-go step.
func TestFCTC_EverySetupGoReadsTheGoModToolchain(t *testing.T) {
	dir := filepath.Join(repoRoot(t), ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	jobKey := regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*$`)
	versionKey := regexp.MustCompile(`^\s*(go-version|go-version-file):\s*(\S+)`)

	var checked int
	for _, e := range entries {
		if e.IsDir() || (!strings.HasSuffix(e.Name(), ".yml") && !strings.HasSuffix(e.Name(), ".yaml")) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("reading %s: %v", e.Name(), err)
		}
		lines := strings.Split(string(raw), "\n")
		job := ""
		for i, line := range lines {
			if m := jobKey.FindStringSubmatch(line); m != nil {
				job = m[1]
			}
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") || !strings.Contains(trimmed, "uses: actions/setup-go@") {
				continue
			}
			checked++
			// The step runs until the next line at or above its own "- " indent.
			stepIndent := len(line) - len(strings.TrimLeft(line, " "))
			got := map[string]string{}
			for _, next := range lines[i+1:] {
				nt := strings.TrimSpace(next)
				if nt == "" || strings.HasPrefix(nt, "#") {
					continue
				}
				if len(next)-len(strings.TrimLeft(next, " ")) <= stepIndent {
					break
				}
				if m := versionKey.FindStringSubmatch(next); m != nil {
					got[m[1]] = m[2]
				}
			}
			want := map[string]string{"go-version-file": "go.mod"}
			if job == "go-latest" {
				want = map[string]string{"go-version": "stable"}
			}
			if len(got) != len(want) || got["go-version-file"] != want["go-version-file"] || got["go-version"] != want["go-version"] {
				t.Errorf("%s:%d job %s: setup-go reads %v, want %v. A version named in a "+
					"workflow does not move when go.mod's toolchain line does, so a "+
					"security toolchain bump would leave this job on the old compiler.",
					e.Name(), i+1, job, got, want)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no actions/setup-go step found in any workflow; the scan is reading nothing")
	}
}

// FC-TC, second route. A workflow can also take its Go from a container image: `golang:1.27.4` names a version as
// surely as `go-version: 1.27.4` does, and with GOTOOLCHAIN=local it keeps building with that compiler after go.mod
// moves. PASS: no workflow line names a mutable golang image by version.
// The snapshot separately checks the immutable image and exact expected compiler.
func TestFCTC_NoWorkflowPinsAGoImageVersion(t *testing.T) {
	dir := filepath.Join(repoRoot(t), ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	pinned := regexp.MustCompile(`golang:[0-9]`)
	var scanned int
	for _, e := range entries {
		if e.IsDir() || (!strings.HasSuffix(e.Name(), ".yml") && !strings.HasSuffix(e.Name(), ".yaml")) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("reading %s: %v", e.Name(), err)
		}
		scanned++
		for i, line := range strings.Split(string(raw), "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") && pinned.MatchString(line) {
				t.Errorf("%s:%d names a golang image by version: %q. Pin an immutable image digest and check the expected compiler against go.mod, "+
					"or a security toolchain bump leaves this job on the old compiler.", e.Name(), i+1, strings.TrimSpace(line))
			}
		}
	}
	if scanned == 0 {
		t.Fatal("no workflow found; the scan is reading nothing")
	}
}

// The manual snapshot uses an immutable image digest, not a mutable Go tag.
// A future compiler-floor change must deliberately update the image and the
// expected version together. The hosted job also verifies the actual binary
// compiler version from inside the container; this test checks only inputs.
func TestFCTC_SnapshotCompilerAndImagePinned(t *testing.T) {
	root := repoRoot(t)
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	wf, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "snapshot-reproducibility.yml"))
	if err != nil {
		t.Fatal(err)
	}
	floor := regexp.MustCompile(`(?m)^toolchain (go[0-9]+\.[0-9]+\.[0-9]+)\s*$`).FindAllStringSubmatch(string(mod), -1)
	expected := regexp.MustCompile(`(?m)^  EXPECTED_GO: (go[0-9]+\.[0-9]+\.[0-9]+)\s*$`).FindAllStringSubmatch(string(wf), -1)
	pinnedImage := regexp.MustCompile(`(?m)^  GO_IMAGE: golang@sha256:[0-9a-f]{64}\s*$`).FindAllString(string(wf), -1)
	if len(floor) != 1 || len(expected) != 1 || floor[0][1] != expected[0][1] || len(pinnedImage) != 1 {
		t.Fatal("snapshot toolchain must match go.mod and use one immutable image digest")
	}
	for _, guard := range []string{"GOTOOLCHAIN=local", "go env GOVERSION", "scripts/wp00/verify_pair.py"} {
		if !strings.Contains(string(wf), guard) {
			t.Fatalf("snapshot workflow missing guard: %s", guard)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "scripts", "wp00", "verify_pair.py")); err != nil {
		t.Fatalf("snapshot verifier is not present: %v", err)
	}
}
