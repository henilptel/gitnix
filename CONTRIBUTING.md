# Contributing

## Prerequisites

1. Go 1.22+
2. Git

## Local Setup

```bash
make tidy
make fmt
make vet
make test
make build
```

## Pull Request Checklist

1. Code follows architecture boundaries from `docs/development.md`.
2. New behavior has tests.
3. Command output contract is preserved.
4. No hidden mutable side effects in command handlers.
5. CI passes on all supported platforms.
