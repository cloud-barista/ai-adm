<p align="left"><a href="README.md">English</a> | <b>한국어</b></p>

# ai-adm

> **프로토타입(PoC) 단계**: 이 코드는 [AI-MCMP](https://github.com/cloud-barista/ai-mcmp) 1차년도 프로토타입입니다. 기능 · 명령 · 설정은 바뀔 수 있습니다.

AI-MCMP 커뮤니티 AI-ADM 프레임워크 팀이 개발하는 AI-MCMP 관리 CLI입니다. 명령 이름은 `aimcmp`입니다.

`aimcmp`는 한 호스트에서 AI-MCMP 구성요소를 Docker Compose로 설치하고, 상태를 확인하고, 제거합니다. 지금은 [AI-Web](https://github.com/cloud-barista/ai-ui/tree/main/ai-web)(통합 활용 포털), [AI-API](https://github.com/cloud-barista/ai-ui/tree/main/ai-api)(개방형 API Facade), 둘의 인증을 맡는 [Keycloak](https://github.com/keycloak/keycloak)을 다룹니다. 다른 구성요소는 서비스 목록에 추가하는 방식으로 늘립니다.

## 명령

| 명령 | 하는 일 |
| --- | --- |
| `aimcmp install` | 호스트를 점검하고 구성요소를 띄운 뒤 모든 서비스가 healthy가 될 때까지 기다립니다(`--timeout`, 기본 300초). 다시 실행해도 안전하며 `.env`에서 고친 값도 반영합니다. |
| `aimcmp status` | 서비스별 상태(state, health, ready)와 포털 · Keycloak 주소를 보여 줍니다. `-o json`은 스크립트용입니다. 준비되지 않은 서비스가 있으면 종료 코드 1입니다. |
| `aimcmp uninstall` | 컨테이너와 네트워크를 지우고 데이터는 남깁니다. `--purge`는 확인을 거쳐 볼륨(Keycloak 데이터베이스)까지 지웁니다. `--yes`는 확인을 건너뜁니다. |
| `aimcmp credentials` | 포털 · Keycloak 주소와 관리자 계정을 보여 줍니다. 비밀번호는 `--reveal`을 줄 때만 출력합니다. |
| `aimcmp admin set-password --password-stdin` | Keycloak 관리자 비밀번호(콘솔 관리자와 포털 관리자)를 바꾸고 `.env`에도 기록합니다. 새 비밀번호는 표준 입력으로 받습니다. 구성요소가 떠 있어야 합니다. |
| `aimcmp images list` | 필요한 이미지와 Docker에 이미 있는지 보여 줍니다. |
| `aimcmp images load <파일 또는 폴더>...` | `docker save`로 만든 이미지 파일(`.tar`, `.tar.gz`, `.tgz`)을 올립니다. |

공통 옵션은 `--dir`(작업 폴더, 기본 `~/.aimcmp`)과 `-o table|json`입니다.

종료 코드는 `0` 성공, `1` 실패 또는 준비되지 않은 서비스, `2` 요청을 수행할 수 없음(Docker 없음, 이미지 없음, 설치되지 않음 등)입니다.

## 준비물

- Compose v2(`docker compose`)가 있는 Docker Engine
- AI-MCMP 이미지 2개(`ai-api`, `ai-web`)는 Docker에 올라와 있어야 합니다. 레지스트리가 없어 내려받지 않고(`pull_policy: never`) `docker save`로 만든 파일을 `aimcmp images load`로 올려 씁니다.
- 공개 이미지 2개(PostgreSQL, Keycloak)는 정확한 버전으로 고정되어 있고, Docker에 없으면 `aimcmp install`이 내려받습니다. 인터넷이 안 되는 호스트에서는 AI-MCMP 이미지와 같은 방법으로 올립니다.
- 작업 폴더를 Docker 엔진이 볼 수 있어야 합니다. Colima나 Docker Desktop에서는 홈 폴더 아래 경로여야 하며, 아니면 `aimcmp install`이 안내와 함께 멈춥니다.

| 서비스 | 기본 이미지 |
| --- | --- |
| keycloak-db | `postgres:16.16-alpine` |
| keycloak | `quay.io/keycloak/keycloak:26.8.3` |
| ai-api | `ai-api:local` |
| ai-web | `ai-web:local` |

`ai-api`와 `ai-web`은 [ai-ui](https://github.com/cloud-barista/ai-ui)의 Dockerfile로 만듭니다(예: `docker build -t ai-api:local ai-api`).

`aimcmp install`은 먼저 AI-MCMP 이미지를 확인합니다. 하나라도 없으면 아무것도 띄우지 않고 종료 코드 `2`로 멈추며, 어떤 이미지가 없는지는 `aimcmp images list`로 봅니다. 이미지를 Docker에 넣는 방법은 둘 중 하나입니다.

- 인터넷이 되는 호스트: 공개 이미지는 `aimcmp install`이 내려받으므로, AI-MCMP 이미지 2개만 ai-ui를 클론해서 `docker build`합니다.
- 인터넷이 안 되는 호스트: 다른 PC에서 빌드하고(대상에 맞춰 `--platform linux/amd64` 또는 `linux/arm64`), `docker save <이미지들> | gzip > aimcmp-images.tgz`로 묶어 옮긴 뒤 `aimcmp images load aimcmp-images.tgz`로 올립니다. 대상에는 ai-ui 저장소도 Go도 필요 없습니다. compose 파일, realm, 로그인 테마는 `aimcmp` 바이너리가 갖고 있습니다.

원격 호스트를 브라우저로 볼 때는 주소가 `localhost`로 유지되도록 두 포트를 함께 전달합니다: `ssh -N -L 8080:localhost:8080 -L 8180:localhost:8180 <사용자>@<호스트>`

### Docker를 버전 고정으로 설치하기

`aimcmp`는 Docker Engine 29.5.2, Docker Compose 5.4.0(`docker compose` 플러그인, Compose v2 계열)으로 확인했습니다. Ubuntu · Debian에서는 Docker apt 저장소를 등록([공식 안내](https://docs.docker.com/engine/install/ubuntu/))하고, 최신 대신 고정 버전으로 설치합니다.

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
echo "engine=$VER_ENGINE compose=$VER_COMPOSE"     # 둘 다 비어 있지 않아야 합니다. 비어 있으면 그 버전이 없는 것이므로 위 목록에서 다른 버전을 고릅니다
sudo apt-get install -y docker-ce=$VER_ENGINE docker-ce-cli=$VER_ENGINE containerd.io docker-buildx-plugin docker-compose-plugin=$VER_COMPOSE
sudo apt-mark hold docker-ce docker-ce-cli docker-compose-plugin
sudo usermod -aG docker $USER      # 이후 다시 로그인
docker version && docker compose version
```

`awk` 두 줄은 확인한 버전과 일치하는 버전 문자열을 고릅니다. 변수가 비어 있으면 저장소에 그 버전이 없는 것이므로, `apt-cache madison` 목록에서 다른 버전을 골라 대신 씁니다. 인터넷이 안 되는 호스트는 같은 버전의 `.deb` 파일을 옮겨 `dpkg -i`로 설치합니다.

## 시작하기

```bash
go build -o bin/aimcmp ./cmd/aimcmp

./bin/aimcmp images load ./images     # 이미지 파일이 있을 때. docker load로 올려도 됩니다
./bin/aimcmp install
./bin/aimcmp status
./bin/aimcmp uninstall                # 데이터까지 지우려면 --purge
```

설치할 호스트에는 Go가 필요 없습니다. 다른 PC에서 대상 CPU에 맞게 빌드해 복사하면 됩니다. compose 파일, realm, 로그인 테마는 바이너리에 들어 있습니다.

```bash
make build-linux ARCH=amd64     # 또는 ARCH=arm64. bin/aimcmp-linux-amd64가 만들어집니다
scp bin/aimcmp-linux-amd64 <사용자>@<호스트>:~/aimcmp && ssh <사용자>@<호스트> chmod +x ~/aimcmp
```

대상에서 `uname -m`이 `x86_64`면 `amd64`, `aarch64`면 `arm64`입니다.

호스트에는 AI-Web만 열립니다(`http://localhost:8080`, Keycloak은 `8180`). `127.0.0.1`에서만 듣기 때문에 네트워크에서는 접근되지 않습니다. AI-API는 다른 컨테이너에서만 접근할 수 있습니다.

## 설정

`aimcmp install`은 처음 한 번 `<작업 폴더>/.env`를 만듭니다. 비밀번호는 무작위로 생성하고 파일 권한은 `600`이며, 이후에는 덮어쓰지 않습니다. 값을 고친 뒤 `aimcmp install`을 다시 실행하면 반영됩니다.

| 키 | 뜻 |
| --- | --- |
| `MCMP_*_IMAGE` | 서비스별 이미지 |
| `MCMP_WEB_PORT`, `MCMP_KEYCLOAK_PORT` | 호스트 포트 |
| `MCMP_BIND_ADDR` | 호스트 포트가 듣는 주소. 기본값 `127.0.0.1`은 호스트 자신(과 SSH 터널)에서만 접근되게 합니다. `0.0.0.0`은 네트워크에 열리므로 https와 출발지를 제한한 방화벽 규칙이 함께 필요합니다. |
| `MCMP_KEYCLOAK_URL` | 브라우저가 Keycloak에 접속하는 주소. 토큰의 발급자(issuer)가 이 주소로 찍히므로, SSH 터널로 접속하는 호스트에서는 터널 주소로 맞춥니다. |
| `MCMP_WEB_URL` | 브라우저가 포털에 접속하는 주소. 로그인 후 돌아오는 주소이므로, SSH 터널로 접속하는 호스트에서는 터널 주소로 맞춥니다. |
| `MCMP_AUTH_MODE` | `jwt`(기본, 로그인 필요) 또는 `off`(AI-API가 아무것도 검사하지 않음) |
| `MCMP_AIAPI_CLIENT_SECRET` | Keycloak `ai-api` 클라이언트의 자동 생성 시크릿. 직접 설정할 필요 없음 |
| `MCMP_KEYCLOAK_ADMIN`, `MCMP_KEYCLOAK_ADMIN_PASSWORD`, `MCMP_KEYCLOAK_DB_PASSWORD` | Keycloak 관리자와 데이터베이스 계정 |
| `MCMP_AIAPI_MODE` | `mock`(저장해 둔 응답, 기본) · `live`(조회만) · `live-write`(실제 VM 생성, CSP 비용 발생) |
| `MCMP_NS_ID`, `MCMP_TB_*`, `MCMP_AIAPP_*` | AI-API가 [CB-Tumblebug](https://github.com/cloud-barista/cb-tumblebug)와 [AI-App](https://github.com/cloud-barista/ai-app)에 접속하는 설정 |

관리자 비밀번호는 `aimcmp credentials --reveal`로 확인합니다. 직접 정하려면 다음처럼 바꿉니다.

```bash
read -rs PW && printf '%s' "$PW" | aimcmp admin set-password --password-stdin
```

관리자와 데이터베이스 비밀번호는 Keycloak과 데이터베이스를 처음 만들 때만 읽습니다. 이후 `.env`에서 값을 고쳐도 실행 중인 계정은 바뀌지 않고, 데이터베이스 비밀번호가 어긋나면 Keycloak이 접속하지 못합니다. 새 값으로 처음부터 시작하려면 먼저 `aimcmp uninstall --purge`를 실행합니다. 이때 Keycloak 데이터는 모두 지워집니다.

`aimcmp status`는 비밀번호를 출력하지 않습니다.

## Keycloak

처음 기동할 때 `ai-mcmp` realm을 가져옵니다. 역할은 `admin` · `operator` · `developer`이고, 클라이언트는 `portal`(인가 코드 + PKCE), `cli`(디바이스 플로우, 예약만 해 두었고 `aimcmp`는 아직 로그인에 쓰지 않음), `ai-api`(서비스 계정), `agent`(서비스 계정)입니다. 로그인 이벤트와 관리 이벤트를 기록합니다. `ai-mcmp` realm이 응답해야 Keycloak 서비스를 healthy로 봅니다.

첫 포털 관리자는 `ai-mcmp` realm에 Keycloak 콘솔 관리자와 같은 이름과 비밀번호(`aimcmp credentials --reveal`)로 만들어집니다. 이 계정으로 포털에 로그인한 뒤 다른 사용자에게 역할을 부여합니다.

`ai-api` 클라이언트는 AI-API가 역할과 사용자를 관리하고 감사 로그를 읽을 때 쓰는 서비스 계정입니다. 시크릿은 `.env`에 자동 생성되고 `aimcmp install`이 Keycloak과 AI-API에 전달하므로 직접 설정할 것은 없습니다. AI-API는 `/v1/status`를 뺀 모든 요청에서 유효한 토큰과 해당 경로를 허용하는 역할을 검사합니다.

로그인 화면은 `aimcmp` 테마(좌우 분할, 한국어 · 영어)를 씁니다. `aimcmp install`이 compose 파일 옆에 테마를 쓰고 Keycloak에 붙입니다. 포털 로그인은 브라우저가 `localhost`에서 http로 접속할 때 동작하며, 다른 주소에서는 세션 쿠키 때문에 https가 필요합니다.

realm은 한 번만 가져옵니다. `MCMP_WEB_URL`과 `MCMP_AIAPI_CLIENT_SECRET`은 그때 채워지므로, 나중에 바꾸려면 먼저 `aimcmp uninstall --purge`를 실행해야 합니다.

## 구조

```
cmd/aimcmp/            시작점
internal/cmd/          cobra 명령 (옵션을 받아 실제 일은 아래 패키지에 맡깁니다)
internal/stack/        서비스 목록, 이미지 기본값, 내장 compose · realm 파일
internal/envfile/      .env 생성 · 읽기 · 값 변경
internal/preflight/    Docker, 이미지, 작업 폴더 점검
internal/compose/      docker compose 호출
internal/status/       컨테이너 목록을 서비스별 상태로 변환
internal/keycloak/     Keycloak 관리 API 호출 (관리자 비밀번호 변경)
internal/runner/       외부 명령 실행 인터페이스 (테스트에서는 가짜로 바꿉니다)
```

## 개발

```bash
go test ./...
go vet ./...
```

## 라이선스

[Apache License 2.0](LICENSE)
