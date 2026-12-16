# Recording a governance decision

A review answers a question about a particular revision. A policy decision identifies the text that takes effect and who authorized it. Record both when the evidence supports both.

## Worked example from pull request 1

The [review history](https://github.com/OffensiveCollective/ARTEX/pull/1) contains three different review outcomes on three revisions. The final review approved the pull request. The last row shows the documents checked on 15 December 2026. Dates of GitHub events are in UTC.

| Date | Event | Revision | Constitution 1.0.0 | ADR 0001 | Entries in ADR index |
| --- | --- | --- | --- | --- | ---: |
| 10 Dec 2026 | [Changes requested](https://github.com/OffensiveCollective/ARTEX/pull/1#pullrequestreview-6288939922) | `46d445d4` | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/46d445d426576d27f3cb03c7511e7f5fd59d15b1/.specify/memory/constitution.md#L24) | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/46d445d426576d27f3cb03c7511e7f5fd59d15b1/docs/adr/0001-spec-driven-development.md#L3-L4) | [1](https://github.com/OffensiveCollective/ARTEX/blob/46d445d426576d27f3cb03c7511e7f5fd59d15b1/docs/adr/README.md#L3-L5) |
| 10 Dec 2026 | [Comment](https://github.com/OffensiveCollective/ARTEX/pull/1#pullrequestreview-6290057658) | `cb27ab28` | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/cb27ab280354b2d7842a1b11a17730fc3c1f8a8e/.specify/memory/constitution.md#L24) | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/cb27ab280354b2d7842a1b11a17730fc3c1f8a8e/docs/adr/0001-spec-driven-development.md#L3-L4) | [6](https://github.com/OffensiveCollective/ARTEX/blob/cb27ab280354b2d7842a1b11a17730fc3c1f8a8e/docs/adr/README.md#L3-L10) |
| 11 Dec 2026 | [Approval](https://github.com/OffensiveCollective/ARTEX/pull/1#pullrequestreview-6300654211) | `a7598659` | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/a7598659a6df129c5fa9acf45366f0e92e40a698/.specify/memory/constitution.md#L24) | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/a7598659a6df129c5fa9acf45366f0e92e40a698/docs/adr/0001-spec-driven-development.md#L3-L4) | [6](https://github.com/OffensiveCollective/ARTEX/blob/a7598659a6df129c5fa9acf45366f0e92e40a698/docs/adr/README.md#L3-L10) |
| 11 Dec 2026 | [Merge](https://github.com/OffensiveCollective/ARTEX/commit/0ad16030e972400ecd5bd89b31b78d89abe48ec2) | `0ad16030` | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/0ad16030e972400ecd5bd89b31b78d89abe48ec2/.specify/memory/constitution.md#L24) | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/0ad16030e972400ecd5bd89b31b78d89abe48ec2/docs/adr/0001-spec-driven-development.md#L3-L4) | [6](https://github.com/OffensiveCollective/ARTEX/blob/0ad16030e972400ecd5bd89b31b78d89abe48ec2/docs/adr/README.md#L3-L10) |
| 15 Dec 2026 | [Snapshot](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe) | `04ab7bfd` | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.specify/memory/constitution.md#L24) | [Proposed](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/0001-spec-driven-development.md#L3-L4) | [6](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/README.md#L3-L10) |

Five more records appeared in the index between the first two reviews. The [six-entry index](https://github.com/OffensiveCollective/ARTEX/blob/cb27ab280354b2d7842a1b11a17730fc3c1f8a8e/docs/adr/README.md#L5-L10) lists the five additions as recorded and pending review. The [constitution](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.specify/memory/constitution.md#L21-L24) still labels ratification as pending. Separate ratification of that version and acceptance of ADR 0001 remain unverified in this record.

## Recording an amendment

Copy the relevant lines into the public decision record. Cite the revision actually reviewed, even if a newer one exists.

- **Proposal.** Link the exact clause, current version, proposed version, rationale and separate amendment PR.
- **Review.** Record the independent verdict, reviewed commit, date and public review link. Keep a verdict on an earlier draft attached to that draft.
- **Decision.** Record the maintainer's explicit decision, the version covered, the date and a public reference. Leave the decision pending if it cannot be verified.
- **Effective text.** Link the resulting document and any record it supersedes. If the effective date is unknown, mark it unverified.

See the [amendment provision](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.specify/memory/constitution.md#L21-L24), [review responsibilities](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/engineering/workflow.md#L13-L20) and [confidentiality requirements](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L11-L15). Omit private discussions and restricted references.
