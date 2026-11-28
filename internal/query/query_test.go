package query

import (
	"testing"
	"time"

	"github.com/ngutman/esq/internal/config"
)

func TestResolveWindow_FromAndTo(t *testing.T) {
	window, err := ResolveWindow("", "2026-03-26T10:00:00Z", "2026-03-26T11:00:00Z")
	if err != nil {
		t.Fatalf("ResolveWindow: %v", err)
	}
	if got := window.From.Format(time.RFC3339); got != "2026-03-26T10:00:00Z" {
		t.Fatalf("unexpected from: %s", got)
	}
	if got := window.To.Format(time.RFC3339); got != "2026-03-26T11:00:00Z" {
		t.Fatalf("unexpected to: %s", got)
	}
}

func TestBuildIndexPath(t *testing.T) {
	got := BuildIndexPath([]string{" logs-* ", "events-*"}, "/_search")
	want := "/logs-*,events-*/_search"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestMergeIndexPatterns_UsesTargetWhenNoExplicitIndex(t *testing.T) {
	selected := config.SelectedProfile{
		Name: "prod",
		Profile: config.Profile{
			Defaults: config.Defaults{IndexPatterns: []string{"default-*"}},
			Targets: map[string]config.Target{
				"api": {IndexPatterns: []string{"api-*"}},
			},
		},
	}

	patterns, target, err := MergeIndexPatterns(nil, selected, "api")
	if err != nil {
		t.Fatalf("MergeIndexPatterns: %v", err)
	}
	if len(patterns) != 1 || patterns[0] != "api-*" {
		t.Fatalf("unexpected patterns: %#v", patterns)
	}
	if len(target.IndexPatterns) != 1 || target.IndexPatterns[0] != "api-*" {
		t.Fatalf("unexpected target: %#v", target)
	}
}

func TestResolveColumns_DefaultFallbacks(t *testing.T) {
	selected := config.SelectedProfile{Profile: config.Profile{Defaults: config.Defaults{TimeField: "@timestamp"}}}
	columns := ResolveColumns("", selected, config.Target{})
	if len(columns) != 3 {
		t.Fatalf("expected 3 fallback columns, got %#v", columns)
	}
	if columns[0] != "@timestamp" || columns[1] != "level" || columns[2] != "message" {
		t.Fatalf("unexpected columns: %#v", columns)
	}
}

func TestMergeIndexPatterns_UnknownTargetErrors(t *testing.T) {
	selected := config.SelectedProfile{
		Name: "prod",
		Profile: config.Profile{
			Defaults: config.Defaults{IndexPatterns: []string{"default-*"}},
			Targets: map[string]config.Target{
				"api": {IndexPatterns: []string{"api-*"}},
			},
		},
	}

	if _, _, err := MergeIndexPatterns(nil, selected, "nonexistent"); err == nil {
		t.Fatal("expected error for unknown --target")
	}
}

func TestMergeIndexPatterns_ExplicitIndexPreservesTargetMetadata(t *testing.T) {
	selected := config.SelectedProfile{
		Name: "prod",
		Profile: config.Profile{
			Targets: map[string]config.Target{
				"api": {
					IndexPatterns: []string{"api-*"},
					TimeField:     "event_time",
					Query:         "service:api",
					Columns:       []string{"event_time", "msg"},
				},
			},
		},
	}

	patterns, target, err := MergeIndexPatterns([]string{"override-*"}, selected, "api")
	if err != nil {
		t.Fatalf("MergeIndexPatterns: %v", err)
	}
	if len(patterns) != 1 || patterns[0] != "override-*" {
		t.Fatalf("unexpected patterns: %#v", patterns)
	}
	if target.TimeField != "event_time" || target.Query != "service:api" || len(target.Columns) != 2 {
		t.Fatalf("expected target metadata preserved, got %#v", target)
	}
}

func TestResolveWindow_RejectsInvalidBounds(t *testing.T) {
	if _, err := ResolveWindow("", "2026-03-26T12:00:00Z", "2026-03-26T11:00:00Z"); err == nil {
		t.Fatal("expected error when --from is after --to")
	}
	if _, err := ResolveWindow("-5m", "", ""); err == nil {
		t.Fatal("expected error for negative --last")
	}
	if _, err := ResolveWindow("0s", "", ""); err == nil {
		t.Fatal("expected error for zero --last")
	}
}
