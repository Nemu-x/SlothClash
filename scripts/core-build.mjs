/**
 * Builds the patched mihomo core described by core/mihomo/manifest.json: the
 * upstream tag (commit-verified) + core/patches/mihomo/*.patch, cross-compiled
 * with the flags upstream release builds use. The release workflow builds every
 * target with it; prebuild uses it to build the host target for local builds.
 *
 * usage: node scripts/core-build.mjs <out-dir> [goos-goarch ...]   (default: every manifest target)
 *        node scripts/core-build.mjs --test-only                   (apply the series, vet + test, no binaries)
 * flags: --skip-tests   skip go vet + the patched packages' tests
 *        --race         with --test-only: run those tests under the race detector (needs cgo)
 * env:   MIHOMO_UPSTREAM  clone source override (e.g. a local mirror); the commit check still applies
 *
 * Output: one raw binary per target, SHA256SUMS, BUILDINFO.txt. Fails — naming
 * the patch — when a patch no longer applies or its hash drifted from the
 * manifest, so a core bump can never ship an unpatched core.
 *
 * Written in Node rather than bash: macOS ships bash 3.2 and `bash` on Windows
 * may resolve to WSL; node, git and go behave the same on every desktop OS.
 */
import { spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

export const ROOT = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  '..',
)
const MANIFEST = path.join(ROOT, 'core', 'mihomo', 'manifest.json')
const PATCH_DIR = path.join(ROOT, 'core', 'patches', 'mihomo')
const SELF = fileURLToPath(import.meta.url)

export function readManifest() {
  return JSON.parse(fs.readFileSync(MANIFEST, 'utf8'))
}

export function sha256File(file) {
  return createHash('sha256').update(fs.readFileSync(file)).digest('hex')
}

function run(cmd, args, opts = {}) {
  const res = spawnSync(cmd, args, {
    stdio: opts.capture ? ['ignore', 'pipe', 'pipe'] : 'inherit',
    encoding: 'utf8',
    ...opts,
  })
  if (res.error) {
    throw new Error(
      res.error.code === 'ENOENT'
        ? `${cmd} not found in PATH (the core build needs git and Go)`
        : `${cmd}: ${res.error.message}`,
    )
  }
  if (res.status !== 0) {
    const detail = opts.capture ? `\n${res.stderr || res.stdout}` : ''
    throw new Error(
      `${cmd} ${args.join(' ')} exited with ${res.status}${detail}`,
    )
  }
  return opts.capture ? res.stdout.trim() : ''
}

/**
 * The patch directory and the manifest must list exactly the same series, and
 * every patch must hash to what the manifest records. Returns the patch files
 * in series order.
 */
export function verifyPatchSeries(m = readManifest()) {
  const listed = m.patches.map((p) => p.file)
  const onDisk = fs
    .readdirSync(PATCH_DIR)
    .filter((f) => f.endsWith('.patch'))
    .sort()
  if (listed.join('\n') !== onDisk.join('\n')) {
    throw new Error(
      `core/patches/mihomo does not match the manifest patch list ` +
        `(manifest: ${listed.join(' ')}; on disk: ${onDisk.join(' ')})`,
    )
  }
  for (const p of m.patches) {
    const got = sha256File(path.join(PATCH_DIR, p.file))
    if (got !== p.sha256) {
      throw new Error(
        `patch ${p.file}: sha256 ${got} does not match manifest ${p.sha256} ` +
          '(update core/mihomo/manifest.json)',
      )
    }
  }
  return listed
}

/**
 * Capability tokens a patch can declare with `"feature"` in the manifest, in
 * a fixed order. The app checks them before using a capability only the
 * patched core has (Desync), so only the tokens of the series actually built
 * are ever reported (prebuild -> core-build.json).
 */
export const FEATURE_ORDER = [
  'xdrive',
  'chain',
  'mldsa65',
  'pin-list',
  'ech-xray',
  'desync',
  'desync-udp',
  'desync-auto',
  'desync-outbound',
  'transfer-test',
  'fingerprint-policy',
  'failed-connections',
  'transfer-check',
  'provider-fallback',
  'transfer-hello',
]

