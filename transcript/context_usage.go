package transcript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DefaultContextTailBytes is the default byte window read from the tail of a transcript
// when scanning for the latest ContextUsage entry.
const DefaultContextTailBytes int64 = 512 << 10

// ContextUsage reports the latest observed prompt-context fill for an agent session.
type ContextUsage struct {
	Model        string    `json:"model,omitempty"`
	UsedTokens   int64     `json:"usedTokens"`
	OutputTokens int64     `json:"outputTokens,omitempty"`
	WindowTokens int64     `json:"windowTokens,omitempty"`
	Percent      float64   `json:"percent,omitempty"`
	UpdatedAt    time.Time `json:"updatedAt,omitempty"`
}

// defaultContextWindows holds baseline model context window limits (in tokens) when a
// transcript does not emit an explicit model_context_window value. Callers may override
// via windowLookup.
var defaultContextWindows = []struct {
	needle string
	window int64
}{
	{"claude-opus-4-6", 1_000_000},
	{"claude-opus-5", 1_000_000},
	{"claude-sonnet-4-6", 1_000_000},
	{"claude-sonnet-5", 1_000_000},
	{"claude", 200_000},
	{"gemini", 1_000_000},
	{"neon", 1_000_000},
	{"gpt-5", 400_000},
	{"gpt-6", 400_000},
	{"codex", 258_400},
	{"o3", 200_000},
	{"o4", 200_000},
}

// DefaultContextWindow returns the baseline context window size in tokens for model,
// or 200,000 when model is unrecognized.
func DefaultContextWindow(model string) int64 {
	low := strings.ToLower(strings.TrimSpace(model))
	for _, entry := range defaultContextWindows {
		if strings.Contains(low, entry.needle) {
			return entry.window
		}
	}
	return 200_000
}

// FormatContextTokens formats a token count compactly (e.g. "84k", "1.0M", "512").
func FormatContextTokens(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%dk", (n+500)/1_000)
	default:
		return fmt.Sprintf("%d", n)
	}
}

// ReadContextUsage scans the tail of a saved conversation transcript in reverse to return
// the most recent ContextUsage snapshot in O(tail) time without re-parsing the full file.
func ReadContextUsage(tool, path string, tailBytes int64, windowLookup func(model string) int64) (ContextUsage, bool) {
	normTool := Tool(tool)
	if normTool == "" || !filepath.IsAbs(path) || filepath.Ext(path) != ".jsonl" {
		return ContextUsage{}, false
	}
	if normTool == "antigravity" {
		full := filepath.Join(filepath.Dir(path), "transcript_full.jsonl")
		if _, err := os.Stat(full); err == nil {
			path = full
		}
	}
	if tailBytes <= 0 {
		tailBytes = DefaultContextTailBytes
	}
	f, err := os.Open(path)
	if err != nil {
		return ContextUsage{}, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		return ContextUsage{}, false
	}
	start := max(int64(0), st.Size()-tailBytes)
	buf := make([]byte, st.Size()-start)
	if _, err := io.ReadFull(io.NewSectionReader(f, start, st.Size()-start), buf); err != nil && err != io.ErrUnexpectedEOF {
		return ContextUsage{}, false
	}
	lines := bytes.Split(buf, []byte("\n"))
	firstIdx := 0
	if start > 0 && len(lines) > 1 {
		firstIdx = 1 // skip partial leading line
	}
	for i := len(lines) - 1; i >= firstIdx; i-- {
		line := bytes.TrimSpace(lines[i])
		if len(line) == 0 {
			continue
		}
		if u, ok := ParseContextUsageLine(normTool, line, windowLookup); ok {
			if u.UpdatedAt.IsZero() {
				u.UpdatedAt = st.ModTime()
			}
			return u, true
		}
	}
	return ContextUsage{}, false
}

// ParseContextUsageLine extracts a ContextUsage sample from a single JSONL transcript line.
func ParseContextUsageLine(tool string, line []byte, windowLookup func(model string) int64) (ContextUsage, bool) {
	if len(line) == 0 {
		return ContextUsage{}, false
	}
	var (
		u  ContextUsage
		ok bool
	)
	switch Tool(tool) {
	case "claude":
		u, ok = parseClaudeContextUsage(line)
	case "codex":
		u, ok = parseCodexContextUsage(line)
	case "antigravity":
		u, ok = parseAntigravityContextUsage(line)
	case "omp", "pi":
		u, ok = parseOmpContextUsage(line)
	default:
		return ContextUsage{}, false
	}
	if !ok || u.UsedTokens <= 0 {
		return ContextUsage{}, false
	}
	if u.WindowTokens <= 0 {
		if windowLookup != nil {
			u.WindowTokens = windowLookup(u.Model)
		}
		if u.WindowTokens <= 0 {
			u.WindowTokens = DefaultContextWindow(u.Model)
		}
	}
	if u.WindowTokens > 0 {
		u.Percent = min(100, (float64(u.UsedTokens)*100)/float64(u.WindowTokens))
	}
	return u, true
}

