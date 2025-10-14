# Repository Guidelines

## Project context
- Always read `project.md`for full context.

## Project Structure & Module Organization
- `scalers/keda-gpu-scaler/`: Go external scaler for KEDA; `cmd/main.go` wires the gRPC server, `internal/prom` wraps Prometheus queries, and `internal/scaler` implements the gRPC contract with tests in `server_test.go`.
- `infra/`: Ansible, Terraform, and playbooks used to bootstrap Windows dev hosts and future bare-metal clusters.
- `docs/`: Architecture notes (`stack.md`), decision log, and platform-specific workflows (`windows-dev.md`).
- `scripts/`: Helper automation, including Windows bootstrap (`setup-windows-dev.ps1`).

## Build, Test, and Development Commands
- `go test ./...` (run from `scalers/keda-gpu-scaler/`): executes unit tests for the external scaler.
- `go run ./cmd` (same directory): launches the scaler locally; pass `START_ADDR=:8080` or wrap in your own bootstrap to expose the gRPC endpoint.
- `docker build -t autoscaler:dev .` (in `scalers/keda-gpu-scaler/`): produces the container used in KEDA deployments.
- `kind create cluster --name autoscaler-dev`: spins up a local Kubernetes cluster for dry-run deployments; delete with `kind delete cluster --name autoscaler-dev`.
- `make setup` (inside `infra/playbooks/`): runs the Ansible play that provisions the demo VM; use `make setup-check` for a dry run.

## Coding Style & Naming Conventions
- Go code follows standard `gofmt` (tabs for indentation). Run `gofmt` before committing; avoid non-ASCII unless required.
- Package names stay lowercase (e.g., `prom`, `scaler`); exported symbols use PascalCase, private helpers use camelCase.
- Prefer small, composable functions and early error returns; add brief comments only when the intent is non-obvious.

## Testing Guidelines
- Use Go’s built-in testing (`testing` package). Mirror production scenarios with table-driven tests (`TestXYZ` functions) as in `internal/scaler/server_test.go`.
- When adding new Prometheus metadata or query logic, extend the test tables to cover missing/invalid metadata and PromQL error paths.
- For integration checks, mock Prometheus via httptest servers or docker-compose before touching real GPU nodes.

## Commit & Pull Request Guidelines
- Commits in history are terse, lowercase summaries (`server grpc`, `infra setup`). Match that style: imperative, under ~60 characters.
- Reference issues in the body when applicable and group related file changes in one commit.
- Pull requests should describe the change, note affected components (`scaler`, `infra`), include test output (`go test ./...`), and capture screenshots/log excerpts for infrastructure playbooks when relevant.
- Ensure manifests, scripts, and docs stay in sync; highlight follow-up tasks or TODOs in the PR description if the work is staged.