/** The feature tokens of the manifest's series, in FEATURE_ORDER. */
export function coreFeatures(m = readManifest()) {
  const seen = new Set()
  for (const p of m.patches) {
    if (p.feature === undefined) continue
    if (!FEATURE_ORDER.includes(p.feature)) {
      throw new Error(
        `patch ${p.file}: unknown feature ${JSON.stringify(p.feature)} (known: ${FEATURE_ORDER.join(', ')})`,
      )
    }
    if (seen.has(p.feature)) {
      throw new Error(`feature ${p.feature} is declared by more than one patch`)
    }
    seen.add(p.feature)
  }
  return FEATURE_ORDER.filter((f) => seen.has(f))
}

/**
 * Shape of the manifest's `citrusCompat`: a Citrus release tag, vX.Y.Z with an
 * optional pre-release (`v1.0.0-beta.2`). It ends up in the subscription
 * User-Agent as `citrus/<tag>`, so nothing that could split the header token
 * (spaces, control characters) is accepted.
 */
export const CITRUS_RELEASE_RE =
  /^v\d+\.\d+\.\d+(?:-[0-9A-Za-z]+(?:\.[0-9A-Za-z]+)*)?$/

/**
 * The Citrus release whose client surface the compat suite covers, from the
 * manifest's `citrusCompat`; '' when the manifest does not name one (then the
 * User-Agent sends no citrus token: never a made-up version). A malformed
 * value fails the build instead of being dropped silently.
 */
export function coreCitrusCompat(m = readManifest()) {
  if (m.citrusCompat === undefined || m.citrusCompat === '') return ''
  if (
    typeof m.citrusCompat !== 'string' ||
    !CITRUS_RELEASE_RE.test(m.citrusCompat)
  ) {
    throw new Error(
      `manifest citrusCompat ${JSON.stringify(m.citrusCompat)} is not a Citrus release tag (vX.Y.Z[-pre])`,
    )
  }
  return m.citrusCompat
}

/**
 * The Go packages the series touches, as `./dir/` paths: every directory of a
 * .go file a patch adds or changes. These are vetted and tested on every core
 * build, so a patch's own tests run without a hand-kept package list.
 */
export function patchedGoPackages(patches) {
  const dirs = new Set()
  for (const p of patches) {
    const text = fs.readFileSync(path.join(PATCH_DIR, p), 'utf8')
    for (const line of text.split(/\r?\n/)) {
      const mm = line.match(/^\+\+\+ b\/(.+\.go)$/)
      if (mm) dirs.add(path.posix.dirname(mm[1]))
    }
  }
  return [...dirs].sort().map((d) => (d === '.' ? './' : `./${d}/`))
}

/**
 * Stock packages a patch touches whose own stock tests the series does not
 * run: only the tests of the series there (`run`, a -run pattern), and under
 * the race detector without `raceSkip` (a top-level -skip pattern) and with
 * `raceEnv` added to the environment; `args` go to both runs. They are
 * vetted like every patched package. An entry needs a measured reason that
 * reproduces on the stock tag without the series, so nothing a patch brings
 * in is hidden here.
 */
export const SCOPED_TEST_PACKAGES = {
  // 0044 adds finalmask to the vless and trojan inbounds. The stock tests of
  // this package, on v1.19.34 without the series:
  //  - leave about 20,400 sockets in TIME_WAIT (Windows, measured
  //    2026-11-19), more than the 16,384 ephemeral ports of Windows, so
  //    packages tested next to it fail to dial loopback (WSAEADDRINUSE);
  //    the FinalMask tests peak at about 660;
  //  - race in transport/vless/vision (TestInboundVless_Reality) and in
  //    github.com/metacubex/restls-client-go (TestInboundVless_Restls). The
  //    FinalMask tests without the Reality and Restls cases are race-clean.
  // Every case opens 128 connections at once in its Concurrent subtest, and
  // the stock HTTP server behind the tunnel drops a connection whose client
  // SETTINGS take over 2 s. With all the cases in parallel on 4 CPUs that
  // happens in 16 of 25 plain runs (any mask chain, an empty one included;
  // no race report); -parallel 2 makes it 0 of 10. Under the race detector
  // a single case still misses it (1 of 12), so there the harness's own
  // SKIP_CONCURRENT_TEST switch turns the Concurrent subtests off; they run
  // in the plain test. Measured in golang:1.26.11, --cpus=4, 2026-11-19.
  './listener/inbound/': {
    run: 'FinalMask',
    args: ['-parallel', '2'],
    raceSkip: 'Reality|Restls',
    raceEnv: { SKIP_CONCURRENT_TEST: '1' },
  },
}

