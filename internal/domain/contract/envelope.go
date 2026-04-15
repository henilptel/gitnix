package contract

import "time"

// Envelope is the stable machine-readable response shape for all commands.
type Envelope struct {
	OK         bool           `json:"ok"`
	Command    string         `json:"command"`
	Version    string         `json:"version"`
	RepoRoot   string         `json:"repo_root"`
	DurationMS int64          `json:"duration_ms"`
	Data       map[string]any `json:"data"`
	Error      *ErrorDetail   `json:"error"`
}

// ErrorDetail contains normalized error metadata for automation consumers.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint"`
}

func Success(command string, version string, repoRoot string, duration time.Duration, data map[string]any) Envelope {
	safeData := data
	if safeData == nil {
		safeData = map[string]any{}
	}

	return Envelope{
		OK:         true,
		Command:    command,
		Version:    version,
		RepoRoot:   repoRoot,
		DurationMS: duration.Milliseconds(),
		Data:       safeData,
		Error:      nil,
	}
}

func Failure(command string, version string, repoRoot string, duration time.Duration, detail ErrorDetail) Envelope {
	return Envelope{
		OK:         false,
		Command:    command,
		Version:    version,
		RepoRoot:   repoRoot,
		DurationMS: duration.Milliseconds(),
		Data:       map[string]any{},
		Error:      &detail,
	}
}
