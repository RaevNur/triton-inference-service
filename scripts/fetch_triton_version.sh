#!/bin/bash
set -e

TAG=$1

if [ -z "$TAG" ]; then
    echo "Usage: $0 <release-tag>"
    echo "Example: $0 r23.04"
    echo "Check https://github.com/triton-inference-server/common/tags for available tags."
    exit 1
fi

echo "Fetching Triton protobuf files for tag: $TAG"

BASE_URL="https://raw.githubusercontent.com/triton-inference-server/common/$TAG/protobuf"
PROTO_DIR="pkg/proto"

mkdir -p $PROTO_DIR

# Download files
wget "$BASE_URL/grpc_service.proto" -O "$PROTO_DIR/grpc_service.proto"
wget "$BASE_URL/model_config.proto" -O "$PROTO_DIR/model_config.proto"
wget "$BASE_URL/health.proto" -O "$PROTO_DIR/health.proto"

echo "Injecting Go package options..."

# Helper function to insert go_package option if missing
inject_go_package() {
    FILE=$1
    PACKAGE=$2
    GO_PKG_PATH=$3
    
    # Check if go_package already exists (to avoid duplicate insertion on re-runs if file wasn't overwritten)
    if grep -q "option go_package" "$FILE"; then
        echo "  Skipping injection for $FILE (already exists)"
    else
        # We insert after the 'package [name];' line
        # 'a' command in sed appends after the match
        sed -i "/package $PACKAGE;/a option go_package = \"github.com/nurbol/triton-inference-service/$GO_PKG_PATH\";" "$FILE"
        echo "  Injected $GO_PKG_PATH into $FILE"
    fi
}

inject_go_package "$PROTO_DIR/grpc_service.proto" "inference" "pkg/grpc/inference"
inject_go_package "$PROTO_DIR/model_config.proto" "inference" "pkg/grpc/inference"
inject_go_package "$PROTO_DIR/health.proto" "grpc.health.v1" "pkg/grpc/health"

echo "Regenerating Go code..."

# Ensure we have the tools
if ! command -v protoc &> /dev/null; then
    echo "Error: protoc not found. Please install Protocol Buffers compiler."
    exit 1
fi

if ! command -v protoc-gen-go &> /dev/null; then
    echo "Warning: protoc-gen-go not found in PATH. Attempting to add \$HOME/go/bin to PATH..."
    export PATH=$PATH:$HOME/go/bin
fi

protoc \
  --go_out=. --go_opt=module=github.com/nurbol/triton-inference-service \
  --go-grpc_out=. --go-grpc_opt=module=github.com/nurbol/triton-inference-service \
  -I pkg/proto \
  pkg/proto/*.proto

echo "Done. Code generated in pkg/grpc/"
