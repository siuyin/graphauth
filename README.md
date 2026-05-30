# Project Overview

This repository provides a **sample Go application** and a **content‑aware Knowledge Graph** for authentication (AuthN) and authorization (AuthZ) in multi‑tenant document repositories.

## Contents

- **main.go** – Simple Go program that demonstrates basic greeting functions and examples of the `Add`/`Sub` math utilities.
- **main_test.go** – Unit tests for the Go code.
- **math/** – A small package implementing `Add` and `Sub` functions.
- **graph.md** – Detailed design of the Knowledge Graph, including:
  - Nodes & edges for identities, groups, tenants, resources, sensitivity labels, and entities.
  - Functions for repository scanning, content‑aware classification, multi‑tenant partitioning, and graph synchronization.
  - Guard‑rail hooks (`before‑agent` and `after‑agent`) that enforce ACLs and prevent data leakage.

> **Note:** The full technical specification of the Knowledge Graph (data model, ingestion pipelines, query APIs, and guard‑rail hooks) is documented in **[graph.md](file:///home/siuyin/exp/junk/graph.md)**. This README intentionally provides only a high‑level overview to avoid duplication.

## Getting Started

1. **Run the Go program**
   ```bash
   docker run --rm \
     -u "$(id -u):$(id -g)" \
     -v "$(pwd):/app" \
     -w /app \
     -e GOCACHE=/app/.go_cache \
     golang:1.26 go run main.go
   ```
2. **Run the tests**
   ```bash
   docker run --rm \
     -u "$(id -u):$(id -g)" \
     -v "$(pwd):/app" \
     -w /app \
     -e GOCACHE=/app/.go_cache \
     golang:1.26 go test -v ./...
   ```
3. **Explore the Knowledge Graph**
   Review the design in `graph.md` and implement the described functions in your preferred graph store (Neo4j, JanusGraph, Dgraph, etc.).

## License

This sample code is provided under the MIT License.
