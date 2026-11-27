IMAGE ?= 172.16.1.6:3000/academy/server:latest
CONTAINER_CLI ?= podman

.PHONY: test build image push deploy migrate sync seed

test:
	go vet ./... && go test -race ./...
	cd web && npm run check && npm run build

build:
	cd web && npm run build
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/academy-server ./cmd/server

image:
	$(CONTAINER_CLI) build -f Containerfile -t $(IMAGE) .

push:
	$(CONTAINER_CLI) push --tls-verify=false $(IMAGE)

deploy:
	nomad job run deploy/nomad/academy-pg.nomad.hcl
	nomad job run deploy/nomad/academy-server.nomad.hcl

migrate:
	go run ./cmd/server migrate up

sync:
	go run ./cmd/server sync --dir ./testdata/content

seed:
	go run ./cmd/server seed
