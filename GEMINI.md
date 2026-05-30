# Antigravity Steering Guide

This file provides instructions for Antigravity agents working on this Go project.

## Project Rules
- Use golang image with tag 1.26 to run the application.
- **Safety**: Do not run commands that delete source files or modify Git history unless explicitly requested by the user.

## Go Execution Commands
The agent should use the following commands to interact with this project:

- **Run the application**:
  ```bash
  docker run --rm \
    -u "$(id -u):$(id -g)" \
    -v "$(pwd):/app" \
    -w /app \
    -e GOCACHE=/app/.go_cache \
    golang:1.26 go run main.go
  ```
- **Run tests**:
  ```bash
  docker run --rm \
    -u "$(id -u):$(id -g)" \
    -v "$(pwd):/app" \
    -w /app \
    -e GOCACHE=/app/.go_cache \
    golang:1.26 go test -v ./...
  ```
- **Do not format code**: The agent must not run `go fmt` commands or format Go files automatically.
- **Tidy dependencies**:
  ```bash
  docker run --rm \
    -u "$(id -u):$(id -g)" \
    -v "$(pwd):/app" \
    -w /app \
    -e GOCACHE=/app/.go_cache \
    golang:1.26 go mod tidy
  ```

## Google Cloud Execution Rules
When executing `gcloud` commands, the agent must run them inside a Docker container using the credentials stored in the `gcloud-config` container. Do not run `gcloud` commands directly on the host.

Use the following command format:
```bash
docker run --rm --volumes-from gcloud-config gcr.io/google.com/cloudsdktool/google-cloud-cli:latest gcloud <arguments>
```

## Containerized Tool Execution & Permissions
When the agent needs to run compilers, build tools (like `cargo`, `go`, etc.), or linters:
1. Run them inside their official Docker containers rather than installing them on the host.
2. Preserve current host user permissions on generated artifacts by passing the host user's UID and GID using `-u "$(id -u):$(id -g)"`.
3. Set the tool cache directories (like `CARGO_HOME` or `GOCACHE`) to a subdirectory within the mounted workspace to prevent write permission errors.

**Example for Cargo (Rust):**
```bash
docker run --rm \
  -u "$(id -u):$(id -g)" \
  -v "$(pwd):/app" \
  -w /app \
  -e CARGO_HOME=/app/.cargo_cache \
  rust:latest cargo build
```

**Example for Go:**
```bash
docker run --rm \
  -u "$(id -u):$(id -g)" \
  -v "$(pwd):/app" \
  -w /app \
  -e GOCACHE=/app/.go_cache \
  golang:latest go build
```

**Example for running Go in a container (using golang:1.26):**
```bash
docker run --rm \
  -u "$(id -u):$(id -g)" \
  -v "$(pwd):/app" \
  -w /app \
  -e GOCACHE=/app/.go_cache \
  golang:1.26 go run main.go
```

