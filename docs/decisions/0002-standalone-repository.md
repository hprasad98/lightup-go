# 0002. Standalone repository and module path

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

The project started under a different GitHub account, which the owner can no longer access.
The copy under `hprasad98` was a private fork of it, and GitHub deletes a private fork when access to its parent is removed.
GitHub's "Leave fork network" option is only available for public forks.

## Decision

- The project lives at `github.com/hprasad98/lightup-go` as a standalone repository, not a fork.
- The Go module path, imports, docs and `CODEOWNERS` use `hprasad98`.
- Commit authorship was rewritten to the owner's `hprasad98` identity. Author dates, commit dates and file contents were kept, and checked to be identical before pushing.
- Environment-specific values were removed from the history of the examples: hostnames became `app.example.com`, tokens became placeholders, and IDs became zero UUIDs.

## Consequences

- Commit IDs changed on all branches. Any older clone must be re-cloned, not pulled, so old history is not pushed back.
- Examples read credentials from environment variables. See [.env.example](../../.env.example).
- GitHub may still cache unreachable old commits, which is one reason for [0009](0009-public-release.md).
