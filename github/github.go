// Package github reads pull requests, reviews, CI checks, and diffs from GitHub.
// It only reads. It takes the token of a login from gh for each call and keeps it
// nowhere: not in a record, a log, an error, or a command line.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ofam.dev/o-agentkit/ghcli"
)

const (
	endpoint         = "https://api.github.com/graphql"
	defaultUserAgent = "o-agentkit"
)

// Source reads GitHub pull requests and pull request details on behalf of gh logins.
// Strictly encapsulated: zero exported fields.
type Source struct {
	url       string
	userAgent string
	client    *http.Client
	config    func(context.Context) ghcli.Config
	token     func(ctx context.Context, login string) (string, error)
	logins    func(ctx context.Context) ([]string, error)
	allowExec bool // off until AllowExec, so that no test reaches the owner's gh by accident
}

// New returns a Source using the logins and tokens of gh. It reads nothing before AllowExec.
func New() *Source { return NewWithConfig(nil) }

// NewWithConfig returns a Source using gh settings read dynamically before each call.
// It reads nothing before AllowExec.
func NewWithConfig(cfg func(context.Context) ghcli.Config) *Source {
	s := &Source{client: &http.Client{Timeout: 40 * time.Second}, userAgent: defaultUserAgent, config: cfg}
	s.token, s.logins = s.ghToken, s.ghLogins
	return s
}

// NewWith returns a Source wired to a custom GraphQL endpoint URL and custom login/token providers,
// primarily for tests or alternative authentication sources.
func NewWith(url string, logins func() ([]string, error), token func(context.Context, string) (string, error)) *Source {
	var fn func(context.Context) ([]string, error)
	if logins != nil {
		fn = func(context.Context) ([]string, error) { return logins() }
	}
	return &Source{
		url:       url,
		userAgent: defaultUserAgent,
		client:    &http.Client{Timeout: 10 * time.Second},
		token:     token,
		logins:    fn,
	}
}

// AllowExec lets this Source run gh and reach GitHub. Call it before the first read.
func (s *Source) AllowExec() { s.allowExec = true }

// SetUserAgent overrides the User-Agent header sent on GitHub HTTP requests.
func (s *Source) SetUserAgent(ua string) {
	if trimmed := strings.TrimSpace(ua); trimmed != "" {
		s.userAgent = trimmed
	}
}

// SetHTTPClient replaces the HTTP client used for GitHub API requests.
func (s *Source) SetHTTPClient(c *http.Client) {
	if c != nil {
		s.client = c
	}
}

// Name returns SourceName ("github").
func (s *Source) Name() string { return SourceName }

// Accounts returns the logins this Source can read as without contacting GitHub.
func (s *Source) Accounts(ctx context.Context) ([]string, error) {
	if s.logins == nil {
		return nil, errors.New("no login provider configured")
	}
	return s.logins(ctx)
}

func (s *Source) cfg(ctx context.Context) ghcli.Config {
	if s.config == nil {
		return ghcli.Config{}
	}
	return s.config(ctx)
}

func (s *Source) userAgentHeader() string {
	if s.userAgent != "" {
		return s.userAgent
	}
	return defaultUserAgent
}

func (s *Source) graphqlURL(ctx context.Context) string {
	if s.url != "" {
		return s.url
	}
	host := ghcli.Host(s.cfg(ctx))
	if host == "github.com" {
		return endpoint
	}
	return "https://" + host + "/api/graphql"
}

func (s *Source) restBaseURL(ctx context.Context) string {
	if s.url != "" {
		return strings.TrimSuffix(s.url, "/graphql")
	}
	host := ghcli.Host(s.cfg(ctx))
	if host == "github.com" {
		return "https://api.github.com"
	}
	return "https://" + host + "/api/v3"
}

// mayRun reports whether this Source may start gh or reach GitHub.
// MAB_NO_EXEC (falling back to MABUCHII_NO_EXEC) set to "1" or "0" overrides AllowExec.
func (s *Source) mayRun() bool {
	switch noExecEnv() {
	case "1":
		return false
	case "0":
		return true
	}
	return s.allowExec
}

func noExecEnv() string {
	if v := strings.TrimSpace(os.Getenv("MAB_NO_EXEC")); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv("MABUCHII_NO_EXEC"))
}

// ghLogins reads the logins from gh's own hosts.yml file, without a call to GitHub.
func (s *Source) ghLogins(ctx context.Context) ([]string, error) {
	if !s.mayRun() {
		return nil, errors.New("github source may not run gh here")
	}
	cfg := s.cfg(ctx)
	if _, err := ghcli.ResolveBin(cfg); err != nil {
		return nil, errors.New("gh is not installed, so nothing is read")
	}
	dir, err := ghcli.ConfigDir(cfg)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "hosts.yml"))
	if err != nil {
		return nil, fmt.Errorf("gh is not logged in (no hosts.yml in %s; run gh auth login or set gh.config_dir)", dir)
	}
	host := ghcli.Host(cfg)
	if out := ghcli.HostLogins(string(data), host); len(out) > 0 {
		return out, nil
	}
	return nil, fmt.Errorf("gh is not logged in to %s (checked %s; run gh auth login or set gh.config_dir / gh.host)", host, dir)
}

// HostLogins returns the logins of github.com in the text of gh's hosts.yml file, the active one first.
func HostLogins(hosts string) []string {
	return ghcli.HostLogins(hosts, "github.com")
}

