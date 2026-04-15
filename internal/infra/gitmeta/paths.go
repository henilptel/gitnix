package gitmeta

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gitnix/gitnix/internal/domain/apperr"
)

// ResolveGitCommonDir resolves the common .git metadata directory.
// It supports normal repositories and linked worktrees.
func ResolveGitCommonDir(repoRoot string) (string, error) {
	gitPath := filepath.Join(repoRoot, ".git")
	info, err := os.Stat(gitPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", apperr.New(
				apperr.KindPrecondition,
				"not a git repository",
				"Run this command inside an initialized repository.",
			)
		}
		return "", apperr.Wrap(
			apperr.KindPrecondition,
			"unable to inspect .git path",
			"Verify repository path and permissions.",
			err,
		)
	}

	if info.IsDir() {
		return gitPath, nil
	}

	resolvedGitDir, parseErr := parseGitDirFile(gitPath, repoRoot)
	if parseErr != nil {
		return "", parseErr
	}

	commonDir := resolvedGitDir
	commonDirFile := filepath.Join(resolvedGitDir, "commondir")
	if bytes, readErr := os.ReadFile(commonDirFile); readErr == nil {
		relative := strings.TrimSpace(string(bytes))
		candidate := relative
		if !filepath.IsAbs(candidate) {
			candidate = filepath.Clean(filepath.Join(resolvedGitDir, relative))
		}
		commonDir = candidate
	}

	commonInfo, statErr := os.Stat(commonDir)
	if statErr != nil {
		return "", apperr.Wrap(
			apperr.KindPrecondition,
			"unable to resolve common git directory",
			"Repository metadata appears invalid.",
			statErr,
		)
	}
	if !commonInfo.IsDir() {
		return "", apperr.New(
			apperr.KindPrecondition,
			"invalid common git directory",
			"Repository metadata appears invalid.",
		)
	}

	return commonDir, nil
}

func parseGitDirFile(gitPath string, repoRoot string) (string, error) {
	content, err := os.ReadFile(gitPath)
	if err != nil {
		return "", apperr.Wrap(
			apperr.KindPrecondition,
			"unable to read .git pointer file",
			"Verify repository metadata permissions.",
			err,
		)
	}

	raw := strings.TrimSpace(string(content))
	prefix := "gitdir: "
	if !strings.HasPrefix(strings.ToLower(raw), prefix) {
		return "", apperr.New(
			apperr.KindPrecondition,
			"invalid .git pointer format",
			"Repository metadata appears invalid.",
		)
	}

	gitDir := strings.TrimSpace(raw[len(prefix):])
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Clean(filepath.Join(repoRoot, gitDir))
	}

	info, statErr := os.Stat(gitDir)
	if statErr != nil {
		return "", apperr.Wrap(
			apperr.KindPrecondition,
			"unable to resolve git directory from pointer",
			"Repository metadata appears invalid.",
			statErr,
		)
	}
	if !info.IsDir() {
		return "", apperr.New(
			apperr.KindPrecondition,
			"git pointer did not resolve to a directory",
			"Repository metadata appears invalid.",
		)
	}

	return gitDir, nil
}
