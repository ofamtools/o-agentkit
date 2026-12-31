package github

import (
	"strings"
	"time"
	"unicode"
)

// SourceName is the canonical name identifying GitHub as a watched source.
const SourceName = "github"

// ItemKindPR is the item kind for pull request items emitted by Read.
const ItemKindPR = "pr"

// File source kinds produced for pull requests and individual commits.
const (
	FilesPull   = "pull"
	FilesCommit = "commit"
)

// Single-letter file change indicators matching git diff status letters.
const (
	LetterAdded    = "A"
	LetterModified = "M"
	LetterDeleted  = "D"
	LetterRenamed  = "R"
)

// Normalized check states for CI runs and commit status contexts.
const (
	CheckPassed  = "passed"
	CheckFailed  = "failed"
	CheckRunning = "running"
	CheckSkipped = "skipped"
)

// Refusal reports that GitHub rejected the login credentials (HTTP 401).
// Callers may pause polling for that login until the user re-authenticates.
type Refusal string

func (r Refusal) Error() string { return string(r) }

// Result is what one read found, and what it cost in GitHub API rate-limit units.
type Result struct {
	Items           []Item
	Used, Left, Max int
}

// Item is one pull request snapshot or gone-status delta produced by Read.
// When Gone is true, the pull request is no longer active for this login
// (merged, closed, or no longer requesting review) and Props holds only
// the fields to update; Pull is non-nil for active pull requests.
type Item struct {
	Kind    string
	KeyProp string
	Key     string
	Props   map[string]any
	Gone    bool
	Pull    *PullRequest
}

// PullRequest is the normalized summary of an open pull request as seen by one login.
type PullRequest struct {
	URL            string   `json:"url"`
	Number         int      `json:"number"`
	Title          string   `json:"title"`
	Repo           string   `json:"repo"`
	Branch         string   `json:"branch"`
	Base           string   `json:"base"`
	HeadCommit     string   `json:"headCommit"`
	Author         string   `json:"author"`
	Mine           bool     `json:"mine"`
	Draft          bool     `json:"draft"`
	Added          int      `json:"added"`
	Removed        int      `json:"removed"`
	Files          int      `json:"files"`
	CreatedOn      string   `json:"createdOn"`
	ChangedAt      string   `json:"changedAt"`
	ReviewDecision string   `json:"reviewDecision"`
	Mergeable      string   `json:"mergeable"`
	Checks         string   `json:"checks"`
	ChecksFailed   int      `json:"checksFailed"`
	ChecksPending  int      `json:"checksPending"`
	ChecksTotal    int      `json:"checksTotal"`
	PushedAt       string   `json:"pushedAt"`
	ReviewAsked    string   `json:"reviewAsked"`
	ReviewTeam     string   `json:"reviewTeam"`
	Reviewers      []string `json:"reviewers,omitempty"`
	MyReview       string   `json:"myReview"`
	MyReviewAt     string   `json:"myReviewAt"`
	AskedAt        string   `json:"askedAt"`
	OpenComments   int      `json:"openComments"`
	Commenters     []string `json:"commenters,omitempty"`
	Status         string   `json:"status"`
}

// Props returns the pull request fields as a flat record-property map suitable
// for generic record stores and diffing watchers.
func (p PullRequest) Props() map[string]any {
	return map[string]any{
		"title":          p.Title,
		"repo":           p.Repo,
		"number":         p.Number,
		"branch":         p.Branch,
		"base":           p.Base,
		"headCommit":     p.HeadCommit,
		"author":         p.Author,
		"mine":           p.Mine,
		"draft":          p.Draft,
		"added":          p.Added,
		"removed":        p.Removed,
		"files":          p.Files,
		"createdOn":      p.CreatedOn,
		"changedAt":      p.ChangedAt,
		"reviewDecision": p.ReviewDecision,
		"mergeable":      p.Mergeable,
		"checksFailed":   p.ChecksFailed,
		"checksPending":  p.ChecksPending,
		"checksTotal":    p.ChecksTotal,
		"pushedAt":       p.PushedAt,
		"checks":         p.Checks,
		"reviewAsked":    p.ReviewAsked,
		"reviewTeam":     p.ReviewTeam,
		"reviewers":      strings.Join(p.Reviewers, ", "),
		"myReview":       p.MyReview,
		"myReviewAt":     p.MyReviewAt,
		"askedAt":        p.AskedAt,
		"openComments":   p.OpenComments,
		"commenters":     strings.Join(p.Commenters, ", "),
		"status":         p.Status,
	}
}

