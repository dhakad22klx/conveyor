# Standalone PostgreSQL source

Requires Docker with Compose v2 and Go 1.25 or newer. Compose runs only one
official PostgreSQL 17 container. Run `main.go` separately on your host to insert
10 rows into `public.orders` every second.

From the repository root:

```sh
cd source
docker compose -f compose.yml up -d --wait
go run main.go
```

Press Ctrl+C to stop the Go program; PostgreSQL stays running. The program logs
each committed batch. It exits on connection or insert errors. You can change
the load with `go run main.go -batch-size 50 -interval 2s`.

To start fresh, stop the Go program, then remove this source's existing volume
and recreate the database:

```sh
docker compose down --volumes --remove-orphans
docker compose up -d --wait
go run main.go
```

Ordinary container starts preserve the data volume. The schema in `init.sql`
is created when PostgreSQL initializes an empty volume.

Connect your migration framework using these local development credentials:

```text
postgresql://source:source_password@127.0.0.1:5433/source_db?sslmode=disable
```

From a container on the `conveyor-source_default` network, use `postgres:5432`.

The Go program uses the connection above by default. Set `DATABASE_URL` to use a
different PostgreSQL connection.

Inspect rows from another terminal:

```sh
cd source
docker compose exec postgres psql -U source -d source_db -c 'SELECT count(*) FROM orders'
docker compose exec postgres psql -U source -d source_db
```

Stop the source:

```sh
docker compose down
```
