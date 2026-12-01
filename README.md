
# Friends Portal

A small Go web app that gives friends and family one place to start with my homelab: where to watch, how to request something, whether everything is up, and how to join the Minecraft server.

> **Status:** in progress. Built milestone by milestone while working through *Let's Go* / *Let's Go Further* (Alex Edwards). See [Roadmap](#roadmap).

## What it does


| Section             | Shows                                                                                                  |
| --------------------- | -------------------------------------------------------------------------------------------------------- |
| **Cards**           | Watch (Jellyfin), Request (Seerr) and Music (Navidrome), each linking to the service                   |
| **Status**          | Online / Down for each service, checked in the background every 30 s, with 24 h uptime *(milestone 5)* |
| **Minecraft**       | Server address, online status and player count *(milestone 6)*                                         |
| **Getting started** | Step-by-step setup for new users                                                                       |

It never shows internal details (IPs, ports, error messages), only "Online" or "Down".

## How it works

    browser ──► Caddy (HTTPS, CrowdSec) ──► portal :4000
                                              │
                                              ├─ GET /           home page (server-rendered templates)
                                              ├─ GET /static/    CSS, embedded in the binary
                                              └─ GET /healthz    liveness check for monitoring

    background checker (every 30 s) ──► each service's health URL
                                    └─► results kept in memory, read by the page

- **Go standard library only:** `net/http` routing (Go 1.22+ patterns), `html/template`, `embed`, `log/slog`.
- **Single binary:** templates and CSS are embedded, so it runs from any folder.
- **No database:** status history lives in memory.
- **Server-rendered:** no JavaScript framework, so a strict Content-Security-Policy is possible.

## Run it locally

Requires Go (version in `go.mod`).

~~~bash
git clone https://github.com/marcmoxey/friends-portal.git
cd friends-portal
go run ./cmd/web
~~~

Then open [http://localhost:4000](http://localhost:4000).

~~~bash
curl -i localhost:4000/healthz    # 200 ok
~~~

## Configuration

Settings come from environment variables, so domains and addresses stay out of Git *(milestone 3)*. See `config.example.yml` for the full list.


| Variable                | Example                       | Purpose           |
| ------------------------- | ------------------------------- | ------------------- |
| `PORTAL_ADDR`           | `:4000`                       | Listen address    |
| `PORTAL_WATCH_URL`      | `https://watch.example.com`   | Watch card link   |
| `PORTAL_REQUEST_URL`    | `https://request.example.com` | Request card link |
| `PORTAL_MUSIC_URL`      | `https://music.example.com`   | Music card link   |
| `PORTAL_MINECRAFT_ADDR` | `mc.example.com:25565`        | Minecraft server  |

## Project layout

    assets/
      efs.go               embedded files (//go:embed)
      html/
        base.tmpl.html     layout
        pages/             one template per page
        partials/          reusable pieces (card, status)
      static/css/          stylesheet
    cmd/web/               main package: routes, handlers, template data
    internal/              app packages (status checker, Minecraft ping)
    .github/workflows/     CI

## CI

Every push and pull request to `main` runs:


| Step                  | Catches                                      |
| ----------------------- | ---------------------------------------------- |
| `go mod verify`       | Tampered dependencies                        |
| `go build ./...`      | Compile errors                               |
| `go vet ./...`        | Likely bugs that still compile               |
| `go test -race ./...` | Failing tests and data races                 |
| `govulncheck`         | Known vulnerabilities in Go and dependencies |

## Roadmap

- [X]  1. Project and first routes (`/`, `/healthz`)
- [ ]  2. Templates, partials, static files, embedding
- [ ]  3. Configuration (env vars), structured logging (`slog`), central error handling
- [ ]  4. Middleware: security headers, request logging, panic recovery; server timeouts
- [ ]  5. Background status checker (goroutines, context timeouts, 24 h history)
- [ ]  6. Minecraft status over raw TCP (Server List Ping)
- [ ]  7–9. Tests, graceful shutdown, metrics for Prometheus
- [ ]  10. Docker image, deployed behind Caddy
- [ ]  11. Kubernetes (k3s) with probes and resource limits
- [ ]  12. Stateless status via Prometheus

## Security notes

- Runs behind Caddy (HTTPS) and CrowdSec; the app itself listens on plain HTTP inside the network.
- `html/template` escapes all output, and URLs are checked before rendering.
- No secrets in the repo: real URLs and addresses come from the environment.
- CI fails on known vulnerabilities (`govulncheck`).

## Learning notes

What I learned at each milestone is in [`NOTES.md`](NOTES.md).

Part of my [homelab](https://github.com/marcmoxey/homelab).
