# Local Docker to managed Google Cloud migration

Status: planning checklist, not an executable procedure. Add exact engine-specific
commands, owners, and measured thresholds after discovery and implementation.

## 1. Establish readiness

- Complete [discovery](discovery.md) and settle the pending decisions.
- Confirm engine/version compatibility, database objects, and application needs.
- Choose the transfer method, runner location, network route, and credentials.
- Verify the destination identity and ensure the target database is dedicated and
  empty, or document an explicit strategy for existing data.
- Verify a recoverable source backup without changing or removing Docker volumes.
- Set the downtime budget, validation criteria, cutover owner, and rollback trigger.

## 2. Rehearse

- Use synthetic or approved sanitized data and a disposable managed target.
- Check permissions, connectivity, client/server tool compatibility, and capacity.
- Test a consistent export and complete restore, including required schema objects.
- Record export, transfer, import, validation, and application reconnection duration.
- Exercise a failed import, cleanup/retry procedure, and rollback before target writes.
- Confirm the measured downtime fits the budget. Revisit the migration method if
  it does not; do not assume continuous replication is already supported.

## 3. Transfer during the agreed window

- Pause application writes, background workers, scheduled jobs, and other writers.
  Keep the source frozen through validation and the cutover decision.
- Record the freeze time and verify that no writer remains active.
- Create a final engine-consistent export and record its protected location,
  completion status, size, and integrity checksum. An artifact checksum verifies
  transfer integrity; it does not prove database equivalence.
- Import into the confirmed destination and retain native tool errors/status.
- Stop on failures. Treat a partially restored target as incomplete; do not retry
  blindly into it or enable application writes.

This write-freeze sequence applies to the proposed one-time export/import method.
A replication method requires its own catch-up and promotion procedure.

## 4. Validate before cutover

- Compare included databases/schemas and expected tables, views, indexes,
  constraints, routines, triggers, extensions, and grants as applicable.
- Compare exact table row counts against the frozen source and investigate every
  unexplained mismatch, including empty and large tables.
- Verify primary/foreign key invariants, sequences/identity next values, and
  agreed business aggregates. Use deterministic content comparisons for critical
  data with explicit handling of ordering, nulls, numeric types, and time zones.
- Check collation/encoding behavior and document expected platform differences.
- Exercise critical application reads against the destination while writes remain
  disabled. Perform write smoke tests on the rehearsal target; any production
  validation writes need an explicit cleanup and rollback plan.
- Record results and require the agreed acceptance criteria before cutover.

## 5. Cut over and observe

- Take a recoverable destination backup according to the chosen service procedure.
- With writes still paused, update application connection configuration and secrets,
  restart/reconnect clients, and confirm they all point to the destination.
- Record the go/no-go decision and time. Enable destination writes only after
  validation passes and connection checks succeed.
- Observe error rates, application workflows, latency, and resource usage for the
  agreed window. Keep the original source inaccessible to application writers.

## 6. Roll back or close

Before destination writes begin, rollback can redirect clients to the preserved
source, verify their connection settings, and then resume source writes. Record
the failure and retain diagnostics before rebuilding a disposable target.

After destination writes begin, the source is stale. Pause writers and assess the
new data before choosing recovery. Reverting the connection string alone may lose
accepted writes; reconciliation or a separately designed reverse migration is
required unless the owner explicitly accepts the documented loss. No automatic
reverse replication is part of this skeleton.

After the acceptance window, record the outcome, restore normal backup/monitoring
ownership, revoke temporary access, and remove artifacts according to retention
policy. Retire the source only after the agreed rollback window and a separate
decommissioning decision.
