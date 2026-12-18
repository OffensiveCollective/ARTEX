# Feature specification: Report export data integrity

Status: Proposed
Branch: feat/m02-report-export-integrity
Baseline: release/panel at 9544dc8c81f10b376e1341d406814f908774d672
Source item: docs/engineering/backlog.md M02 (report text and evidence integrity)

## Purpose

Keep exported finding reports valid UTF-8, bounded in filename length, and safe to open in spreadsheet tools, without changing any report content or capability.

## Requirements

- FR-001: FindingsCSV prefixes every text cell that starts with = + - @ (after leading whitespace) with a single quote, so spreadsheet tools do not evaluate a finding field as a formula. Numeric ID cells are unchanged.
- FR-002: FindingFilename truncates to at most 120 runes (not bytes) and never cuts a UTF-8 sequence; the result keeps the .md extension and remains path-safe.
- FR-003: Existing report Markdown, CSV headers, sorting and JSON export behaviour are unchanged for ordinary values.

## Acceptance scenarios

- Given a finding whose Name is `=cmd|' /C calc'!A0`, FindingsCSV writes `'=cmd... ` in the name cell.
- Given a finding whose Summary starts with `+` or `@` or `-`, the CSV cell is prefixed with `'`.
- Given a 200-rune CJK title, FindingFilename returns a valid UTF-8 string of at most 120 runes plus `.md`, with no replacement characters.
- Given an ordinary ASCII name, all existing outputs are byte-identical to baseline.

## Out of scope

Any change to report wording, severity logic, evidence capture, network behaviour, targets, or release/deploy. No live or external targets: synthetic fixtures only.

## Validation

go test ./report -race -count=1 (new tests red first, then green); go vet ./...; CI.
