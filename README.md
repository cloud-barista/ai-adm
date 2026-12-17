<p align="left"><b>English</b> | <a href="README.ko.md">한국어</a></p>

# ai-adm

> **Prototype (PoC) stage**: this code is a first-year prototype of [AI-MCMP](https://github.com/cloud-barista/ai-mcmp). Features, commands and settings may change.

Admin CLI for AI-MCMP, developed by the AI-MCMP community AI-ADM framework team. The command is `aimcmp`.

`aimcmp` installs, checks and removes AI-MCMP components on one host with Docker Compose. It currently manages [AI-Web](https://github.com/cloud-barista/ai-ui/tree/main/ai-web) (the integrated portal), [AI-API](https://github.com/cloud-barista/ai-ui/tree/main/ai-api) (the open API Facade) and the [Keycloak](https://github.com/keycloak/keycloak) that authenticates them. Other components are added by extending the service list.

## Commands

| Command | What it does |
| --- | --- |
| `aimcmp install` | Checks the host, starts the components and waits until every service is healthy (`--timeout`, default 300 s). Safe to run again; it also applies edits made to the `.env`. |
| `aimcmp status` | Shows the state, health and readiness of each service and the portal and Keycloak addresses. `-o json` is for scripts. Exit code 1 when a service is not ready. |
| `aimcmp uninstall` | Removes the containers and the network and keeps the data. `--purge` also deletes the volumes (the Keycloak database) after a confirmation; `--yes` skips it. |
| `aimcmp credentials` | Shows the portal and Keycloak addresses and the admin account. The password is printed only with `--reveal`. |
| `aimcmp admin set-password --password-stdin` | Changes the Keycloak admin password (console and portal administrator) and records it in the `.env`. The new password is read from standard input. The services must be running. |
| `aimcmp images list` | Lists the required images and whether Docker already holds them. |
| `aimcmp images load <file-or-dir>...` | Loads image archives made with `docker save` (`.tar`, `.tar.gz`, `.tgz`). |

Global flags: `--dir` (work directory, default `~/.aimcmp`) and `-o table|json`.

Exit codes: `0` success, `1` failure or a service that is not ready, `2` the request cannot be carried out (Docker missing, image not loaded, nothing installed, and so on).

## Requirements

- Docker Engine with Compose v2 (`docker compose`).
- The two AI-MCMP images (`ai-api`, `ai-web`) must already be in the local Docker. There is no registry, so they are not pulled (`pull_policy: never`); move them with `docker save` and load them with `aimcmp images load`.
- The two public images (PostgreSQL, Keycloak) are pinned to exact versions and pulled by `aimcmp install` when Docker does not have them. A host without internet access loads them the same way as the AI-MCMP images.
- The work directory must be visible to the Docker engine. With Colima or Docker Desktop, use a path under your home directory; otherwise `aimcmp install` stops with a message.

| Service | Default image |
| --- | --- |
| keycloak-db | `postgres:16.16-alpine` |
| keycloak | `quay.io/keycloak/keycloak:26.8.3` |
| ai-api | `ai-api:local` |
| ai-web | `ai-web:local` |

Build `ai-api` and `ai-web` from the Dockerfiles in [ai-ui](https://github.com/cloud-barista/ai-ui), for example `docker build -t ai-api:local ai-api`.

`aimcmp install` checks the AI-MCMP images first. If one is missing it stops before starting anything and exits with code `2`; `aimcmp images list` shows which one. Get the images into Docker in one of these ways:

- On a host with internet access: the public images are pulled by `aimcmp install`; only `docker build` the two AI-MCMP images from a clone of ai-ui.
- On a host without internet access: build on another machine (add `--platform linux/amd64` or `linux/arm64` to match the target), run `docker save <images> | gzip > aimcmp-images.tgz`, copy the file and run `aimcmp images load aimcmp-images.tgz`. The target needs neither the ai-ui repository nor Go; the `aimcmp` binary carries the compose file, the realm and the sign-in theme.

To reach a remote host from a browser, forward both ports so the addresses stay `localhost`: `ssh -N -L 8080:localhost:8080 -L 8180:localhost:8180 <user>@<host>`.

### Installing Docker at a fixed version

`aimcmp` was verified with Docker Engine 29.5.2 and Docker Compose 5.4.0 (the `docker compose` plugin, Compose v2 line). On Ubuntu or Debian, add the Docker apt repository (from the [official steps](https://docs.docker.com/engine/install/ubuntu/)) and install fixed versions instead of the latest:

```bash
sudo apt-get update && sudo apt-get install -y ca-certificates curl
sudo install -m 0755 -d /etc/apt/keyrings
. /etc/os-release
sudo curl -fsSL https://download.docker.com/linux/$ID/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/$ID ${UBUNTU_CODENAME:-$VERSION_CODENAME} stable" | sudo tee /etc/apt/sources.list.d/docker.list
sudo apt-get update

apt-cache madison docker-ce | head -5
apt-cache madison docker-compose-plugin | head -5
VER_ENGINE=$(apt-cache madison docker-ce | awk '/29\.5\.2/ {print $3; exit}')
VER_COMPOSE=$(apt-cache madison docker-compose-plugin | awk '/5\.4\.0/ {print $3; exit}')
echo "engine=$VER_ENGINE compose=$VER_COMPOSE"     # both must be non-empty; if not, that version is not offered, so pick another from the list above
sudo apt-get install -y docker-ce=$VER_ENGINE docker-ce-cli=$VER_ENGINE containerd.io docker-buildx-plugin docker-compose-plugin=$VER_COMPOSE
sudo apt-mark hold docker-ce docker-ce-cli docker-compose-plugin
sudo usermod -aG docker $USER      # log in again afterwards
docker version && docker compose version
```

The two `awk` lines pick the version strings that match the tested versions. If a variable is empty, the repository does not offer that version; choose another from the `apt-cache madison` lists and use it instead. A host without internet access needs the `.deb` files for the same versions copied in and installed with `dpkg -i`.

## Quick start

```bash
go build -o bin/aimcmp ./cmd/aimcmp

./bin/aimcmp images load ./images     # if you have image archives; docker load works too
./bin/aimcmp install
./bin/aimcmp status
./bin/aimcmp uninstall                # add --purge to delete the data as well
```

The target host does not need Go. Build the binary on another machine for the target's CPU and copy it over; it carries the compose file, the realm and the sign-in theme:

```bash
make build-linux ARCH=amd64     # or ARCH=arm64; writes bin/aimcmp-linux-amd64
scp bin/aimcmp-linux-amd64 <user>@<host>:~/aimcmp && ssh <user>@<host> chmod +x ~/aimcmp
```

`uname -m` on the target prints `x86_64` for `amd64` and `aarch64` for `arm64`.

Only AI-Web is published on the host (`http://localhost:8080`; Keycloak on `8180`), on `127.0.0.1` so that nothing is reachable from the network. AI-API is reachable from the other containers only.

## Settings

`aimcmp install` writes `<work directory>/.env` once. Passwords are generated, the file mode is `600`, and the file is never overwritten afterwards. Edit it and run `aimcmp install` again to apply a change.

| Key | Meaning |
| --- | --- |
| `MCMP_*_IMAGE` | Image of each service |
| `MCMP_WEB_PORT`, `MCMP_KEYCLOAK_PORT` | Host ports |
| `MCMP_BIND_ADDR` | Address the host ports listen on. The default `127.0.0.1` makes them reachable from the host itself (and through an SSH tunnel) only; `0.0.0.0` opens them to the network, which also needs https and a firewall rule that limits the source. |
| `MCMP_KEYCLOAK_URL` | Address the browser uses for Keycloak. Tokens carry it as their issuer, so on a host reached through an SSH tunnel set it to the tunnel address. |
| `MCMP_WEB_URL` | Address the browser uses for the portal. It is the sign-in redirect target; set it to the tunnel address on a host reached through an SSH tunnel. |
| `MCMP_AUTH_MODE` | `jwt` (default, sign-in required) or `off` (AI-API checks nothing) |
| `MCMP_AIAPI_CLIENT_SECRET` | Generated secret of the `ai-api` Keycloak client; nothing to set by hand |
| `MCMP_KEYCLOAK_ADMIN`, `MCMP_KEYCLOAK_ADMIN_PASSWORD`, `MCMP_KEYCLOAK_DB_PASSWORD` | Keycloak admin and database accounts |
| `MCMP_AIAPI_MODE` | `mock` (saved responses, default), `live` (read only) or `live-write` (creates real VMs, CSP cost) |
| `MCMP_NS_ID`, `MCMP_TB_*`, `MCMP_AIAPP_*` | How AI-API reaches [CB-Tumblebug](https://github.com/cloud-barista/cb-tumblebug) and [AI-App](https://github.com/cloud-barista/ai-app) |

Show the admin password with `aimcmp credentials --reveal`. To choose your own:

```bash
read -rs PW && printf '%s' "$PW" | aimcmp admin set-password --password-stdin
```

The admin and database passwords are read only when Keycloak and its database are first created. Editing them in the `.env` afterwards does not change the running accounts, and a wrong database password stops Keycloak from connecting. To start over with new values, run `aimcmp uninstall --purge` first; this deletes the Keycloak data.

`aimcmp status` never prints a password.

## Keycloak

The `ai-mcmp` realm is imported at the first start. Its roles are `admin`, `operator` and `developer`; its clients are `portal` (authorization code with PKCE), `cli` (device flow; reserved, `aimcmp` does not sign in yet), `ai-api` (service account) and `agent` (service account). Sign-in and admin events are recorded. A Keycloak service counts as healthy only when the realm answers.

The first portal administrator is created in the `ai-mcmp` realm with the same name and password as the Keycloak console administrator (`aimcmp credentials --reveal`); sign in to the portal with it and give other users their roles there.

The `ai-api` client is a service account that AI-API uses to manage roles and users and to read the audit log. Its secret is generated into the `.env` and passed to Keycloak and AI-API by `aimcmp install`; nothing needs to be set up by hand. AI-API checks every request except `/v1/status` for a valid token and the role that allows the route.

The sign-in pages use the `aimcmp` theme (split layout, Korean and English), which `aimcmp install` writes next to the compose file and mounts into Keycloak. The portal sign-in works with the browser at `localhost` over http; on any other address the session cookies need https.

The realm is imported once. `MCMP_WEB_URL` and `MCMP_AIAPI_CLIENT_SECRET` are filled in at that moment, so changing them later needs `aimcmp uninstall --purge` first.

## Layout

```
cmd/aimcmp/            entry point
internal/cmd/          cobra commands (read the options, hand the work to the packages below)
internal/stack/        service list, image defaults, embedded compose and realm files
internal/envfile/      create, read and update the .env
internal/preflight/    checks of Docker, images and the work directory
internal/compose/      docker compose calls
internal/status/       container list to per-service rows
internal/keycloak/     Keycloak admin API calls (admin password change)
internal/runner/       external command interface (replaced by a fake in tests)
```

## Development

```bash
go test ./...
go vet ./...
```

## License

[Apache License 2.0](LICENSE)
