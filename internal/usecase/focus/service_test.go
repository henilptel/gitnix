package focusuc

import (
	"context"
	"testing"

	"github.com/gitnix/gitnix/internal/domain/options"
)

func TestExecuteRejectsEmptyPaths(t *testing.T) {
	service := NewService()
	_, err := service.Execute(context.Background(), "", options.Global{}, Request{Paths: []string{}})
	if err == nil {
		t.Fatal("expected error for empty paths")
	}
}

func TestExecuteNormalizesPathsAndDryRun(t *testing.T) {
	service := NewService()
	data, err := service.Execute(context.Background(), "", options.Global{DryRun: true}, Request{
		Paths: []string{" packages/a ", "packages/a", "packages/b"},
		Scope: "build",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expanded, ok := data["expanded_paths"].([]string)
	if !ok {
		t.Fatalf("expected []string expanded_paths, got %T", data["expanded_paths"])
	}
	if len(expanded) != 2 {
		t.Fatalf("expected 2 expanded paths, got %d", len(expanded))
	}
	if changed, ok := data["changed"].(bool); !ok || changed {
		t.Fatalf("expected changed=false, got %#v", data["changed"])
	}
}
