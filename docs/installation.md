# Installation

Slate runs as a container. It is meant for a home network, so do not open it to the internet. Start it with this Compose file:

```yaml
services:
  slate:
    image: ghcr.io/miklakapi/slate:latest
    hostname: my-server          # the host label in Loki
    restart: unless-stopped
    ports:
      - "8080:8080"
    volumes:
      - data:/data
      # Optional, see configuration.
      # - /path/to/slate.yaml:/etc/slate.yaml:ro

volumes:
  data:
```

```bash
docker compose up -d
```

On TrueNAS paste it into **Apps → Discover Apps → ⋮ → Install via YAML**.

Open port 8080 and set the password of `admin` right away, see [users](configuration.md#users).

Everything is kept in the volume, so back it up. The container does not run as root: a folder mounted in place of the volume, and the config file, have to be accessible to the user `65532`. On TrueNAS, for a dataset owned by `apps`, add `user: "568:568"` to the service instead.

## Update

```bash
docker compose pull && docker compose up -d
```
