.PHONY: fmt lint generate proto

fmt:
	golangci-lint fmt

lint:
	golangci-lint run ./...
	golangci-lint fmt --diff

generate:
	go generate ./...

proto:
	go generate ./pkg/grpc
