package main

// These tests run .github/scripts/release.sh, which the Release workflow runs
// on every push to main and development, against a fake gh that records its
// calls. They check what the script publishes without touching GitHub.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	pushedCommit   = "1111111111111111111111111111111111111111"
	backfillCommit = "2222222222222222222222222222222222222222"
	otherCommit    = "3333333333333333333333333333333333333333"
)

// fakeGh answers the gh calls release.sh makes from FAKE_* variables and
// appends every call to GH_LOG. An API call whose path contains a word of
// FAKE_FAIL fails as a GitHub outage would.
const fakeGh = `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GH_LOG"
if [ "$1" = api ]; then
  for f in $FAKE_FAIL; do
    case "$*" in *"$f"*) echo "HTTP 502: Bad Gateway" >&2; exit 1 ;; esac
  done
  # Creating a tag: remember it, so the lookups after it see it.
  case " $* " in
    *" POST "*)
      ref=""; sha=""
      for a in "$@"; do
        case "$a" in ref=*) ref="${a#ref=refs/tags/}" ;; sha=*) sha="${a#sha=}" ;; esac
      done
      echo "$ref=$sha" >> "$GH_TAGS"
      exit 0
      ;;
  esac
fi
case "$1 $2" in
  "release view")
    for t in $FAKE_RELEASES; do [ "$t" = "$3" ] && exit 0; done
    echo "release not found" >&2
    exit 1
    ;;
  "release create"|"release delete")
    exit 0
    ;;
esac
# Tags known to the fake: the ones the test gives and the ones the script made.
all_tags="$FAKE_TAGS $(cat "$GH_TAGS" 2>/dev/null | tr '\n' ' ')"
case "$2" in
  */compare/*) echo "$FAKE_COMPARE" ;;
  */matching-refs/tags/*)
    for pair in $all_tags; do
      [ "${pair%%=*}" = "${2##*/}" ] && { echo 1; exit 0; }
    done
    echo 0
    ;;
  */commits/*)
    # FAKE_MOVED: the tag is moved to FAKE_MOVED once the Release exists.
    if [ -n "$FAKE_MOVED" ] && grep -q '^release create ' "$GH_LOG"; then
      echo "$FAKE_MOVED"; exit 0
    fi
    for pair in $all_tags; do
      [ "${pair%%=*}" = "${2##*/}" ] && { echo "${pair#*=}"; exit 0; }
    done
    echo "no commit found" >&2
    exit 1
    ;;
  */releases?per_page=100*)
    # Without --paginate only the first page comes back: the first release.
    paginate=false
    for a in "$@"; do [ "$a" = --paginate ] && paginate=true; done
    n=0
    for t in $FAKE_RELEASES; do
      n=$((n + 1))
      [ "$paginate" = true ] || [ "$n" -eq 1 ] && echo "${t#v}"
    done
    ;;
  */releases*) set -- $FAKE_RELEASES; echo "$#" ;;
  *) echo "unexpected call" >&2; exit 2 ;;
esac
`

type scriptRun struct {
	ref, backfillVersion, backfillCommit string
	releases, tags, compare, fail        string
	// moved, when set, is the commit the tag names once the Release exists.
	moved string
	// versionFile, when set, replaces internal/version/VERSION.
	versionFile string
}

