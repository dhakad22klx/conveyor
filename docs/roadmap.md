# Roadmap

Only phase 0 belongs to this change. Later phases describe future work.

## Phase 0 — Project skeleton (current)

- [x] Describe the local Docker to Google Cloud focus and scope limits.
- [x] Establish documentation and proposed implementation directories.
- [x] Provide discovery, configuration, architecture, and runbook templates.
- [x] Record validation, recovery, and pending design decisions.

## Phase 1 — Confirm the first migration

- [ ] Fill in the source inventory, especially SQL engine and version.
- [ ] Choose managed service/version, region, and a disposable target.
- [ ] Measure data size and define downtime and recovery requirements.
- [ ] Choose native export/import or evaluate a supported managed migration path.
- [ ] Confirm implementation language, module path, and configuration contract.

Exit: one documented engine pair, method, connectivity plan, and acceptance criteria.

## Phase 2 — Implement the smallest complete path

- [ ] Add the application entry point and configuration validation.
- [ ] Add a pinned local Docker fixture with synthetic data for the chosen engine.
- [ ] Implement preflight and native-tool integration for that engine only.
- [ ] Add transfer, error handling, sanitized reports, and explicit retry behavior.
- [ ] Add schema/data validation and relevant automated checks.
- [ ] Document exact local setup and execution commands.

Exit: a reproducible local rehearsal, including a failed import and safe retry.

## Phase 3 — Rehearse on Google Cloud

- [ ] Document or automate provisioning of the chosen disposable destination.
- [ ] Verify connectivity, identity, backups, and target protections.
- [ ] Measure full migration time and validate the restored data and application.
- [ ] Rehearse cutover/rollback and document cost and resource cleanup.

Exit: a reviewed runbook with measured thresholds and evidence from a cloud rehearsal.

## Phase 4 — Migrate the intended workload

- [ ] Complete source backup/restore verification and readiness review.
- [ ] Execute the agreed write freeze, migration, validation, and cutover.
- [ ] Observe the target, close the rollback window, and hand over operations.

Additional engines, cross-engine conversion, continuous replication, and automatic
cutover require separate scope decisions after the first migration works.
