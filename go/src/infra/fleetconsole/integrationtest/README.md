## Requirements

All you need is either Docker or Podman installed, with the latter preferred [go/dont-use-docker](go/dont-use-docker)

## Run

Run it simply with `go test ./...` or through your IDE, just like unit tests

## Migrations

Integration tests use reusable containers and an sql migration generated with alembic. To regenerate the migration run

```
alembic upgrade head --sql ./alembic/sql/init.sql
```

Then you will need to terminate the container, as migrations are only run on startup.

This is a temporary solution, which will be replaced when ENT is introduced ([tf/449714249](http://tf/449714249)) and will not require any manual work