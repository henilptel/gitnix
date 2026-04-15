package apperr

import "testing"

func TestExitCodeMapping(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "invalid usage", err: New(KindInvalidUsage, "bad", "fix"), want: 2},
		{name: "precondition", err: New(KindPrecondition, "bad", "fix"), want: 3},
		{name: "network", err: New(KindNetworkAuth, "bad", "fix"), want: 4},
		{name: "git", err: New(KindGitFailure, "bad", "fix"), want: 5},
		{name: "txn", err: New(KindInterruptedTxn, "bad", "fix"), want: 6},
		{name: "internal", err: New(KindInternal, "bad", "fix"), want: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ExitCode(tc.err)
			if got != tc.want {
				t.Fatalf("expected exit code %d, got %d", tc.want, got)
			}
		})
	}
}
