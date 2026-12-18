# Feature specification: Report Markdown fence integrity

Status: Proposed
Branch: feat/m02-report-markdown-fences
Baseline: release/panel at 2da913dc42a3c3ee90f492e41f8eb1e6e63d039f
Source item: docs/engineering/backlog.md M02 (report text and evidence integrity)

## Purpose

Prevent finding fields (evidence, PoC, report) from closing a fenced code block or injecting Markdown structure in exported reports.

## Requirements

- FR-001: Report.Markdown and report.FindingsMarkdown/SingleFindingMarkdown render evidence/PoC inside a fence that cannot be closed by the content: the fence uses at least as many backticks as the longest backtick run in the content plus one (minimum 3).
- FR-002: Ordinary content without backticks keeps exactly the current output (fence of 3 backticks).
- FR-003: Heading/list fields (title, goal, name, summary, remark) keep current rendering; no field is dropped or altered.

## Acceptance scenarios

- Given a finding whose Evidence or PoC contains ````` in the middle, the rendered report contains a fence longer than 3 backticks around it and the content is closed only by the matching fence.
- Given a finding filled with ````` at the start and end, the document still opens and closes one code block.
- Given a plain evidence string, output is byte-identical to baseline.

## Out of scope

No change to report wording, data model, export formats, endpoints, network or targets. Synthetic fixtures only.
