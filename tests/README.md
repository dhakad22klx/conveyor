# Future verification strategy

No application tests exist because this iteration has no runtime implementation.

When implementation begins, cover these behaviors:

- Configuration rejects missing/unsupported engine, destination, and scope values.
- Preflight rejects an incompatible or unintended destination before transfer.
- The chosen engine's synthetic Docker fixture exports/restores schema and data.
- Validation detects missing objects, row/content mismatches, and invalid next IDs.
- Failed native tools produce a failure result without exposing credentials.
- A partial restore stops safely and has a reproducible cleanup/retry procedure.

Cloud integration checks should use a dedicated disposable target, require explicit
environment configuration, and document cleanup and cost. They must not run
against a real workload by default. Rehearsal evidence should include measured
duration, validation outcomes, and the before-writes rollback procedure.
