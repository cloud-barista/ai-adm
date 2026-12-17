# ai-adm

Admin CLI for the AI-MCMP platform. The command is `aimcmp`.

`aimcmp` installs, checks and removes the AI-MCMP stack on one host with Docker Compose. The first version manages the portal (AI-Web), the open API Facade (AI-API) and the Keycloak that will authenticate them. Other components join by being added to the service list.

## Commands

| Command | What it does |
| --- | --- |
| `aimcmp install` | Checks the host, starts the stack and waits until every service is healthy (`--timeout`, default 300 s). Safe to run again; it also applies edits made to the `.env`. |
| `aimcmp status` | One row per service (state, health, ready) and the portal and Keycloak addresses. `-o json` for scripts. Exit code 1 when a service is not ready. |
| `aimcmp uninstall` | Removes the containers and the network and keeps the data. `--purge` also deletes the volumes (the Keycloak database) after a confirmation; `--yes` skips it. |
| `aimcmp credentials` | Shows the portal and Keycloak addresses and the admin account. The password is hidden unless `--reveal` is given. |
| `aimcmp admin set-password --password-stdin` | Changes the Keycloak admin password (the stack must be running) and records it in the `.env`. The new password is read from standard input. |
| `aimcmp images list` | Lists the images the stack needs and whether Docker already holds them. |
| `aimcmp images load <file-or-dir>...` | Loads image archives made with `docker save` (`.tar`, `.tar.gz`, `.tgz`). |

Global flags: `--dir` (work directory, default `~/.aimcmp`) and `-o table|json`.

Exit codes: `0` ok, `1` failure or a service not ready, `2` the request cannot be carried out (Docker missing, image not loaded, nothing installed, ...).

## Requirements

- Docker Engine with Compose v2 (`docker compose`).
- The images must already be in the local Docker. There is no registry yet, so nothing is pulled (`pull_policy: never`). Move them with `docker save` and `aimcmp images load`.
- The work directory must be visible to the Docker engine. With Colima or Docker Desktop that means a path under your home directory; `aimcmp install` stops with a message otherwise.

| Service | Default image |
| --- | --- |
| keycloak-db | `postgres:16-alpine` |
| keycloak | `quay.io/keycloak/keycloak:26.8.3` |
| ai-api | `ai-api:local` |
| ai-web | `ai-web:local` |

`ai-api` and `ai-web` are built from [ai-ui](https://github.com/cloud-barista/ai-ui) (`docker build -t ai-api:local ai-api`).

## Quick start

```bash
go build -o bin/aimcmp ./cmd/aimcmp

./bin/aimcmp images load ./images     # once, or load them with docker load
./bin/aimcmp install
./bin/aimcmp status
./bin/aimcmp uninstall                # add --purge to delete the data as well
```

Only AI-Web is published on the host (`http://localhost:8080`, Keycloak on `8180`). AI-API is reachable from the other containers only.

## Settings

`aimcmp install` writes `<dir>/.env` once, with generated passwords and mode `600`, and never overwrites it. Edit the file and run `aimcmp install` again to apply a change.

| Key | Meaning |
| --- | --- |
| `MCMP_*_IMAGE` | Image of each service |
| `MCMP_WEB_PORT`, `MCMP_KEYCLOAK_PORT` | Host ports |
| `MCMP_KEYCLOAK_URL` | Address the browser uses for Keycloak. Tokens carry it as their issuer, so on a host reached through an SSH tunnel set it to the tunnel address. |
| `MCMP_KEYCLOAK_ADMIN`, `MCMP_KEYCLOAK_ADMIN_PASSWORD`, `MCMP_KEYCLOAK_DB_PASSWORD` | Keycloak admin and database accounts |
| `MCMP_AIAPI_MODE` | `mock` (saved responses, default), `live` (read only) or `live-write` (real VMs, CSP cost) |
| `MCMP_NS_ID`, `MCMP_TB_*`, `MCMP_AIAPP_*` | CB-Tumblebug and AI-App access for AI-API |

The admin and database passwords are generated at the first install. Show the admin password with `aimcmp credentials --reveal`; to choose your own, run:

```bash
read -rs PW && printf '%s' "$PW" | aimcmp admin set-password --password-stdin
```

They are read from the `.env` only when Keycloak and its database are first created. Editing them in the `.env` afterwards does not change the running accounts (and a wrong database password stops Keycloak from connecting). To start over with new values, run `aimcmp uninstall --purge` first; this deletes the Keycloak data.

`aimcmp status` never prints a password; use `aimcmp credentials --reveal`.

## Keycloak

The `ai-mcmp` realm is imported at the first start: roles `admin`, `operator`, `developer`, and the clients `portal` (authorization code with PKCE), `cli` (device flow) and `agent` (service account). A service counts as healthy only when the realm answers.

The portal client's redirect URI is `http://localhost:8080/*` for now.

## Layout

```
cmd/aimcmp/            entry point
internal/cmd/          cobra commands (options in, work delegated)
internal/stack/        service list, image defaults, embedded compose and realm files
internal/envfile/      .env creation and reading
internal/preflight/    Docker, images and work-directory checks
internal/compose/      docker compose calls
internal/status/       container list to per-service rows
internal/runner/       external command interface (faked in tests)
```

## Develop

```bash
go test ./...
go vet ./...
```

## License

Apache License 2.0. See [LICENSE](LICENSE).