// Check is one CI check run or commit status context on the newest commit of a pull request.
type Check struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Note  string `json:"note,omitempty"`
	URL   string `json:"url,omitempty"`
}

// Comment is a review, issue comment, or review-thread opening comment on a pull request.
// Text is authored by external users and must be treated as untrusted data.
type Comment struct {
	Who      string    `json:"who"`
	At       time.Time `json:"at"`
	Kind     string    `json:"kind"`            // review, comment, or line
	State    string    `json:"state,omitempty"` // approved, changes asked, or empty
	Path     string    `json:"path,omitempty"`
	Line     int       `json:"line,omitempty"`
	Text     string    `json:"text"`
	Replies  int       `json:"replies,omitempty"`
	Resolved bool      `json:"resolved,omitempty"`
}

// Commit is one commit belonging to a pull request.
type Commit struct {
	Hash    string    `json:"hash"`
	Subject string    `json:"subject"`
	Author  string    `json:"author,omitempty"`
	At      time.Time `json:"at"`
	Merge   bool      `json:"merge,omitempty"`
}

// Short returns up to the first 7 characters of the commit hash.
func (c Commit) Short() string { return c.Hash[:min(7, len(c.Hash))] }

// CommitList is a list of commits ordered newest first, with truncation metadata.
type CommitList struct {
	Source  string   `json:"source"`
	Commits []Commit `json:"commits,omitempty"`
	Count   int      `json:"count"`
	LeftOut []string `json:"leftOut,omitempty"`
}

// NewCommitList builds a CommitList, ensuring Count is at least len(commits).
func NewCommitList(source string, commits []Commit, count int, leftOut []string) CommitList {
	return CommitList{Source: source, Commits: commits, Count: max(count, len(commits)), LeftOut: leftOut}
}

// FileSource identifies where a FileList came from (e.g. pull:<url> or commit:<hash>).
type FileSource struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	To   string `json:"to,omitempty"`
	Dir  string `json:"dir,omitempty"`
}

// Name formats the FileSource as "kind:id" or "kind:id..to".
func (s FileSource) Name() string {
	if s.To != "" {
		return s.Kind + ":" + s.ID + ".." + s.To
	}
	return s.Kind + ":" + s.ID
}

// ChangedFile is one changed file in a pull request or commit.
type ChangedFile struct {
	Path      string `json:"path"`
	OldPath   string `json:"oldPath,omitempty"`
	Letter    string `json:"letter"`
	Added     int    `json:"added"`
	Removed   int    `json:"removed"`
	Uncounted string `json:"uncounted,omitempty"`
}

// FileList aggregates changed files along with total line counts and truncation notes.
type FileList struct {
	Source  FileSource    `json:"source"`
	Files   []ChangedFile `json:"files,omitempty"`
	Count   int           `json:"count"`
	Added   int           `json:"added"`
	Removed int           `json:"removed"`
	LeftOut []string      `json:"leftOut,omitempty"`
}

// NewFileList sums added/removed lines and ensures Count is at least len(files).
func NewFileList(from FileSource, files []ChangedFile, count int, leftOut []string) FileList {
	l := FileList{Source: from, Files: files, Count: max(count, len(files)), LeftOut: leftOut}
	for _, f := range files {
		l.Added += f.Added
		l.Removed += f.Removed
	}
	return l
}

// PullDetail holds the full read-only view of one pull request (or one commit of it):
// description, changed files and truncated patches, commits, checks, and comments.
type PullDetail struct {
	URL      string            `json:"url"`
	Text     string            `json:"text,omitempty"`
	Files    FileList          `json:"files"`
	Patches  map[string]string `json:"patches,omitempty"`
	Commits  CommitList        `json:"commits"`
	Checks   []Check           `json:"checks,omitempty"`
	Comments []Comment         `json:"comments,omitempty"`
}

// SanitizeText makes untrusted text safe to display on a single line: line breaks
// and tabs become spaces, control characters and Unicode bidi/BOM marks are stripped,
// and runs of whitespace are collapsed.
func SanitizeText(text string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t' || r == '\r':
			return ' '
		case unicode.IsControl(r), r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069, r == 0x200E, r == 0x200F, r == 0xFEFF:
			return -1
		}
		return r
	}, text)), " ")
}