// runReleaseScript runs the script from the repository root and returns
// whether it succeeded and the gh calls it made.
func runReleaseScript(t *testing.T, r scriptRun) (bool, []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("release.sh runs on the Linux runner")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}
	bin := t.TempDir()
	if writeErr := os.WriteFile(filepath.Join(bin, "gh"), []byte(fakeGh), 0o700); writeErr != nil { //nolint:gosec // the fake gh has to be executable
		t.Fatal(writeErr)
	}
	ghLog := filepath.Join(t.TempDir(), "gh.log")
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if r.backfillVersion == "" {
		r.backfillVersion = "0.1.0"
	}
	if r.backfillCommit == "" {
		r.backfillCommit = backfillCommit
	}

	cmd := exec.Command(bash, filepath.Join(root, ".github", "scripts", "release.sh"))
	cmd.Dir = root
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GH_LOG="+ghLog,
		"GH_TAGS="+filepath.Join(t.TempDir(), "tags"),
		"FAKE_MOVED="+r.moved,
		"REPO=owner/repo",
		"REF="+r.ref,
		"PUSHED_COMMIT="+pushedCommit,
		"BACKFILL_VERSION="+r.backfillVersion,
		"BACKFILL_COMMIT="+r.backfillCommit,
		"FAKE_RELEASES="+r.releases,
		"FAKE_TAGS="+r.tags,
		"FAKE_COMPARE="+r.compare,
		"FAKE_FAIL="+r.fail,
		"VERSION_FILE="+r.versionFile,
	)
	out, err := cmd.CombinedOutput()
	t.Logf("release.sh output:\n%s", out)

	calls, readErr := os.ReadFile(ghLog) //nolint:gosec // path built from t.TempDir
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return err == nil, strings.Split(strings.TrimSpace(string(calls)), "\n")
}

func currentVersion(t *testing.T) string {
	t.Helper()
	v, err := os.ReadFile("../../internal/version/VERSION")
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(v))
}

// created returns the release create call, or "" when there is none.
func created(calls []string) string {
	for _, c := range calls {
		if strings.HasPrefix(c, "release create ") {
			return c
		}
	}
	return ""
}

func TestReleaseScriptPublishesMainVersion(t *testing.T) {
	ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/main"})
	if !ok {
		t.Fatal("release.sh failed")
	}
	tag := "v" + currentVersion(t)
	got := created(calls)
	want := "release create " + tag + " --repo owner/repo --verify-tag --title " + tag + " --notes-file "
	if !strings.HasPrefix(got, want) || !strings.HasSuffix(got, " --latest=true") {
		t.Fatalf("release create call = %q, want %q... --latest=true", got, want)
	}
	if strings.Contains(got, "--target") {
		t.Fatalf("release create call = %q, want no --target: the tag is made first", got)
	}
	assertTagCreatedBeforeRelease(t, calls, tag, pushedCommit)
	if d := deleted(calls); d != "" {
		t.Fatalf("deleted the Release on the happy path: %q", d)
	}
}

// A retried run of an older version must not take Latest from a newer release.
func TestReleaseScriptMainLatestDependsOnPublishedReleases(t *testing.T) {
	tests := []struct {
		name, releases, latest string
	}{
		{"no releases", "", "--latest=true"},
		{"only older releases", "v0.0.1 v0.0.9", "--latest=true"},
		{"a newer release", "v9.0.0", "--latest=false"},
		{"a newer release among older ones", "v0.0.1 v9.0.0 v0.0.9", "--latest=false"},
		{"a newer release past the first page", "v0.0.1 v9.0.0", "--latest=false"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/main", releases: tt.releases})
			if !ok {
				t.Fatal("release.sh failed")
			}
			if got := created(calls); !strings.HasSuffix(got, " "+tt.latest) {
				t.Fatalf("release create call = %q, want it to end in %s", got, tt.latest)
			}
		})
	}
}

// deleted returns the release delete call, or "" when there is none.
func deleted(calls []string) string {
	for _, c := range calls {
		if strings.HasPrefix(c, "release delete ") {
			return c
		}
	}
	return ""
}

// assertTagCreatedBeforeRelease checks that the tag was created on commit
// through the API before the Release was published.
func assertTagCreatedBeforeRelease(t *testing.T, calls []string, tag, commit string) {
	t.Helper()
	wantPost := "api --method POST repos/owner/repo/git/refs -f ref=refs/tags/" + tag + " -f sha=" + commit
	post, rel := -1, -1
	for i, c := range calls {
		switch {
		case c == wantPost:
			post = i
		case strings.HasPrefix(c, "release create "):
			rel = i
		}
	}
	if post < 0 || rel < 0 || post > rel {
		t.Fatalf("gh calls = %q, want %q before the release create", calls, wantPost)
	}
}

