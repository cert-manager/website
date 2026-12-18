package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/sets"
)

func TestPRNumberFromMessage(t *testing.T) {
	for message, want := range map[string]int{
		"Merge pull request #9765 from wallrj/fix\n\nAccept P-384 (#1)": 9765,
		"Fix a bug (#9204)": 9204,
		"fix(scheduler): keep a newer timer (#9269) (#9312)": 9312,
		"Fix a bug\n\nSee (#123)":                            0,
		"Bump the version":                                   0,
	} {
		assert.Equal(t, want, prNumberFromMessage(message), message)
	}
}

func TestNoteText(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want string
		ok   bool
	}{
		"plain": {
			body: "Some text\n\n```release-note\nFixed a bug.\n```\n",
			want: "Fixed a bug.", ok: true,
		},
		"windows line endings": {
			body: "```release-note\r\nFixed a bug.\r\nMore.\r\n```\r\n",
			want: "Fixed a bug.\nMore.", ok: true,
		},
		"closing fence on the text line": {
			body: "```release-note\nFixed a bug.```\n",
			want: "Fixed a bug.", ok: true,
		},
		"indented fences": {
			body: "  ```release-note\n  Fixed a bug.\n  ```\n",
			want: "Fixed a bug.", ok: true,
		},
		"indented text keeps its relative indentation": {
			body: "```release-note\n  Fixed a bug:\n    - one\n```\n",
			want: "Fixed a bug:\n  - one", ok: true,
		},
		"action required prefix is kept": {
			body: "```release-note\nACTION REQUIRED: change your config.\n```",
			want: "ACTION REQUIRED: change your config.", ok: true,
		},
		"angle brackets are kept": {
			body: "```release-note\nUse `_acme-challenge.<domain>`.\n```",
			want: "Use `_acme-challenge.<domain>`.", ok: true,
		},
		"none":           {body: "```release-note\nNONE\n```"},
		"quoted n/a":     {body: "```release-note\n\"N/A\"\n```"},
		"empty":          {body: "```release-note\n\n```"},
		"no block":       {body: "Just a description.\n```go\ncode\n```"},
		"other language": {body: "```release-notes-draft\nnot this\n```"},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := noteText(tc.body)
			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}

func testCommit(sha, message string, parents ...string) commit {
	c := commit{SHA: sha}
	c.Commit.Message = message
	for _, p := range parents {
		c.Parents = append(c.Parents, struct {
			SHA string `json:"sha"`
		}{p})
	}
	return c
}

func TestMainLinePRs(t *testing.T) {
	// "side" was brought in by the merge of #20. Its subject names #7, the
	// PR that it was cherry-picked from, which must not be reported.
	commits := []commit{
		testCommit("a", "Squashed change (#10)", "base"),
		testCommit("side", "Original change (#7)", "a"),
		testCommit("b", "Merge pull request #20 from someone/backport", "a", "side"),
		testCommit("c", "No PR here", "b"),
		testCommit("d", "Another (#5) (#30)", "c"),
	}
	assert.Equal(t, []int{30, 20, 10}, mainLinePRs(commits))
	assert.Empty(t, mainLinePRs(nil))
}

func testPR(number int, login, body string, labels ...string) pullRequest {
	pr := pullRequest{Number: number, Body: body, HTMLURL: fmt.Sprintf("https://example.com/pull/%d", number)}
	pr.User.Login = login
	for _, l := range labels {
		pr.Labels = append(pr.Labels, struct {
			Name string `json:"name"`
		}{l})
	}
	return pr
}

func TestKindHeading(t *testing.T) {
	assert.Equal(t, "Feature", kindHeading(testPR(1, "a", "", "kind/feature")))
	assert.Equal(t, "Bug or Regression", kindHeading(testPR(1, "a", "", "kind/regression")))
	assert.Equal(t, "Other (Cleanup or Flake)", kindHeading(testPR(1, "a", "", "kind/flake")))
	assert.Equal(t, "Feature", kindHeading(testPR(1, "a", "", "kind/cleanup", "kind/feature")))
	assert.Equal(t, "Uncategorized", kindHeading(testPR(1, "a", "", "area/acme")))
}

