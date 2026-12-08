GO ?= go
BIN := bin/dijkstra

.PHONY: all fmt-check vet build test cover run clean

all: fmt-check vet test build

# fmt-check fails when any file is not gofmt-formatted. It never rewrites
# files, so CI and local runs report the same violations.
fmt-check:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt required for:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet:
	$(GO) vet ./...

build:
	$(GO) build -o $(BIN) ./cmd/dijkstra

test:
	$(GO) test ./...

cover:
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -func=coverage.out | tail -n 1

run: build
	./$(BIN) -start A -to E -edges "A:B:1,A:C:4,B:C:2,B:D:5,C:D:1,D:E:3"

clean:
	rm -rf bin coverage.out
