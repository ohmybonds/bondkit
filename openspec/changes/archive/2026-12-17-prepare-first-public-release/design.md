# Design

## Context

The cash-flow engine and its acceptance tests are complete. The release tree starts from a Go module without third-party dependencies.

## Goals / Non-Goals

- Make the existing API understandable from its Go documentation, README, and sample output.
- Prepare the files and checks needed for the first release while keeping publication local to the owner workflow.
- Preserve the cash-flow contract. Market data, accrued interest, security selection, and other currencies remain outside this release.

## Decisions

- Keep English as the source language for public materials and provide a Russian README. Use `CONTRIBUTING.md` and the minimal OpenSpec config to record the convention for future changes.
- Use `errors.Is` and `errors.As` as the stable way to classify errors; translate their human-readable messages without changing classes or fields.
- Keep the README snippet synchronized with the Go example through a documentation test. Use fictional issue IDs.
- Test Go 1.23 and the latest stable Go series in read-only CI. Verify a separate consumer against the local module while the tag is unpublished.
- Include the MIT text with an explicit copyright notice placeholder pending owner approval.

## Risks / Trade-offs

- The local consumer check demonstrates the package imports and behavior. The Go proxy, module checksum, documentation index, and hosted CI can only be verified once the owner publishes the relevant artifacts.
- The owner must approve the copyright notice and staged tree before the first push.