/**
 * The `go test` invocations for the patched packages, scoped ones apart:
 * [{ args, env }], env being extra variables for that invocation.
 */
export function goTestRuns(pkgs, race) {
  const plain = pkgs.filter((p) => !SCOPED_TEST_PACKAGES[p])
  const runs = plain.length ? [{ args: plain, env: {} }] : []
  for (const p of pkgs) {
    const scope = SCOPED_TEST_PACKAGES[p]
    if (!scope) continue
    const args = ['-run', scope.run, ...(scope.args ?? [])]
    if (race && scope.raceSkip) args.push('-skip', scope.raceSkip)
    runs.push({ args: [...args, p], env: race ? (scope.raceEnv ?? {}) : {} })
  }
  return runs
}

/**
 * The Go release every core is built with, from core/mihomo/.tool-versions
 * (also read by setup-go in CI and bumped by Renovate). Forced through
 * GOTOOLCHAIN, so a local build fetches that exact toolchain when the installed
 * one differs (checksum-verified by the go command) and produces the same bytes
 * as the release. Changing it changes the core hash, so it moves deliberately.
 */
export function coreGoToolchain() {
  const text = fs.readFileSync(
    path.join(ROOT, 'core', 'mihomo', '.tool-versions'),
    'utf8',
  )
  const v = text.match(/^golang\s+(\d+\.\d+\.\d+)\s*$/m)?.[1]
  if (!v) throw new Error('core/mihomo/.tool-versions: expected "golang x.y.z"')
  return `go${v}`
}

function goEnv() {
  const env = {
    ...process.env,
    CGO_ENABLED: '0',
    GOTOOLCHAIN: coreGoToolchain(),
    GOFLAGS: '-mod=readonly',
  }
  delete env.GOOS
  delete env.GOARCH
  delete env.GOAMD64
  return env
}

export function goVersion() {
  return run('go', ['version'], { capture: true, env: goEnv(), cwd: ROOT })
}

/**
 * Cache key for one built target: everything that determines its bytes — the
 * upstream commit, the patch hashes, the Go version and this script (flags).
 */
export function coreBuildKey(m, target, goVer = goVersion()) {
  return createHash('sha256')
    .update(
      JSON.stringify({
        commit: m.commit,
        patches: m.patches.map((p) => p.sha256),
        target,
        go: goVer,
        script: sha256File(SELF),
      }),
    )
    .digest('hex')
    .slice(0, 16)
}

// Upstream stamps BuildTime with `date`; the tag's commit time keeps a rebuild
// with the same Go version byte-identical. Format: "Sat Oct 04 12:00:00 UTC 2026".
function buildTimeOf(unixSeconds) {
  const d = new Date(unixSeconds * 1000)
  const pad = (n) => String(n).padStart(2, '0')
  const day = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'][d.getUTCDay()]
  const mon = [
    'Jan',
    'Feb',
    'Mar',
    'Apr',
    'May',
    'Jun',
    'Jul',
    'Aug',
    'Sep',
    'Oct',
    'Nov',
    'Dec',
  ][d.getUTCMonth()]
  return (
    `${day} ${mon} ${pad(d.getUTCDate())} ` +
    `${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}:${pad(d.getUTCSeconds())} ` +
    `UTC ${d.getUTCFullYear()}`
  )
}

/**
 * Clone the pinned tag, check its commit, apply the series, optionally vet +
 * test, then build `targets` into `outDir`. With no outDir only the checks and
 * tests run; `race` runs those tests under the race detector instead (no vet).
 */
