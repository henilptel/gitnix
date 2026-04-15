package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestExecuteNoArgsLaunchesDashboard(t *testing.T) {
	original := runInteractiveDashboard
	called := 0
	runInteractiveDashboard = func(_ *Runtime) error {
		called++
		return nil
	}
	defer func() {
		runInteractiveDashboard = original
	}()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := Execute(context.Background(), "test", []string{}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if called != 1 {
		t.Fatalf("expected dashboard to be launched once, got %d", called)
	}
}

func TestExecuteRootHelpDoesNotLaunchDashboard(t *testing.T) {
	original := runInteractiveDashboard
	called := 0
	runInteractiveDashboard = func(_ *Runtime) error {
		called++
		return nil
	}
	defer func() {
		runInteractiveDashboard = original
	}()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := Execute(context.Background(), "test", []string{"--help"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if called != 0 {
		t.Fatalf("expected dashboard not to be launched, got %d", called)
	}
	if !strings.Contains(stdout.String(), "Usage:") {
		t.Fatalf("expected help output, got: %s", stdout.String())
	}
}

func TestExecuteSubcommandBypassesDashboard(t *testing.T) {
	original := runInteractiveDashboard
	called := 0
	runInteractiveDashboard = func(_ *Runtime) error {
		called++
		return nil
	}
	defer func() {
		runInteractiveDashboard = original
	}()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := Execute(context.Background(), "test", []string{"doctor", "--help"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if called != 0 {
		t.Fatalf("expected dashboard not to be launched, got %d", called)
	}
	if !strings.Contains(stdout.String(), "Run diagnostics and suggest safe remediations") {
		t.Fatalf("unexpected doctor help output: %s", stdout.String())
	}
}

func TestExecuteDashboardFailureReturnsNonZero(t *testing.T) {
	original := runInteractiveDashboard
	runInteractiveDashboard = func(_ *Runtime) error {
		return errors.New("dashboard failed")
	}
	defer func() {
		runInteractiveDashboard = original
	}()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := Execute(context.Background(), "test", []string{}, &stdout, &stderr)

	if code == 0 {
		t.Fatal("expected non-zero exit code when dashboard fails")
	}
	if !strings.Contains(stderr.String(), "dashboard failed") {
		t.Fatalf("expected stderr to include dashboard error, got: %s", stderr.String())
	}
}
