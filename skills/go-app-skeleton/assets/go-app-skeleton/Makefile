PROTO_DIR ?= pkg/grpc
PROTOC ?= protoc
PROTO_FILES := $(sort $(shell find $(PROTO_DIR) -type f -name '*.proto' 2>/dev/null))

.PHONY: fmt lint proto

fmt:
	golangci-lint fmt

lint:
	golangci-lint run ./...
	golangci-lint fmt --diff

proto:
	@test -n "$(PROTO_FILES)" || { echo "No .proto files found in $(PROTO_DIR)" >&2; exit 1; }
	$(PROTOC) -I . --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative $(PROTO_FILES)
