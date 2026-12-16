# 0008. Apache License 2.0

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

`LICENSE` was MIT with the line `Copyright (c) 2024 Lightup`, added in the first commit.
This is an independent, unofficial client library written by its owner, not by Lightup, so that line did not describe who holds the copyright.

Options considered:

| Option | Allows | Good for |
|---|---|---|
| None | nothing without permission | staying private |
| MIT | almost anything, keeping the notice | short and simple |
| Apache-2.0 | like MIT, plus an explicit patent grant and no trademark rights | libraries that companies adopt |

## Decision

License the project under the **Apache License 2.0**.

- `LICENSE` holds the unmodified license text, so GitHub and Go tooling detect it.
- `NOTICE` holds the copyright line: `Copyright 2025 Hari Prasad (https://github.com/hprasad98)`, using the year of the first commit.

## Consequences

- Users get an explicit patent grant; redistributors must keep `LICENSE` and `NOTICE` and mark files they change.
- The license grants no rights to the project name or to Lightup's trademarks.
- The library is modeled on Lightup's Python library [lightctl](https://github.com/lightup-data/lightctl), whose repository is Apache-2.0, so a port is compatible. `NOTICE` credits it. Its `setup.py` metadata says "Proprietary License", which conflicts with its `LICENSE.md`; this project relies on the repository's `LICENSE.md`.
- Adding per-file license headers is optional and not required.
