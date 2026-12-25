package widgets

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/martino-vigiani/tiny/internal/spec"
)

func searchStep() spec.Step {
	return spec.Step{
		Type:    spec.TypeSearch,
		Key:     "find",
		Title:   "Search a fruit",
		Options: []string{"Apple", "Apricot", "Banana", "Cherry"},
	}
}

func TestSearchHappyPath(t *testing.T) {
	env, _ := menuTestEnv("ap\n2\n")
	got, err := RunStep(context.Background(), searchStep(), env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Apricot" {
		t.Fatalf("got %q, want %q", got, "Apricot")
	}
}

func TestSearchEmptySelectsFirst(t *testing.T) {
	env, _ := menuTestEnv("ap\n\n")
	got, err := searchWidget{}.Run(context.Background(), searchStep(), env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Apple" {
		t.Fatalf("got %q, want %q", got, "Apple")
	}
}

func TestSearchDefaultAmongMatches(t *testing.T) {
	step := searchStep()
	step.Default = "Apricot"
	env, _ := menuTestEnv("ap\n\n")
	got, err := searchWidget{}.Run(context.Background(), step, env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Apricot" {
		t.Fatalf("got %q, want %q", got, "Apricot")
	}
}

func TestSearchNoMatchRetries(t *testing.T) {
	env, buf := menuTestEnv("zzz\nap\n1\n")
	got, err := searchWidget{}.Run(context.Background(), searchStep(), env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Apple" {
		t.Fatalf("got %q, want %q", got, "Apple")
	}
	if !strings.Contains(buf.String(), "No matches") {
		t.Fatalf("expected no-match message, got output %q", buf.String())
	}
}

func TestSearchByNumber(t *testing.T) {
	env, _ := menuTestEnv("a\n3\n")
	got, err := searchWidget{}.Run(context.Background(), searchStep(), env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Banana" {
		t.Fatalf("got %q, want %q", got, "Banana")
	}
}

func TestSearchInvalidSelectionRetries(t *testing.T) {
	env, buf := menuTestEnv("a\n9\n3\n")
	got, err := searchWidget{}.Run(context.Background(), searchStep(), env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Banana" {
		t.Fatalf("got %q, want %q", got, "Banana")
	}
	if !strings.Contains(buf.String(), "Invalid choice") {
		t.Fatalf("expected invalid-choice message, got output %q", buf.String())
	}
}

func TestSearchEOF(t *testing.T) {
	env, _ := menuTestEnv("zzz\n")
	got, err := searchWidget{}.Run(context.Background(), searchStep(), env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Fatalf("got %q, want empty string", got)
	}
}

func TestSearchEOFUsesDefault(t *testing.T) {
	step := searchStep()
	step.Default = "Banana"
	env, _ := menuTestEnv("")
	got, err := searchWidget{}.Run(context.Background(), step, env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Banana" {
		t.Fatalf("got %q, want %q", got, "Banana")
	}
}

func TestSearchContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	env, _ := menuTestEnv("a\n")
	_, err := searchWidget{}.Run(ctx, searchStep(), env)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

// The numbered prompt filtered on values only and listed values only, so
// typing the word the live prompt shows answered "No matches".
func TestNumberedFilterUsesLabels(t *testing.T) {
	step := spec.Step{
		Key: "db", Title: "Database",
		Options:      []string{"pg", "pgb", "my"},
		Labels:       []string{"Postgres", "Postgres pool", ""},
		Descriptions: []string{"relational", "", ""},
	}
	for _, tc := range []struct {
		kind     spec.StepType
		match    string
		in, want string
		drawn    string
	}{
		{spec.TypeSearch, "", "postgres\n2\n", "pgb", "1) Postgres  relational"},
		{spec.TypeSearch, "", "pgb\n1\n", "pgb", "1) Postgres pool"},
		{spec.TypeSearch, spec.MatchFuzzy, "pspl\n1\n", "pgb", "1) Postgres pool"},
		{spec.TypeAutocomplete, "", "post\nPostgres pool\n", "pgb", "2) Postgres pool"},
		{spec.TypeAutocomplete, "", "my\n", "my", ""},
		{spec.TypeSelect, spec.MatchSubstring, "pool\n", "pgb", "2) Postgres pool"},
	} {
		s := step
		s.Type, s.Match = tc.kind, tc.match
		env, out := menuTestEnv(tc.in)
		got, err := RunStep(context.Background(), s, env)
		if err != nil {
			t.Fatalf("%s %q: %v", tc.kind, tc.in, err)
		}
		if got != tc.want {
			t.Errorf("%s %q = %q, want %q", tc.kind, tc.in, got, tc.want)
		}
		if !strings.Contains(out.String(), tc.drawn) {
			t.Errorf("%s %q drew %q, want %q in it", tc.kind, tc.in, out.String(), tc.drawn)
		}
	}
}
