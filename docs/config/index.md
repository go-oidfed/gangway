---
icon: material/cog
---

# Configuration

Gangway is configured with two files:

- **`config.yaml`** — server, logging, cache, federation, and signing
  configuration. See [Gangway Configuration](gangway.md).
- **`clients.yaml`** — a plain YAML list of downstream clients. See
  [Clients Configuration](clients.md).

You can also specify the paths via command line flags:

```bash
gangway -config /path/to/config.yaml -clients /path/to/clients.yaml
```

<div class="grid cards" markdown>

- [:material-file-cog: Gangway Configuration](gangway.md)
- [:material-account-multiple: Clients Configuration](clients.md)

</div>

## Duration Values

Some configuration options take a duration, e.g. key rotation intervals or
cache lifetimes. Durations are written as a number with a unit suffix:

- `30d` — 30 days
- `12h` — 12 hours
- `5m` — 5 minutes
- `1h30m` — 1 hour and 30 minutes
