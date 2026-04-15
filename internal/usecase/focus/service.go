package focusuc

import (
	"context"
	"strings"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/domain/options"
)

// Request contains inputs for focus usecase execution.
type Request struct {
	Paths  []string
	Scope  string
	Verify bool
}

// Service orchestrates sparse focus intent validation and planning.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Execute(_ context.Context, _ string, flags options.Global, request Request) (map[string]any, error) {
	normalized := normalizePaths(request.Paths)
	if len(normalized) == 0 {
		return nil, apperr.New(
			apperr.KindInvalidUsage,
			"at least one path is required",
			"Pass --paths with a comma-separated list.",
		)
	}

	scope := request.Scope
	if scope == "" {
		scope = "build"
	}

	data := map[string]any{
		"requested_paths": normalized,
		"expanded_paths":  normalized,
		"dep_scope":       scope,
		"verify_only":     request.Verify,
	}

	if request.Verify {
		data["unresolved_local_references"] = []string{}
		data["changed"] = false
		return data, nil
	}

	if flags.DryRun {
		data["changed"] = false
		return data, nil
	}

	data["changed"] = false
	data["status"] = "scaffold"
	return data, nil
}

func normalizePaths(input []string) []string {
	seen := map[string]struct{}{}
	paths := make([]string, 0, len(input))
	for _, raw := range input {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		paths = append(paths, trimmed)
	}
	return paths
}
