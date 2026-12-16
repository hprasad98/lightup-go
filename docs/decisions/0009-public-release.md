# 0009. Public release as a fresh repository

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

The plan is to make the library public once ownership, licensing and other details are settled.
Even after the rewrite in [0002](0002-standalone-repository.md), old commits can stay reachable on GitHub by ID, and the history is long and noisy.
An audit on 2026-12-15 found commit metadata clean, but older file contents still hold the previous module path, and GitHub keeps pull-request refs that only GitHub Support can remove. Rewriting this repository again was rejected in favour of a fresh public repository.

## Decision

Publish a **new public repository with a single clean commit** of the current tree, instead of making this repository public.

Release checklist:

1. ~~CI is green on `main`.~~ Done.
2. ~~A full-history secret scan is clean: `gitleaks git --redact -v`.~~ Done: no leaks across all branches.
3. ~~The license is decided~~ Done: Apache-2.0 ([0008](0008-license.md)).
4. ~~The README states the library is unofficial and not affiliated with or endorsed by Lightup.~~ Done.
5. ~~No customer names, hostnames, IDs or credentials appear in files, examples or docs.~~ Done.
6. ~~`CHANGELOG.md` has a release entry, and a `v0.x.y` tag is pushed.~~ Done: `v0.1.0` on 2026-12-17. The first tag is `v0.1.0`: Go treats `v0` as unstable, which fits an API that still lacks some endpoints. The old untagged `1.0.0` changelog entry was dropped. Moving to `v1` is a separate decision, made once the API is stable; `v2` and later would need a `/v2` module path.

## Consequences

- Public history starts at the first release. The earlier history stays in a private archive repository, `lightup-go-history`.
- The module path stays `github.com/hprasad98/lightup-go`; if the public repository uses another name, update [0002](0002-standalone-repository.md) and the module path together.
