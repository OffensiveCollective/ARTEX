# Drafting a GitHub release description

Use this worksheet for the text readers will see on the release page. Keep unconfirmed details in the draft and mark them unverified. Only a maintainer can [authorize publication](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L10-L12).

## Copy into the editorial draft

> **[Project name and approved version]**
>
> [Exact tag and public link] · [Commit] · [Publication date, once confirmed]
>
> Compared with [previous release and public link], this version [one verified change and its effect on readers].
>
> **Changes.** [For each change, describe the result and cite the public revision or merged PR that documents it.]
>
> **Limitations.** [State what remains unresolved and which claims could not be verified.]
>
> **Credits.** [Include approved public acknowledgements and applicable source notices.]

Remove the prompts before publication. Omit the credits paragraph if there is no public credit to include. Check the [reporter's preference](../SECURITY.md#what-to-expect) and leave private correspondence out of the draft.

## Check the opening sentence

Both historical GitHub descriptions call their version the first release of the fork. The dates below come from the release records. The line numbers refer to the raw `body` field, counting blank lines.

| Display title | Exact tag | Published (UTC) | Description evidence |
| --- | --- | --- | --- |
| ARTEX v1.0.0 | [`1.0.0`](https://api.github.com/repos/OffensiveCollective/ARTEX/git/refs/tags/1.0.0) | 9 Dec 2026 | [Record 475493902, line 3](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/475493902) |
| v1.0.1 | [`v1.0.1`](https://api.github.com/repos/OffensiveCollective/ARTEX/git/refs/tags/v1.0.1) | 10 Dec 2026 | [Record 477084607, line 1](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/477084607) |

The [v1.0.1 changelog](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L7-L10) repeats the later description's claim. A dated summary avoids the ambiguity. For example, “OffensiveCollective published v1.0.1 on 10 December 2026, following ARTEX v1.0.0 on 9 December.”

## Review before sign-off

- Compare the display title, tag and revision separately. The first row shows why copying the title into a tag reference can give the wrong spelling.
- Check every change against the cited revision. Exclude pending proposals and changes beyond the cited revision.
- Use the actual publication date once the record exists. Keep the drafting date in the review notes.
- Record the reviewer, exact draft revision and maintainer decision separately under the [review policy](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/engineering/workflow.md#L13-L20). Preserve earlier release records under the [version policy](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L10).
