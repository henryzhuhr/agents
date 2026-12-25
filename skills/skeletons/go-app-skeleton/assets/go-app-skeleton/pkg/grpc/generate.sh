#!/bin/sh
set -eu

# go generate 在包目录启动。保持描述符中的源文件路径相对模块根目录。
cd ../..
dir=${PROTO_DIR:-pkg/grpc}
compiler=${PROTOC:-protoc}
if [ -z "$(find "$dir" -type f -name '*.proto' -print)" ]; then
    echo "No .proto files found in $dir" >&2
    exit 1
fi

# 只对工具模块关闭工作区，避免使用 PATH 中其他版本的插件。
go_plugin=$(GOWORK=off go -C pkg/grpc/tools tool -n protoc-gen-go)
grpc_plugin=$(GOWORK=off go -C pkg/grpc/tools tool -n protoc-gen-go-grpc)
find "$dir" -type f -name '*.proto' -exec "$compiler" -I . \
    --plugin=protoc-gen-go="$go_plugin" --plugin=protoc-gen-go-grpc="$grpc_plugin" \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative {} +
