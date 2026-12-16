# Contributing to BondKit

Use Go 1.23 or later and run these checks from the module root.

```sh
gofmt -l bond cashflow
GOWORK=off go vet ./...
GOWORK=off go test ./...
GOWORK=off go test -race ./...
```

Formatting should produce no file names. Keep examples and fixtures fictional. Review the files you stage for local paths, private holdings, credentials, and generated workspace files.

Write public documentation, OpenSpec artifacts, Go comments and diagnostics, commits, and release notes in English. Keep the Russian README in sync with the English one. Use Russian for discussion and handoffs with the project owner. These conventions also apply to automated contributions.

Update the [cash-flow specification](openspec/specs/bond-cashflow/spec.md) when changing observable behavior. Archived plans are in [OpenSpec change history](openspec/changes/archive). Building and testing the module requires only Go, with a C compiler for the race detector.