export function buildCore({
  outDir = '',
  targets = [],
  skipTests = false,
  race = false,
  log = console.log,
} = {}) {
  const m = readManifest()
  const patches = verifyPatchSeries(m)
  const upstream = (process.env.MIHOMO_UPSTREAM || '').trim() || m.upstream
  if (outDir && targets.length === 0) targets = Object.keys(m.assets)
  for (const t of targets) {
    if (!m.assets[t])
      throw new Error(`target ${t} is not in the manifest assets`)
  }

  let out = ''
  if (outDir) {
    fs.mkdirSync(outDir, { recursive: true })
    out = path.resolve(outDir)
    // Never leave binaries of an earlier run next to a failed one.
    for (const f of fs.readdirSync(out)) {
      if (
        f.startsWith('mihomo-') ||
        f === 'SHA256SUMS' ||
        f === 'BUILDINFO.txt'
      ) {
        fs.rmSync(path.join(out, f), { force: true })
      }
    }
  }

  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'sloth-core-'))
  try {
    const src = path.join(work, 'mihomo')
    log(`==> clone ${upstream} @ ${m.tag}`)
    // LF checkout on every OS: the patches carry LF context, and CRLF in Go
    // sources would leak into raw string literals.
    run('git', [
      '-c',
      'advice.detachedHead=false',
      'clone',
      '--quiet',
      '--depth',
      '1',
      '--config',
      'core.autocrlf=false',
      '--config',
      'core.eol=lf',
      '--branch',
      m.tag,
      upstream,
      src,
    ])
    const head = run('git', ['-C', src, 'rev-parse', 'HEAD'], { capture: true })
    if (head !== m.commit) {
      throw new Error(
        `tag ${m.tag} resolves to ${head}, manifest pins ${m.commit} (tag moved?)`,
      )
    }

    for (const p of patches) {
      const file = path.join(PATCH_DIR, p)
      try {
        run('git', ['-C', src, 'apply', '--check', file], { capture: true })
      } catch (e) {
        throw new Error(
          `patch ${p} does not apply to mihomo ${m.tag}; rebase it before bumping the core\n${e.message}`,
          { cause: e },
        )
      }
      run('git', ['-C', src, 'apply', file])
      log(`==> applied ${p}`)
    }

    const env = goEnv()
    const goVer = goVersion()
    log(`==> ${goVer}`)

    if (race) {
      // The race detector needs cgo (a C compiler) on Linux; the plain
      // --test-only run already vets, so this is the tests only.
      const pkgs = patchedGoPackages(patches)
      log(`==> go test -race of the patched packages: ${pkgs.join(' ')}`)
      for (const t of goTestRuns(pkgs, true)) {
        run('go', ['test', '-race', '-count=1', ...t.args], {
          cwd: src,
          env: { ...env, ...t.env, CGO_ENABLED: '1' },
        })
      }
    } else if (!skipTests) {
      const pkgs = patchedGoPackages(patches)
      log(`==> go vet + tests of the patched packages: ${pkgs.join(' ')}`)
      run('go', ['vet', ...pkgs], { cwd: src, env })
      for (const t of goTestRuns(pkgs, false)) {
        run('go', ['test', '-count=1', ...t.args], {
          cwd: src,
          env: { ...env, ...t.env },
        })
      }
      if (process.platform === 'win32' && coreFeatures(m).includes('desync')) {
        log('==> native Windows desync library tests')
        run(
          'go',
          ['test', '-count=1', '-timeout=2m', 'github.com/Nemu-x/desync/...'],
          { cwd: src, env },
        )
      }
    }
    if (!out) return { goVersion: goVer }

    const commitTime = Number(
      run('git', ['-C', src, 'log', '-1', '--format=%ct'], { capture: true }),
    )
    const ldflags =
      `-extldflags --static ` +
      `-X 'github.com/metacubex/mihomo/constant.Version=${m.tag}' ` +
      `-X 'github.com/metacubex/mihomo/constant.BuildTime=${buildTimeOf(commitTime)}' ` +
      `-w -s -buildid=`

    const sums = []
    for (const t of targets) {
      const file = m.assets[t].file
      const [goos, goarch] = t.split('-')
      log(`==> build ${t} -> ${file}`)
      run(
        'go',
        [
          'build',
          '-tags',
          'with_gvisor',
          '-trimpath',
          '-ldflags',
          ldflags,
          '-o',
          path.join(out, file),
          '.',
        ],
        {
          cwd: src,
          // amd64-v2 matches the upstream builds shipped before the patch series.
          env: {
            ...env,
            GOOS: goos,
            GOARCH: goarch,
            ...(goarch === 'amd64' ? { GOAMD64: 'v2' } : {}),
          },
        },
      )
      sums.push(`${sha256File(path.join(out, file))}  ${file}`)
    }
    fs.writeFileSync(path.join(out, 'SHA256SUMS'), `${sums.join('\n')}\n`)
    fs.writeFileSync(
      path.join(out, 'BUILDINFO.txt'),
      [
        `core:      mihomo ${m.tag} + ${patches.length} SlothClash patches`,
        `upstream:  ${upstream}`,
        `tag:       ${m.tag}`,
        `commit:    ${m.commit}`,
        `go:        ${goVer}`,
        'flags:     CGO_ENABLED=0 GOAMD64=v2(amd64) -tags with_gvisor -trimpath',
        `ldflags:   ${ldflags}`,
        'patches:',
        ...m.patches.map((p) => `  ${p.sha256}  ${p.file}`),
        '',
      ].join('\n'),
    )
    log(`==> done: mihomo ${m.tag} + ${patches.length} patches`)
    log(sums.join('\n'))
    return { goVersion: goVer, sums }
  } finally {
    fs.rmSync(work, { recursive: true, force: true, maxRetries: 3 })
  }
}

