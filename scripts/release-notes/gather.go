package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"k8s.io/apimachinery/pkg/util/sets"
)

// githubClient is a minimal read-only client for the GitHub REST API.
type githubClient struct {
	baseURL string
	token   string
}

// get fetches path and decodes the JSON response into v.
func (c *githubClient) get(path string, v any) error {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("GET %s: %s: %s", path, resp.Status, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// refExists reports whether a tag (a ref starting with "v") or a branch exists.
func (c *githubClient) refExists(repo, ref string) bool {
	kind := "heads/"
	if strings.HasPrefix(ref, "v") {
		kind = "tags/"
	}
	var ignored struct{}
	return c.get(fmt.Sprintf("/repos/%s/git/ref/%s%s", repo, kind, ref), &ignored) == nil
}

type commit struct {
	SHA    string `json:"sha"`
	Commit struct {
		Message string `json:"message"`
	} `json:"commit"`
	Parents []struct {
		SHA string `json:"sha"`
	} `json:"parents"`
}

const comparePageSize = 100

// compareCommits returns the commits that are reachable from head but not
// from base.
func (c *githubClient) compareCommits(repo, base, head string) ([]commit, error) {
	var all []commit
	for page := 1; ; page++ {
		var result struct {
			Commits []commit `json:"commits"`
		}
		path := fmt.Sprintf("/repos/%s/compare/%s...%s?per_page=%d&page=%d",
			repo, url.PathEscape(base), url.PathEscape(head), comparePageSize, page)
		if err := c.get(path, &result); err != nil {
			return nil, err
		}
		all = append(all, result.Commits...)
		if len(result.Commits) < comparePageSize {
			return all, nil
		}
	}
}

type pullRequest struct {
	Number  int    `json:"number"`
	Body    string `json:"body"`
	HTMLURL string `json:"html_url"`
	User    struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"user"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

func (c *githubClient) pullRequest(repo string, number int) (pullRequest, error) {
	var pr pullRequest
	err := c.get(fmt.Sprintf("/repos/%s/pulls/%d", repo, number), &pr)
	return pr, err
}

func (pr pullRequest) hasLabel(name string) bool {
	for _, l := range pr.Labels {
		if l.Name == name {
			return true
		}
	}
	return false
}

// bots are accounts which open PRs on behalf of other people. They are not
// listed as contributors.
var bots = sets.New[string]("cert-manager-bot", "cert-manager-prow")

func (pr pullRequest) byBot() bool {
	return pr.User.Type == "Bot" || bots.Has(pr.User.Login)
}

var (
	reMergeSubject  = regexp.MustCompile(`^Merge pull request #(\d+) `)
	reSquashSubject = regexp.MustCompile(`\(#(\d+)\)`)
	reCherryPickOf  = regexp.MustCompile(`(?i)cherry[- ]pick of #(\d+)`)
	// The opening fence may be indented, and the closing fence may follow
	// the text on the same line. GitHub renders both as a code block, so
	// authors do not notice.
	reNoteBlock = regexp.MustCompile("(?ms)^[ \t]*```release-notes?[ \t]*\r?\n(.*?)```")
	reNoNote    = regexp.MustCompile(`(?i)^['"]?(none|n/a|na)['"]?$`)
)

// prNumberFromMessage returns the number of the PR that a commit on the main
// line of a branch merged, or 0 if the commit message does not name one.
// GitHub appends the PR number to the subject of a squash merge, so when a
// subject has several "(#N)", the last one is the merged PR. The others come
// from the title, as in "fix a bug (#9269) (#9312)" for a backport.
func prNumberFromMessage(message string) int {
	subject, _, _ := strings.Cut(message, "\n")
	var number int
	if m := reMergeSubject.FindStringSubmatch(subject); m != nil {
		fmt.Sscan(m[1], &number)
	} else if all := reSquashSubject.FindAllStringSubmatch(subject, -1); all != nil {
		fmt.Sscan(all[len(all)-1][1], &number)
	}
	return number
}

// mainLinePRs returns the PRs merged by the commits on the first-parent line
// which ends at the newest of the given commits, newest first. Commits which
// were brought in by a merge are skipped, because their subjects can name
// other PRs.
func mainLinePRs(commits []commit) []int {
	bySHA := make(map[string]commit, len(commits))
	isParent := sets.New[string]()
	for _, c := range commits {
		bySHA[c.SHA] = c
		for _, p := range c.Parents {
			isParent.Insert(p.SHA)
		}
	}
	// Every commit except the newest is the parent of another one.
	var head string
	for _, c := range commits {
		if !isParent.Has(c.SHA) {
			head = c.SHA
		}
	}
	var numbers []int
	for c, ok := bySHA[head]; ok; {
		if n := prNumberFromMessage(c.Commit.Message); n != 0 {
			numbers = append(numbers, n)
		}
		if len(c.Parents) == 0 {
			break
		}
		c, ok = bySHA[c.Parents[0].SHA]
	}
	return numbers
}

// cherryPickSource returns the number of the PR that this PR says it is a
// cherry-pick of, or 0.
func cherryPickSource(body string) int {
	var number int
	if m := reCherryPickOf.FindStringSubmatch(body); m != nil {
		fmt.Sscan(m[1], &number)
	}
	return number
}

// noteText returns the text of the release-note block in a PR description.
// It returns false if there is no block, or if the block says there is no
// release note.
func noteText(body string) (string, bool) {
	m := reNoteBlock.FindStringSubmatch(body)
	if m == nil {
		return "", false
	}
	lines := strings.Split(strings.ReplaceAll(m[1], "\r", ""), "\n")
	indent := -1
	for _, line := range lines {
		if trimmed := strings.TrimLeft(line, " \t"); trimmed != "" {
			if n := len(line) - len(trimmed); indent < 0 || n < indent {
				indent = n
			}
		}
	}
	for i, line := range lines {
		if len(line) >= indent && indent > 0 {
			line = line[indent:]
		}
		lines[i] = strings.TrimRight(line, " \t")
	}
	text := strings.TrimSpace(strings.Join(lines, "\n"))
	if text == "" || reNoNote.MatchString(text) {
		return "", false
	}
	return text, true
}

// kinds lists the changelog sections in the order in which they are printed,
// with the "kind/" labels that belong to each.
var kinds = []struct {
	heading string
	labels  []string
}{
	{"Deprecation", []string{"kind/deprecation"}},
	{"API Change", []string{"kind/api-change"}},
	{"Feature", []string{"kind/feature"}},
	{"Design", []string{"kind/design"}},
	{"Documentation", []string{"kind/documentation"}},
	{"Failing Test", []string{"kind/failing-test"}},
	{"Bug or Regression", []string{"kind/bug", "kind/regression"}},
	{"Other (Cleanup or Flake)", []string{"kind/cleanup", "kind/flake"}},
}

const uncategorized = "Uncategorized"

// kindHeading returns the changelog section for a PR. A PR with several kind
// labels goes in the first section that matches.
func kindHeading(pr pullRequest) string {
	for _, kind := range kinds {
		for _, label := range kind.labels {
			if pr.hasLabel(label) {
				return kind.heading
			}
		}
	}
	return uncategorized
}

type releaseNote struct {
	heading string
	// markdown is the list item text, without the leading "- ".
	markdown string
}

// formatNote renders a changelog entry. The PR number and the handle are in
// backticks so that the spell checker ignores them.
func formatNote(text string, pr pullRequest, author string) string {
	first, size := utf8.DecodeRuneInString(text)
	text = string(unicode.ToUpper(first)) + text[size:]
	return fmt.Sprintf("%s ([`#%d`](%s), [`@%s`](https://github.com/%s))",
		strings.ReplaceAll(text, "\n", "\n  "), pr.Number, pr.HTMLURL, author, author)
}

// gatherReleaseNotes collects the release notes of the PRs merged between
// start and end, and the people who wrote those PRs.
func gatherReleaseNotes(c *githubClient, repo, start, end string) ([]releaseNote, sets.Set[string], error) {
	merged, err := c.compareCommits(repo, start, end)
	if err != nil {
		return nil, nil, fmt.Errorf("listing commits %s...%s: %w", start, end, err)
	}

	// When start is on a release branch and end is not, start has
	// cherry-picks of PRs which are also between the two revisions. Those
	// changes were already released in start.
	onlyInStart, err := c.compareCommits(repo, end, start)
	if err != nil {
		return nil, nil, fmt.Errorf("listing commits %s...%s: %w", end, start, err)
	}
	alreadyReleased := sets.New[int]()
	for _, number := range mainLinePRs(onlyInStart) {
		pr, err := c.pullRequest(repo, number)
		if err != nil {
			return nil, nil, err
		}
		if source := cherryPickSource(pr.Body); source != 0 {
			alreadyReleased.Insert(source)
		}
	}

	var releaseNotes []releaseNote
	authors := sets.New[string]()
	numbers := mainLinePRs(merged)
	log.Printf("Found %d merged PRs between %s and %s", len(numbers), start, end)
	for _, number := range numbers {
		if alreadyReleased.Has(number) {
			log.Printf("#%d: skipped, a cherry-pick of it is already in %s", number, start)
			continue
		}
		pr, err := c.pullRequest(repo, number)
		if err != nil {
			return nil, nil, err
		}

		// Credit the author of the original PR for a cherry-pick made by a bot.
		author := pr.User.Login
		if source := cherryPickSource(pr.Body); pr.byBot() && source != 0 {
			original, err := c.pullRequest(repo, source)
			if err != nil {
				return nil, nil, err
			}
			author = original.User.Login
			if original.byBot() {
				author = ""
			}
		} else if pr.byBot() {
			author = ""
		}
		if author != "" {
			authors.Insert(author)
		}

		text, ok := noteText(pr.Body)
		switch {
		case pr.hasLabel("release-note-none"):
			continue
		case !ok:
			log.Printf("#%d: WARNING: no release-note block found, and no release-note-none label: %s", number, pr.HTMLURL)
			continue
		case author == "":
			author = pr.User.Login
		}
		releaseNotes = append(releaseNotes, releaseNote{
			heading:  kindHeading(pr),
			markdown: formatNote(text, pr, author),
		})
	}
	return releaseNotes, authors, nil
}

// renderChangelog renders the changelog section for one version.
func renderChangelog(previousRevision, currentRevision string, releaseNotes []releaseNote) string {
	byHeading := map[string][]string{}
	for _, note := range releaseNotes {
		byHeading[note.heading] = append(byHeading[note.heading], note.markdown)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## `%s`\n\nChanges since `%s`:\n", currentRevision, previousRevision)
	headings := []string{}
	for _, kind := range kinds {
		headings = append(headings, kind.heading)
	}
	for _, heading := range append(headings, uncategorized) {
		entries := byHeading[heading]
		if len(entries) == 0 {
			continue
		}
		sort.Strings(entries)
		fmt.Fprintf(&b, "\n### %s\n\n", heading)
		for _, entry := range entries {
			fmt.Fprintf(&b, "- %s\n", entry)
		}
	}
	return b.String()
}
