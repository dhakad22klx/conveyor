# Source and target inventory

Status: unfilled. Complete this before selecting tools or provisioning resources.
Use redacted identifiers and secret references; never record passwords or row data.

## Local Docker source

| Item | Value |
| --- | --- |
| Database engine, edition, and exact version | TBD |
| Container image and tag/digest | TBD |
| Docker Compose service/container name | TBD |
| Database names and included schemas/tables | TBD |
| Host port and access from the migration runner | TBD |
| Persistent volume and existing backup procedure | TBD |
| Total size, largest tables, and approximate row counts | TBD |
| Character set, collation, and time zone | TBD |
| Extensions, routines, triggers, views, and scheduled jobs | TBD |
| Keys, constraints, indexes, sequences/identity columns | TBD |
| Roles/grants and application connection requirements | TBD |
| Active writers, write rate, and ability to pause writes | TBD |

“SQL” does not identify an engine. Confirm whether this means PostgreSQL, MySQL,
Microsoft SQL Server, or another database before writing engine-specific commands.

## Google Cloud target

| Item | Value |
| --- | --- |
| Managed service, engine, edition, and version | TBD |
| Project, region, and instance identifier | TBD |
| Destination database and schema mapping | TBD |
| Existing instance or new disposable rehearsal target | TBD |
| Compute/storage estimate and spending limit | TBD |
| Network route from migration runner to destination | TBD |
| Auth method, identity, and required permissions | TBD |
| TLS settings and secret reference locations | TBD |
| Backup, recovery, availability, and retention requirements | TBD |
| Unsupported features and required replacements | TBD |

Cloud SQL is a candidate because it manages MySQL, PostgreSQL, and SQL Server.
Confirm the actual engine/version and feature compatibility before choosing it.
See the [Cloud SQL overview](https://docs.cloud.google.com/sql/docs/introduction).

## Migration requirements

| Item | Value |
| --- | --- |
| Migration owner and application cutover owner | TBD |
| One-time copy or continuing replication requirement | TBD |
| Allowed write-freeze and total downtime | TBD |
| Acceptable data loss and recovery time | TBD |
| Data handling, export location, and retention rules | TBD |
| Validation queries and critical application workflows | TBD |
| Cutover success criteria and observation window | TBD |
| Rollback trigger, decision owner, and deadline | TBD |

Exit criteria: the engine pair, migration method, connectivity, access, validation
criteria, and downtime plan are recorded and reviewed. Any unresolved requirement
that affects correctness must be resolved before implementing the transfer path.
