APP_PATH := ./cmd/app
REGISTRY ?= docker.io/learngolang

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

export VERSION COMMIT DATE

.PHONY: build-main version ko-push gen-api gen-conv

build-main:
	go build -o main ./cmd/app/
	
version:
	@echo "Version: $(VERSION) | Commit: $(COMMIT) | Date: $(DATE)"

ko-push: 
	KO_DOCKER_REPO=$(REGISTRY) ko build --tags "$(VERSION),$(COMMIT),latest" $(APP_PATH)

# go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen
gen-api:
	go generate ./internal/api/...
gen-conv:
	go generate ./internal/...

.PHONY: migration-hash migration migration-status migration-apply migration-down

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