// The tag is read again after publishing. If it was moved, the Release is
// deleted (not the tag) and the script fails.
func TestReleaseScriptDeletesReleaseWhenTagMoved(t *testing.T) {
	ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/main", moved: otherCommit})
	if ok {
		t.Fatal("release.sh succeeded, want a failure")
	}
	d := deleted(calls)
	tag := "v" + currentVersion(t)
	if d != "release delete "+tag+" --repo owner/repo --yes" {
		t.Fatalf("release delete call = %q, want the Release of %s deleted and the tag kept", d, tag)
	}
	for _, c := range calls {
		if strings.Contains(c, "cleanup-tag") || strings.HasPrefix(c, "api --method DELETE") {
			t.Fatalf("the tag must be kept, got %q", c)
		}
	}
}

// If the tag cannot be read again it cannot be confirmed: same outcome.
func TestReleaseScriptDeletesReleaseWhenTagCannotBeReread(t *testing.T) {
	ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/main", fail: "commits"})
	if ok {
		t.Fatal("release.sh succeeded, want a failure")
	}
	if deleted(calls) == "" {
		t.Fatalf("gh calls = %q, want the Release deleted", calls)
	}
}

func TestReleaseScriptSkipsPublishedMainVersion(t *testing.T) {
	ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/main", releases: "v" + currentVersion(t)})
	if !ok {
		t.Fatal("release.sh failed")
	}
	if c := created(calls); c != "" {
		t.Fatalf("published again: %q", c)
	}
}

func TestReleaseScriptBackfillsOnDevelopment(t *testing.T) {
	tests := []struct {
		name, releases, latest string
	}{
		{"first release of the repository", "", "--latest=true"},
		{"after a newer release", "v0.2.0", "--latest=false"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/development", releases: tt.releases, compare: "ahead"})
			if !ok {
				t.Fatal("release.sh failed")
			}
			got := created(calls)
			want := "release create v0.1.0 --repo owner/repo --verify-tag --title v0.1.0 --notes-file "
			if !strings.HasPrefix(got, want) || !strings.HasSuffix(got, " "+tt.latest) {
				t.Fatalf("release create call = %q, want %q... %s", got, want, tt.latest)
			}
			assertTagCreatedBeforeRelease(t, calls, "v0.1.0", backfillCommit)
		})
	}
}

func TestReleaseScriptBackfillRunsOnce(t *testing.T) {
	ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/development", releases: "v0.1.0", compare: "ahead"})
	if !ok {
		t.Fatal("release.sh failed")
	}
	if len(calls) != 1 || !strings.HasPrefix(calls[0], "release view v0.1.0 ") {
		t.Fatalf("gh calls = %q, want only the release view", calls)
	}
}

// On development a tag without a Release means the back-fill was withdrawn,
// whichever commit the tag names: nothing is published and nothing fails.
func TestReleaseScriptBackfillWithdrawnWhenTagHasNoRelease(t *testing.T) {
	for name, tags := range map[string]string{
		"tag on the back-fill commit": "v0.1.0=" + backfillCommit,
		"tag on another commit":       "v0.1.0=" + otherCommit,
	} {
		t.Run(name, func(t *testing.T) {
			ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/development", tags: tags, compare: "ahead"})
			if !ok {
				t.Fatal("release.sh failed, want a clean exit")
			}
			if c := created(calls); c != "" {
				t.Fatalf("published a withdrawn back-fill: %q", c)
			}
			for _, c := range calls {
				if strings.Contains(c, "POST") {
					t.Fatalf("created a tag for a withdrawn back-fill: %q", c)
				}
			}
		})
	}
}

