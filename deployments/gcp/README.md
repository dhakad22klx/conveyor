# Managed Google Cloud destination (planned)

No cloud resources or infrastructure definitions are created by this skeleton.
Cloud SQL is a candidate pending source/target compatibility confirmation.

Before provisioning, record the project, region, engine/version, sizing, budget,
identity/permissions, network route, TLS, secret references, backup/recovery policy,
and resource owner in [discovery](../../docs/discovery.md).

Rehearse with a dedicated disposable database. Document provisioning, connection
verification, cost monitoring, and explicit cleanup once the service and tooling
are selected. Keep credentials, local overrides, plans, and state out of Git.
