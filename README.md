# Triton Inference Service

A lightweight Go microservice that acts as a middleware/gateway to NVIDIA Triton Inference Server. It handles HTTP requests, transforms data (e.g., image resizing), communicates with Triton via gRPC, and exposes Prometheus metrics.

## Features

- **Protocol Translation**: HTTP JSON/Multipart -> Triton gRPC.
- **Image Preprocessing**: Built-in handler for YOLO-style image resizing and normalization (NCHW).
- **Metrics**: Prometheus metrics for request duration and counts.
- **Health Checks**: Live/Readiness probes for Kubernetes.

## Quick Start

### Prerequisites

- Docker & Docker Compose
- NVIDIA GPU (optional, for GPU inference)
- NVIDIA Container Toolkit (if using GPU)

### Running

1. **Start the Stack**
   ```bash
   docker-compose up --build
   ```
   This starts:
   - `triton_server` (localhost:8000/8001/8002)
   - `inference_service` (localhost:8080)

2. **Setup Models (optional)**
   The `scripts/setup_models.sh` runs automatically or can be run manually to create dummy models for testing.
   ```bash
   ./scripts/setup_models.sh
   ```

### API Endpoints

- **Health**: `GET /health` - Returns 200 OK if connected to Triton.
- **Generic Inference**: `POST /api/v1/inference/generic` - Pass raw Triton JSON request.
- **YOLO Inference**: `POST /api/v1/inference/yolo`
    - Body: Multipart form-data with file field `image`.
    - Resizes image to 640x640, normalizes to [0,1], converts to NCHW `[1, 3, 640, 640]`.

## Configuration

Configuration is loaded from `config/config.yaml`. Values can be overridden by environment variables:

| Config | Env Var | Default |
|--------|---------|---------|
| `triton.url` | `TRITON_URL` | `localhost:8001` |
| `server.port` | `SERVER_PORT` | `8080` |

## Versioning & Upgrades

Using a specific Triton version? See our [Versioning Guide](docs/triton_versioning_guide.md) to ensure your client protos match your server version.

## Development

```bash
# Run tests
go test ./...

# Run locally (requires local Triton or port-forwarding)
go run cmd/server/main.go
```
