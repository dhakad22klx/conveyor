---
name: git-conventions
description: Apply this repository's branch naming, scoped Conventional Commit messages, and pull request title conventions when preparing Git changes or suggesting PR text.
---

# Git conventions

Use the following types consistently for branch prefixes, commit messages, and
pull request titles:

| Branch prefix | Type | Purpose |
| --- | --- | --- |
| `feat/` | `feat` | New feature |
| `fix/` | `fix` | Bug fix |
| `docs/` | `docs` | Documentation only |
| `refactor/` | `refactor` | Code refactoring with no behavior change |
| `test/` | `test` | Adding or updating tests |
| `chore/` | `chore` | Build, CI, or tooling changes |

## Branches

Name branches `<type>/<short-kebab-case-summary>`, selecting the type for the
overall change. Example: `feat/postgres-source-simulation`.

## Commit messages

Use `<type>(<scope>): <short summary>` for every new commit. Scope is required;
choose the affected component, such as `source`, `migration`, or `agent`.
Use a short imperative summary and one space after the colon.

Examples:

- `feat(source): add PostgreSQL container and initial schema`
- `feat(source): add continuous Go data writer`
- `docs(source): document setup and data loading`
- `fix(migration): preserve numeric precision during export`

When multiple commits are requested, group related changes into meaningful
commits and choose each commit's type based on its own changes.

## Pull requests

Use the same `<type>(<scope>): <short summary>` format for PR titles, including
titles suggested in chat. Describe the complete PR's resulting behavior.

Example: `feat(source): add standalone PostgreSQL migration source`.

In the description, explain the problem and resulting behavior, summarize the
meaningful changes, and report validation and any material limits. Keep the
description focused on the final changes.

Before presenting Git results, check that branch prefixes, commit subjects, and
the PR title follow these conventions.
