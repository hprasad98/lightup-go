# 0001. Record decisions in `docs/decisions/`

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

Decisions about this project were made in conversation and in commit messages, and were hard to find later.
Contributors, including AI coding agents, need the reasons behind the current setup before changing it.

## Decision

Each decision that affects structure, tooling, public API, security or release gets a short numbered record in `docs/decisions/`, using [template.md](template.md).
The index in [README.md](README.md) lists them all.

## Consequences

- A change that reverses a decision needs a new record.
- [AGENTS.md](../../AGENTS.md) points agents here and requires them to add records.
