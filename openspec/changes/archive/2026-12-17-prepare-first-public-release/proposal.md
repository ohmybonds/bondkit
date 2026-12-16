# Proposal

## Why

The first public release needs an auditable source tree, clear usage documentation, and repeatable compatibility checks.

## What Changes

- Document the existing RUB cash-flow API in English, with a Russian README and a tested fictional example.
- Keep the current OpenSpec requirements and change history in English. Exclude local workflow files and private data from the release tree.
- Add a changelog, contribution guidance, a proposed MIT license, and CI for the minimum and current Go versions.
- Verify local consumption from another Go module and prepare the release handoff.

## Capabilities

### New Capabilities

### Modified Capabilities

## Impact

This change updates documentation, developer-facing error text, and repository tooling. Exported Go declarations, error classes and fields, calculations, and dependencies retain their existing contract. Publishing and consumer integration require a separate release decision.
