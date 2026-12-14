# Configuration

Slate reads one YAML file, `/etc/slate.yaml`. Another file can be used with `--config`.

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

Behind a reverse proxy set `trusted_proxies`, otherwise every visitor has the address of the proxy and one block stops them all.

## Login

There is one account, created on the first visit. Until then anybody who reaches the page can create it, so do it right after the installation. A password has 8 to 72 characters.

If you forget it, run `slate --reset-password` and create the account again. Your to-dos stay.

## log

The container log always gets everything. This section also sends it to Grafana Loki.

| Option | Description |
|---|---|
| `level` | `debug`, `info`, `warn` or `error`, default `info`. |
| `loki.url` | Push endpoint, `http` or `https`. |
| `loki.timeout` | Time to wait for Loki, default `3s`. |
| `loki.basic_auth` | `username` and `password`. |
| `loki.ca_file` | Certificate of a local CA. |
| `loki.insecure_skip_verify` | `true` accepts any TLS certificate. |

Each line has the labels `job=slate` and `host`.
