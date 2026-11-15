# Conveyor

A general-purpose database migration framework. The first milestone is migrating
a SQL database running in local Docker to a managed Google Cloud database.

**Status: skeleton and documentation only.** There is no executable application,
database driver, migration command, Docker stack, or cloud provisioning yet.

## Initial scope

- Inventory the local database and assess compatibility with a managed target.
- Plan a same-engine migration of schema and data.
- Define preflight checks, transfer, validation, cutover, and rollback.
- Rehearse with disposable data before migrating a real workload.

The source engine/version and Google Cloud destination are unconfirmed. Cloud SQL
is a candidate; the migration method and downtime budget remain open. Cross-engine
conversion and continuous replication are outside the first implementation unless
discovery establishes a need for them.

## Start here

1. Complete the [source and target inventory](docs/discovery.md).
2. Review the [architecture](docs/architecture.md) and
   [pending decisions](docs/decisions/0001-initial-migration-scope.md).
3. Review the [migration runbook](docs/migration-runbook.md).
4. Use the [roadmap](docs/roadmap.md) to scope the next implementation step.

## Repository layout

```text
cmd/conveyor/       Proposed command entry point; documentation only
internal/          Proposed application boundaries; documentation only
configs/           Illustrative migration configuration
deployments/docker/ Local fixture planning
deployments/gcp/    Managed destination planning
docs/              Discovery, design, runbook, decisions, and roadmap
tests/             Future verification strategy
```

The proposed layout follows the repository's existing Go-oriented ignore file.
The language and Go module path must be confirmed before adding application code.

## Configuration

[configs/migration.example.yaml](configs/migration.example.yaml) describes the
information a future migration plan may need. It is a design example, not an
accepted configuration format. No parser or command consumes it.

Keep credentials, database exports, and migration reports out of version control.
No tools, containers, Google Cloud account, or credentials are required to review
this skeleton. Build and execution instructions will accompany implementation.
