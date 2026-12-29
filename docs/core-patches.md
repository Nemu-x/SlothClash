# Core patch series

SlothClash ships [mihomo](https://github.com/MetaCubeX/mihomo) built from an unmodified
MetaCubeX release tag plus a short series of patches kept in
[`core/patches/mihomo/`](../core/patches/mihomo). There is no SlothClash fork of mihomo, and
there must not be one: a patch that is no longer small enough to rebase in minutes is a sign to
get it into mihomo or drop it.

Settings → Info shows which core a build carries (`mihomo v1.19.36 + 50 SlothClash patches`)
with links to the patches and to this page.

## Where the core comes from

| Piece | Role |
|---|---|
| [`core/mihomo/manifest.json`](../core/mihomo/manifest.json) | MetaCubeX tag + its commit, every patch with its SHA-256, the binary name per target |
| [`core/mihomo/.tool-versions`](../core/mihomo/.tool-versions) | the Go release every core is built with |
| [`scripts/core-build.mjs`](../scripts/core-build.mjs) | clones the tag, checks the commit, applies the series, runs the patch tests, cross-compiles |
| [`.github/workflows/core-build.yml`](../.github/workflows/core-build.yml) | builds every target in parallel, runs the REALITY lab, hands the result on as the `core-dist` artifact |
| [`.github/workflows/desktop-artifacts.yml`](../.github/workflows/desktop-artifacts.yml) | on a `v*` tag: runs the core build first, then builds the app for every OS from that `core-dist` |
| [`scripts/prebuild.mjs`](../scripts/prebuild.mjs) | puts the core for the build target next to the app (see below) |

A release is one tag push. The core is built from source in the same run, before any app build,
and a patch that no longer applies, a failing patch test or a REALITY lab regression stops the
release: no app is built and nothing is published. There are no separate core releases.

The trust anchor is the source, not a binary: the manifest pins the upstream commit and the hash of
every patch, `.tool-versions` pins Go, and the build is reproducible. The same inputs give the same
bytes on any machine, so the privileged service's SHA-256 pin only changes when one of those
inputs changes (the "reinstall service" banner appears once per core change, not once per app
release).

`prebuild` gets the core in one of three ways:

- **Release CI**: `SLOTH_CORE_DIR` points at `core-dist` from the same run. prebuild checks that its
  `BUILDINFO.txt` names the pinned tag, commit and patch hashes and that the binary matches its
  `SHA256SUMS` line. In CI without `SLOTH_CORE_DIR` it fails instead of building an untested core.
- **Local build** (default): builds the host target with `core-build.mjs` (git and Go needed; Go
  fetches the pinned toolchain itself if the installed one differs). It takes a minute once, then
  comes from `node_modules/.verge/core` until the tag, a patch or the Go pin changes. The bytes
  equal the release's.
- **Escape hatches**, never used by release CI: `SLOTH_CORE_FILE=<path>` embeds that binary as-is
  (Settings → Info says "local build"); `MIHOMO_CORE_VERSION=<tag>` embeds the stock MetaCubeX
  build of that tag (Settings → Info says "stock").

### Build flags

The same as MetaCubeX release builds: `CGO_ENABLED=0`, `-tags with_gvisor`, `-trimpath`,
`-ldflags "-extldflags --static -X constant.Version=<tag> -X constant.BuildTime=… -w -s -buildid="`,
`GOAMD64=v2` on amd64. Two differences, both deliberate:

- **Toolchain:** stock Go, the release pinned in `core/mihomo/.tool-versions`, for every target.
  MetaCubeX builds with its own Go fork and ships extra builds for old Windows and macOS; the app
  itself needs Windows 10 / macOS 12 or later, so those builds buy nothing here.
- **BuildTime:** the tag's commit time instead of the wall clock, so the build is reproducible.

`constant.Version` stays the plain tag (`v1.19.36`). The core's `/version`, the User-Agent it
uses for providers and everything panels match on are identical to an unpatched core.

### Reproducing a release core

```bash
node scripts/core-build.mjs out        # all targets; or: node scripts/core-build.mjs out linux-amd64
cat out/SHA256SUMS
```

The hashes equal those in `BUILDINFO.txt`/`SHA256SUMS` of the `core-dist` artifact of the release
run, and the binary embedded in the app.

## Rules for a patch

- One concern per patch, numbered, with a comment in the code explaining why it exists.
- Behaviour that users may need to change is read from the config, not baked in (see 0003).
- Logic ships with a Go test inside the patch; the core build vets and tests every package the
  series touches, on every PR that touches the core and on every release, once plainly and once
  under the race detector on Linux (`--test-only --race`, see 0040).
- Record the related mihomo issue or PR below, and the condition under which the patch goes away.
- Never edit a patch without updating its hash in the manifest; the build refuses the mismatch.

## Bumping the core or changing the series

1. Edit `core/mihomo/manifest.json`: `tag` and `commit` for a bump, the patch hashes if a patch
   changed.
2. Open the PR. The "Core build" workflow builds every target and runs the REALITY lab. If a
   patch no longer applies it stops with `patch <name> does not apply to mihomo <tag>`; no core is
   produced.
3. To fix a patch: `git apply --3way core/patches/mihomo/<patch>` on a checkout of the new tag
   with the earlier patches applied, resolve, then regenerate it with `git diff` against a tree
   that has only the earlier patches. If mihomo fixed the problem, delete the patch and its entry
   below.
4. Merge. The next tag ships it; nothing else to run.

The Go pin moves the same way: Renovate opens a PR for `core/mihomo/.tool-versions` (never
automerged, since it changes the core bytes and the service pin). Take it when the Go release fixes
something the core uses (`crypto/tls`, `net`, …).

The tag is pinned; nothing forces a bump. If an area a patch touches was rewritten, stay on the
previous tag until the patch is redone.

## Verifying behaviour

`tests/reality-lab` runs real Xray servers of every generation in Docker (24.12.31, 25.7.25,
26.4.13, 26.7.11, 26.7.28, 26.9.9, 26.9.30, 26.10.21, 26.10.29, 26.11.9, each plain, with
`minClientVer: 25.1.1` and with `maxClientVer: 2.0.0`) and
probes every combination of key share, fingerprint (chrome, plus firefox, safari, chrome155, Xray's hellofirefox_148 and hellosafari_26_3 and no fingerprint on
one server per generation and every current release), policy and client version through the core
under test. Images are `teddysun/xray`; a release not published there yet (26.11.9 today) is built
from the official `Xray-linux-64.zip`, pinned by its SHA-256 in the test. The expected result of each cell comes from a model of the server generations, so a
regression in either direction fails the test. "Core build" runs it against the freshly built
core and the stock core of the same tag, on every core PR and on every release.
`TestXHTTPPacketUp` in the same lab sends 16 MiB through VLESS-REALITY-XHTTP packet-up to Xray
24.12.31, 25.7.25, 26.11.9 and 26.11.9 with `scMaxBufferedPosts: 7`, to a hash endpoint on the host
(`host.docker.internal`), checks the hash and logs the speed of each core (0037).
The matrix also runs under `client-fingerprint-policy: modern` (0047) with `reality-mlkem` auto, off
and on: generic names, versioned names and no fingerprint, one server per generation and every
current release; the core's debug log has to show Chrome 155 and Firefox 160 for the generic names
only then. `TestFingerprintTransports` covers what the matrix leaves out, under both policies:
REALITY over gRPC and XHTTP, VLESS without TLS and VLESS over ordinary TLS, on Xray 24.12.31,
26.4.13 and 26.11.9.

```bash
cd tests/reality-lab
XRAY_LAB=1 SLOTH_MIHOMO_BIN=<patched core> SLOTH_MIHOMO_STOCK_BIN=<stock core> go test -v -count=1 .
```

The same package holds the `mux.cool` lab of 0039 (`TestMuxCool`: Xray 26.11.9, no internet), see
below.

### Citrus lab

`tests/citrus-lab` runs real [Citrus](https://github.com/getmikan/Citrus) servers on the loopback
against the core under test: a local HTTP echo, a UDP echo and a local TLS 1.3 REALITY target, no
internet past the downloads and no Docker. Which Citrus is pinned in `tests/citrus-lab/citrus.json`:
`release` (a published build, checked against the pinned sha256 and the release's `checksums.txt`) and
`dev` (a pinned commit of the dev branch, built from source). Four stages:

1. **Citrus' own client suite.** `TestMihomoClientCitrusServer` from the Citrus checkout at that
   version (about 30 inbounds with TCP and UDP echo), run as Citrus wrote it, with the patched core as
   the client. Cases the patched core fails by design are listed in `knownDivergences` with the
   reason (today one: a client without `support-x25519mlkem768` is not refused by a
   `require-x25519mlkem768` server, because adaptive X25519MLKEM768 from 0002 retries with the hybrid
   share); a listed case that starts passing fails the test, so the list cannot go stale.
2. **The lab's matrix.** Each case has an expected outcome (traffic reaches the echo through the
   Citrus inbound, or the client is refused) for the patched core and for the stock core of the same
   tag: REALITY `mldsa65-verify` right and wrong, `min-client-ver` / `max-client-ver` against the
   default and the per-proxy `client-version`, `reality-mlkem` auto/on/off/forced against a
   `require-x25519mlkem768` server, wrong UUID and short-id, XHTTP stream-up, packet-up with the
   uplink in GET headers, packet-up uploads of 8 MiB with a hash check (also against
   `sc-max-buffered-posts: 8` and over HTTP/3, speed in the cell's detail), XHTTP over HTTP/3, ECH in base64, `xray tls ech --pem` and wrapped form plus
   a wrong config, `type: chain` across two Citrus inbounds (the entry hop's log must show the exit
   hop, not the echo), ShadowQUIC, and XDrive `local` / `template`, which the shipped core must refuse
   without writing to the storage. A case the Citrus version does not serve is skipped by name
   (read from its source: `max-client-ver`, XHTTP/3 and XDrive were dev-only before v1.0.0-beta.3; since beta.3 both versions
   serve every case).
3. **UDP block** (`TestCitrusUDP`), on vless-reality-vision, vless-xhttp, hysteria2, tuic-v5,
   mieru-udp and anytls, one protocol at a time: echoes of 74, 1200 and 1400 bytes, 12 calls in a
   row (a fresh UDP ASSOCIATE each, closed after), 8 at once, 200 voice-sized packets 1 ms apart with
   loss under 5 %, and `[UDP]` in the server log. The same burst with no spacing is logged, not
   asserted.
4. **Long idle** (`TestCitrusUDPLongIdle`, skipped under `-short`): one association per protocol for
   90 s, a packet every 2 s, 35 s of silence in the middle; the first packets after the silence must
   come back.

Flake handling follows the REALITY lab: fixed port bands per cell (22000 and up), at most eight
cells at once, three probes per cell, a mismatch counts only if it reproduces when the cell is run
again alone (logged as `~~` otherwise), readiness and bind checks for every process, and the process
logs of a failing cell in the output. "Core build" runs it for both Citrus versions on every core
PR and every release; `citrus-lab-head.yml` runs it weekly against the current dev head of Citrus
without gating anything.

```bash
cd tests/citrus-lab
CITRUS_LAB=1 SLOTH_MIHOMO_BIN=<patched core> SLOTH_MIHOMO_STOCK_BIN=<stock core> \
  CITRUS_LAB_FLAVOR=release go test -v -count=1 -parallel 12 -timeout 15m .
```

`CITRUS_LAB_FLAVOR` is `release`, `dev` or `head`; `CITRUS_BIN` (with `CITRUS_SRC` for its source
tree) uses a local Citrus instead; `CITRUS_LAB_LOG_DIR` keeps every process log and config. To bump
Citrus, change `citrus.json` (the sha256 is the asset's line in the release's `checksums.txt`).

## Current series

### 0001 REALITY: configurable client version

mihomo sends the constant `1.8.2` as the client version in the REALITY session id. Xray servers
configured with `minClientVer` compare it with their threshold and, when it is lower, silently
hand the connection to the cover site: the client sees a timeout. The patch turns the constant
into `tlsC.RealityClientVersion`, default `26.11.9` since 0029 (`26.9.9` before, `26.10.29`
while the former 0024 was in the series; the Xray release the core was validated against). Only `minClientVer` / `maxClientVer` depend on this value.

Xray 26.7.11 and 26.7.28 apply `minClientVer: 26.3.27` when the server config sets none
(XTLS/Xray-core af7eb680; commented out again in 47cfe999, the 26.9.8 change that also requires
the hybrid key share). A stock mihomo cannot reach a default-configured server of those two
releases at all; the patched core can, as long as the configured client version stays at
26.3.27 or above. `0.0.0` or any lower value is harmless elsewhere but fails exactly there.

Lab: servers with `minClientVer: 25.1.1`, and 26.7.11 / 26.7.28 servers without one, fail on the
stock core and pass with the patch (2026-10-23). A
server with `maxClientVer: 2.0.0` now rejects the default; 0003 lets a user who meets one set an
older version.

mihomo: out of scope for MetaCubeX. Delete when mihomo makes the version configurable or tracks
Xray releases.

### 0002 REALITY: adaptive X25519MLKEM768

Xray generations disagree about the post-quantum key share: servers before 25.x do not accept a
hybrid ClientHello, 26.9.8+ servers (XTLS/REALITY `8cdf7bf`) do not accept a classic one, 25.x and
26.4 accept both, and no server tells which it is. A server that does not accept the hello does not
fail the handshake either: it treats the client as unauthenticated and relays it to its cover site,
so the client completes a TLS handshake with the cover site's certificate and REALITY verification
fails (measured 2026-11-02 against 24.12.31 with a hybrid hello and 26.10.29 with a classic one:
`REALITY authentication failed` within 300 ms on loopback). The patch adds
`tlsC.SetRealityMLKEMPolicy` (Auto / On / Off). In Auto the outcome is remembered per server
address and public key: classic first, flip after one failure, pin after one success, flip again
after three failures of a pinned verdict (servers get upgraded). A per-proxy
`support-x25519mlkem768: true` still forces the hybrid share, `false` rules it out (0061).

Only that signal moves the memo: a handshake counts as failed when the server sent a certificate
chain and it was not the REALITY one. Dial and DNS errors (they happen before the handshake),
resets, EOFs, timeouts, non-TLS answers and cancelled requests leave it alone, so a flaky network
cannot flip a classic-only server to the hybrid share and kill it. The cost: a server whose cover
site is unreachable closes the connection instead of relaying it, and Auto alone never learns its
key share; 0030 lets such failures buy one attempt with the other share.

Since mihomo v1.19.34 (`metacubex/utls` v1.9.0-alpha.1) the chrome (Chrome 133), firefox
(Firefox 148) and safari (Safari 26.3) parrots carry the hybrid share; ios, edge and the randomized
families cannot offer it. The fingerprint is the user's choice and is never swapped: when a hybrid
handshake is wanted and the configured fingerprint cannot produce one, its classic hello goes out
unchanged (logged once per fingerprint at debug level) and that handshake is not reported to the
memo, since it says nothing about the server. With `reality-mlkem: off` and the stock
`support-x25519mlkem768` key the handshake is the stock one.

Tests in the patch run real handshakes on loopback: servers that close, reset, stay silent past the
deadline, answer with plain HTTP, or meet a cancelled request leave the memo untouched; a cover-site
answer flips it; ios and edge keep their classic hello under a hybrid verdict and never report it;
firefox and safari offer the share from their own parrots and strip it for a classic attempt, and
chrome, firefox and safari hybrid hellos pass the XTLS/REALITY 26.9.8+ key-share gate with the
X25519 key the server uses equal to the client's auth key (Firefox one key in both shares, Safari
two).

The core logs each verdict, which is the main diagnostic signal in the Logs screen:

```
REALITY 203.0.113.7:443: handshake with X25519MLKEM768=false failed, next attempt uses true
REALITY 203.0.113.7:443: X25519MLKEM768=true confirmed
```

mihomo: issue MetaCubeX/mihomo#3193 (closed as out of scope for Xray 26.7.11+), PR #2983 ("always
send the hybrid share", closed). Delete when mihomo negotiates this itself.

### 0003 REALITY: policy from the config file

The desktop core runs as a separate process, so the policy reaches it through two top-level keys
of the generated `config.yaml`, applied on every config load (a reload undoes earlier values):

```yaml
reality-mlkem: auto                # auto | on | off; absent = auto
reality-client-version: "26.11.9"  # x.y.z, each part 0..255; absent = core default
```

Invalid values fail the config with a message naming the key. On load the core logs
`REALITY policy: client version 26.11.9, X25519MLKEM768 auto` at debug level. An unpatched mihomo ignores
unknown top-level keys, so the same config still starts on a stock core.

The app writes them from Settings → REALITY ("ML-KEM key share": Auto / Always / Never, "Client
version": empty = the subscription's value if it sets one, else the core default). Saving reloads
the running core's config.

### 0004-0015 Citrus client compatibility

[Citrus](https://github.com/getmikan/Citrus) is a mihomo fork some panels build configs for. These
twelve patches make the client side of its config surface work on this core without a fork: they are
the series [ClashFest](https://github.com/Nemu-x/ClashFest) ships as its 0003-0014, applied in the same
order after our 0003 (so ClashFest's number is ours minus one). Nine files are byte-identical to
ClashFest's, and their code comments keep ClashFest's numbering; syncing a later fix is a copy. The
four that differ:

- **0005** drops ClashFest's own `ParseRealityClientVersion` and uses the one from our 0003, which
  also takes a leading `v` (both reject anything that is not `x.y.z` with parts 0..255).
- **0008** keeps the stock fingerprint names case-sensitive, as in stock mihomo (ClashFest lowercases
  every name). The Xray table is ClashFest's: since mihomo v1.19.34 (metacubex/utls v1.9.0-alpha.1)
  both map `hellofirefox_148` and `hellosafari_26_3` to the real Firefox 148 and Safari 26.3
  parrots instead of Firefox 120 and Safari 16.0. Our test also checks that both carry the
  X25519MLKEM768 share.
- **0007** adds `github.com/metacubex/mldsa v0.1.1` to mihomo's own `go.mod` / `go.sum`: the core is
  built from mihomo's module here, while ClashFest pins the dependency in its outer module.
- **0004** carries later Citrus `dev` fixes of the XDrive client (its header lists them):
  `6f580ef9` + `a2cfd331` (a stream's write deadline or a cancelled dial fails that stream only, not
  the Mux.Cool session and its siblings; End frames are queued without blocking Close), `d447a87a`
  (a session whose conn takes over 30 s to accept one frame fails, so new dials stop queueing behind
  a dead storage), `94f62093` (a session without streams closes after 16 s, as Xray's mux client,
  instead of polling storage for the life of the proxy), `b1835036` (test of the cancelled-dial
  path), and the `transport/xdrive` hunk of `d3a24184` (the default storage TLS client verifies
  against `component/ca`'s roots, so `custom-certifactes` applies). Our own addition: a `template`
  key the decoder does not know is an error naming it, instead of being dropped; Xray's two-step
  `hrefPath` / `hrefMethod` operations (Xray `00c02777`) are not implemented and would otherwise run
  a different storage protocol than the panel configured. Mux.Cool is only used by `network:
  xdrive`; plain VLESS does not touch it.

| Patch | What a config gains | UA token |
|---|---|---|
| 0004 VLESS over XDrive | `network: xdrive` + `xdrive-opts` (Google Drive; the templated HTTP and local storages are refused in shipped builds, see 0016), client side only | `xdrive` |
| 0005 REALITY per-proxy client version | `reality-opts.client-version` overrides the global one from 0001/0003 | |
| 0006 chain groups | `type: chain`: hops in `proxies`, each dialed through the one before (`dialer-proxy` wiring at load), health check names the first broken hop | `chain` |
| 0007 REALITY mldsa65-verify | `reality-opts.mldsa65-verify` (Xray `mldsa65Verify`, share link `pqv`); without the patch the key is ignored and the client only believes it pins the server | `mldsa65` |
| 0008 Xray fingerprint names | `client-fingerprint: hellochrome_131`, `randomizednoalpn`, ... map to the nearest utls parrot instead of falling back to Go's own hello (`hellofirefox_148` and `hellosafari_26_3` to the real Firefox 148 and Safari 26.3). Only these Xray names are case-insensitive; stock names match exactly, as in stock mihomo (`Chrome` stays an unknown name) | |
| 0009 pin and name lists | `fingerprint` and `name-cert-verify` take comma-separated lists | `pin-list` |
| 0010 ECH Xray forms | `ech-opts.config` takes the `ECH CONFIGS` PEM; `ech-opts.query-server` | `ech-xray` |
| 0011 OpenVPN server identity | `verify-x509-name` / `-type`, `verify-server-name`, `tls-version-min` are enforced (vanilla ignores them: any certificate of the CA is trusted); a proxy without them is noted at debug level | |
| 0012 QUIC disable-mtu-discovery | the option on hysteria2 and masque | |
| 0013 tcp-connect-timeout | top-level `tcp-connect-timeout` (ms, 100..600000, default 5000) | |
| 0014 sniffer.skip-threshold | failed sniffs before a destination is skipped (was the constant 5) | |
| 0015 dns.serve-expired | `serve-expired`, `serve-expired-ttl`, `serve-expired-client-timeout` (RFC 8767) | |

Every patch carries its tests; the core build runs them (it vets and tests every package a patch
touches). Origin, design notes and the condition under which each patch goes away are in ClashFest's
`docs/core-patches.md`, sections 0003-0014. Not taken, by decision: DNSCrypt `sdns://`, the `PROTOCOL`
rule (it comes with a mihomo release), Citrus' XHTTP defaults, ML-KEM on by default, the protocols
Citrus removed, library forks.

### 0016 XDrive: local and template storage only in tests

SlothClash ships vanilla XDrive: Google Drive only. Two storages of 0004 let a config reach into
the user's machine and network, and both are refused wherever the node comes from (config.yaml,
http, file and inline proxy-providers, manual and local profiles):

- `service: local` keeps the storage in a folder whose path comes from the config. ClashFest refuses
  it on Android only; here the core can run under the privileged helper service (SYSTEM on Windows,
  root on macOS and Linux), where a config-chosen folder would be a privileged file read and write.
- `service: template` lets the config choose the method, URL, headers and body of every storage
  request. They are sent from the user's machine, to loopback and LAN hosts too, as soon as a health
  check dials the node: a subscription could drive requests against local services. Citrus refuses
  both services in http proxy-providers only; we refuse them everywhere.

The patch turns `xdrive.AllowLocalService` into `testing.Testing()` and adds
`xdrive.AllowTemplateService`, also `testing.Testing()`: the series' own tests keep using both
storages, a shipped binary never does. Such a node still loads, so one bad node does not fail a
subscription, but its storage (`disabledStorage`) touches no file and sends no request: every dial
through it fails with `xdrive service local (a folder on the device) is disabled in this build` or
`xdrive service template is disabled in this build`. The gate sits in the core, so it also covers
proxy-providers the core fetches itself. `TestTemplateServiceGate` checks that a refused template node sends no request to a
test server; `xdrive_hardening_test.go` checks the local gate on the built core: the folder of a local
node must not exist after the config is loaded (a build with the gate open creates it).

A service the build does not implement at all (`s3`, a typo, a different spelling such as `Template`
or `google_drive`, an empty service) is handled the same way. Vanilla 0004 fails validation for it,
and mihomo fails a whole http or file proxy-provider (or the whole config, for a top-level proxy)
when one entry fails to parse; providers the core downloads itself never pass through the app's
checks. Such a node now loads, sends no request and fails every dial with
`xdrive service "s3" is not supported by this build` (`xdrive.UnsupportedServiceError`). A refused
node, unsupported or gated off, is valid whatever its other options, since none of them is used.
Malformed options of a service the build runs are still load errors: a `google-drive` node without
three non-empty secrets, without `remote-folder` or with a bad `fronting` fails as before.
`TestUnsupportedServiceLoadsButNeverDials` checks the no-request dial through a counting HTTP
transport, `TestSupportedServiceStillValidated` the remaining load errors, and
`TestProviderLoadsUnsupportedXDriveService` parses a provider document with one unsupported and one
Google Drive node through the real provider parser: both load, only the first fails when dialed.

Delete together with 0004, or when XDrive drops local and template storage.

### 0024 (removed with mihomo v1.19.34)

0024 carried the Firefox 148 and Safari 26.3 hellos as data so that firefox and safari proxies could
offer X25519MLKEM768 to Xray 26.9.8+ servers while `metacubex/utls` 1.8.8 had no such parrots.
mihomo v1.19.34 moved to `metacubex/utls` v1.9.0-alpha.1, whose `HelloFirefox_Auto` and
`HelloSafari_Auto` are those same parrots (same extensions, groups, key shares, signature schemes
and cipher suites; Firefox reuses one X25519 key in both shares there too), so the patch was
deleted as its own condition said. Behaviour difference for users: with `reality-mlkem: off` and a
forced `support-x25519mlkem768`, firefox and safari now send the hybrid share, exactly as stock
mihomo v1.19.34 does. Its tests moved to 0002 (`TestRealityFirefoxSafariParrotsOfferMLKEM`,
`TestRealityHybridParrotsPassXrayGate`), and the REALITY lab models firefox and safari as hybrid
parrots for both the patched and the stock core.

### 0026 Citrus: root CA policy (`tls.ca-roots`, `tls.ca-denylist`)

Citrus (6183f272, 6b5ce5b9, d3a24184) lets a config choose where the roots of the core's own TLS
clients (proxies, DoH/DoT/DoQ, provider and geodata downloads) come from, and refuses chains through
state interception CAs (the Russian Trusted Root / Sub CAs, Kazakhstan's Qaznet and ISCA roots,
matched by the SHA-256 of their public key). Without the patch the core ignores both keys.

Citrus turns both on by default. Here they are opt-in: without the keys the pool is mihomo's own
(the system roots plus the `ca-certificates.crt` the build embeds, which is empty in mihomo's git and
in this build) and nothing is checked after verification, so a vanilla config behaves exactly as on
a stock core.

| Key | Effect |
|---|---|
| `ca-roots: both` | the system pool plus the embedded Mozilla bundle (`DISABLE_SYSTEM_CA` / `DISABLE_EMBED_CA` still narrow it) |
| `ca-roots: bundle` | the Mozilla bundle only: CAs installed on the device are ignored |
| `ca-roots: system` | the system pool only |
| `ca-denylist: true` | a verified chain through a denylisted CA fails with `certificate chain goes through the distrusted CA`; one clean chain is enough |

`tls.custom-certifactes` is added on top in every mode, and a chain anchored at one of them is exempt
from the denylist. `fingerprint` pinning and `skip-cert-verify` are explicit choices and are not
affected. The denylist is checked in `GetTLSConfig`, the `name-cert-verify` verifier, and the JLS,
Restls and ShadowQUIC clients that use the pool directly; with a policy set, the Sudoku `wss` client
also verifies against the core's pool instead of the platform's, and the DoH HTTP/3 probe keeps the
verifier. The XDrive storage client needs no hunk here: 0004 already builds its TLS config with
`GetTLSConfig`, so it follows the policy like every other client. The Tailscale control client is an exception, as in Citrus.

Most proxies keep the pool they were built with, and mihomo rebuilds it only in `ApplyConfig`, after
the proxies are parsed. With a policy (or when the running config had one), the config's pool is
installed before its proxies are parsed and put back if the config fails to parse; without one,
mihomo's flow is untouched.

The bundle is the file Citrus commits, curl's extract of Mozilla's store (Mozilla data of
2026-10-20), embedded as `component/ca/mozilla-roots.crt` and pinned by its SHA-256
(`796f1389…3e3cbe`) in a test. It adds about 200 KB to every core binary, whether or not a config
uses it.

Tests in the patch: the default policy builds mihomo's pool and installs no `VerifyConnection`;
`bundle` / `system` / `both` pools; a denylisted root is left out of the bundle and rejected from the
system pool; custom certificates win; pinning and `skip-cert-verify` pass; the caller's own
`VerifyConnection` still runs; every denylist entry matches its certificate (`testdata/denylist`);
the config's pool reaches an HTTPS proxy on the first parse and a failed parse restores the previous
one.

No mihomo counterpart. Delete when mihomo gets an equivalent root policy.

### 0027 Citrus: geodata SHA-256 pins (`geox-sha256`)

Citrus (395e8d4b, 85e07053) takes optional SHA-256 pins of the databases `geox-url` downloads:

```yaml
geox-sha256:
  geoip: ""   # 64 hex characters, "" = no pin
  geosite: ""
  mmdb: ""
  asn: ""
```

A pinned database with another SHA-256 is refused: a download at start goes to a temporary file
that replaces the old one only when it matches, a file already on disk that does not match is
replaced, and the updater refuses the new data. An invalid pin is a config error. Without a pin
(absent or empty) nothing is checked and the download path is mihomo's own; `/configs` shows
`geox-sha256` only when a pin is set. The app keeps the key in its place next to `geox-url`.

Tests in the patch: pin validation, per-type pins, an existing file against the current pin, a
mismatched download leaves the old file and no temporary file, an unpinned download is unchanged,
and `geox-sha256` parsing.

No mihomo counterpart. Delete when mihomo verifies geodata itself.

### 0028 XHTTP: default uplink-data-key

With `uplink-data-placement: header` or `cookie` (packet-up, uplink data in the request instead of
the body), mihomo names the chunks `<uplink-data-key>-<n>` (headers) or `<uplink-data-key>_<n>`
(cookies) and uses `uplink-data-key` as written. With the key unset it sends headers named `-0`,
`-1`, ... and cookies `_0`, `_1`, ..., which no Xray-compatible server reads: the upload is
dropped and the connection never carries data. Xray-core fills the key in when it loads the config
(`X-Data` for header and auto, `x_data` for cookie), Citrus does the same, and share links leave
`uplinkDataKey` out when it is the default, so such links did not work on this core.

The patch adds `Config.GetNormalizedUplinkDataKey(placement)`: an explicit key is returned as is,
otherwise `X-Data` for headers and `x_data` for cookies. The client builders
(`GetRequestHeaderWithPayload`, `GetRequestCookiesWithPayload`) and the inbound packet-up reader use
it, so a mihomo server with the key unset accepts uploads from Xray clients too. Only configs
that leave the key unset change, and those sent malformed requests before; an explicit key behaves
as in vanilla. Unlike Xray, a server in `auto` placement looks for cookies under `x_data` (Xray
looks for `X-Data_<n>`), the name a client in `cookie` placement actually sends. This is one
default, not the Citrus XHTTP defaults declined under 0004-0015.

Tests in the patch: default and explicit keys for both placements, a multi-chunk upload in GET
headers carrying `X-Data-0`, `X-Data-1`, ... and no header with an empty prefix, cookies named
`x_data_<n>`, and an upload built by the client read back by the server handler under the default
key for both placements. The Citrus lab cell `xhttp/reality-packet-up-GET-header-default-key`
passes on the patched core (the stock core still sends `-0`).

No upstream issue is claimed. Delete when mihomo defaults the key itself.

### 0029 TLS: Chrome 155 hello (`chrome155`)

Xray-core 26.11.9 sends Chrome 155 as its default fingerprint, and Citrus v1.0.0-beta.3 makes its
`chrome` Chrome 155 too (through its utls fork). `metacubex/utls` v1.9.0-alpha.1 (pinned by mihomo
v1.19.34) still stops at Chrome 133. The patch carries the profile as data in
`component/tls/chrome155.go` and builds the hello through `HelloCustom` + `ApplyPreset`; the
library stays the one mihomo pins. The profile is
refraction-networking/utls `6ebdceb2` (`HelloChrome_155`, checked there against a capture of Chrome
155.0.8059.40), the same one Citrus ships (getmikan/utls `a6dee38a`); the wiring follows
[Rerowros/veles](https://github.com/Rerowros/veles) (`component/tls/chrome155.go`, GPL-3.0). Against
Chrome 133 the hello gains a GREASE value and the ML-DSA-44/65/87 schemes at the head of
`signature_algorithms` (advertised only, as in the browser: nothing here verifies them) and the
`trust_anchors` extension (`0xca34`) with 28 Chrome Root Store IDs.

| Name | Hello |
|---|---|
| `chrome155`, `hellochrome_155` (any case), `hellochrome_auto` (Xray's name, any case) | Chrome 155 |
| `chrome` (stock), `chrome133`, `hellochrome_133` | Chrome 133, as in stock mihomo |

`chrome` keeps its stock meaning: a stock config sends the same hello as on a stock core, and a
Citrus subscription that writes `client-fingerprint: chrome` gets Chrome 133 here. A config that
wants Chrome 155 names it. `hellochrome_auto` is not a stock name (stock mihomo sends Go's own hello
for it), so it follows Xray. The ID is unknown to utls: every client goes through `tlsC.UClient`
(REALITY, JLS and `transport/jls` now included), and a test fails when code outside
`component/tls` calls `utls.UClient` directly. A config with a TLS session cache is handled as utls
handles its own parrots (resumption skipped instead of the HelloCustom panic). REALITY needs no
special case: the hello carries the hybrid share, and `reality-mlkem: off` or a classic Auto
verdict removes it exactly as for chrome.

The default REALITY client version moves from `26.9.9` to `26.11.9`, the Xray release the
series was checked against (an explicit `reality-client-version` still wins).

Tests in the patch: twenty generated hellos per name match the capture
(`testdata/chrome155_clienthello.hex`, from refraction-networking/utls) modulo extension order,
GREASE values, random, key material and the GREASE ECH body; `chrome` and `chrome133` stay Chrome 133
without `trust_anchors`; specs are fresh and the GREASE signature scheme is drawn per hello; a
session cache does not panic and leaves the caller's config alone; a REALITY handshake against
utls' own REALITY server authenticates with the classic and the hybrid share and puts Chrome 155 on
the wire; JLS client and server complete with `chrome155`. The REALITY lab probes `chrome155` against
24.12.31 to 26.11.9, forced and Auto.

mihomo: none claimed. Delete when mihomo moves to a utls release that ships `HelloChrome_155`.

### 0030 REALITY: one probe after silent handshakes

0002 learns a server's key share only from an answer: a cover-site certificate means the hello was
relayed. A server that closes the connection instead (an Xray 26.9.8+ server whose cover site is
unreachable, so it cannot relay a classic hello) never answers the wrong share, and Auto would stay
on it forever. The patch counts handshakes that ended before the server answered (a reset, EOF,
timeout, cancelled request, an alert or a non-TLS answer instead of a certificate chain) per
server and public key. They still never flip or unpin a verdict. After three in a row the next
attempt uses the other share once: success pins it, failure is a stale report and changes nothing,
and the count starts over. Any answer resets the count. Only Auto probes; `on`, `off` and a per-proxy
`support-x25519mlkem768` do not.

The idea is the silent probe of [Rerowros/veles](https://github.com/Rerowros/veles)
(`realityClassify`, GPL-3.0). Not taken from there: counting any failure after a ServerHello as a
refusal (here only a certificate chain that is not the REALITY one counts, the signal measured for
0002) and swapping in Chrome's hello for a fingerprint without the hybrid share (the fingerprint is
the user's choice, see 0002).

Tests in the patch: silent handshakes never move a pinned verdict; a probe after three, at most one
per round, a silent or refused probe is stale and a successful one pins; an answer in between
resets the count; no probe outside Auto; and end to end, a server that closes on a classic hello and
authenticates a hybrid one is learned on the fourth dial and stays learned.

mihomo: none claimed. Delete together with 0002.

### 0031 REALITY: a fingerprint for the hybrid handshakes (`mlkem-client-fingerprint`)

0002 never swaps the configured fingerprint: when a server needs the X25519MLKEM768 share and the
proxy's parrot has none (`ios`, `edge`, `chrome120`, `firefox120`, `safari16`, ...), its classic
hello goes out unchanged and cannot reach an Xray 26.9.8+ server. The patch adds an opt-in key that
names the hello for exactly those handshakes:

```yaml
reality-opts:
  public-key: ...
  mlkem-client-fingerprint: firefox   # any name client-fingerprint takes whose hello has the share
```

The hello is used for every handshake that offers the hybrid share (`support-x25519mlkem768`, policy
`on`, or Auto after the server relayed a classic hello); classic handshakes keep
`client-fingerprint`. A name without the share (`ios`, `chrome120`, ...) or an unknown name is
ignored with a warning (0043; it failed the proxy at load time before). `random` is one pick per process and may land on `ios`; chrome, one of its
picks, is used then, so the config does not fail on some starts only. Without the key nothing
changes. The choice stays with the config: the core never picks a hello on its own.

The key and its checks are [Rerowros/veles](https://github.com/Rerowros/veles) P7 (GPL-3.0); Veles
also swaps in chrome on its own for a parrot without the share, which is not taken (see 0002).

Tests in the patch: which parrots carry the share (chrome, chrome155, firefox, safari, hellochrome_131
yes; ios, edge, chrome120, firefox120, safari16, hellochrome_120 no); name checks and the `random`
fallback; on loopback, the hello is Firefox only on hybrid handshakes (Auto after a relay, `on`,
forced) and the configured iOS hello otherwise. Old parrots that share the client name of a current
one (`chrome120` is "Chrome" like `chrome`) send their classic hello under a hybrid verdict and never
reach the memo, because 0002 looks at the key shares the hello really carries, not at the client name.

mihomo: none claimed. Delete together with 0002.

### 0032 TLS: ClientHello fragmentation per proxy (`fragment-opts`)

Some networks reset a TCP connection as soon as they can read a whole TLS ClientHello with a
blocked SNI in one record or one segment. Xray's finalmask `fragment` splits the hello so they
cannot; mihomo has nothing comparable for proxies. The patch adds an opt-in block on any proxy:

```yaml
fragment-opts:
  packets: tlshello   # "tlshello" (default) or a range of writes, "1-3"
  length: 10-20       # bytes per piece (default 10-20)
  delay: 0            # ms between pieces (default 0)
  max-split: 0        # at most this many pieces, 0 = no limit
```

The names and values follow Xray finalmask `fragment` (Xray-core v26.10.21, MPL-2.0):

- `tlshello`: a first write that is a whole ClientHello record is re-framed into several TLS records
  of `length` bytes each. With delay 0 they go out in one write (the kernel segments as usual);
  with a delay each record is its own write followed by the pause.
- `N-M`: writes N to M of the connection are cut into raw TCP pieces of `length` bytes, no
  re-framing.

Everything after that passes untouched. Only TCP connections of the proxy's own dialer are wrapped
(UDP and QUIC are not), so the outer TLS or REALITY hello of `vless`, `trojan`, `vmess`, `anytls`,
... is what gets split. An invalid block is dropped with a warning at load time and the proxy runs
unsplit (0043; it failed the proxy before). A VLESS or VMess share link
with Xray's `fm` parameter (`{"tcp":[{"type":"fragment","settings":{...}}]}`) gets the same block
when the core parses it; other masks are ignored, and a mask that does not parse is dropped, not
the link. Without the block nothing changes: the dialer is the stock one.

Ported from [Rerowros/veles](https://github.com/Rerowros/veles) P19 (`component/fragment`, GPL-3.0).

Tests in the patch: parsing and defaults; `tlshello` merged and delayed (the records below TLS are
valid, re-assemble to the original hello, a TLS server still completes the handshake and echoes up
to 256 KiB, and later writes pass one to one); raw TCP pieces; off by default; a first write that is not a ClientHello passes untouched;
and a model of the middlebox (`dpifilter`, test-only) that resets a connection whose first record,
or first segment, holds a whole ClientHello with SNI: without the block it resets, with the right
mode it passes. The dialer of vless and trojan proxies is wrapped only when the block is set;
`ParseProxy` takes YAML numbers and refuses bad ranges; the `fm` mapping.

mihomo: none claimed. Delete when mihomo has its own ClientHello fragmentation for proxies.

### 0033 gRPC: frame reader without recursion

mihomo's gun (gRPC transport) reader called itself once per frame header, so a peer that sends a
stream of empty frames grows the stack until the process dies (a fatal stack overflow, not an
error), and a protobuf length larger than its gRPC message was taken as is. The patch reads frame
headers in a loop and refuses a payload length beyond its gRPC message (or beyond `math.MaxInt32`)
with `ErrInvalidLength`. Well-formed streams read exactly as before. The reader is shared by the
client and the server side of `grpc` transports.

From [Rerowros/veles](https://github.com/Rerowros/veles) `transport/gun/gun.go` (GPL-3.0). Tests:
200 000 empty frames under a 1 MiB stack limit (the old reader dies), oversized lengths, and a
payload split across reads.

mihomo: none claimed. Delete when mihomo's reader loops.

### 0034 XHTTP: per-direction deadlines that only end blocked operations

mihomo's XHTTP connection keeps one timer for both directions and closes the whole connection when
it fires, busy or idle; `SetReadDeadline` and `SetWriteDeadline` both reset that one timer, so
setting one direction moves (or with a zero time clears) the other. A multiplexer that keeps a
write deadline ahead of its writes (yamux, smux) tears down an idle session that way. The patch
gives each direction its own deadline: an operation that starts after it fails at once with
`os.ErrDeadlineExceeded`, one still blocked when it passes is ended by closing the connection (the
only way to unblock the HTTP body), and an idle connection stays open. `Close` runs once.

From [Rerowros/veles](https://github.com/Rerowros/veles) `transport/xhttp/conn.go`, which took it
from getmikan/Citrus (GPL-3.0). Tests: an idle deadline keeps the connection open and later
operations time out until it is moved, a blocked read ends with a timeout, a cleared deadline has no
effect, and `Close` runs its hooks once.

mihomo: none claimed. Delete when mihomo's XHTTP conn keeps separate deadlines.

### 0035 Share links: no credentials in the skip warning

When the core parses a subscription of share links (a proxy-provider whose body is not YAML) and a
`vless://` or `vmess://` link fails, mihomo logs `error:... line:<the whole link>`: the UUID, the
REALITY keys and any password end up in the log, which users paste into bug reports. The patch logs
`skip vless link to <host:port> (<name>): <error>` instead. Nothing else changes; the link is
skipped as before.

From [Rerowros/veles](https://github.com/Rerowros/veles) `common/convert/converter.go` (GPL-3.0).
Tests: a failing VLESS link with a REALITY key and a failing VMess link are logged without the UUID,
the key or the query, and with the server and the name.

mihomo: none claimed. Delete when mihomo stops logging the link.

### 0036 external-ui: never a directory that holds the core's files

`external-ui` (with `external-ui-name`) is served at `/ui` without the controller secret, and a UI
update (`POST /upgrade/ui`) first empties that directory. mihomo only checks that the path is inside
the home directory or a `SAFE_PATHS` root, so a config, a subscription included, can set
`external-ui: ./`: `/ui/config.yaml` then serves the running config (the controller secret, every
node's credentials) to anything that can reach the controller, a web page through DNS rebinding
included, and a UI update would delete the core's files.

The patch adds `C.Path.HoldsCoreState` (the home directory, the directory of the config file, a
`SAFE_PATHS` root, or an ancestor of one of them) and `config.CheckExternalUI`. Such an
`external-ui` does not fail the config, since one bad key from a subscription should not stop the
core: the UI is turned off with the warning `External UI disabled: external-ui ... would hold the
files of the core`, so `/ui` serves nothing and the updater keeps its default path. The `-ext-ui`
command-line flag with such a directory is a fatal error. A UI in a subdirectory (`ui`,
`ui/zashboard`, the default) is unchanged.

From [Rerowros/veles](https://github.com/Rerowros/veles) `constant/path.go`, `config/config.go` and
`main.go` (GPL-3.0). Tests: `HoldsCoreState` for the home, its parents, a `SAFE_PATHS` root, a
config directory outside the home and their subdirectories; `CheckExternalUI` for the cases above;
a config with `external-ui: .`, `./` or the home directory loads with the UI off and the warning, and
`ui` + `zashboard` is kept.

mihomo: none claimed. Delete when mihomo refuses such a directory itself.

### 0037 XHTTP: packet-up keeps several uploads in flight

In `packet-up` mode mihomo sends an upload request and waits for its response before it sends the
next one, so upload speed is capped at one `sc-max-each-post-bytes` per round trip plus
`sc-min-posts-interval-ms`, whatever the link. Xray's client does not wait: it starts an upload
every `sc-min-posts-interval-ms` (30 ms by default) and the server puts the uploads back in order by
seq, buffering up to `sc-max-buffered-posts` out-of-order uploads (30 by default in Xray, mihomo and
Citrus) and dropping the session past that.

The patch does the same with a bound. The next upload starts once the **headers** of the previous
one are written, so the server sees the seqs in order while the bodies go out side by side; the
interval paces uploads, not writes, so data after a pause goes out at once. Uploads wait for their
response in a window of 8 seqs: seq N starts only once seq N-8 has been answered. The window is
counted in seqs, not requests, so a server never holds more than 7 uploads ahead of the one it waits
for, however the requests are reordered; a slow seq holds the window instead of letting later ones
run past the server's buffer. `sc-max-each-post-bytes` and `sc-min-posts-interval-ms` keep their
meaning. A failed upload (transport error or a status other than 200) aborts the others and fails
the next `Write`, as a failed upload did before. `Close` waits up to a second for the uploads in
flight, then cancels them. With `alpn: [http/1.1]` every upload still waits for its response:
HTTP/1.1 cannot multiplex, so each upload in flight would need a connection (and a TLS or REALITY
handshake) of its own. The server side is unchanged; mihomo's listener already reorders by seq.

The client code is the same as ClashFest core patch 0038
([Nemu-x/ClashFest#295](https://github.com/Nemu-x/ClashFest/pull/295)); only the patch number in
its comments differs, so the two clients stay in sync. The first version of this patch started the
next upload only once the whole previous request (body included) was written, like Xray's client.
Behind a reverse proxy or CDN that gives each HTTP/2 stream a small flow-control window, that
serialises the bodies and gains nothing over stock (nginx below: 10 Mbit/s at 50 ms against 56 when
the next upload starts after the headers). Direct to Xray or Citrus the two are within noise.

Why 8: at the default 30 ms interval 8 uploads keep the pipeline full up to a 240 ms round trip, and
the bound stays far below the default buffer of 30. Server limits checked in the sources:
Xray 24.12.31 to 26.x fail a session once more than `scMaxBufferedPosts` uploads wait past the
missing seq (its client has no bound at all and relies on the interval); mihomo's queue does the
same; Citrus (and its own client, which keeps up to 30 in flight) also answers 503 to more than
`sc-max-buffered-posts` uploads in progress before the client has authenticated. So the patch
works with a server's `sc-max-buffered-posts` down to 7 (Xray, mihomo) or 8 (Citrus).

Measured (lab on Windows, Docker Desktop; 16 MiB POST through the core's HTTP proxy to a hash
endpoint, VLESS-XHTTP packet-up over h2 with default `sc-*` settings; round trip added by a
delaying TCP proxy in front of the server; 5 rounds per cell with the order of the cores rotated
each round, median [min-max] Mbit/s). stock is the v1.19.34 release binary; write-wait is the first
version of this patch (next upload after the whole request); 0037 is this patch. Xray 26.11.9 and
Citrus beta.2 are reached over REALITY; nginx-front is nginx 1.27 terminating TLS with h2 and
proxying HTTP/1.1 to Xray 26.11.9 (`proxy_request_buffering off`):

| Server | Added RTT | stock | write-wait | 0037 |
| --- | --- | --- | --- | --- |
| Xray 26.11.9 | 0 | 130 [44-139] | 167 [146-169] | 171 [151-177] |
| Xray 26.11.9 | 30 ms | 88 [82-90] | 147 [136-157] | 158 [140-159] |
| Xray 26.11.9 | 100 ms | 48 [34-49] | 63 [43-63] | 60 [41-61] |
| Citrus beta.2 | 0 | 167 [165-169] | 173 [166-176] | 175 [144-176] |
| Citrus beta.2 | 30 ms | 96 [94-98] | 144 [34-152] | 156 [149-161] |
| Citrus beta.2 | 100 ms | 48 [47-50] | 59 [42-60] | 59 [58-61] |
| nginx-front | 0 | 179 [161-187] | 249 [111-250] | 250 [187-251] |
| nginx-front | 50 ms | 9 [9-9] | 10 [9-10] | 56 [56-57] |
| nginx-front | 100 ms | 5 [5-5] | 5 [5-5] | 29 [29-29] |

An earlier run of the write-wait version against Xray 24.12.31 gave the same picture as 26.11.9
(132 / 88 / 47 stock against 174 / 157 / 64 at 0 / 30 / 100 ms). Direct to the server at 100 ms
every client is likely held by the server's HTTP/2 receive window (all uploads of a session share
one connection), so more requests in flight do not help there.

The seq window follows [Rerowros/veles](https://github.com/Rerowros/veles) (P5/P8,
`transport/xhttp/client.go`, GPL-3.0); the HTTP/1.1 exception follows getmikan/Citrus
(`transport/xhttp/client.go`, GPL-3.0). Veles' server changes and its request timeout are not
taken: the server already reorders, and a stuck upload is ended by the connection's deadlines
(0034) or `Close`. Tests (`packet_up_pipelining_test.go`, the same as ClashFest's, helpers after
Veles' `packet_up_veles_test.go`): the stream is reassembled in order while the server answers out
of order, over h2 and HTTP/1.1, with the uplink in POST bodies and in GET headers; at most 8 (one
over HTTP/1.1) are in flight and `Write` blocks while the server holds every response; a slow seq 0
holds seq 8 back while 1-7 are answered, against a queue the size of Xray's smallest
`scMaxBufferedPosts` that holds the window; the interval paces requests, not writes; a refused
upload aborts the others and fails `Write`; `Close` with stuck uploads returns and leaves no
goroutine; `Close` delivers the tail; with a 100 ms response time pipelining is several times
faster; the whole client against mihomo's server handler echoes the stream back. Lab:
`TestXHTTPPacketUp` in the REALITY lab (16 MiB through Xray 24.12.31, 25.7.25, 26.11.9 and 26.11.9
with `scMaxBufferedPosts: 7`, hash checked, speed logged), and the Citrus lab's
`xhttp/reality-packet-up-upload` (also with `sc-max-buffered-posts: 8`) and `xhttp/h3-packet-up`
cells upload 8 MiB with a hash check.

mihomo: none claimed. Delete when mihomo's packet-up client keeps uploads in flight with a bound
like this one.

### 0038 Relay: small buffer while idle, batched writes while busy, lazy `BufferedConn` reader

`N.Relay` copies both directions with sing's `bufio.Copy`. For a source that is neither a socket nor
a read waiter, which is every TLS-based outbound (Trojan, VLESS/VMess over TLS, REALITY), that copy
takes a 32 KiB pool buffer before each read: an idle proxied connection holds one on its download
side for as long as it stays open, and during a download every decrypted TLS record goes to the
inbound socket with a `write(2)` of its own. Every inbound connection is also wrapped in a
`BufferedConn` whose 4 KiB reader was made at once and, once the connection had been peeked
(sniffing, the mixed port), kept for the whole relay.

The patch has three parts, each in `common/net`:

- **Small buffer while idle** (`relay_copy.go`): `copyConn` is `bufio.Copy` with another fallback for
  such sources. It reads into a 2 KiB buffer while the connection looks idle and into full pool
  buffers while data keeps coming; a read that fills the small buffer switches up, two short reads
  in a row switch back. Cached data, Vision's replaceable reader and writer, splice and read waiters
  (sockets, Shadowsocks) keep `bufio.Copy`'s own code.
- **Batched writes** (`relay_batch.go`): while a transfer runs on full buffers and the destination
  unwraps to a socket, a reader goroutine decrypts up to 8 buffers ahead and the copy writes
  everything read meanwhile with one `writev(2)`. The reader never waits for data: when the burst
  ends it hands the source back, so an idle connection has no extra goroutine or buffer. Order is
  kept (one reader, a FIFO channel); a read error or EOF is returned only after every buffer read
  before it was written, so half-close works as before; after a write error the reader exits when
  the relay closes the connection. Uploads (socket to proxy) and socket-to-socket copies (splice,
  `DIRECT`) do not go through it.
- **Lazy `BufferedConn` reader** (`bufconn.go`): the reader is made on first use, a read without one
  goes straight to the connection, and `ReaderReplaceable` drops a drained reader when the relay
  unwraps the connection. Buffered data is never dropped.

From getmikan/Citrus (GPL-3.0) `common/net` (commits 6c1d881e, d23b8008, 415e7791, 316b3af7,
8c11680f, b00599ab), in the form [Rerowros/veles](https://github.com/Rerowros/veles) carries it as
its P12. Not taken, measured or judged not worth the risk here: Citrus' wait on a TLS connection
without a buffer and its AnyTLS queue (both need Citrus' own forks), the 64 KiB socket reads of the
upload side (no gain in the measurement below, and they change the write size every outbound
protocol sees), and the scheduler yields of the copy loops.

Measured in Docker (golang:1.26 image, Linux): load generator → SOCKS on the client core (limited to
2 CPUs) → Trojan (TLS) or Shadowsocks 2022 → stock v1.19.34 + series server (4 CPUs) → target, all
on one Docker network; stock series vs series + 0038, interleaved runs, medians. The host ran other
Docker labs at the same time, so single runs vary by up to ±30 %.

| Trojan download, 8 s, 7 runs each | stock series | + 0038 | paired median | wins |
| --- | --- | --- | --- | --- |
| 1 stream | 991 MB/s, 1.07 CPU s/GB | 1251 MB/s, 1.18 CPU s/GB | +18 % MB/s | 6/7 |
| 4 streams | 2276 MB/s, 0.88 CPU s/GB | 2663 MB/s, 0.75 CPU s/GB | +25 % MB/s, −20 % CPU/GB | 6/7 |
| 16 streams | 2100 MB/s, 0.97 CPU s/GB | 2897 MB/s, 0.70 CPU s/GB | +34 % MB/s, −26 % CPU/GB | 7/7 |

The batched writes give all of the throughput gain; the small buffer alone is neutral (paired median
0.91-1.05 of stock). A single stream uses the second core for decryption while the first writes, so
it is faster at slightly more CPU per GB.

Client RSS growth for 2000 idle connections (3 runs each, first round): Trojan 153 MB stock, 134 MB
with the lazy reader alone, 93 MB with the small buffer as well (a second round, stock against the
whole patch: 140 MB → 96 MB, about 22 KB less per idle connection). Shadowsocks 2022 is a read waiter
and holds no idle buffer already: 70 MB → 71 MB. Uploads, Shadowsocks 2022 and `DIRECT` throughput
were unchanged within the noise (5 builds × 3 rounds × 9 tests).

Tests (from Citrus, cut to what is ported): copies of up to 8 MiB through the adaptive and the
batched copy with reads of every size; the exact buffer size of every read through a burst and back
(with and without Vision's replaceable reader); batches gathered while a write is blocked are
bounded by the read-ahead and keep their order; a write error ends the batched copy with that error
and the reader goroutine exits; a relayed TLS connection with a 6 MiB upload, a half-close and a
5 MiB answer; the `BufferedConn` reader made only by a peek, dropped once drained, and dropped while
a relay waits on a peeked connection. `common/net` passes with `-race`.

mihomo: none claimed. Delete when sing's `bufio.Copy` stops holding a pool buffer while it waits on
a TLS source and writes a burst with one call, and `BufferedConn` makes its reader lazily.

### 0039 VLESS: Mux.Cool client (`mux.cool`)

Xray clients can multiplex a node's connections (outbound `mux`): TCP streams and UDP share a few
VLESS connections ("carriers"), each one VLESS request with the Mux command, and UDP rides them as
XUDP. mihomo has only sing-mux (`smux`), which an Xray server does not speak. The patch adds an
opt-in block on `vless` proxies, with the names and defaults of
[Rerowros/veles](https://github.com/Rerowros/veles) so configs written for Veles load unchanged:

```yaml
mux.cool:
  enabled: true
  max-concurrency: 8        # sessions at once per carrier (default 8)
  max-connections: 128      # sessions over a carrier's lifetime, then a new one (default 128)
  max-carriers: 0           # carriers at once, 0 = no limit
  xudp-concurrency: 0       # > 0: UDP gets its own pool of that width; 0 = shares the TCP pool
  xudp-proxy-udp443: reject # reject (default) | allow | skip
```

`xudp-proxy-udp443` is Xray's policy for UDP/443 (QUIC): `reject` refuses it, so browsers fall back
to TCP inside the mux; `allow` carries it over the mux; `skip` sends it over a plain VLESS
connection (with the proxy's own `packet-encoding`). A carrier idle for 16 s closes; a session
waits up to 100 ms for its first data so the New frame carries it, as in Xray.

Ignored at load time with a warning that names the conflict (0043; a config error before):
`mux.cool` on a non-`vless` proxy, together with an
enabled `smux`, with a Vision `flow` (Vision splices the TLS of one TCP connection; Xray refuses
mux with Vision for TCP too), and with `network: xdrive` (0004 already runs its own Mux.Cool
client inside the outbound; the two stay separate because 0004's is TCP-only and tied to the XDrive
session lifetime, and merging would change 0004). A disabled block is ignored. Without the block
nothing changes: the VLESS outbound sends the Mux command only for the carrier dial the wrapper
marks in its context (the exact metadata of that dial), so a plain connection to `v1.mux.cool`, or a
`dialer-proxy` hop that inherits the context, stays an ordinary TCP request. Share links carry no
mux setting (Veles' share-link changes are 0032 and 0035), so the converter is untouched.

Ported from Veles P15, client side, at f3d6ddaf (v1.19.33-veles.3; added in 278fbabc): the
`transport/muxcool` client (codec, sessions, pool, carrier limiter), the `MuxCool` wrapper and the
parser block. Veles took P15 from [legiz-ru/Prizrak-Core](https://github.com/legiz-ru/Prizrak-Core)
(branch `v1-19-34`), author Jolymmiles, commits 8ab053b11ea8, 321b7c1a2615, 88ff3e6e8223,
00806cdf91f4 and 9090c2c0ee19. Licence: Veles and Prizrak-Core (a fork of snakem982/mihomo) are
GPL-3.0, like mihomo; the ported files carry no headers and there is no NOTICE. The server side
(`server*.go`, the listener) and the tests that need it or an Xray binary are left out.

Tests in the patch (Veles' client tests): the codec against Xray's frame vectors and malformed
input; sessions (full duplex, deadlines, End/Error, a payload-free New for server-first protocols);
packet sessions (XUDP frames, datagram boundaries, a response without target, a full queue that
does not stall the carrier); the worker (serialized writes, demultiplexing, unknown sessions,
malformed frames, write failure); the pool (reuse and growth at the limit, lifetime rotation with
monotonic ids, idle close, coalesced dials, `max-carriers` shared by the TCP and XUDP pools, close
during a dial); an independent Xray-compatible echo server for streams, stress and XUDP GlobalID
across carriers; the wrapper (sentinel dial, UDP/443 policies, GlobalID, pools, close order) and
the parser (defaults, every refusal above). SlothClash's own: the Mux command only for the marked
carrier, and `mux.cool` over xdrive refused.

Lab (`tests/reality-lab/muxcool_test.go`, same `XRAY_LAB=1` switch, runs in "Core build"): Xray
26.11.9 in Docker with a plain VLESS inbound, the core under test in front, a counting TCP relay per
proxy. 8 concurrent streams of 1 MiB each come back intact over 1 carrier (8 connections without
the key); UDP joins that carrier as XUDP with every datagram echoed; UDP/443 is carried (`allow`),
refused with no connection and the reason in the log (`reject`) or sent over one plain VLESS
connection (`skip`); the stock core ignores the key and opens 8 connections. Measured on Windows
(Docker Desktop, loopback, 4 runs): 8 x 1 MiB echoed in a median 256 ms (200-257) over the mux and
245 ms (225-310) without it, the same within noise; the gain is fewer handshakes on real paths,
not loopback throughput.

mihomo: none claimed. Delete when mihomo has an Xray Mux.Cool client.

### 0040 Listeners: closed flag without a data race

The accept and read loops of 20 inbound listeners in mihomo (socks TCP/UDP, http, mixed, redir,
tproxy TCP/UDP, tunnel TCP/UDP, shadowsocks TCP/UDP, sing_shadowsocks, sing_vmess, sing_vless,
trojan, snell, anytls, sudoku, tuic, shadowquic) check a plain `closed bool` after `Accept` or
`ReadFrom` fails, to tell a closed listener from a transient error, while `Close` sets it from
another goroutine. That is a data race. After a single `Close` the race detector does not see it
(closing the socket happens to order the two accesses), but a second `Close` writes the flag again
with nothing ordering it against the loop's read. The chain-group tests of 0006 close their
listeners twice (once in the test, once in cleanup), so `go test -race ./config` failed on vanilla
v1.19.34 with races in `listener/socks` and `listener/sing_shadowsocks`. The patch makes the flag
an `atomic.Bool` (`Store` in `Close`, `Load` in the loops); nothing else changes. Listeners that
only ever write the flag (sing_hysteria2, hysteria2_realm, sing_tun, trusttunnel) are left alone.

User impact: none observed. A racing `bool` read on amd64/arm64 gives a stale value at worst, and
the loop sees the error again on the next turn; the fix is about correctness under the Go memory
model and a clean `-race` run.

Own code (SlothClash). Test: `listener/close_race_test.go` opens each of the 16 inbound types above
(socks, http and mixed with UDP, shadowsocks with an AEAD and a stream cipher, which take the sing
and the embedded server; tproxy is skipped where it cannot listen: without CAP_NET_ADMIN on Linux,
and on other systems), closes it, waits 100 ms for the loops to read the flag and closes it again.
Without the fix `go test -race` reports 20 races there (every changed file; the shadowquic one only
when `Serve` returns an error, so not on every run); with it, none. Without `-race` it checks that a
second `Close` neither panics nor hangs.

**Race job.** `node scripts/core-build.mjs --test-only --race` runs the tests of every patched
package under the race detector (cgo on, no vet), and the `patches (race)` job of
`core-build.yml` runs it on ubuntu. With this patch every patched package passes: 4 runs in a
golang:1.26 container capped at 4 CPUs, warm build cache, took 83–97 s for the tests (median
84 s), no race and no failure; the CI job, clone and cold race build included, took 3 min 21 s on
its first run. Packages the series does not touch are not run: `listener/inbound` (mihomo's own
inbound tests) still reports races in `transport/vless/vision` and `transport/anytls/session`,
which are out of scope here.

mihomo: none claimed. Delete when mihomo's listeners use an atomic (or `net.ErrClosed`) for this.

### 0041 REALITY: chrome when no `client-fingerprint` is set

REALITY only works over uTLS, and stock mihomo fails every dial of a REALITY proxy without
`client-fingerprint` with `REALITY is based on uTLS, please set a client-fingerprint`. Xray clients
send chrome when a share link has no `fp=`, so such links (and hand-written configs that leave the
key out) worked everywhere but here. The patch dials them with the `chrome` hello. That is Chrome 133,
the stock meaning of `chrome` (0029 leaves it alone); a config that wants Chrome 155 names
`chrome155`.

Only the empty value changes. `client-fingerprint: none` (and Xray's `unsafe` / `hellogolang`, see
0008) still means no uTLS and still fails the dial; an explicit fingerprint is used as written; a
plain TLS proxy without the key keeps Go's own hello. The default is applied in `StreamTLSConn`,
which every REALITY dial goes through (VLESS, VMess and Trojan, every transport, proxy-providers
included), after config parsing, so 0031's `mlkem-client-fingerprint` and 0002's key-share choice
see chrome like an explicit `chrome`.

Ported from [Nemu-x/ClashFest](https://github.com/Nemu-x/ClashFest) core patch 0032 (PR #291,
GPL-3.0), which takes it from [Rerowros/veles](https://github.com/Rerowros/veles) P7 (GPL-3.0).

Tests in the patch (`transport/vmess`, over a pipe, reading the ClientHello the dial sends): without
the key the REALITY hello is chrome's (cipher suites, groups, signature schemes and versions, GREASE
normalised, 32-byte REALITY session id) and carries no ML-DSA scheme, so it is Chrome 133 and not
Chrome 155; `none`, `unsafe` and `HelloGolang` still fail; `firefox`, `safari`, `ios` and `chrome155`
keep their own hellos; plain TLS without the key sends the same hello as with `none`, not chrome's.
The first test fails on the series without this patch. The REALITY lab has a no-fingerprint row (Auto
and forced) on every browser server: the patched core passes it like `chrome`, the stock core fails
it.

mihomo: none claimed. Delete when mihomo picks a default fingerprint for REALITY itself.

### 0042 Snell v6: warning for `mode: unsafe-raw`

mihomo v1.19.34 brought Snell v6 with three modes. `unsafe-raw` drops the crypto as well as the
traffic shaping: it never uses the PSK, so there is no authentication and no encryption. Traffic to
such a server is plaintext, and an `unsafe-raw` listener is an open proxy to anyone who reaches its
port. Citrus refuses the mode for that reason (`transport/snell/v6.go`: "it does not use the psk, use
default or unshaped").

The core keeps it accepted, as stock mihomo does, so a subscription with such a node still loads, but
it logs one warning per proxy and per listener when the config loads:

- outbound, in `adapter/outbound` `NewSnell` after the mode is parsed: `snell <name>: mode unsafe-raw
  does not use the psk: no authentication and no encryption, traffic to this server is plaintext; use
  mode default or unshaped`;
- inbound, in `listener` `ParseListener` after the listener is built: `snell inbound <name>: ... this
  listener is an open proxy and its traffic is plaintext; ...`. The check sits in `ParseListener`
  rather than in `listener/inbound`, so the series still does not touch that package (its stock
  tests report races, see 0040).

`default`, `unshaped` (and no `mode`) and Snell before v6 do not warn. The warning is a core log line
only; the app adds no text of its own.

Own code (SlothClash), the same patch body as [Nemu-x/ClashFest](https://github.com/Nemu-x/ClashFest)
core patch 0039. Tests in the patch (`adapter/outbound`, `listener`): v6 proxies and listeners with
no mode, `default`, `unshaped` and `unsafe-raw`, plus a v4 one, are all built; the log, read through
`log.Subscribe`, has exactly one warning for the `unsafe-raw` one and none for the others. Both fail
on the series without the patch.

mihomo: none claimed. Delete when mihomo warns about or refuses `unsafe-raw` itself.

### 0043 Proxy options: unusable values are ignored, not fatal

`fragment-opts` (0032), `mux.cool` (0039), `reality-opts.client-version` (0005) and
`reality-opts.mlkem-client-fingerprint` (0031) failed the whole profile when a value could not apply,
so one such node made the core reject a subscription that stock mihomo, which ignores keys it does
not know, loads. Each is now dropped with a warning in the core log and the proxy loads without it:

- `fragment-opts` that does not decode or parse: no fragmentation (`[Proxy] <name>: ignore
  unsupported fragment-opts: ...`); the caller's mapping is copied, not modified;
- `mux.cool` with invalid options, on a non-vless proxy, with a Vision `flow`, with enabled `smux` or
  with `network: xdrive`, and a non-map `mux.cool`: no MuxCool wrapper (`[Proxy] <name>: ignore
  mux.cool: ...`);
- an invalid `client-version`: the global REALITY client version;
- an unknown `mlkem-client-fingerprint` or one without the X25519MLKEM768 share: the default ML-KEM
  handshake (the warning names the reason).

`reality-opts.mldsa65-verify` (0007) stays a config error: it pins the server, and dropping it would
weaken the check. `smux` over `network: xdrive` (0004) also stays an error. The warning goes to the
core log only; the app adds no text of its own.

Origin: [Rerowros/veles](https://github.com/Rerowros/veles) v1.19.34-veles.1 (`ff6de754`,
GPL-3.0), the same change as [Nemu-x/ClashFest](https://github.com/Nemu-x/ClashFest) core patch 0040,
adapted to this series. Tests in the patch: `adapter` (fragment-opts and mux.cool load, warn once per
bad block, no wrapper, the caller's mapping unchanged), `adapter/outbound` (the REALITY fields stay
unset, the fingerprint warning carries the reason). The Citrus compatibility suite is unchanged
(161 cases, 154 accept, 6 unsupported, 1 deferred).

mihomo: none claimed. Delete together with the patches it softens.

### 0044 finalmask on vless and trojan

Xray-core's `finalmask` (`streamSettings.finalmask`) as a `finalmask` block on `vless` and `trojan`
proxies and inbounds: a chain of masks between the socket and TLS / REALITY, written as in Xray
(first entry outermost, `settings` nesting optional).

```yaml
finalmask:
  tcp:
    - type: fragment
      packets: "1-1"
      length: 10-20
  udp:                 # xhttp over HTTP/3 only
    - type: noise
      noise:
        - rand: 10-20
```

- `tcp`: `header-custom`, `fragment`, `sudoku`, `xmc`. `fragment` runs on `component/fragment`
  (0032); per-piece `lengths` / `delays` lists work since 0058.
- `udp`: `noise`, `header-custom`, `sudoku`, `udphop`, `xdns`; used only by `type: vless`,
  `network: xhttp` with `alpn: [h3]`.

Xray's camelCase keys (`maxSplit`, `randRange`) are read as the kebab-case of the options
(`max-split`, `rand-range`) at every depth, so a block copied verbatim from Xray JSON or a panel
decodes completely instead of losing those keys silently.

Remnawave (3.4+) does not emit `finalmask` in its mihomo output on its own. The operator copies it
with a Host Mapper operation on the host:
`{"mihomo": [{"op": "copy", "from": "$host.streamOverrides.finalMask", "to": "finalmask"}]}`. The
mapper runs for the response rule that serves the mihomo format; our subscription User-Agent
(`clash.meta/<v> ...`) matches Remnawave's default "Mihomo Clients" rule
(`^(?:...|clash(?:-verge|-nyanpasu|x meta|[-.]?meta))`, case-insensitive, checked before the
generic `^clash` rule), so the block arrives unless the operator changed the rules.

With REALITY, `fragment` with `packets: tlshello` and pieces too small for the first TLS record to
hold the SNI (about 150 bytes for Firefox) is refused by the server, which looks for the SNI in the
first record only; Xray-core 26.11.9 fails the same way against the same server. Split TCP segments
instead (`packets: "1-1"`).

Every mask opens its sockets through the proxy's dialer, so `interface-name`, `routing-mark`,
`auto-detect-interface` and `dialer-proxy` apply. A block that cannot be used does not fail the
profile (in the spirit of 0043): the proxy loads, the core logs `[Proxy] <name>: unusable
finalmask, the proxy will not connect: ...`, and every dial fails (`finalmask.Broken`), so the node
never goes out without its masks. Unusable means: a bad option, an unknown mask, UDP masks on
another network, any mask on `network: xdrive` (0004 talks to a storage service that cannot take
masks off; the xdrive dial checks the chain too), and `xicmp`.

`xicmp` is refused on every platform. It opens its ICMP sockets itself (`icmp.ListenPacket` on the
wildcard address), not through the proxy's dialer, so interface binding does not apply: with TUN
and auto-route the echo requests to the server would enter the core's own tunnel, whose stack
answers echo requests itself. The package stays in the patch (with its unit tests on fake sockets)
for the day its sockets can be bound to the outbound interface.

Ported from Prizrak-Core v1.19.34-r4 (`634043dc`), through ClashFest core patch 0041, adapted to
this series: its fragment transport replaced by `component/fragment` (0032), its trojan listener
hunk rebased on 0040, the Xray interop test that needs a utls fork left out, graceful errors, the
`xicmp` refusal and the xdrive rule added. Xray-core code keeps its MPL-2.0 notices.

Tests in the patch: `transport/finalmask/...` (every mask, the option registry with the camelCase
keys and the xicmp refusal), `adapter` (vless / trojan parse; an unusable block, xicmp and xdrive
load and fail their dials), `adapter/outbound`, `listener/inbound` (loopback client to inbound with
the same chains), and `config` (`finalmask_test.go`: a profile with valid blocks loads with working
chains, one with unusable blocks still loads and those proxies fail with the finalmask error).
`adapter/finalmask_xray_test.go` runs against an Xray-core binary with finalmask and is skipped
without `XRAY_BINARY`. The core build runs only the series' tests in `listener/inbound`
(`SCOPED_TEST_PACKAGES` in `scripts/core-build.mjs`): the stock tests there leave about 20,400
sockets in TIME_WAIT, more than the ephemeral ports of Windows, and race in Vision and Restls code
on the stock tag.

Not ported: VLESS over mKCP with the UDP chain (Prizrak `7583dd0a`), xdns DoH resolvers
(`8b42dafe`, `9cec8374`; the HTTP/3 variant needs a quic-go change), the share-link `fm` beyond
`fragment` (0032).

mihomo: none claimed. Delete when mihomo ships finalmask.

### 0045 finalmask: the compact xdns spelling

**An error since 0058**, which explains why; what follows describes the wire.

`<domain>[:<method>]+udp://<server>` resolvers and `<domain>[:<method>]` zones, as the first Xray
xdns (v26.1.31 to v26.9.9) and the panels of that time write them, with that client's wire (DNSTT
framing, polls doubling from 500 ms to 10 s, resolver rotation); the structured form speaks the
current wire. The two spellings do not mix; compact zones on an inbound are refused.

Ported from Prizrak-Core v1.19.34-r4 (`586bc431`, `eb5b04df`). Tests: `transport/finalmask/xdns`,
`transport/finalmask/option`. Delete with 0044.

### 0046 TLS: `firefox156` / `firefox160`

Firefox 156 and 160 send the same fresh ClientHello: Firefox 148 without the ECDSA CBC suites and
the FFDHE groups, with a GREASE ECH payload of 240 bytes. `metacubex/utls` v1.9.0-alpha.1 stops at
148, so the spec is data in `component/tls/firefox160.go`, applied through `HelloCustom` like
`chrome155` (0029): `customHello` in `chrome155.go` now serves both profiles behind the same
`fingerprintSpec` / `uClient` hooks (session-cache handling, fallback to the closest built-in
parrot, Firefox 148 here, when a spec cannot apply). The GREASE ECH enc is drawn uniformly per
connection, as NSS does, instead of the X25519 public key utls would put there (whose last byte
never has the top bit set).

| Name | Hello |
|---|---|
| `firefox156`, `firefox160`, `hellofirefox_156`, `hellofirefox_160` (Xray names, any case) | Firefox 156 / 160 |
| `firefox` (stock) | Firefox 148, as in stock mihomo |

Ported from Prizrak-Core v1.19.34-r4 (the Firefox 156 and 160 fingerprints of its utls fork,
`36e99b0`, `f7b2359`), with its browser captures as fixtures (`testdata/firefox156_clienthellos.hex`,
`testdata/firefox160_clienthellos.hex`).

Tests in the patch: `component/tls` (byte for byte against the captures except key shares and the
GREASE ECH contents, uniform enc, `firefox` stays 148, a TLS 1.3 handshake with a session cache,
REALITY with the hybrid share under policy On and without it under Off), `config` (the names load
in a profile).

Known gap: utls keeps only the private key of the first classical key share, so a server that
picks P-256 from Firefox's X25519 + P-256 shares fails the handshake (refraction-networking/utls
#402, fixed upstream in #416, not in metacubex/utls). REALITY and common TLS servers pick X25519.

mihomo: none claimed. Delete when mihomo moves to a utls release with these profiles.

### 0047 TLS: `client-fingerprint-policy`

`chrome` and `firefox` follow the `metacubex/utls` release mihomo pins, Chrome 133 and Firefox 148,
while subscriptions mean "what the browser sends". A top-level key decides what the generic names
send:

| Name | `compatibility` (default, no key) | `modern` |
|---|---|---|
| `chrome`, `hellochrome_auto` | Chrome 133 | Chrome 155 (0029) |
| `firefox`, `hellofirefox_auto` | Firefox 148 | Firefox 160 (0046) |
| `auto` (new name) | Chrome 133 | the newest checked profile, Chrome 155 |
| versioned names, `random`, `randomized` | unchanged | unchanged |
| `edge`, `safari`, `ios`, `android`, `360`, `qq` | unchanged | unchanged: no newer profile is checked against a capture |

Any other value of the key fails the config. A proxy without `client-fingerprint` gets none: plain
TLS keeps Go's hello and REALITY its `chrome` (0041), which follows the policy. The hybrid profile
(`mlkem-client-fingerprint`, 0031) is resolved at the handshake, and the adaptive key share of 0002
works on the modern hellos as on the old ones. Authentication is untouched.

`GET /configs/client-fingerprints` answers `{"policy":"modern","fingerprints":[{"name":"chrome",
"tls":"Chrome-155","reality":"Chrome-155","client":"Chrome","version":"155","mlkem":true},…]}`: browser names only,
nothing of the config. Key, path and shape are those of Citrus, which has no `client`, `version` and
`mlkem`. The feature token is `fingerprint-policy`; the app sets the key from Settings (see docs/fingerprints.md).

The idea of a client-side policy is ClashFest's (`59890f11`); the code is new. Tests:
`component/tls` (only generic names move, the JA4 of the modern hellos equals the browser captures),
`config`, `hub/route`.

mihomo: none claimed. Delete when mihomo's own generic names are current.

### 0048 Failed connections

A connection whose outbound could not be dialled never enters `/connections`. The tunnel records it
once its retries are over, for TCP and UDP; a `REJECT` rule is not a failure.

```yaml
failed-connections: { enable: true, size: 200, max-age: 600 }   # off by default; size 1-1000, max-age 1-86400 s
```

```text
GET    /connections/failed    ?limit=N keeps the newest; 404 while off
                              {"failedTotal":3,"connections":[{"id":…,"metadata":…,"chains":[…],"rule":…,"error":…}]}
DELETE /connections/failed    204, clears the records; failedTotal keeps counting
```

`/connections` gains `failedTotal`. The history is in memory only; the app turns it on in the config
it generates (256 entries, an hour). An error is
cut to 512 bytes and redacted like the warnings of 0035, the inbound user name is dropped. The
feature token is `failed-connections`.

The endpoint follows Rerowros/veles (`02c91175`), the key and its bounds getmikan/Citrus#244. An
entry here also has the source address and the process. Tests: `tunnel/statistic`, `tunnel`,
`hub/route`, `config`. mihomo: none claimed.

### 0049 Health checks that read a body

A delay test passes on the response headers, so a node that answers `generate_204` and then freezes
every download stays alive in `url-test` and `fallback`. The `health-check` of a proxy provider and
the three testing groups take two more keys:

```yaml
proxy-groups:
  - { name: Auto, type: url-test, use: [sub], url: https://example.com/64k, interval: 300, min-bytes: 65536, stall: 3000 }
```

`min-bytes` (at most 1 MiB) turns the check into the transfer test of 0025, `stall` is the longest
pause between reads in ms (default 3000). The engine moved from `hub/route` to `adapter.Transfer`,
one for both. Without `min-bytes` a health check is mihomo's. A transfer costs traffic, so at most 8
run at a time in the whole core, a proxy is not checked again within 30 s, and the check's timeout
covers the transfer; a cancelled check records nothing. The feature token is `transfer-check`.

The option comes from Rerowros/veles (`02c91175`), the engine is this series' own. Tests:
`adapter/outboundgroup`, `hub/route`. mihomo: none claimed.

### 0050 Providers: `fallback-urls`

An `http` proxy or rule provider may list addresses to try in order after `url`:

```yaml
rule-providers:
  ru: { type: http, behavior: domain, format: mrs, url: https://a.example/ru.mrs, fallback-urls: [https://b.example/ru.mrs] }
```

A request error, a status other than 2xx and 304, and a body that breaks off or is empty move on to
the next address (more does since 0060). `proxy` and `size-limit` apply to each of them, `header` to
those of the same origin (0060), the ETag is kept per address, a 304 is an answer. When none answers, the
provider keeps the data and the file it has and is read again on its normal schedule. At most 8
addresses, `http`/`https` only; each has the usual timeout and all together get three of them,
because providers are read while a config is applied. The provider API shows `lastUrl`, scheme
and host only (0053). Not to be confused with a `fallback` group or a health check `url`. The feature token is
`provider-fallback`.

Ported from Prizrak-Core `63de05b7` and `e10c5622` (legiz-ru); the limits and the empty body are
this series'. Tests: `component/resource`, `adapter/provider`, `rules/provider`. mihomo: none
claimed.

### 0051 Geo databases are replaced whole

mihomo writes a downloaded database over the file whatever the server answered, and removes an
invalid one before its replacement arrived. Every download, at start and in "update geo", now goes to
a temporary file that replaces the old one only after the status, the `geox-sha256` pin (0027) and
the content are checked: an MMDB must open, a `.dat` must consist of whole entries to its last byte.
On any failure the old file stays. A missing database that cannot be downloaded is still a config
error, so geo rules are never skipped silently.

Tests: `component/geodata`. mihomo: none claimed.

### 0052 Desync voice binding: other peers

0021 keeps one local UDP port for a voice call. It also put other traffic of the same client socket
on that port and refused packets it could not place. A packet to another peer, one that is not
voice, and one over the binding's limits now get a socket of their own, as without the binding; a
new SSRC keeps the port. The probe gains `ownSockets` and `fallbacks`. The profile probe of 0022 now
goes through `hosts` and reaches a UDP peer like a live connection.

Ported from getmikan/Citrus#239 (`2d33a5d1`); the `hosts` part follows `2a564b1b`. Tests:
`adapter/outbound`, `hub/route`. mihomo: none claimed.

### 0053 Download errors name the host only

A subscription's token is in the path or the query of its URL, and a failed download put the whole
URL into the log and the API's answer. `component/http` now reduces every URL in the error to scheme
and host, for providers, geo databases and updates, after redirects too. Tests: `component/http`,
`component/resource`. mihomo: none claimed.

### 0054 desync v0.3.0

Moves the series from `github.com/Nemu-x/desync` v0.2.1 to
[v0.3.0](https://github.com/Nemu-x/desync/releases/tag/v0.3.0). Existing configs need no change:

- Linux: a fake could leave with the real ClientHello when the packet waited in a local queue. The
  decoy now stays 20 ms longer, and each connection with a fake takes that much more time.
- Windows: two connections to servers that stopped reading blocked every other fake. A fake that is
  not accepted within its timeout (3 s) now closes its own connection; one that gets no turn fails
  with "too many pending TCP fake operations", which the app does not count against a strategy
  (docs/desync.md).
- Windows: `oob` obeys deadlines and closing.

`type: desync` gains two optional keys, the same as in Citrus:

```yaml
record-version: "0x0304"     # version in the headers of the records that carry the ClientHello, 0x0301-0x0304
fake: { ttl: 4, hold: 20 }   # Linux: ms the decoy stays after the kernel reports it sent, below timeout
```

A position that can cut no ClientHello, such as `split: "-1"`, still loads and is named in a warning.
Ported from getmikan/Citrus#248 (`886b6c7b`). Tests: `adapter/outbound`, `hub/route` and the
library's own suite. mihomo: none claimed.

### 0055 The transfer test sends a browser's ClientHello

`GET /proxies/{name}/transfer` ([Transfer test](#transfer-test)) sent the ClientHello of Go's TLS
stack, which has the server name near its start. Chrome shuffles its extensions, so its server name
is often in the second TCP segment, where a filter that reassembles the stream still finds it. A
desync strategy chosen with Go's ClientHello could open a page now and then and play no video. Three
additions, all optional:

- `fingerprint=chrome155`: the ClientHello that `client-fingerprint` of that name sends, shuffled
  anew for each test. The certificate is verified as before, `h2` and `http/1.1` are offered as before.
- `capture=N` (up to 1024): the first N bytes of the body, as `body`.
- a failed test answers `connected`: whether the outbound had a connection, which tells an address
  that does not answer from a connection that broke later.

Without the parameters, and in the health checks of 0049, nothing else changes. The feature token is
`transfer-hello`. Tests: `hub/route`. mihomo: none claimed; remove together with 0025.

### 0056 desync v0.3.1, and a full fake queue is no verdict

Moves the series to [v0.3.1](https://github.com/Nemu-x/desync/releases/tag/v0.3.1); existing configs
need no change. On Linux a fake that reached a close server is recognised, and the next connections to
that network go without a decoy. The catalog has two more TCP strategies, `tlsrec-dense` and
`tlsrec-dense-disorder-1`.

Windows sends two TCP fakes at a time per process. A connection that gets no turn fails with "too many
pending TCP fake operations", which says nothing about its strategy. A health check that ends there
keeps the state and the history of the proxy, and a `url-test`, `fallback` or `load-balance` group does
not count it towards the failures that start a health check. The same goes for a check or a transfer
test that runs out of time while the fake still waits. The desktop controller did this already.

The health check is ported from getmikan/Citrus#253 (`b25bf1d0`). Tests: `adapter`,
`adapter/outboundgroup`. mihomo: none claimed.

### 0057 Desync connects once more when the fake reached the server

A fixed `fake.ttl` can reach a server a few hops away, which then gets the decoy in place of the
ClientHello. The library notices it on Linux (0056) and leaves the decoy out of the next connections,
but the first ones would fail. The desync outbound now replaces such a connection itself: only for
that error, never after a timeout, a reset, a TLS or certificate error; once; on a new socket with the
options of the first, to the same address, within the ordinary dial timeout and the write deadline.
Data after the ClientHello, 0-RTT included, is sent for the first time on the second connection. A
connection the application has read from is not replaced.

Limits: Windows cannot tell that a fake arrived, so nothing changes there. With `disorder` and `fake`
the cause sometimes stays unknown and the failure is returned as before. With a round trip of 20-28 ms
up to 1.6 % of the first connections are not recognised (Nemu-x/desync#27).

Ported from getmikan/Citrus#252 (`c8933861`). Tests: `adapter/outbound`, on the wire on Linux. mihomo:
none claimed.

### 0058 finalmask: stricter and sturdier masks

- `header-custom`: sizes, operations, variables and metadata are checked when the config is read; the
  state per peer is bounded; the standalone exchange repeats a lost request and gives up after 2 s;
  `Close` releases a waiting read or write.
- `noise`: the pause between noise packets holds back one peer, not all of them.
- `udphop`: `intervalRemote` alone changes the remote port; `remote-ports` also takes `443,20000-30000`;
  a datagram that does not fit the buffer is skipped.
- `xdns`: `Close` ends a dial of a resolver, which takes 5 s at most, read deadlines work, the fragment table is bounded by age, and settings whose answers cannot
  hold a QUIC packet are an error.
- `fragment`: a length and a delay per piece.

**The compact xdns spelling of 0045 is an error now.** It carries at most 223 bytes per datagram and
QUIC starts with 1200, so no connection could come up. The proxy loads and refuses to dial with a message
that shows the current spelling, as every unusable `finalmask` block does (0044).

Checked against Xray-core 26.12.22 in both directions, except `xmc`: Xray changed its format in that
release, so `xmc` works with Xray up to 26.11.9 only. `xicmp` stays refused.

Ported from getmikan/Citrus, branch `feat/finalmask` (`0409af6b`, `a5dd3771`, `498aebbe`, `e71b1b30`).
Not taken: refusing unknown keys and empty lists, which load today. Tests: `transport/finalmask/...`,
`component/fragment`, `adapter` (with `XRAY_BINARY` also against a live Xray). mihomo: none claimed.
Delete with 0044.

### 0059 TUN: `udp-session-limit`

```yaml
tun: { udp-session-limit: 4096 }   # the default, also for 0 and without the key; negative is an error
```

Every local UDP socket that sends through TUN is a session with an outbound socket of its own, which
lives for a minute after its last datagram. An application that opens thousands of short-lived sockets
could use up the 16,384 ephemeral ports Windows gives all programs together, and then no program can
open a socket. The sessions of all TUN inbounds together are now bounded; other inbounds are not.

A slot is taken before the dial and given back once the dial, the outbound's `Close` and the goroutines
have ended, so pending and closing sockets count too. When all slots are taken, the least recently
active sessions are closed, a sixteenth of the limit at a time; the next datagram opens a closed one
again from another port. New sessions wait for a slot off the packet path, for 5 s at most. Closes that
hang may hold a quarter of the slots, after that the open sessions are left alone. The core logs once per 30 s
that the limit was reached, with the process that has the most sessions.

A reload and `PATCH /configs` apply a new limit without recreating the TUN device. `Tun.Equal` now also
compares `loopback-address`, `exclude-src-port`, `exclude-dst-port` and their ranges, which a reload
did not apply.

Measured on Windows 11 with real sockets behind the tunnel (not through a wintun device): 20,000 new
sessions at once leave at most 4096 sessions and about 3,840 sockets, the packet path waits 6-20 ms at
worst, and closing them leaves none.

Ported from getmikan/Citrus#232 (`95981355`) and #236 (`bd9f5d9d`). Tests: `tunnel`, `component/nat`,
`config`, `hub/executor`, `hub/route`, `listener/config`. mihomo: none claimed.

### 0060 `fallback-urls`: check the answer, keep the tokens

Until now (0050) any answer with a body ended the search and every header went to every address.

- **What moves on to the next address:** also a document that does not parse, an HTML page, a rule file
  without rules, a subscription without usable proxies, an answer over `size-limit`. Only an accepted
  document reaches the cache file and sets the traffic counters (`subscription-userinfo`).
- **What a mirror is sent:** an address on another scheme, host or port than `url` gets of the
  configured `header` only `User-Agent`, `Accept`, `Accept-Language`, `Cache-Control` and `Pragma`. A
  token or a device ID (`Authorization`, `Cookie`, `X-Api-Key`, `X-HWID`) may have any name, so the list
  is of what is sent. A mirror that needs a token of its own takes it in its address.
- **Redirects** to another origin are treated the same way. The `Referer`, which names the address with
  its token, goes to no other origin, also without `fallback-urls`. A change from `http` to `https` on
  the same host is not another origin.
- **Time:** `url` has one whole timeout, the fallback addresses share the rest of the three, so one that
  hangs does not keep the last from being tried.

Without `fallback-urls` nothing else changes: that includes `size-limit`, which cuts the body there.

After getmikan/Citrus#242 (`cab8034f`), which holds back `Authorization`, `Proxy-Authorization` and
`Cookie`. Tests: `component/resource`, `adapter/provider`, `rules/provider`. mihomo: none claimed.
Delete with 0050.

### 0061 REALITY: `support-x25519mlkem768: false` means never

An explicit `false` was read like an absent key, so `reality-mlkem: on` and the adaptive choice (0002,
0030) could still offer the hybrid key share. The key now has three states:

| `support-x25519mlkem768` | X25519MLKEM768 key share |
|---|---|
| absent | the policy decides, adaptively by default, as before |
| `true` | always |
| `false` | never: no policy, no learned verdict and no probe changes it |

A server that requires the hybrid share (Xray 26.9.8 and later) refuses a node with `false`; remove the
key to let the core choose. Such a node teaches the others nothing about the server. Authentication and
the check of the certificate are the same in all three.

Tests: `component/tls` (the choice, and the ClientHello on the wire under every policy), `adapter`.
mihomo: none claimed. Delete with 0002.

### 0062 Sudoku: the HTTP mask keeps its connections

From getmikan/Citrus#255 (58e6be96), unchanged. A Sudoku v2 server hangs up on a client that sends
nothing for one second, as it takes it for a probe. Over plain HTTP (`httpmask`) that could hit real
clients: the HTTP transport opens spare connections and leaves them silent, and a push sent over one
at that moment failed and broke the carried connection with all its streams.

- The client dials when the first bytes are written. HTTPS and HTTP/3 are unchanged.
- A server too busy to read within the second looks once more, for at most 50 ms. A silent client is
  still dropped after a second.

The two parts work independently: an updated client also helps with an old server. A badly overloaded
machine can still lose a connection, as only a longer wait would cover that and it would weaken the
answer to probes. No option, default or wire format changes.

Tests: `transport/sudoku/tsudoku` and its `httpht`. mihomo: none claimed; the code is the same in
v1.19.36. Delete when it is fixed there.

### 0063 Health check history without races

`common/queue` read the length of the queue before it took the lock. That is a data race in `Pop` and
`Last`, and a panic when another `Pop` took the last item in between (the health checks themselves
only pop above ten entries, so there it stayed a race). `URLTest` added a result to the history and cut
it back in separate steps, so a reader could see more results than the limit of 10.

- `Pop` and `Last` check the length under the lock.
- `PutBounded` appends a result and drops the surplus in one step; `URLTest` uses it for both histories.

The queue part is from [Rerowros/veles](https://github.com/Rerowros/veles) 02c91175
(v1.19.34-veles.8, GPL-3.0).

Tests: `TestPopLastConcurrent` (panics or reports a race without the change), `TestPutBounded`,
`TestPutBoundedConcurrent`, `TestURLTestHistoryBounded`. mihomo: none claimed; the code is the same in
v1.19.36. Delete when it is fixed there.

### 0064 XHTTP server: one download per session

The XHTTP server gave every GET of a session an inner handler of its own. Two of them read the same
upload queue and take the data from each other, which breaks the connection. While a download is
served, another one of the same session now gets 409; the first goes on undisturbed, and the ID is
free again when it ends, so a proxy in front of the server can ask again after a broken connection.

Only `beginDownload` comes from [Citrus](https://github.com/getmikan/Citrus) (8fb9ce87, GPL-3.0). The
limits of its server for sessions that are not authenticated yet are not part of this patch. mihomo
and Xray clients ask for one download per session, so nothing changes for them.

Tests: `TestServerSecondDownloadRefused`, `TestServerConcurrentDownloads`,
`TestServerDownloadAfterTheFirstEnded`; `TestXrayClientXHTTPInbound` in `tests/reality-lab` runs Xray
25.7.25 and 26.11.9 as clients of the core's inbound in packet-up, stream-up and stream-one. mihomo:
none claimed; the code is the same in v1.19.36. Delete when it is fixed there.

### 0065 DNS: a network change resets every client

`ResetConnection` (called when the default interface changes and on a reload) reached `nameserver`,
`fallback` and `default-nameserver` only. The servers of `nameserver-policy` and
`proxy-server-nameserver-policy` kept their DoH, DoT and DoQ connections from the old network, and
queries hung on them until the timeout.

- The servers of the policies are reset too. One shared by several resolvers or policies is reset once.
- DoT closes a connection whose query began before the reset and was answered after it; before, it went
  back among the idle ones, where the reset no longer saw it.
- The servers got over DHCP are read under the lock.

From [Citrus](https://github.com/getmikan/Citrus) (61339a59, 916b393e, 472d4c39, GPL-3.0). No option or
default changes.

Tests: `TestResetConnectionResetsPolicyServers`, `TestResetConnectionClosesPolicyConnections`,
`TestDoTConnectionFromBeforeResetIsNotKept`. mihomo: none claimed; the code is the same in v1.19.36.
Delete when it is fixed there.

### 0066 Failed connections: the proxy of a load-balance group

The history of 0048 asked a `load-balance` group after the dial which proxy it uses, and a round-robin
group names the next one then, so the Failed tab could blame a proxy that was never tried. The error of
the dial now carries the proxy the group had picked (`constant.GroupDialError`), and a connection that
fails in a deferred handshake its chain (`constant.ConnError`). The text of the errors is unchanged.

The errors are from [Citrus](https://github.com/getmikan/Citrus) (bff12aca, GPL-3.0), fitted to 0048.

Tests: `TestFailedConnectionsNameTheProxyOfLoadBalance` (TCP and UDP, nested groups, deferred
handshake). Goes with 0048.

### 0067 VLESS Encryption: the 0-RTT ticket ends by the wall clock

The client compared the end of a ticket with the monotonic clock, which stops while a device sleeps on
Linux, Android and macOS. After the sleep it took a ticket for valid that the server had dropped, and
the first connections failed. The end is now kept as wall clock time, as on the server.

From [Citrus](https://github.com/getmikan/Citrus) (3db2cf55, GPL-3.0).

Tests: `TestTicketExpiresByWallClock` (fails on v1.19.36). mihomo: none claimed. Delete when it is fixed
there.

### 0068 XHTTP packet-up: a lost upload ends the connection

When an upload request failed on the way (a CDN answered 502, for example), only the next `Write`
returned the error. An application that had sent its request and waited for the answer never wrote
again, and the server waited for the missing part, so both hung for good. After a lost upload a `Read`
that gets nothing for 30 seconds now fails. The download goes on for as long as something comes, and a
pause of the reader does not count.

From [Citrus](https://github.com/getmikan/Citrus) (a4a1c43f, GPL-3.0), fitted to the writer of 0037.

Tests: `TestPacketUpLostUploadEndsTheRead` (hangs on v1.19.36), `TestPacketUpLostUploadKeepsTheDownload`.
mihomo: none claimed. Delete when it is fixed there.

### 0069 Group failures are counted without races

A group counts the failed dials of its members and checks them when there are too many. The counter
was written without its lock, two dials could start the same check at once, and the check ran while
the lock was held. A dial the caller itself canceled (a DNS query another server answered first)
counted as a failure of the proxy.

- The counter is only used under its lock. The check runs outside it, one at a time.
- A canceled dial or delay test is no failure. One that timed out still is.
- A connection without a first write to wait for ends the streak of failures. Fallback counts failed
  UDP dials, as url-test does.
- The choice of fallback and select groups is atomic. `sticky-sessions` finds the living members its
  random picks miss.

From [Citrus](https://github.com/getmikan/Citrus) (0ca04804, 396b5fca, GPL-3.0), after
[Rerowros/veles](https://github.com/Rerowros/veles) 753da24, P54 and P76.
Not taken: the recheck of dead members and the longer failure window, both change when a group
switches.

Tests: `group_failures_test.go` (a data race without the change), `TestURLTestCanceledKeepsState`, and
`never_direct_test.go`: a group whose members are all dead fails, it never connects directly. mihomo: none claimed. Delete when it is fixed there.

### 0070 A lost UDP DNS query is sent again

A query to a plain UDP server went out once, so one lost packet cost the whole 5 second timeout and
ended in an error. The same datagram (same ID, same source port) now goes out again after 1 and after
2 seconds without an answer. The timeout is as before, and so are TCP, DoT, DoH and DoQ.

The repeats wait for the first write to finish, which through a proxy can last as long as a handshake.

From [Citrus](https://github.com/getmikan/Citrus) (ad19311e, GPL-3.0), after
[Rerowros/veles](https://github.com/Rerowros/veles) 753da24, P57.

Tests: `udp_resend_test.go`.
mihomo: none claimed. Delete when it resends itself.

### 0071 A closed XHTTP connection frees its TLS state

The HTTP/2 client keeps timers on a closed connection (ping 45 s, idle 300 s), and through them the
whole TLS state stayed in memory until they fired. The transport now gets a thin wrapper that lets go
of the connection once it is closed.

From [Rerowros/veles](https://github.com/Rerowros/veles) (753da24, v1.19.36-veles.1-rc.1, GPL-3.0), P63,
as in [Citrus](https://github.com/getmikan/Citrus) 0e504d22.

Tests: `closed_conn_test.go`. mihomo: none claimed. Delete when it is fixed there.

### 0072 mux.cool sessions do not hold each other up

For vless proxies with the opt-in `mux.cool` block (0039):

- A closed session wrote its End before it was marked closed. On a full carrier that write waited,
  the read loop waited for the session, and every session of the carrier stopped. The read loop also
  wrote the End of an unknown session itself. Now the session is closed first and the read loop only
  queues the End.
- New sessions joined a carrier that had not answered for 5 seconds (dead after a network change) or
  that a paused download blocks. Now they take another carrier, unless the carrier limit leaves no
  room for one.

From [Rerowros/veles](https://github.com/Rerowros/veles) (753da24, v1.19.36-veles.1-rc.1, GPL-3.0), P45 and P55,
fitted to our client. Not taken: closing a session nobody has read for 30 seconds, which would cut a
paused download.

Tests: `TestClosedSessionDoesNotHoldReadLoop`, `TestPacketEndDoesNotWaitForWriter`,
`TestClientUnknownSessionEndDoesNotBlockReadLoop`, `TestEndQueueDedupesAndDrops`,
`TestPoolSkipsSilentCarrier`, `TestPoolSkipsStalledCarrier` and the cases next to them. mihomo has no
mux.cool client.

### 0073 XHTTP does not lose the last data before Close

- stream-one and stream-up: `Write` returned once the transport had read the data into its buffer, and
  `Close` reset the stream before it went to the wire, so a server could miss the end of an upload.
  `Write` now waits for the next read of the transport, which comes after the data is written.
- packet-up: `Close` flushed the buffer and shut the writer in two steps. Data a concurrent `Write` put
  in between was reported as sent and dropped.

From [Citrus](https://github.com/getmikan/Citrus) (3459bb4f, GPL-3.0), after
[Rerowros/veles](https://github.com/Rerowros/veles) 753da24 (P53 and its upload pipe), fitted to the
writer of 0037.

Tests: `close_tail_test.go`. mihomo: none claimed. Delete when it is fixed there.

### 0074 Sniffer: client connections only

The sniffer looks at the connections of clients. Connections the core opens itself (`INNER`) go where the
config says and are left alone.

### 0075 Shadowsocks: the length of a datagram

A datagram that is too short is dropped before decryption.

### What else Rerowros/veles changes

[Veles](https://github.com/Rerowros/veles) (checked up to v1.19.34-veles.1) is a mihomo fork. 0029,
0030, 0031-0039, 0041, 0043, 0048 and 0049 take parts of it. The rest is not taken:

- **Already here:** client version 26.11.9 (0001/0029), XHTTP packet-up uploads in flight
  (P5/P8, 0037), per-proxy client version (0005), Chrome 155
  (0029), the ML-KEM memo with the silent probe (0002/0030), XDrive (0004), the v1.19.34 base and
  graceful proxy keys (0043).
- **Not taken from the log of failed dials (0048):** `dial.error` on `/events`; the app reads the list.
- **Changes stock behaviour:**
  - `chrome` meaning Chrome 155;
  - the automatic swap to chrome for a parrot without the hybrid share;
  - the controller refusing a non-loopback address without a secret (P17);
  - redacted `GET /configs`.
- **Server only:**
  - per-user traffic, limits and IP limits (P10/P18);
  - the Xray gRPC API (P11);
  - pre-auth checks of inbounds (P13);
  - fallback pages (P14);
  - `/metrics`, `/healthz`, `/events` (P16);
  - the PROXY protocol;
  - the AnyTLS stream cap;
  - the VLESS addons and XHTTP upload-queue bounds;
  - the Linux GC ballast;
  - `age` CLI key files;
  - the `mux.cool` server (the server half of P15; 0039 is the client).

## What the app does with the Citrus surface

- **User-Agent.** The subscription User-Agent advertises Citrus client compatibility the way a
  Citrus core writes its own: `clash.meta/v1.19.34 citrus/v1.0.0-beta.3 SlothClash/0.10.1`. The
  `clash.meta/` prefix and the core version stay first, so panels keep selecting the format and the
  core version as before; panels tell a Citrus client from a stock mihomo by `\bcitrus/(\S+)`. The
  citrus tag is the manifest's `citrusCompat`: the latest Citrus release whose client surface the
  compat suite covers, not our core version. It is bumped together with a Citrus release sync, and
  `scripts/core-build.mjs` fails the build on a value that is not a `vX.Y.Z[-pre]` tag. prebuild
  writes it into `core-build.json` only for our own build: a stock core (`MIHOMO_CORE_VERSION`) or a
  `SLOTH_CORE_FILE` binary sends no citrus token, and neither does a manifest without the field.
- **Capability tokens.** A patch may declare a `feature` in the manifest. prebuild writes the tokens
  of the series it actually built into `core-build.json`, and the app checks them before using a
  capability only the patched core has (Desync). They are not sent to panels.
- **XDrive hardening.** The config pipeline drops `listeners` entries with `xdrive-config` (an XDrive
  inbound polls cloud storage: a reverse tunnel into this machine that no bind address contains) and
  turns `service: local` and `service: template` nodes (value trimmed, any case), in `proxies` and
  inline provider payloads, into `type: reject` with the same name. The `XDRIVE-1` debug log counts
  them separately (`localNodesRejected`, `templateNodesRejected`). Keys are matched the way the
  core's decoder matches them (`Xdrive_Opts` counts). Both run again after a profile's JavaScript
  override, so a script cannot bring them back.
- **XDrive services.** The shipped build runs `service: google-drive` (and its alias `Google Drive`)
  only. Any other service, such as `s3` from newer Xray, a typo or a missing one, would make mihomo
  fail the whole config (a top-level proxy that does not parse) or the whole provider, so
  `xdrive_unknown_service.go` turns such a node, in `proxies` and inline provider payloads, into
  `type: reject` with the same name, next to the hardening above and again after the script.
  Providers the core fetches itself are outside the app's reach; there the core's error still fails
  that one provider.
- **Credentials.** `xdrive-opts.secrets`, `template.auth` and credential-looking headers, query values
  and bodies of template operations are shown as `[redacted]` in the script preview; credential query
  values (`token`, `key`, `signature`, ...) are redacted in the log views and the TUN diagnostics. The
  profile config editor keeps the real values, since saving it writes the file back.
- **Chain groups** reach the core with exactly the hops the config lists: the generic group cleanup,
  which drops unknown members and falls back to DIRECT, never touches them (a dropped hop would
  silently shorten the chain). A chain the core would refuse (an unknown, repeated or self hop, fewer
  than two hops, a built-in after the first hop, `use` / `include-all` / `filter`, or a later hop that is
  itself such a chain) becomes `select [REJECT]` with the same name, so the rest of the subscription
  loads and traffic for it fails closed. The Proxies screen shows a chain as hops in dial order, not
  selectable, with the hop the last health check failed at.
- **`tcp-connect-timeout`** has its place in the generated layout next to the other TCP keys.

## Direct TCP desynchronization

Patch **0017** links the separately published `github.com/Nemu-x/desync` library at an exact version and checksum. An optional `desync` mapping on a named `direct` outbound wraps the TCP socket before its first TLS write; the ordinary DIRECT route and UDP behaviour remain unchanged. The parser validates settings, rejects unsupported native fake platforms and disallows TFO/MPTCP for these outbounds. Tests verify configuration decoding and that the core's buffered copy path retains the transformation.

The client injects service-specific routes only when explicitly enabled in Settings. See [Desync](desync.md) for controls, production-subscription testing and rollback. Windows patch tests also execute the standalone library's native tests.

## Citrus compatibility suite

`apps/sloth-clash-desktop/citrus_compat_test.go` runs Citrus' own client-side examples through the
app's config pipeline and then the shipped core's preflight (`mihomo -t`), and reports per case
whether the pipeline kept every Citrus-only key, whether the core accepts the config, and whether it
silently ignores a key Citrus reads (the key is replaced by a mapping and then a sequence; a key the
core decodes fails for one of them). Fixtures and `manifest.json` in `testdata/citrus/` are ClashFest's
(its `docs/core-patches.md` describes them and how to refresh them from a newer Citrus commit). The
test fails on an `accept` case that is rejected, loses a key in the pipeline or has an ignored key not
listed as harmless, and on an `unsupported` / `deferred` case that no longer shows a gap. Fingerprint
names are resolved by the core only when dialing, so they are not probed here; patch 0008 tests its
whole table on every core build.

```bash
cd apps/sloth-clash-desktop
SLOTH_MIHOMO_BIN=<patched core> go test -count=1 -run TestCitrusCompat -v .
```

Without a core that carries the series the test skips. Outcomes at Citrus `b0f91a16`
(v1.0.0-beta.3, released 2026-11-11), with mihomo v1.19.34: 161 cases, 154 accept, 6 unsupported,
1 deferred. Before the Snell v6 case was accepted it was 153 / 6 / 2, the same as at the release
candidate `22da58f1` (the tag adds only the mihomo v1.19.34 dependency bumps,
`metacubex/utls` v1.9.0-alpha.1 among them, Go toolchain pins, an age key fix and the changelog;
none of it is in the examples) (at `62d1f567`: 156, 149 / 6 / 1; at `ecaa9466`:
145, 140 / 4 / 1).

New client surface between `62d1f567` and beta.3, case by case:

- **accept**: TUN `dns-mode` (`citrus-tun-dns-mode`; a mihomo v1.19.33 key Citrus took over, the
  pipeline keeps it), the names `chrome155`, `chrome133` and `hellochrome_155` in
  `citrus-xray-fingerprints` (0029). Citrus' `chrome` became Chrome 155; ours stays Chrome 133 as in
  stock mihomo (0029 explains why) unless `client-fingerprint-policy` is `modern` (0047), which the
  app sets by default. The REALITY client-version and fingerprint comments of the
  examples follow Citrus (26.11.9, Chrome 155).
- **accept** (since the core is mihomo v1.19.34): Snell v6 (`citrus-snell-v6`), `version: 6` and
  its `mode`, the same code as Citrus `transport/snell`. The example's `psk: yourpsk` is replaced by a
  15-byte placeholder (noted in the fixture header): v6 needs 12 to 255 bytes, and Citrus and the
  core both refuse the 7-byte example, so with it the case failed although Snell v6 itself works.
  The core also accepts `mode: unsafe-raw` (no PSK, no encryption), which Citrus refuses; it logs a
  warning for it at config load (0042). The Citrus docs do not show that mode, so it is not a case.
- **not a client key**: `mux-option.max-streams` (sing-mux inbound limit), the Snell v6 and mieru
  `tcp-idle-timeout` listener options, the listener `dns-mode`. Nothing new in `tls.ca-roots`,
  `tls.ca-denylist`, `geox-sha256` (0026, 0027) or the `type: desync` options since `62d1f567`.

- **accept**: everything before, plus `geox-sha256` in the general example (0027),
  `tls.ca-roots` / `tls.ca-denylist` (`citrus-tls-ca-policy`, 0026), the `type: desync` outbound of
  `docs/config.yaml` with every option uncommented and of the desync site page (0023; all 28 option
  paths are read), the `vless-xdrive` Google Drive proxy (0004), and the new interop clients: XHTTP
  over HTTP/3 (`alpn: [h3]`, three modes; vanilla) and the two Citrus clients of the sing-box suite.
- **unsupported**: `PROTOCOL` rule, DNSCrypt, BitTorrent sniffer, server log format, and XDrive
  `service: local` / `service: template` (`citrus-xdrive-local`, `citrus-xdrive-template`; owner
  decision, see 0016). The template case passes because the app turns such nodes into `reject`.
- **deferred**: TrustTunnel timers.
- `skip-host-key-check` is ignored and harmless.

Not copied, by the refresh rules: `egress-guard`, PROXY protocol, `fallbacks` / `fallback-page`,
listener `alpn: [h3]`, `zero-rtt` and KCPTun server keys (server side), `external-ui-sha256`,
`external-ui-allow-insecure` and the WebSocket ticket options (controller). The Windows TUN
forwarding note is a comment and a runtime event, not a key.

Running it the first time found two app bugs, fixed with it: a subscription's own url-test group
named `Auto` that another group uses was pruned as if it were the app's synthetic fallback group, and
`SUB-RULE` targets were checked against proxies instead of `sub-rules`.

## Controller diagnostics

Patch `0019-desync-dns-udp.patch` adds explicit DNS fallback for named Desync outbounds when direct DNS returns no IP, plus a validated Windows UDP fake option with per-outbound counters. The ordinary direct route and subscription resolvers are retained. Tests cover cold empty resolution, retry scope/cancellation, UDP configuration, native datagram integrity and the core wrapper path. Desktop media routing is enabled independently in Settings; live network success remains an owner-run measurement.

Patch `0020-desync-auto-diagnostics.patch` provides the `desync-auto` capability used by automatic client calibration. Its authenticated UDP probe is limited to an owned candidate and an active public Discord UDP endpoint, sends a bounded discovery sequence, and validates complete replies. Separate bounded application-only activity counters distinguish discovery from RTP-shaped traffic without storing payloads; internal probes do not populate them. For delay tests that opt in with `detail=1`, controller request cancellation stops the pending probe and an explicit expected HTTP status range is enforced (`503` on a mismatch); without it `GET /proxies/{name}/delay` keeps the stock timeout and reports the latency of a mismatching response. Tests cover endpoint scope, mismatched replies, initial-only response loss, cancellation, telemetry bounds and error-page rejection. Candidate selection, network caching and recovery policy live in the client rather than the transport library.

Patch `0018-probe-error-details.patch` makes `GET /proxies/{name}/delay?...&detail=1` return the URL-test error message (`504` with the timeout and its cause, `503` with the dial/TLS error) and log the failure with the outbound name at debug level. Without `detail=1` the endpoint answers exactly as stock mihomo (`504 {"message":"Timeout"}`, `503 {"message":"An error occurred in the delay test"}`), so panels and scripts written for stock mihomo see no change. The app's Desync probes send `detail=1` when the core has no transfer test. Tests cover both forms for dial/TLS failures, timeouts, zero-delay failures and successful responses; log assertions wait for the matching event under one fixed deadline and tolerate unrelated asynchronous log events. A controller `503` indicates a failed core test, not necessarily an upstream HTTP status.

Patch `0021-desync-stable-udp-binding.patch` adds the explicit `desync.udp.stable-binding` option. It reuses a native socket only for the same Discord TUN source/process/inbound/interface/server/discovery-session identity, across local port replacement. Discovery replies and logical deadlines remain independent; private socket starts, other traffic and inner probes are excluded from sharing. Buffers, memberships and idle lifetime are bounded, and adapter shutdown owns cleanup. Private diagnostics expose aggregate counts only. Regression coverage includes concurrent sessions, handover/old-close behavior, native library fake-window continuity, deadlines, bounds, shutdown and a 75-second native core PacketConn test. Remove this patch when upstream offers equivalent scoped association continuity and lifecycle guarantees; no upstream issue is claimed.

Patch `0022-desync-profile-reserve.patch` adds bounded authenticated prospective reserve probes for the three generated service selectors. Fixed HTTPS targets or actually observed Discord UDP endpoints are evaluated through the original full rule engine with only generated overlay targets skipped. Probes never change live selectors; results contain availability/error categories without subscription node names. DIRECT/REJECT and unsupported UDP do not qualify as remote reserve. `desync.reject-quic` rejects UDP/443 only inside explicitly configured Desync candidates, allowing selector PASS to restore the profile's QUIC policy as well as TCP rules. Tests cover full rule order, process/corporate precedence, PASS, local HTTPS success/error validation, strict request scope, endpoint ownership and UDP capability. Client hysteresis and sticky recovery remain outside the transport library.

## Desync outbound

Patch `0023-desync-outbound.patch` adds `type: desync`, a first-class outbound for the same client-side
library, and moves the series to `github.com/Nemu-x/desync` `v0.2.1` (commit 673cbef,
Nemu-x/desync#11), exact version and checksum in mihomo's `go.mod` / `go.sum`. It is a DIRECT connection whose first TLS ClientHello leaves the
client's own socket transformed; non-TLS traffic and everything after the ClientHello pass through.
Named `direct` outbounds with a `desync` mapping (0017-0022) keep working unchanged during the
migration; the app generates `type: desync` outbounds from the desync presets catalog
(docs/desync.md, "Strategy catalog").

The keys, values, defaults, validation and the `/proxies` fields under `desync` are those of Citrus'
`type: desync` (getmikan/Citrus#172, `adapter/outbound/desync.go`, `docs/config.yaml`), so a client
generates one config for both cores. Only `dns-fallback`, `reject-quic` and `udp.stable-binding` are
SlothClash's own (Citrus does not have them); Citrus' egress guard has no counterpart in mihomo and
is not ported.

```yaml
proxies:
  - name: SLOTH-DESYNC-YOUTUBE
    type: desync
    tlsrec: "1+s"              # TLS record cuts, comma-separated ("3", "1+s", "-2+s")
    split: "1+s"               # TCP write cuts
    split-delay: 5             # ms between pieces, 0-1000
    split-wait: sent           # sent | acked (absent = no wait; macOS: acked only; Android: sent per connection)
    split-wait-timeout: 2000   # ms per wait (also bounds disorder), 0-60000, default 2000
    disorder: true             # first split piece with hop limit 1 (ByeDPI --disorder)
    oob: false                 # urgent byte after the first split piece; with disorder = disoob
    oob-byte: "a"              # one ASCII character, default "a"
    random:                    # random cuts per connection; count and min-piece default to 1
      tlsrec: [{from: "-8+s", to: "8+s", count: 2, min-piece: 2}]
      split: [{from: 1, to: 120}]
      seed: 0                  # 0 = a new seed per connection
    fake:                      # low-TTL decoy (Windows, Linux, Android per connection)
      ttl: 4                   # with auto-ttl the fallback (0 = no fallback)
      auto-ttl: {delta: 1, min: 3, max: 20}   # {} = these defaults; absent = off; observable on Linux/Android over IPv6
      prefix: -1               # end of the fake piece; with split it is the piece ending here
      timeout: 3000            # ms
      sni: [www.example.com, "cdn-##.example.net"]   # decoy ClientHello
      randomize: true
      from-original: false
      offset: 0
    dns-fallback: true         # SlothClash only (0019)
    reject-quic: true          # SlothClash only (0022)
  - name: SLOTH-DESYNC-DISCORD-UDP-1
    type: desync
    udp:                       # low-TTL burst before the first datagrams per peer (all OSes)
      ttl: 4
      repeats: 6               # 1-16
      packets: 3               # 1-8
      template: quic           # zero (default) | quic
      sni: www.wikipedia.org   # with template: quic
      quic-only: false
      stable-binding: true     # SlothClash only (0021)
```

What an OS cannot do is a configuration error naming the outbound, the method, the OS and the
library's reason (`desync.PlatformCapabilities`), never a silent plain DIRECT: `fake` on macOS and
`split-wait: sent` on macOS. On Android the library lists `split-wait: sent`, `disorder` and `fake`
in `Capabilities.Conditional`: apps may not read `SIOCOUTQNSD`, so unsent bytes come from `TCP_INFO`
`tcpi_notsent_bytes` (Linux 4.6+), decided per socket. As in Citrus, such a method loads and logs once
per outbound that it is verified per connection; a socket without the field fails the connection
before any byte is sent, with the library's `ErrSplitWaitUnsupported` / `ErrDisorderUnsupported` /
`ErrFakeUnsupported`, never a substitute. As in Citrus, `auto-ttl` fails only where it can never derive a TTL
(Windows, macOS, Linux with `ip-version: ipv4`) and no fallback `ttl` is set; with a fallback it
loads and logs that every fake uses it, and on Linux without a fallback it logs that IPv4
connections fail. Options are parsed on every load, validation and snapshot of a
configuration (with proxy auto-selection, many times per load), so each of these notes is logged once
per process: the same outbound name, methods and OS never repeat it. `tfo`, `mptcp` and `dialer-proxy` are refused. The transformed connection hides
the socket and the transformer from relay fast paths on writes (no `NetConn`/`Upstream`/
`SyscallConn`, no replaceable writer); reads go to the socket directly. UDP is Direct's path with the
0019-0022 options, so the burst counters, activity, the stable binding pool and the profile-reserve
classification (a desync outbound counts as `direct`) work as for `direct.desync`.

`/proxies` shows type `Desync` and, under `desync`, Citrus' `strategy` (`static`), `tcp` (`tlsrec`,
`split`, `split-delay`, `split-wait`, `split-wait-timeout`, `disorder`, `oob{byte}`,
`random{tlsrec,split,seed}`, `fake{ttl,auto-ttl{delta,min,max},prefix,timeout,sni,randomize,
from-original,offset,last-ttl{ttl,auto}}`) and `udp` (`ttl`, `repeats`, `packets`, `template`, `sni`,
`quic-only`, `counters`), with defaults filled in; SlothClash adds `dns-fallback`, `reject-quic` and
`udp.stable-binding`. The 0019-0022 diagnostics stay at the top level under the keys of
`direct.desync` (`desyncDNSFallbacks`, `desyncUDP`). The dial takes its options from a strategy seam,
static for now. The feature token is `desync-outbound`.

Remove when the client generates only `type: desync` and mihomo carries an equivalent outbound; no
upstream issue is claimed.

## Transfer test

Patch `0025-proxy-transfer-test.patch` adds `GET /proxies/{name}/transfer`, a delay test that also
reads the response body. The delay test (`adapter.URLTest`) sends one HEAD over HTTP/1.1 and passes
when the headers arrive, a few hundred bytes. Some networks let a TLS connection through and stop
forwarding server data after the first tens of kilobytes (the connection stays open and freezes),
so a desync strategy can pass the delay test and still leave the service unusable.

```text
GET /proxies/{name}/transfer?url=https://discord.com/login&timeout=5000&expected=200-299&min-bytes=32768&max-bytes=65536&stall=2000
200 {"delay":298,"elapsed":343,"bytes":32768,"status":200,"protocol":"HTTP/2.0"}
503 {"message":"transfer stalled after 16384 bytes: nothing arrived for 2000 ms","bytes":16384}
```

The test dials through the named proxy, sends GET with ALPN `h2` and `http/1.1` and
`Accept-Encoding: identity` (so `bytes` is what the network carried), verifies the certificate
against the system roots for the URL's host and does not follow redirects. It passes when
`max-bytes` (1-1048576, default 1048576) arrived, or the body ended after at least `min-bytes`
(default 0), with no pause longer than `stall` ms (100 to `timeout`, default 3000) between reads.
`url` must be `https`; `timeout` is 1-60000 ms; `expected` is the delay test's status filter. A stall
or a short body is `503` with the bytes received, the deadline `504`; failures go to the warning log
with the proxy name, as 0018 does for the delay test. The test records no delay history. The feature
token is `transfer-test`; the app uses the test for every desync HTTPS probe when the token is
present (docs/desync.md).

Tests: HTTP/2 and min-bytes against a local TLS server, a connection frozen after 16 KB reported as
a stall with its byte count well before the deadline, a short body, an error status, the deadline,
and query validation. Checked live through DIRECT: discord.com/login and www.youtube.com/ deliver
32 KB over HTTP/2, the small Discord and YouTube targets pass with their whole bodies.

Remove when the client no longer needs transfer-level probes; no upstream issue is claimed.

## Lab results (2026-10-04, Windows, same host and containers for every run)

Stock v1.19.32 against the patched core, `chrome` fingerprint; "forced" = per-proxy
`support-x25519mlkem768: true`; patched columns in Auto.

| Server | stock classic | stock forced | patched classic | patched forced |
|---|---|---|---|---|
| 24.12.31 | OK | FAIL | OK | FAIL (expected) |
| 25.7.25, 26.4.13 | OK | OK | OK | OK |
| 26.9.9 | FAIL | OK | OK | OK |
| any, `minClientVer: 25.1.1` | FAIL | FAIL | OK | as the row of its version |
| any, `maxClientVer: 2.0.0` | as the row of its version | as the row of its version | FAIL (expected: 26.9.9 > 2.0.0) | FAIL (expected) |

- firefox / safari / ios / edge against 26.9.9: stock 0/10, patched 20/20 over two runs.
- XHTTP + REALITY against 26.9.9: stock classic FAIL, patched OK. (24.12.31 rejects mihomo's
  XHTTP on any core, `invalid x_padding length:0`; a server-age limitation.)
- 0003 keys: `off` fails 26.9.9 classic, `on` fails 24.12.31, `auto` passes everything above,
  `"1.9.0"` revives `maxClientVer: 2.0.0` and fails `minClientVer: 25.1.1`; the stock core with
  the keys behaves exactly like the stock core without them.
- A real 34-node subscription (tcp+vision and xhttp, chrome and firefox, older Xray): stock 34/34,
  patched 34/34, every node `X25519MLKEM768=false confirmed` on the first attempt.
