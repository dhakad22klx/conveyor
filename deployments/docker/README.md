# Local Docker fixture (planned)

No Compose file is included until the source engine and version are confirmed.

The future fixture should pin the selected database image, use a named persistent
volume, expose access appropriate to the runner, and define a readiness check.
Keep credentials outside version control. Include deterministic synthetic data for
keys/relationships, nulls, Unicode, timestamps, numeric precision, and empty tables.

Document startup, fixture loading, backup/restore, and explicit cleanup commands.
Keep disposable fixtures distinct from the user's existing database and volumes.
