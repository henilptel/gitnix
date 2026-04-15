package inituc

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gitnix/gitnix/internal/domain/apperr"
	"github.com/gitnix/gitnix/internal/domain/options"
	"github.com/gitnix/gitnix/internal/ports"
)

// Request contains inputs for init usecase execution.
type Request struct {
	RepoURL      string
	Branch       string
	Filter       string
	SingleBranch bool
	Directory    string
	SparsePaths  []string
}

// Service orchestrates the init workflow.
type Service struct {
	git ports.GitRunner
}

func NewService(git ports.GitRunner) *Service {
	return &Service{git: git}
}

func (s *Service) Execute(ctx context.Context, _ string, flags options.Global, request Request) (map[string]any, error) {
	if request.RepoURL == "" {
		return nil, apperr.New(
			apperr.KindInvalidUsage,
			"repo URL is required",
			"Pass --repo for non-interactive usage.",
		)
	}

	branch := request.Branch
	if branch == "" {
		branch = "main"
	}

	filter := request.Filter
	if filter == "" {
		filter = "blob:none"
	}

	planned := fmt.Sprintf(
		"git clone --filter=%s --branch %s %s",
		filter,
		branch,
		request.RepoURL,
	)

	if request.SingleBranch {
		planned += " --single-branch"
	}

	destination := strings.TrimSpace(request.Directory)
	if destination == "" {
		destination = guessDestinationFromRepoURL(request.RepoURL)
	}
	if destination == "" {
		return nil, apperr.New(
			apperr.KindInvalidUsage,
			"unable to resolve destination directory",
			"Pass --dir with a target folder name.",
		)
	}

	normalizedSparsePaths := normalizeSparsePaths(request.SparsePaths)

	data := map[string]any{
		"clone_mode":        "partial+sparse",
		"default_branch":    branch,
		"sparse_paths":      normalizedSparsePaths,
		"planned_clone_cmd": planned + " " + destination,
		"destination":       destination,
	}

	if flags.DryRun {
		data["changed"] = false
		return data, nil
	}

	cloneArgs := []string{"clone", "--filter=" + filter, "--no-checkout", "--branch", branch}
	if request.SingleBranch {
		cloneArgs = append(cloneArgs, "--single-branch")
	}
	cloneArgs = append(cloneArgs, request.RepoURL, destination)

	_, err := s.git.Run(ctx, "", cloneArgs)
	if err != nil {
		return nil, err
	}

	if len(normalizedSparsePaths) > 0 {
		_, err = s.git.Run(ctx, "", []string{"-C", destination, "sparse-checkout", "init", "--cone"})
		if err != nil {
			return nil, err
		}

		setArgs := []string{"-C", destination, "sparse-checkout", "set"}
		setArgs = append(setArgs, normalizedSparsePaths...)
		_, err = s.git.Run(ctx, "", setArgs)
		if err != nil {
			return nil, err
		}
	}

	_, err = s.git.Run(ctx, "", []string{"-C", destination, "checkout", branch})
	if err != nil {
		return nil, err
	}

	versionResult, err := s.git.Run(ctx, "", []string{"--version"})
	if err != nil {
		return nil, err
	}

	data["git_version"] = versionResult.Stdout
	data["changed"] = true
	return data, nil
}

func normalizeSparsePaths(paths []string) []string {
	seen := map[string]struct{}{}
	normalized := make([]string, 0, len(paths))
	for _, path := range paths {
		trimmed := strings.TrimSpace(path)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		normalized = append(normalized, trimmed)
	}
	return normalized
}

func guessDestinationFromRepoURL(repoURL string) string {
	trimmed := strings.TrimSpace(repoURL)
	if trimmed == "" {
		return ""
	}
	base := filepath.Base(trimmed)
	base = strings.TrimSuffix(base, ".git")
	if base == "." || base == string(filepath.Separator) {
		return ""
	}
	return base
}
