# CloudFS

A self-hostable file sync service: keep a folder in sync across your devices, with a backend you own. The same system runs locally (Docker Compose + Garage) or in AWS (S3, RDS, ECS), provisioned with Terraform.

**Status:** Phase 1, Sprint 1 — building the foundations. Not usable yet.

## Docs

- [Design doc](docs/design.md): living document, updated at each sprint review
- [Architecture Decision Records](docs/adr/): why things are the way they are
- [Research spikes](docs/research/): findings that feed the decisions

## Development

Prerequisites:
- [Go](https://go.dev/dl/) 1.27.4 or newer
- [Docker](https://docs.docker.com/get-docker/) for the local stack and integration tests
- [golangci-lint](https://golangci-lint.run/welcome/install/) v2 for `make lint`

| Command | What it does |
|---|---|
| `make build` | Builds `bin/cloudfs` and `bin/cloudfs-server`, stamped with the git version |
| `make test` | Unit tests |
| `make test-integration` | Integration tests against throwaway containers (needs Docker) |
| `make lint` | golangci-lint |
| `make up` / `make down` | Start / stop the local Compose stack |

Layout and library choices: [ADR-0020](docs/adr/0020-repository-layout-and-core-libraries.md). The `spikes/` folders are Sprint 0 experiments, each its own Go module; root builds and tests skip them.

## Self-hosting note

CloudFS is built as a personal, single-user tool. If you run it for other people, you're responsible for your own privacy policy and terms of service for those users.

## License

[MIT](LICENSE)
