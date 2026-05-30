# Sample Go Project

A simple Go application demonstrating clean containerized execution, unit testing, and automation via Docker.

## Project Structure

- **[main.go](file:///home/siuyin/exp/junk/main.go)**: The main entry point of the Go application, containing `hello` and `goodbye` greeting functions.
- **[main_test.go](file:///home/siuyin/exp/junk/main_test.go)**: Unit tests that assert stdout behavior for `hello`, `goodbye`, and `main` functions.
- **[math/math.go](file:///home/siuyin/exp/junk/math/math.go)**: A math package implementing `Add` and `Sub` functions.
- **[math/math_test.go](file:///home/siuyin/exp/junk/math/math_test.go)**: Unit tests verifying the functionality of the `math` package.
- **[graph.md](file:///home/siuyin/exp/junk/graph.md)**: Conceptual architecture document detailing a Knowledge Graph for AuthN and AuthZ.
- **[GEMINI.md](file:///home/siuyin/exp/junk/GEMINI.md)**: Configuration and agent instructions for containerized execution and steering.

## Requirements

- [Docker](https://www.docker.com/)

## Commands

All commands are containerized to ensure consistent execution environments without requiring a local Go installation.

### Run the Application

```bash
docker run --rm \
  -u "$(id -u):$(id -g)" \
  -v "$(pwd):/app" \
  -w /app \
  -e GOCACHE=/app/.go_cache \
  golang:1.26 go run main.go
```

**Expected Output:**
```
Greetings Siu Yin
Goodbye Siu Yin
2 + 3 = 5
5 - 3 = 2
```

### Run Tests

```bash
docker run --rm \
  -u "$(id -u):$(id -g)" \
  -v "$(pwd):/app" \
  -w /app \
  -e GOCACHE=/app/.go_cache \
  golang:1.26 go test -v ./...
```

### Tidy Dependencies

```bash
docker run --rm \
  -u "$(id -u):$(id -g)" \
  -v "$(pwd):/app" \
  -w /app \
  -e GOCACHE=/app/.go_cache \
  golang:1.26 go mod tidy
```
