# woodgate 🚪

[![Release](https://img.shields.io/github/v/release/woodleighschool/woodgate?display_name=tag&sort=semver)](https://github.com/woodleighschool/woodgate/releases/latest)
[![CI](https://github.com/woodleighschool/woodgate/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/woodleighschool/woodgate/actions/workflows/ci.yaml)
[![Go](https://img.shields.io/github/go-mod/go-version/woodleighschool/woodgate?logo=go)](https://github.com/woodleighschool/woodgate/blob/main/go.mod)
[![Container](https://img.shields.io/badge/container-ghcr.io-2496ED?logo=github&logoColor=white)](https://github.com/orgs/woodleighschool/packages/container/package/woodgate)
[![License](https://img.shields.io/github/license/woodleighschool/woodgate)](https://github.com/woodleighschool/woodgate/blob/main/LICENSE)

Woodgate records check-ins and check-outs on a dedicated iPhone or iPad. Staff manage location rosters and export records from the web app, which supports SSO and IdP sync.

## 🚀 Usage

The [Compose example](docker-compose.yml) runs `ghcr.io/woodleighschool/woodgate:rolling` and PostgreSQL for local testing and demos.

```bash
cp .env.example .env
openssl rand -hex 32
```

Paste the key into `WOODGATE_STORAGE_CAPABILITY_KEY` in `.env`. For HTTP on [localhost:8080](http://localhost:8080), set `WOODGATE_SESSION_COOKIE_SECURE=false`.

```bash
docker compose up -d
docker compose exec woodgate /woodgate user create \
  --email you@example.com --name "Your Name" --role admin
```

Sign in and create a location.

### Pairing a Station

For the [companion app](app/README.md), set `WOODGATE_URL` to an HTTPS address the device can reach. Terminate TLS at the reverse proxy and keep secure cookies enabled. Reapply the settings with `docker compose up -d` before creating a station and scanning its pairing QR code.

The companion ships separately as a private Custom App through Apple School Manager and MDM.

See [configuration](docs/configuration.md) for staff roles, Entra sync, sign-in and storage.

## 🧑‍💻 Development

Use the local HTTP settings above. If the Compose app is running, stop it with `docker compose stop woodgate` to free port `8080`.

```bash
mise install
docker compose up -d --wait postgres
mise run dev
```

The app at [localhost:5173](http://localhost:5173) shares the Compose database and stores uploads in `./data/`. For a new database, create an administrator.

```bash
WOODGATE_DATABASE_URL='postgres://woodgate:woodgate@127.0.0.1:5432/woodgate?sslmode=disable' \
  mise exec -- go run ./cmd/woodgate user create \
  --email you@example.com --name "Your Name" --role admin
```

Run `mise run generate` after API changes. `mise run test-postgres` uses the local database server unless you set `WOODGATE_TEST_DATABASE_URL`.
