# Proposed architecture

Status: design only. No component below is implemented.

## First migration path

```text
Local Docker SQL database
          |
          | engine-native consistent export (candidate)
          v
Protected temporary migration artifact
          |
          | compatible restore/import over an authenticated connection
          v
Managed Google Cloud SQL database
          |
          v
Validation report -> application cutover decision
```

The initial candidate is a one-time, same-engine export/import with a write freeze.
Choose it only if a rehearsal fits the downtime budget. If it does not, assess a
supported managed migration or replication path before implementing the transfer.

Cloud SQL supports MySQL, PostgreSQL, and SQL Server; this does not imply that every
source version or database feature is portable. See the
[Cloud SQL overview](https://docs.cloud.google.com/sql/docs/introduction).
Google's [Database Migration Service compatibility matrix](https://docs.cloud.google.com/database-migration/docs/supported-databases)
is a reference when evaluating a managed transfer path. Eligibility, prerequisites,
and connectivity must be checked for the chosen engine pair.

## Planned responsibilities

| Boundary | Responsibility |
| --- | --- |
| Command entry point | Load a plan, select an operation, report status and exit code |
| Configuration | Validate required fields and resolve secret references |
| Planner/preflight | Inventory, compatibility, connectivity, and target safety checks |
| Engine adapter | Wrap supported native export/import operations |
| Orchestration | Coordinate stages and record sanitized results |
| Validation | Compare schema/data invariants and record discrepancies |

Start with one confirmed engine adapter and one destination. Extract shared
interfaces only when implementation needs them; general-purpose scope does not
require implementing multiple engines now. The proposed Go layout and module path
remain pending decisions.

## Connectivity and credentials

Run the future migration tooling where it can reach both endpoints. A Docker
service name is scoped to its Docker network; host access depends on published
ports. A cloud migration service also needs a supported route to the local source;
it cannot assume access to a developer machine's localhost.

Document the selected route, TLS requirements, and identity in discovery. Use
least-privilege credentials and external secret references. Native tool arguments,
connection strings, logs, and reports must not expose secrets. Keep temporary
exports protected and outside version control, with a defined retention policy.

## Execution and recovery

The planned stages are inventory, preflight, export, import, validate, and cutover.
Cutover is an operator procedure until an application integration is explicitly
designed. A successful import alone does not authorize switching application
traffic.

Record stage results and artifact metadata without storing database contents in
reports. Do not promise automatic resume: restore operations may be partial or
non-idempotent. A failed import should stop and require an explicit recovery plan,
normally recreating a disposable destination before retrying.

Use a fresh, dedicated target database for rehearsal and first import. Existing
destination objects or data must cause preflight to stop unless an explicit,
reviewed replacement/merge strategy is part of the plan. Preserve the original
source and its verified backup through the rollback retention window.
