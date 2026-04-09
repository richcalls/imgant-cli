VERSION ?= dev
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w \
  -X github.com/richcalls/imgant-cli/internal/cli.Version=$(VERSION) \
  -X github.com/richcalls/imgant-cli/internal/cli.Commit=$(COMMIT) \
  -X github.com/richcalls/imgant-cli/internal/cli.Date=$(DATE)

.PHONY: build install test tidy clean

build:
	go build -ldflags "$(LDFLAGS)" -o bin/imgant ./cmd/imgant

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/imgant

test:
	go test ./...

tidy:
	go mod tidy

clean:
	rm -rf bin dist
