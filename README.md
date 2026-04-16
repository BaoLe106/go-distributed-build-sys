# Distributed Build System Prototype (Bazel-inspired)

A Go-based distributed build prototype for C++ projects featuring:

- dependency graph resolution and incremental builds
- content-addressable caching to avoid redundant compilation
- distributed worker nodes with parallel task scheduling
- CI integration for scalable, automated validation

## Architecture

- `cmd/coordinator`: API service that loads the build graph, resolves dependencies, computes action digests, checks cache, and schedules work.
- `cmd/worker`: Stateless worker node that executes compile commands and returns build artifacts.
- `cmd/client`: CLI to trigger remote builds.
- `internal/graph`: Manifest parsing + DAG traversal (dependency resolution).
- `internal/build`: Action fingerprinting for incremental builds.
- `internal/cache`: Content-addressable storage (blob store + action index).
- `internal/scheduler`: Worker selection and remote execution client.

## Build Manifest

The coordinator consumes a project manifest (`examples/cpp-project/build.json`) with targets:

- `name`: target ID
- `deps`: target dependencies
- `sources`: files used in action fingerprinting
- `command` + `args`: compiler command to execute on worker
- `output`: artifact path for caching/materialization
- `workDir`: command working directory

## Run Locally

Start one or more workers:

```bash
go run ./cmd/worker -listen :9091
go run ./cmd/worker -listen :9092
```

Start the coordinator:

```bash
go run ./cmd/coordinator \
  -listen :8080 \
  -manifest examples/cpp-project/build.json \
  -workers http://127.0.0.1:9091,http://127.0.0.1:9092 \
  -parallel 4
```

Trigger a build:

```bash
go run ./cmd/client -coordinator http://127.0.0.1:8080 -target app
```

Re-run the same build to observe cache hits and faster completion.

## Incremental Build + Caching Flow

1. Coordinator computes an action digest from sources, command, args, env, and dependency artifact hashes.
2. If digest exists in CAS action index, artifact is materialized from blob storage (cache hit).
3. On cache miss, coordinator schedules remote execution on a worker.
4. Worker returns artifact bytes; coordinator stores blob by SHA256 and updates action index.

## CI

GitHub Actions (`.github/workflows/ci.yml`) validates:

- gofmt formatting
- unit tests (`go test ./...`)
- binary compilation for coordinator/worker/client

## Notes

- Prototype assumes workers can execute toolchains needed by the manifest command.
- For real deployments, add sandboxing, auth, retries, remote artifact streaming, and persistent distributed metadata storage.
