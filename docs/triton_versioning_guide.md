# Guide: Managing Triton Versions & Proto Generation

This guide explains how to ensure compatibility between your Go client, the generated Protobuf code, and the specific version of NVIDIA Triton Inference Server you are deploying.

## 1. Understanding Triton Versioning

NVIDIA Triton uses a YY.MM versioning scheme (e.g., `23.04` released in April 2023).

- **Docker Image**: `nvcr.io/nvidia/tritonserver:23.04-py3`
- **GitHub Tags**: The corresponding Git tag in NVIDIA repositories is usually prefixed with `r` (e.g., `r23.04`).

## 2. Installing a Specific Server Version

To run a specific version of the server, simply update your `docker-compose.yml`:

```yaml
services:
  triton:
    image: nvcr.io/nvidia/tritonserver:23.10-py3 # Change tag here
    # ...
```

## 3. Synchronizing Protobuf Files

The Go client interacts with Triton via gRPC. The API definition lives in `.proto` files in the [triton-inference-server/common](https://github.com/triton-inference-server/common) repository.

**Crucial**: You must generate Go code from the `.proto` files that match your server version to guarantee compatibility.

### Using the Helper Script

We have provided a script to automate fetching and regeneration.

**Usage:**
```bash
# ./scripts/fetch_triton_version.sh <release-tag>
./scripts/fetch_triton_version.sh r23.10
```

This script will:
1. Download `grpc_service.proto`, `model_config.proto`, and `health.proto` from the specified tag of the `common` repo.
2. Inject the necessary Go package options.
3. Run `protoc` to regenerate the Go code in `pkg/grpc`.

### Manual Steps (If script fails)

1. **Identify the Tag**: For server `23.10`, use tag `r23.10`.
2. **Download URLs**:
   - `https://raw.githubusercontent.com/triton-inference-server/common/r23.10/protobuf/grpc_service.proto`
   - `https://raw.githubusercontent.com/triton-inference-server/common/r23.10/protobuf/model_config.proto`
   - `https://raw.githubusercontent.com/triton-inference-server/common/r23.10/protobuf/health.proto`
3. **Save**: Overwrite files in `pkg/proto/`.
4. **Modify**: You *must* add `option go_package = ...` to the `.proto` files before generating, or `protoc` will fail/complain.
5. **Generate**:
   ```bash
   protoc \
     --go_out=. --go_opt=module=github.com/nurbol/triton-inference-service \
     --go-grpc_out=. --go-grpc_opt=module=github.com/nurbol/triton-inference-service \
     -I pkg/proto \
     pkg/proto/*.proto
   ```

## 4. Troubleshooting Compatibility

- **"Unimplemented" Errors**: Often means your generated client is newer than the server, or vice versa (rare, but APIs do change).
- **"Tensor Not Found"**: Make sure the input naming convention in your Go code (`handleYOLOInference`) matches exactly what `protoc` generated and what your model expects.
- **Breaking Changes**: Major version bumps or large gaps (e.g., 21.xx to 24.xx) might introduce breaking changes in `ModelInferRequest` fields. Always regenerate protos when upgrading the server.
