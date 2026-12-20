# Fail loudly instead of downloading a newer toolchain if a pin ever requires Go 1.26.
export GOTOOLCHAIN := local

.PHONY: all generate check-generated build test vet command-map

all: build

generate:
	go generate ./...

check-generated: generate
	git diff --exit-code -- internal/mealie
	@test -z "$$(git status --porcelain -- internal/mealie)" || (git status --porcelain -- internal/mealie; exit 1)

build:
	go build -o mealie ./cmd/mealie

vet:
	go vet ./...

test: vet
	go test -race ./...
	python3 scripts/command-map.py --check

command-map:
	python3 scripts/command-map.py