// ghToken asks gh for the token of one login. The login is an argument; the token comes back on
// a pipe and is never an argument. The active login of gh stays as it is.
func (s *Source) ghToken(ctx context.Context, login string) (string, error) {
	if !s.mayRun() {
		return "", errors.New("github source may not run gh here")
	}
	cfg := s.cfg(ctx)
	if _, err := ghcli.ResolveBin(cfg); err != nil {
		return "", errors.New("gh is not installed, so nothing is read")
	}
	if strings.HasPrefix(login, "-") || strings.ContainsAny(login, " \t\n") {
		return "", errors.New("that is no login")
	}
	host := ghcli.Host(cfg)
	cmd, bin, err := ghcli.Command(ctx, cfg, "", "auth", "token", "--hostname", host, "--user", login)
	if err != nil {
		return "", errors.New("gh is not installed, so nothing is read")
	}
	out, err := cmd.Output()
	if token := strings.TrimSpace(string(out)); err == nil && token != "" {
		return token, nil
	}
	return "", fmt.Errorf("gh is not logged in as %s on %s (gh=%s, dir=%s; run gh auth login or set gh.bin / gh.cwd / gh.config_dir)", login, host, bin, cmd.Dir)
}

// Read reads the open pull requests of one login: its own, and those that ask it for a review or
// that it reviewed. Then it asks what became of those in open that are no longer among them.
func (s *Source) Read(ctx context.Context, login string, open []string) (Result, error) {
	if s.token == nil {
		return Result{}, errors.New("no token provider configured")
	}
	token, err := s.token(ctx, login)
	if err != nil {
		return Result{}, err
	}
	var res Result
	var data listData
	if err := s.call(ctx, token, listQuery, nil, &data, &res); err != nil {
		return res, err
	}
	me := data.Viewer.Login
	seen := map[string]bool{}
	add := func(nodes []pull, mine bool) {
		for _, p := range nodes {
			if p.URL == "" || seen[p.URL] {
				continue
			}
			if it, ok := p.item(me, mine); ok {
				seen[p.URL] = true
				res.Items = append(res.Items, it)
			}
		}
	}
	add(data.Mine.Nodes, true)
	add(data.Asked.Nodes, false)
	add(data.Reviewed.Nodes, false)
	var gone []string
	for _, u := range open {
		if !seen[u] {
			gone = append(gone, u)
		}
	}
	if len(gone) == 0 {
		return res, nil
	}
	if len(gone) > 40 {
		gone = gone[:40] // the rest at the next reads
	}
	q, vars := strings.Builder{}, map[string]any{}
	q.WriteString("query(")
	for i := range gone {
		fmt.Fprintf(&q, "$u%d: URI! ", i)
	}
	q.WriteString(") { rateLimit { cost remaining limit }")
	for i, u := range gone {
		fmt.Fprintf(&q, " r%d: resource(url: $u%d) { ... on PullRequest { url state isDraft updatedAt } }", i, i)
		vars[fmt.Sprintf("u%d", i)] = u
	}
	q.WriteString(" }")
	var after map[string]json.RawMessage
	if err := s.call(ctx, token, q.String(), vars, &after, &res); err != nil {
		return res, nil // the list is good; what is gone is asked again next time
	}
	for i, u := range gone {
		var p struct {
			URL, State string
			UpdatedAt  string
		}
		if json.Unmarshal(after[fmt.Sprintf("r%d", i)], &p) != nil || p.URL == "" {
			continue
		}
		it := Item{Kind: ItemKindPR, KeyProp: "url", Key: u, Props: map[string]any{"reviewAsked": "", "changedAt": p.UpdatedAt}}
		switch p.State {
		case "MERGED":
			it.Gone, it.Props["status"] = true, "merged"
		case "CLOSED":
			it.Gone, it.Props["status"] = true, "closed"
		default: // still open, but nothing asks you any more
			it.Gone = true
			it.Props["myReviewAt"], it.Props["pushedAt"] = "", ""
		}
		res.Items = append(res.Items, it)
	}
	return res, nil
}

// call sends one GraphQL query to GitHub. The token is only in the Authorization header of this request.
func (s *Source) call(ctx context.Context, token, query string, vars map[string]any, into any, res *Result) error {
	body, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.graphqlURL(ctx), bytes.NewReader(body))
	if err != nil {
		return errors.New("could not ask GitHub")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", s.userAgentHeader())
	resp, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return errors.New("GitHub did not answer in time")
		}
		return errors.New("GitHub could not be reached: no network, or it is down")
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return Refusal("GitHub does not take this login any more (gh auth login)")
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		return errors.New("over GitHub's limit of calls: it reads again when the limit is back")
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("GitHub answered with an error (%d)", resp.StatusCode)
	}
	var out struct {
		Data   json.RawMessage
		Errors []struct{ Type, Message string }
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return errors.New("GitHub's answer could not be read")
	}
	for _, e := range out.Errors {
		if e.Type == "RATE_LIMITED" {
			return errors.New("over GitHub's limit of calls: it reads again when the limit is back")
		}
	}
	if len(out.Data) == 0 || string(out.Data) == "null" {
		msg := "GitHub answered with an error"
		if len(out.Errors) > 0 {
			msg += ": " + SanitizeText(out.Errors[0].Message)
		}
		return errors.New(msg)
	}
	var rate struct {
		RateLimit struct{ Cost, Remaining, Limit int }
	}
	if json.Unmarshal(out.Data, &rate) == nil {
		res.Used += max(1, rate.RateLimit.Cost)
		res.Left, res.Max = rate.RateLimit.Remaining, rate.RateLimit.Limit
	}
	return json.Unmarshal(out.Data, into)
}