// On main a tag made by hand on the pushed commit is used as it is.
func TestReleaseScriptUsesHandMadeTagOnSameCommitOnMain(t *testing.T) {
	tag := "v" + currentVersion(t)
	ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/main", tags: tag + "=" + pushedCommit})
	if !ok || created(calls) == "" {
		t.Fatalf("release.sh ok=%v, calls %q, want a published release", ok, calls)
	}
	for _, c := range calls {
		if strings.Contains(c, "POST") {
			t.Fatalf("created a tag that already exists: %q", c)
		}
	}
}

// versionFile writes a VERSION file with the given content and returns its path.
func versionFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "VERSION")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReleaseScriptTrimsOnlySurroundingWhitespace(t *testing.T) {
	ok, calls := runReleaseScript(t, scriptRun{ref: "refs/heads/main", versionFile: versionFile(t, "\n  0.1.0 \t\n\n")})
	if !ok {
		t.Fatal("release.sh failed")
	}
	if got := created(calls); !strings.HasPrefix(got, "release create v0.1.0 ") {
		t.Fatalf("release create call = %q, want v0.1.0", got)
	}
}

func TestReleaseScriptRefuses(t *testing.T) {
	tests := []struct {
		name string
		run  scriptRun
	}{
		{"backfill commit not on main", scriptRun{ref: "refs/heads/development", compare: "diverged"}},
		{"backfill commit after main", scriptRun{ref: "refs/heads/development", compare: "behind"}},
		{"main tag on another commit", scriptRun{ref: "refs/heads/main", tags: "v" + currentVersion(t) + "=" + otherCommit}},
		{"version without changelog section", scriptRun{ref: "refs/heads/development", compare: "ahead", backfillVersion: "9.9.9"}},
		{"invalid version", scriptRun{ref: "refs/heads/development", compare: "ahead", backfillVersion: "0.1.0; echo x"}},
		{"short commit", scriptRun{ref: "refs/heads/development", compare: "ahead", backfillCommit: "aeeed88"}},
		{"other branch", scriptRun{ref: "refs/heads/feature", compare: "ahead"}},
		{"space inside VERSION", scriptRun{ref: "refs/heads/main", versionFile: versionFile(t, "0. 1.0\n")}},
		{"U+00A0 before VERSION", scriptRun{ref: "refs/heads/main", versionFile: versionFile(t, "\u00a00.1.0\n")}},
		{"releases lookup fails on main", scriptRun{ref: "refs/heads/main", fail: "releases"}},
		{"tag creation fails", scriptRun{ref: "refs/heads/main", fail: "git/refs"}},
		{"two lines in VERSION", scriptRun{ref: "refs/heads/main", versionFile: versionFile(t, "0.1.0\n0.2.0\n")}},
		{"two lines in the version", scriptRun{ref: "refs/heads/development", compare: "ahead", backfillVersion: "0.1.0\n9.9.9"}},
		{"two lines in the commit", scriptRun{ref: "refs/heads/development", compare: "ahead", backfillCommit: backfillCommit + "\n" + otherCommit}},
		{"tag lookup fails", scriptRun{ref: "refs/heads/main", fail: "matching-refs"}},
		{"tag commit lookup fails on a tag of another commit", scriptRun{ref: "refs/heads/main", tags: "v" + currentVersion(t) + "=" + otherCommit, fail: "commits"}},
		{"release count lookup fails", scriptRun{ref: "refs/heads/development", compare: "ahead", fail: "releases"}},
		{"compare lookup fails", scriptRun{ref: "refs/heads/development", compare: "ahead", fail: "compare"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, calls := runReleaseScript(t, tt.run)
			if ok {
				t.Fatal("release.sh succeeded, want a failure")
			}
			if c := created(calls); c != "" {
				t.Fatalf("published despite the failure: %q", c)
			}
		})
	}
}