func parseClaudeContextUsage(line []byte) (ContextUsage, bool) {
	if !bytes.Contains(line, []byte(`"usage"`)) {
		return ContextUsage{}, false
	}
	var l struct {
		Type    string    `json:"type"`
		At      time.Time `json:"timestamp"`
		Message struct {
			Model string `json:"model"`
			Usage struct {
				InputTokens              int64 `json:"input_tokens"`
				CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
				CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
				OutputTokens             int64 `json:"output_tokens"`
			} `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &l) != nil || l.Type != "assistant" {
		return ContextUsage{}, false
	}
	used := l.Message.Usage.InputTokens + l.Message.Usage.CacheCreationInputTokens + l.Message.Usage.CacheReadInputTokens
	if used <= 0 {
		return ContextUsage{}, false
	}
	return ContextUsage{
		Model:        l.Message.Model,
		UsedTokens:   used,
		OutputTokens: l.Message.Usage.OutputTokens,
		UpdatedAt:    l.At,
	}, true
}

func parseCodexContextUsage(line []byte) (ContextUsage, bool) {
	if !bytes.Contains(line, []byte(`"token_count"`)) {
		return ContextUsage{}, false
	}
	var l struct {
		Type    string    `json:"type"`
		At      time.Time `json:"timestamp"`
		Payload struct {
			Type string `json:"type"`
			Info struct {
				ModelContextWindow int64 `json:"model_context_window"`
				LastTokenUsage     struct {
					InputTokens  int64 `json:"input_tokens"`
					OutputTokens int64 `json:"output_tokens"`
				} `json:"last_token_usage"`
			} `json:"info"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &l) != nil || l.Type != "event_msg" || l.Payload.Type != "token_count" {
		return ContextUsage{}, false
	}
	used := l.Payload.Info.LastTokenUsage.InputTokens
	if used <= 0 {
		return ContextUsage{}, false
	}
	return ContextUsage{
		Model:        "codex",
		UsedTokens:   used,
		OutputTokens: l.Payload.Info.LastTokenUsage.OutputTokens,
		WindowTokens: l.Payload.Info.ModelContextWindow,
		UpdatedAt:    l.At,
	}, true
}

func parseAntigravityContextUsage(line []byte) (ContextUsage, bool) {
	if !bytes.Contains(line, []byte(`"input_tokens"`)) {
		return ContextUsage{}, false
	}
	var l struct {
		Type            string    `json:"type"`
		At              time.Time `json:"created_at"`
		Model           string    `json:"model"`
		InputTokens     int64     `json:"input_tokens"`
		CacheReadTokens int64     `json:"cache_read_tokens"`
		OutputTokens    int64     `json:"output_tokens"`
	}
	if json.Unmarshal(line, &l) != nil || l.Type != "PLANNER_RESPONSE" {
		return ContextUsage{}, false
	}
	used := l.InputTokens + l.CacheReadTokens
	if used <= 0 {
		return ContextUsage{}, false
	}
	return ContextUsage{
		Model:        l.Model,
		UsedTokens:   used,
		OutputTokens: l.OutputTokens,
		UpdatedAt:    l.At,
	}, true
}

func parseOmpContextUsage(line []byte) (ContextUsage, bool) {
	if !bytes.Contains(line, []byte(`"usage"`)) {
		return ContextUsage{}, false
	}
	var l struct {
		At      time.Time `json:"timestamp"`
		Message struct {
			Model string `json:"model"`
			Usage struct {
				Input       int64 `json:"input"`
				InputTokens int64 `json:"input_tokens"`
				CacheRead   int64 `json:"cacheRead"`
				CacheWrite  int64 `json:"cacheWrite"`
				Output      int64 `json:"output"`
				OutputToks  int64 `json:"output_tokens"`
			} `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &l) != nil {
		return ContextUsage{}, false
	}
	inTok := max(l.Message.Usage.Input, l.Message.Usage.InputTokens)
	used := inTok + l.Message.Usage.CacheRead + l.Message.Usage.CacheWrite
	if used <= 0 {
		return ContextUsage{}, false
	}
	return ContextUsage{
		Model:        l.Message.Model,
		UsedTokens:   used,
		OutputTokens: max(l.Message.Usage.Output, l.Message.Usage.OutputToks),
		UpdatedAt:    l.At,
	}, true
}
