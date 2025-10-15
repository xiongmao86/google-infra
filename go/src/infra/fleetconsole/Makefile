# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

MAKEFLAGS += -j4

LOCAL_DB_CONNECTION_URL := pgx://postgres@localhost:5432/postgres
LOCAL_DB_PASSWORD_SECRET := devsecret-text://password
DEV_DB_CONNECTION_URL := pgx://postgres@localhost:5432/console_db
DEV_DB_PASSWORD_SECRET := devsecret-text://"$$(gcloud secrets versions access latest --project="fleet-console-dev" --secret=db-password)"

RUN_EXEC_DB_CONNECTION_VALUE := pgx://postgres@localhost:$$(read -p 'PG PORT: ' port; printf '%s' "$$port")/postgres
RUN_EXEC_DB_PASSWORD_VALUE := devsecret-text://$$(read -s -p 'PG PASS: ' password; printf '%s' "$$password")

.PHONY: default
default: test consoleadmin fleetconsoleserver

.PHONY: fleetconsoleserver
fleetconsoleserver:
	go build -o=fleetconsoleserver ./cmd/fleetconsoleserver

.PHONY: consoleadmin
consoleadmin:
	go build -o=consoleadmin ./cmd/consoleadmin

.PHONY: debug-server
debug-server: fleetconsoleserver.dlv

.PHONY: fleetconsoleserver.dlv
fleetconsoleserver.dlv:
	go build -gcflags="all=-N -l" -o=fleetconsoleserver.dlv ./cmd/fleetconsoleserver

.PHONY: test
test:
	go vet ./...
	go test ./...

.PHONY: lint
lint:
	golangci-lint run --fix ./...

.PHONY: tools
tools:
	go install github.com/cosmtrek/air@v1.51.0

.PHONY: dev
dev: dev-local-db

.PHONY: dev-local-db
dev-local-db: run-hot-local-db

.PHONY: run-hot-local-db
run-hot-local-db:
	air -- -sqldb-connection-url=$(LOCAL_DB_CONNECTION_URL) -sqldb-password-secret=$(LOCAL_DB_PASSWORD_SECRET)

.PHONY: run-hot-dev-db
run-hot-dev-db:
	air -- -sqldb-connection-url=$(DEV_DB_CONNECTION_URL) -sqldb-password-secret='$(DEV_DB_PASSWORD_SECRET)'

.PHONY: build
build: consoleadmin fleetconsoleserver

.PHONY: cache
cache: consoleadmin
	./consoleadmin repopulate-cache -local

# Regenerate protos for Fleet Console Server
.PHONY: gen
gen:
	go generate api/fleetconsolerpc/gen.go
	go generate ./...

.PHONY: run
run:
	go run ./cmd/fleetconsoleserver \
		-sqldb-connection-url=$(RUN_EXEC_DB_CONNECTION_VALUE) \
		-sqldb-password-secret=$(RUN_EXEC_DB_PASSWORD_VALUE)

.PHONY: run-local-db
run-local-db:
	go run ./cmd/fleetconsoleserver \
		-sqldb-connection-url=$(LOCAL_DB_CONNECTION_URL) \
		-sqldb-password-secret=$(LOCAL_DB_PASSWORD_SECRET)

.PHONY: run-dev-db
run-dev-db:
	go run ./cmd/fleetconsoleserver \
		-sqldb-connection-url=$(DEV_DB_CONNECTION_URL) \
		-sqldb-password-secret=$(DEV_DB_PASSWORD_SECRET)

.PHONY: exec
exec:
	./fleetconsoleserver \
		-sqldb-connection-url=$(RUN_EXEC_DB_CONNECTION_VALUE) \
		-sqldb-password-secret=$(RUN_EXEC_DB_PASSWORD_VALUE)

.PHONY: exec-local-db
exec-local-db:
	./fleetconsoleserver \
		-sqldb-connection-url=$(LOCAL_DB_CONNECTION_URL) \
		-sqldb-password-secret=$(LOCAL_DB_PASSWORD_SECRET)

.PHONY: exec-dev-db
exec-dev-db:
	./fleetconsoleserver \
		-sqldb-connection-url=$(DEV_DB_CONNECTION_URL) \
		-sqldb-password-secret=$(DEV_DB_PASSWORD_SECRET)

.PHONY: dlv-exec
dlv-exec: fleetconsoleserver.dlv
	dlv exec ./fleetconsoleserver.dlv -- \
		-sqldb-connection-url=$(RUN_EXEC_DB_CONNECTION_VALUE) \
		-sqldb-password-secret=$(RUN_EXEC_DB_PASSWORD_VALUE)

.PHONY: dlv-exec-local-db
dlv-exec-local-db: fleetconsoleserver.dlv
	dlv exec ./fleetconsoleserver.dlv -- \
		-sqldb-connection-url=$(LOCAL_DB_CONNECTION_URL) \
		-sqldb-password-secret=$(LOCAL_DB_PASSWORD_SECRET)

.PHONY: dlv-exec-dev-db
dlv-exec-dev-db: fleetconsoleserver.dlv
	dlv exec ./fleetconsoleserver.dlv -- \
		-sqldb-connection-url=$(DEV_DB_CONNECTION_URL) \
		-sqldb-password-secret=$(DEV_DB_PASSWORD_SECRET)

.PHONY: clean
clean:
	rm -rf ./tmp
