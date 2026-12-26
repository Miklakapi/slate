# Configuration

Slate reads one YAML file, `/etc/slate.yaml`. Every option has a default, so the file can be left out. Another file can be used with `--config`.

Unknown fields are errors. Restart Slate after a change.

```yaml
listen: ":8080"
database: /data/slate.db

login_attempts: 5
block_for: 1h
trusted_proxies:
  - 192.168.1.10

log:
  level: info
  loki:
    url: https://loki.example:3100/loki/api/v1/push
    basic_auth:
      username: loki
      password: secret
```

| Option | Description |
|---|---|
| `listen` | Address and port, default `:8080`. |
| `database` | SQLite file, default `/data/slate.db`. |
| `login_attempts` | Wrong passwords before an address is blocked, default `5`. `-1` means no limit. |
| `block_for` | How long the block lasts, default `1h`. A restart ends all blocks. |
| `trusted_proxies` | Addresses or networks of reverse proxies. |

Wrong passwords are forgotten `block_for` after the last one, a good login does not reset them. IPv6 addresses are blocked by their `/64` network.

Behind a reverse proxy set `trusted_proxies`, otherwise every visitor has the address of the proxy and one block stops them all.

## Users

The first visit sets the password of the `admin` account. Until then anybody who reaches the page can set it, so do it right after the installation.

Only the admin adds users, resets their passwords and archives them. A user has to change the password the admin gave before doing anything else. Everybody can do everything with the to-dos.

A password has 8 to 72 characters. If the admin forgets it, run `slate --reset-password` and set a new one. With Compose it is `docker compose exec slate slate --reset-password`.

A login ends after 30 days without use, and after 180 days at the latest. A new password and archiving end the logins of the user at once. Every user sees their logged in devices in Settings and can log them out.

## Two-step login

Every user can turn it on in Settings, and then every login also asks for a code from an authenticator app. Turning it on logs out the user's other devices. A new password leaves it on, archiving turns it off. MCP tokens work without a code.

A code works once. After 5 wrong codes the user's codes are blocked for an hour, this cannot be configured. The codes depend on the time, so the clock of the server has to be right. The database keeps their secrets unencrypted, so keep its backups private.

There are no recovery codes. For a lost phone:

- a user who is still logged in somewhere turns it off in Settings with the password,
- otherwise the admin turns it off in Users,
- the admin who is not logged in anywhere runs `slate --disable-totp`, with Compose `docker compose exec slate slate --disable-totp`.

## AI assistant

An assistant connects over MCP to `/mcp`. Every user creates named tokens in Settings, one for each assistant. A token is shown once, and the assistant sends it as `Authorization: Bearer <token>`. It works until it is removed or its user is archived, also after a password change.

The assistant reads the to-dos and the archive, adds to-dos and ticks them. It cannot edit, archive or delete, and it cannot tick a to-do while its subtasks are unfinished.

Wrong tokens are blocked like wrong passwords.

## log

The container log always gets everything. This section also sends it to Grafana Loki.

| Option | Description |
|---|---|
| `level` | `debug`, `info`, `warn` or `error`, default `info`. |
| `loki.url` | Push endpoint, `http` or `https`. Redirects are not followed. |
| `loki.timeout` | Time to wait for Loki, default `3s`. |
| `loki.basic_auth` | `username` and `password`. |
| `loki.ca_file` | Certificate of a local CA. |
| `loki.insecure_skip_verify` | `true` accepts any TLS certificate. |
| `loki.labels` | Labels added to `job` and `host`. |

Each line has the labels `job=slate`, `host` and those of `loki.labels`.
