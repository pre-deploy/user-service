build:
	go build cmd/app/main.go

migration-hash:
	atlas migrate hash --env local -c file://internal/storage/postgres/atlas.hcl

# make migration name=something
migration:
	atlas migrate diff $(or $(name),default) --env local -c file://internal/storage/postgres/atlas.hcl
	sqlc generate

migration-status:
	atlas migrate status --env local -c file://internal/storage/postgres/atlas.hcl
migration-apply:
	atlas migrate apply --env local -c file://internal/storage/postgres/atlas.hcl
migration-down:
	atlas migrate down --env local -c file://internal/storage/postgres/atlas.hcl