/**
 * Checks a core directory produced by buildCore (a CI artifact) against the
 * manifest: BUILDINFO names the pinned tag, commit and patch hashes, and the
 * target binary hashes to its SHA256SUMS line. Returns the binary's path and hash.
 */
export function verifyBuiltCore(dir, target, m = readManifest()) {
  const asset = m.assets[target]
  if (!asset) throw new Error(`target ${target} is not in the manifest assets`)
  const info = fs.readFileSync(path.join(dir, 'BUILDINFO.txt'), 'utf8')
  const expect = [
    `tag:       ${m.tag}`,
    `commit:    ${m.commit}`,
    ...m.patches.map((p) => `  ${p.sha256}  ${p.file}`),
  ]
  for (const line of expect) {
    if (!info.split(/\r?\n/).includes(line)) {
      throw new Error(
        `${dir}/BUILDINFO.txt was not built from this manifest (missing "${line.trim()}")`,
      )
    }
  }
  const sums = fs.readFileSync(path.join(dir, 'SHA256SUMS'), 'utf8')
  const want = sums
    .split(/\r?\n/)
    .map((l) => l.match(/^([0-9a-f]{64})\s+\*?(.+)$/))
    .find((mm) => mm && mm[2] === asset.file)?.[1]
  if (!want) throw new Error(`${dir}/SHA256SUMS has no line for ${asset.file}`)
  const file = path.join(dir, asset.file)
  const got = sha256File(file)
  if (got !== want) {
    throw new Error(
      `${asset.file}: sha256 ${got} does not match SHA256SUMS ${want}`,
    )
  }
  return { file, sha256: got }
}

if (process.argv[1] && path.resolve(process.argv[1]) === SELF) {
  const args = process.argv.slice(2)
  const testOnly = args.includes('--test-only')
  const skipTests = args.includes('--skip-tests')
  const race = args.includes('--race')
  const positional = args.filter((a) => !a.startsWith('--'))
  try {
    if (testOnly) {
      buildCore({ race })
    } else {
      if (race) {
        console.error('--race goes with --test-only')
        process.exit(2)
      }
      if (positional.length === 0) {
        console.error(
          'usage: node scripts/core-build.mjs <out-dir> [goos-goarch ...] | --test-only',
        )
        process.exit(2)
      }
      const [outDir, ...targets] = positional
      buildCore({ outDir, targets, skipTests })
    }
  } catch (e) {
    if (process.env.GITHUB_ACTIONS)
      console.log(`::error::${e.message.split('\n')[0]}`)
    console.error(`ERROR: ${e.message}`)
    process.exit(1)
  }
}
