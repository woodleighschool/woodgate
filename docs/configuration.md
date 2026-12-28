# Configuration

The [Compose example](../docker-compose.yml) uses PostgreSQL and a local volume for uploads. For a demo on localhost, follow the [setup instructions](../README.md).

Compose reads `.env` for the settings referenced in `docker-compose.yml`. To pass other variables from your shell, list their names under `services.woodgate.environment` in `docker-compose.override.yml`.

## Server

| Variable                         | Default or purpose                                         |
| -------------------------------- | ---------------------------------------------------------- |
| `WOODGATE_LISTEN`                | `:8080`                                                    |
| `WOODGATE_URL`                   | Required public origin used by browsers and companion apps |
| `WOODGATE_DATABASE_URL`          | Required connection URL for PostgreSQL 18 or later         |
| `WOODGATE_LOG_LEVEL`             | `info`. Also accepts `debug`, `warn` or `error`            |
| `WOODGATE_SESSION_COOKIE_SECURE` | `true`. Disable only for local HTTP development            |
| `WOODGATE_CORS_ALLOWED_ORIGINS`  | Optional comma-separated browser origins                   |

Browser sessions are stored in PostgreSQL and expire after 14 days. Local users authenticate with stored passwords. Manage access with `woodgate user create`, `user set-password` and `user set-roles`.

Staff roles grant view or edit access to resources. Users can receive roles directly or through directory groups. Directory membership alone does not grant application access. Personal user API keys inherit staff roles. Companion stations use separate pairing secrets and belong to one location.

## Single Sign-On

| Variable                      | Default or purpose                                  |
| ----------------------------- | --------------------------------------------------- |
| `WOODGATE_OIDC_CLIENT_ID`     | Client identifier                                   |
| `WOODGATE_OIDC_CLIENT_SECRET` | Client secret                                       |
| `WOODGATE_OIDC_REDIRECT_URL`  | `WOODGATE_URL` followed by `/api/auth/sso/callback` |

For Entra sign-in set `WOODGATE_ENTRA_TENANT_ID` to the tenant GUID and supply the OIDC client ID and secret. The server derives the Microsoft issuer and requests `openid profile`. It matches the verified tenant and object ID to an enabled, synced user. The directory email is a contact address and can change independently of sign-in.

## Directory Sync

| Variable                           | Default or purpose          |
| ---------------------------------- | --------------------------- |
| `WOODGATE_ENTRA_TENANT_ID`         | Entra tenant                |
| `WOODGATE_ENTRA_CLIENT_ID`         | Directory client identifier |
| `WOODGATE_ENTRA_CLIENT_SECRET`     | Directory client secret     |
| `WOODGATE_ENTRA_TRANSITIVE_GROUPS` | `false`                     |
| `WOODGATE_ENTRA_SYNC_INTERVAL`     | `1h`                        |

With all 3 credentials configured, the server syncs Microsoft Entra groups and member accounts only. Disabled members cannot sign in or use personal API keys. A successful full sync soft-deletes absent members. The first successful sync binds the database to this tenant. If the database already has active directory users or groups, the first sync must match at least 1 existing Graph object ID. Sign-in requires this binding. Subsequent syncs reject any other tenant.

## Storage

Bloby owns uploaded objects. Locations own their background and logo, and check-ins own their photo. Removing or replacing an attachment releases its object when no owner references it. Cleanup also removes unattached images after 24 hours by default. Images shared with another location remain available.

| Variable                          | Default or purpose                                              |
| --------------------------------- | --------------------------------------------------------------- |
| `WOODGATE_STORAGE_KIND`           | `file`; also accepts `s3`                                       |
| `WOODGATE_STORAGE_FILE_ROOT`      | `data/storage`; persist this directory for file storage         |
| `WOODGATE_STORAGE_CAPABILITY_KEY` | Required for file storage; generate with `openssl rand -hex 32` |
| `WOODGATE_STORAGE_TRANSFER_TTL`   | `15m`                                                           |
| `WOODGATE_STORAGE_S3_BUCKET`      | Required S3 bucket                                              |
| `WOODGATE_STORAGE_S3_REGION`      | Required S3 region                                              |
| `WOODGATE_STORAGE_S3_ENDPOINT`    | Optional HTTPS endpoint for an S3-compatible service            |
| `WOODGATE_STORAGE_S3_ACCESS_KEY`  | Required S3 access key                                          |
| `WOODGATE_STORAGE_S3_SECRET_KEY`  | Required S3 secret key                                          |
| `WOODGATE_STORAGE_S3_PATH_STYLE`  | `false`                                                         |

The administration interface uploads backgrounds and logos directly to storage. It declares each file's size, SHA-256, and CRC64NVME before sending it, and the upload URL accepts only those bytes. An image is published when its location is saved.

With S3 storage, uploads go to the bucket. Its CORS policy must allow `PUT` requests from the administration interface's origin, including their `Content-Type` and `x-amz-checksum-sha256` headers. The S3 service must enforce the SHA-256 checksum signed into a presigned upload and report it on `HEAD` requests.

Persist both PostgreSQL and the configured object storage.

## Reverse Proxies

`WOODGATE_HTTP_CLIENT_IP_SOURCE` defaults to `remote_addr`. Alternative sources require an explicit trust boundary:

| Source                | Additional configuration                                                   |
| --------------------- | -------------------------------------------------------------------------- |
| `xff_trusted_cidrs`   | `WOODGATE_HTTP_CLIENT_IP_TRUSTED_CIDRS`, comma-separated CIDRs             |
| `xff_trusted_proxies` | `WOODGATE_HTTP_CLIENT_IP_TRUSTED_PROXY_COUNT`                              |
| `header`              | `WOODGATE_HTTP_CLIENT_IP_HEADER`, set and overwritten by the trusted proxy |
