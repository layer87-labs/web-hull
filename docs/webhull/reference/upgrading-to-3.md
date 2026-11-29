---
sidebar_position: 6
title: Upgrading to 3.0
---

# Upgrading to 3.0

webhull 3.0 replaces the `arconGate` configuration block with `pathGate`. The old block protected a fixed `/arcon` prefix; the new one protects a prefix you choose. Sites that do not use `arconGate` need no change.

Release 2.1.0 contains the same change by mistake (the release tooling did not read the breaking-change marker). Skip it and upgrade to 3.0.0.

A configuration that still contains `arconGate` is rejected at startup, so a leftover block can never leave a path unprotected without notice.

## Migrate the configuration

1. Rename the key `arconGate` to `pathGate`.
2. Add `pathPrefix`. To keep the former URLs, use `"/arcon"`.
3. Rename the secret reference `${ARCON_GATE_SECRET}` to `${PATH_GATE_SECRET}` (or keep your own variable name) and update the environment variable that provides it.
4. Optional: set `cookieName`. The default changed from `arcon_session` to `path_gate_session`. Visitors have to log in once again after the upgrade when the name changes.

Before:

```yaml
arconGate:
  enabled: true
  contentDir: "arcon"
  cookieSecret: "${ARCON_GATE_SECRET}"
  codes:
    - code: "cedar-frost-9"
```

After:

```yaml
pathGate:
  enabled: true
  pathPrefix: "/arcon"
  contentDir: "arcon"
  cookieSecret: "${PATH_GATE_SECRET}"
  codes:
    - code: "cedar-frost-9"
```

## Other changes

- The gate login page no longer shows product-specific branding; it shows a neutral "SECURE ACCESS" header.
- `pathPrefix` must not equal or lie beneath a built-in route or a page slug; webhull refuses to start otherwise.

See [Access Gate](../features/access-gate.md) and [`pathGate`](configuration.md#pathgate--path-scoped-access-gate).
