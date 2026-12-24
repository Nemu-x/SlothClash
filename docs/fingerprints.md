# TLS fingerprints

A node in a profile may name the browser whose TLS ClientHello the core imitates
(`client-fingerprint`). Most profiles use a generic name, `chrome` or `firefox`. **Settings → TLS
fingerprint** decides what a generic name sends.

| Name in the profile | Modern (default) | Compatibility |
|---|---|---|
| `chrome`, `hellochrome_auto` | Chrome 155 | Chrome 133 |
| `firefox`, `hellofirefox_auto` | Firefox 160 | Firefox 148 |
| `auto` | the newest checked profile, now Chrome 155 | Chrome 133 |
| a versioned name (`chrome133`, `chrome155`, `firefox148`, …), `random`, `randomized` | unchanged | unchanged |
| `edge`, `safari`, `ios`, `android`, `360`, `qq` | unchanged | unchanged |

`edge`, `ios` and the others stay as they are because the core carries no newer profile of them that
is checked against a real browser. The app does not present an old profile as a new one.

- **REALITY without `client-fingerprint`** uses `chrome`, and so follows the setting.
- **TLS without `client-fingerprint`** keeps the core's own ClientHello. VLESS without TLS is not
  affected.
- The profile text and the subscription are never changed. The app writes one key into the config it
  generates, `client-fingerprint-policy`, read by core patch 0047 (docs/core-patches.md).
- The ML-KEM key share of REALITY has its own setting and works with both choices.

## What is really sent

The setting's card lists what the running core answers for `auto`, `chrome` and `firefox`. The core's
API has the whole list: `GET /configs/client-fingerprints`. It contains browser names and versions, nothing from the
profile.

## Request header for subscription providers

With Modern, subscription requests carry

```http
X-Client-Fingerprint-Policy: modern
```

It is a Sloth Clash header, not a standard. A provider can use it to send generic names instead of
pinned ones. Nothing is sent with Compatibility, or when the app was built with a core that lacks the
policy. The header goes to the host of the subscription address only: a redirect to another host does
not get it. No response header changes a fingerprint.
