package transcript

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseAndReadContextUsageAcrossHarnesses(t *testing.T) {
	t.Run("claude", func(t *testing.T) {
		line := []byte(`{"type":"assistant","timestamp":"2026-12-31T22:00:00Z","message":{"model":"claude-opus-5-6","usage":{"input_tokens":2,"cache_creation_input_tokens":61560,"cache_read_input_tokens":21338,"output_tokens":20}}}`)
		u, ok := ParseContextUsageLine("claude", line, nil)
		if !ok {
			t.Fatalf("expected claude usage to parse")
		}
		if u.UsedTokens != 82900 || u.WindowTokens != 1_000_000 || u.OutputTokens != 20 {
			t.Fatalf("claude usage = %+v", u)
		}
	})

	t.Run("codex explicit model_context_window", func(t *testing.T) {
		line := []byte(`{"timestamp":"2026-12-31T11:20:06Z","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":35038,"cached_input_tokens":5888,"output_tokens":41},"model_context_window":258400}}}`)
		u, ok := ParseContextUsageLine("codex", line, nil)
		if !ok {
			t.Fatalf("expected codex usage to parse")
		}
		if u.UsedTokens != 35038 || u.WindowTokens != 258400 || u.Percent < 13 || u.Percent > 14 {
			t.Fatalf("codex usage = %+v", u)
		}
	})

	t.Run("antigravity input + cache_read and ReadContextUsage reverse tail", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "transcript_full.jsonl")
		content := `{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"2026-12-31T22:26:45Z","model":"gemini-4-neon-high","input_tokens":40456,"cache_read_tokens":0,"output_tokens":624}` + "\n" +
			`{"step_index":3,"type":"PLANNER_RESPONSE","created_at":"2026-12-31T22:26:53Z","model":"gemini-4-neon-high","input_tokens":3396,"cache_read_tokens":40457,"output_tokens":1661}` + "\n" +
			`{"step_index":4,"type":"USER_INPUT","content":"hi"}` + "\n"
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		u, ok := ReadContextUsage("antigravity", p, 0, nil)
		if !ok {
			t.Fatalf("expected ReadContextUsage to find step 3")
		}
		if u.UsedTokens != 43853 || u.WindowTokens != 1_000_000 {
			t.Fatalf("antigravity usage = %+v", u)
		}
	})

	if got := FormatContextTokens(84200); got != "84k" {
		t.Fatalf("FormatContextTokens(84200) = %q", got)
	}
	if got := FormatContextTokens(1_000_000); got != "1.0M" {
		t.Fatalf("FormatContextTokens(1_000_000) = %q", got)
	}
}
