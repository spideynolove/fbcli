COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")

.PHONY: build test test-cover vet clean mocks

build:
	go build -ldflags "-X github.com/spideynolove/fbcli/internal/cli.Version=dev -X github.com/spideynolove/fbcli/internal/cli.Commit=$(COMMIT)" -o bin/fb ./cmd/fb

test:
	go test ./... -short

test-cover:
	go test ./... -cover

vet:
	go vet ./...

clean:
	rm -rf bin/

mocks:
	mockery --config .mockery.yaml
