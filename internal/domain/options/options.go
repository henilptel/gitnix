package options

// Global contains command-level options available across all subcommands.
type Global struct {
	JSON       bool
	DryRun     bool
	NoColor    bool
	Quiet      bool
	AllowDirty bool
	Debug      bool
}
