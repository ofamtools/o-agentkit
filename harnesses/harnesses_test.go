package harnesses

import (
	"slices"
	"testing"
)

func TestCatalogLoadsAndIncludesPiAndOmp(t *testing.T) {
	all := All()
	if len(all) == 0 {
		t.Fatal("All() returned no harnesses")
	}

	pi, ok := Lookup("pi")
	if !ok {
		t.Fatal("Lookup(\"pi\") not found")
	}
	if pi.Title != "Pi" || pi.Binary != "pi" || !pi.Runnable {
		t.Fatalf("unexpected pi definition: %+v", pi)
	}
	if got := TranscriptFiles("pi"); got != ".pi/agent/sessions/*/*.jsonl" {
		t.Errorf("TranscriptFiles(\"pi\") = %q", got)
	}
	if got := SessionStrategy("pi"); got != "uuid_suffix" {
		t.Errorf("SessionStrategy(\"pi\") = %q", got)
	}

	if _, ok := Lookup("omp"); !ok {
		t.Fatal("Lookup(\"omp\") not found")
	}

	runnableIDs := make([]string, 0, len(all))
	for _, d := range Runnable() {
		runnableIDs = append(runnableIDs, d.ID)
	}
	for _, want := range []string{"claude", "codex", "antigravity", "omp", "pi", "shell"} {
		if !slices.Contains(runnableIDs, want) {
			t.Errorf("Runnable() missing %q: %v", want, runnableIDs)
		}
	}
}