func TestRenderChangelog(t *testing.T) {
	got := renderChangelog("v1.0.0", "v1.1.0", []releaseNote{
		{heading: "Bug or Regression", markdown: "Zebra"},
		{heading: "Feature", markdown: "New thing"},
		{heading: "Bug or Regression", markdown: "Aardvark\n  second line"},
		{heading: "Uncategorized", markdown: "Unlabelled"},
	})
	assert.Equal(t, dedent(`
		## `+"`v1.1.0`"+`

		Changes since `+"`v1.0.0`"+`:

		### Feature

		- New thing

		### Bug or Regression

		- Aardvark
		  second line
		- Zebra

		### Uncategorized

		- Unlabelled
		`), got)
}

// fakeGitHub serves the compare and pull request endpoints from fixed data.
func fakeGitHub(t *testing.T, compares map[string][]commit, prs map[int]pullRequest) *githubClient {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/o/r/compare/{basehead}", func(w http.ResponseWriter, r *http.Request) {
		commits, ok := compares[r.PathValue("basehead")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		// Serve one commit per page beyond the first, to exercise paging.
		var page int
		fmt.Sscan(r.URL.Query().Get("page"), &page)
		start := min((page-1)*comparePageSize, len(commits))
		end := min(start+comparePageSize, len(commits))
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"commits": commits[start:end]}))
	})
	mux.HandleFunc("GET /repos/o/r/pulls/{number}", func(w http.ResponseWriter, r *http.Request) {
		var number int
		fmt.Sscan(r.PathValue("number"), &number)
		pr, ok := prs[number]
		if !ok {
			http.NotFound(w, r)
			return
		}
		require.NoError(t, json.NewEncoder(w).Encode(pr))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return &githubClient{baseURL: server.URL}
}

func TestGatherReleaseNotes(t *testing.T) {
	note := func(text string) string { return "```release-note\n" + text + "\n```" }
	bot := testPR(4, "some-app", "This is an automated cherry-pick of #40\n\n"+note("backported fix"), "kind/bug")
	bot.User.Type = "Bot"

	client := fakeGitHub(t,
		map[string][]commit{
			"v1.0.0...v1.1.0": {
				testCommit("a", "Merge pull request #1 from x/y", "base"),
				testCommit("b", "Merge pull request #2 from x/y", "a"),
				testCommit("c", "Merge pull request #3 from x/y", "b"),
				testCommit("d", "Merge pull request #4 from x/y", "c"),
				testCommit("e", "Merge pull request #5 from x/y", "d"),
				testCommit("f", "Merge pull request #6 from x/y", "e"),
			},
			// v1.0.0 is on a release branch which has a cherry-pick of #6.
			"v1.1.0...v1.0.0": {
				testCommit("r", "Merge pull request #60 from x/y", "base"),
			},
		},
		map[int]pullRequest{
			1:  testPR(1, "alice", note("a new feature"), "kind/feature"),
			2:  testPR(2, "bob", note("NONE"), "release-note-none"),
			3:  testPR(3, "carol", "No block at all."),
			4:  bot,
			5:  testPR(5, "cert-manager-bot", note("NONE"), "release-note-none"),
			6:  testPR(6, "dave", note("already released"), "kind/bug"),
			40: testPR(40, "erin", note("the original fix"), "kind/bug"),
			60: testPR(60, "cert-manager-bot", "This is an automated cherry-pick of #6"),
		})

	releaseNotes, authors, err := gatherReleaseNotes(client, "o/r", "v1.0.0", "v1.1.0")
	require.NoError(t, err)
	assert.ElementsMatch(t, []releaseNote{
		{heading: "Feature", markdown: "A new feature ([`#1`](https://example.com/pull/1), [`@alice`](https://github.com/alice))"},
		// The bot's cherry-pick is credited to the author of the original PR.
		{heading: "Bug or Regression", markdown: "Backported fix ([`#4`](https://example.com/pull/4), [`@erin`](https://github.com/erin))"},
	}, releaseNotes)
	// bob and carol have no release note but are still contributors.
	// dave's PR was already released in v1.0.0.
	assert.Equal(t, sets.New("alice", "bob", "carol", "erin"), authors)
}

func TestCompareCommitsPaging(t *testing.T) {
	var commits []commit
	for i := range comparePageSize*2 + 3 {
		commits = append(commits, testCommit(fmt.Sprint(i), "x"))
	}
	client := fakeGitHub(t, map[string][]commit{"a...b": commits}, nil)
	got, err := client.compareCommits("o/r", "a", "b")
	require.NoError(t, err)
	assert.Len(t, got, len(commits))

	_, err = client.compareCommits("o/r", "a", "missing")
	assert.True(t, err != nil && strings.Contains(err.Error(), "404"), "got %v", err)
}
