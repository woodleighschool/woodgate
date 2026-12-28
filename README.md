# woodgate 🚪

[![Release](https://img.shields.io/github/v/release/woodleighschool/woodgate?display_name=tag&sort=semver)](https://github.com/woodleighschool/woodgate/releases/latest)
[![CI](https://github.com/woodleighschool/woodgate/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/woodleighschool/woodgate/actions/workflows/ci.yaml)
[![Go](https://img.shields.io/github/go-mod/go-version/woodleighschool/woodgate?logo=go)](https://github.com/woodleighschool/woodgate/blob/main/go.mod)
[![Container](https://img.shields.io/badge/container-ghcr.io-2496ED?logo=github&logoColor=white)](https://github.com/orgs/woodleighschool/packages/container/package/woodgate)
[![License](https://img.shields.io/github/license/woodleighschool/woodgate)](https://github.com/woodleighschool/woodgate/blob/main/LICENSE)

Woodgate records check-ins and check-outs on a dedicated iPhone or iPad. Staff manage location rosters and export records from the web app, which supports SSO and IdP sync.

## 🚀 Usage

The [Compose example](docker-compose.yml) runs `ghcr.io/woodleighschool/woodgate:rolling` and PostgreSQL for local testing and demos.

To change the local defaults, copy [`.env.example`](.env.example) to `.env`. Generate a file transfer key once for the demo. Reuse it when recreating the container to keep outstanding upload and download links valid.

```bash
export WOODGATE_STORAGE_CAPABILITY_KEY=$(openssl rand -hex 32)
docker compose up -d
docker compose exec woodgate /woodgate user create \
  --email you@example.com --name "Your Name" --role admin
```

Sign in at [localhost:8080](http://localhost:8080) and create a location.

### Pairing a Station

For the [companion app](app/README.md), set `WOODGATE_URL` to an HTTPS address the device can reach. Terminate TLS at the reverse proxy and set `WOODGATE_SESSION_COOKIE_SECURE=true`. The example listens on loopback. Set `WOODGATE_LISTEN` to the address and port reachable by the proxy. Repeat the startup command before creating a station and scanning its pairing QR code.

The companion ships separately as a private Custom App through Apple School Manager and MDM.

See [configuration](docs/configuration.md) for staff roles, Entra sync, sign-in and storage.

## 🧑‍💻 Development

Mise starts PostgreSQL and Air runs the server. Development uses its own database, `data/storage` and a fixed example key for file transfers. Stop the Compose app first if it is using port 8080.

```bash
mise install
mise run dev-user -- create --email you@example.com --name "Your Name" --role admin
mise run dev
```

Open [localhost:5173](http://localhost:5173). Create the account once per database. With the backend stopped, `mise run db:reset` recreates only the development database and leaves uploads in place.

Put local preferences in `.mise.local.toml`. To test live integrations, run `mise daemons start postgres` before supplying credentials so the database process doesn't inherit them. Pass credentials to `mise run dev-backend` and start `mise run //web:dev` separately.

Run `mise run generate` after API changes. `mise run test-postgres` creates temporary databases. Mise reuses a running PostgreSQL server or starts one for the test run.
