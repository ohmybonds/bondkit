# portfolio Specification

## Purpose

Represent a fixed composition of whole bonds independently of schedules so callers can compare purchases against the same starting holdings.

## Requirements

### Requirement: Composition by issue
A portfolio SHALL store one positive signed 64-bit quantity per nonblank issue ID. Empty holdings MUST be valid. Construction SHALL require neither a catalog nor transaction information. Reading quantities, membership, size or a copy of the holdings MUST leave the snapshot unchanged.

#### Scenario: Holdings are isolated
- **WHEN** a caller constructs a portfolio with 10 A and 4 C, then edits the input map and a returned copy
- **THEN** the portfolio still contains two issues, with 10 A, 4 C and zero B
- **AND** membership for B is false

#### Scenario: Invalid holding
- **WHEN** a holding has a blank ID or a nonpositive quantity
- **THEN** construction fails and identifies the invalid input

### Requirement: Independent purchase scenarios
Adding a portfolio SHALL produce a new portfolio containing the sum for each ID. Both operands MUST remain unchanged even if addition fails. Quantity overflow MUST yield an explicit error and no partial composition.

#### Scenario: Compare two purchases
- **WHEN** 29 A and 29 B are added separately to the same portfolio of 10 A and 4 C
- **THEN** the first result holds 39 A and 4 C and the second holds 10 A, 29 B and 4 C
- **AND** neither result changes the baseline or purchase inputs

#### Scenario: Quantity overflow
- **WHEN** one bond is added to an existing holding of 9223372036854775807 of that issue
- **THEN** the addition fails with an overflow error and the original quantity is unchanged

### Requirement: Resolution against a catalog
Both calculations SHALL consider only held IDs. An unresolved holding MUST leave resolved amounts available and produce a missing-issue warning for that ID over the entire requested period. Results, warnings and validation failures MUST be deterministic across input orderings.

#### Scenario: Missing issue alongside a known holding
- **WHEN** a portfolio holds A and B but the catalog contains only A and an unheld C
- **THEN** both calculations retain A, ignore C and mark every requested interval incomplete for missing B
- **AND** the same portfolio can be recalculated against a catalog containing B without rebuilding holdings
