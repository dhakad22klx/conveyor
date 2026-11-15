# 0001: First migration scope

Status: proposed; technical choices pending discovery.

## Context

Conveyor is a general-purpose database migration project. Its first use case is
moving schema and data from a local Docker SQL database to a managed Google Cloud
database. This iteration is restricted to skeleton and documentation.

## Established scope

- Define one end-to-end migration path before expanding engine coverage.
- Include preflight, data validation, and an explicit cutover/rollback procedure.
- Add no executable migration, Docker deployment, or cloud infrastructure now.

## Proposals and open decisions

| Decision | Current proposal | Needed before implementation |
| --- | --- | --- |
| Source engine | Unspecified | Exact engine, edition, version, and features |
| Destination | Cloud SQL candidate | Compatible managed service and version |
| Schema mapping | Same-engine, preserve supported schema/data | Object inventory and compatibility findings |
| Transfer method | Native consistent export/import | Volume, measured duration, and downtime budget |
| Replication | Defer unless downtime requires it | Supported engine pair, prerequisites, and network route |
| Language/layout | Go-oriented layout, matching existing ignore template | Confirm language, toolchain, and module path |
| Configuration | Illustrative YAML plan | Validate fields and define actual parser/schema |
| Infrastructure | Document requirements first | Target ownership, provisioning tool, region, and budget |

## Consequences

The skeleton intentionally contains no runtime dependencies or runnable commands.
The example configuration is not a supported interface. Cloud SQL and one-time
export/import are proposals, not claims of compatibility or a committed platform.
Update this decision record after completing discovery, before adding tool-specific
implementation or a managed resource definition.
