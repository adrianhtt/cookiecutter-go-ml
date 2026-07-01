# cookiecutter-go-ml

A [Cookiecutter](https://cookiecutter.readthedocs.io) template for **production ML
model-serving APIs** in **Go** (Fiber). High-throughput, low-footprint serving with
env-based config, bearer-token middleware, liveness/readiness probes, a pluggable
model, a distroless non-root Docker image, a Helm chart with safe placeholders, and
GitHub Actions CI.

## Usage

```bash
pip install cookiecutter
cookiecutter gh:adrianhtt/cookiecutter-go-ml
```

Then:

```bash
cd ml-service
go mod tidy
API_TOKEN=dev-token go run .
go test ./...
```

## What you get

- **Fiber** app with `/health`, `/ready`, and a token-protected `/predict`
- **Env config** (`internal/config`) and **bearer-token middleware** (`internal/middleware`)
- **Pluggable model** (`internal/model`) — swap in ONNX runtime, a linked lib, or a remote server
- **Distroless, non-root Dockerfile** (multi-stage, static binary)
- **Helm chart** with generic placeholders and secret-sourced token
- **GitHub Actions** CI (`go vet` + `go test`)

MIT licensed. Built by Adrian Hartanto as a clean-room reference template.
