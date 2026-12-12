GOBIN := $(HOME)/go/bin
SQLC := $(GOBIN)/sqlc

.PHONY: all sqlc build run test tidy gen-icons

all: sqlc build

sqlc:
	$(SQLC) generate

build:
	go build ./...

run:
	go run ./cmd/eventally

test:
	go test ./...

tidy:
	go mod tidy

# Regenerate the served Lucide sprite (the curated used-set, ~90 KB) from the
# pinned full source (internal/web/iconsource/lucide.full.svg). Run after
# adding or removing an icon so the served sprite stays current.
gen-icons:
	go run ./cmd/genicons .
