import { execSync } from 'child_process'
import { createHash } from 'crypto'
import fs from 'fs'
import fsp from 'fs/promises'
import path from 'path'
import zlib from 'zlib'

import AdmZip from 'adm-zip'
import { glob } from 'glob'
import { HttpsProxyAgent } from 'https-proxy-agent'
import fetch from 'node-fetch'
import { extract } from 'tar'

import {
  buildCore,
  coreBuildKey,
  coreCitrusCompat,
  coreFeatures,
  readManifest as readCoreManifest,
  verifyBuiltCore,
  verifyPatchSeries,
} from './core-build.mjs'
import { log_debug, log_error, log_info, log_success } from './utils.mjs'

/**
 * Prebuild script with optimization features:
 * 1. Skip downloading mihomo core if it already exists (unless --force is used)
 * 2. Cache version information for 1 hour to avoid repeated version checks
 * 3. Use file hash to detect changes and skip unnecessary chmod/copy operations
 * 4. Use --force or -f flag to force re-download and update all resources
 *
 */

const cwd = process.cwd()
const TEMP_DIR = path.join(cwd, 'node_modules/.verge')
const FORCE = process.argv.includes('--force') || process.argv.includes('-f')
const HASH_CACHE_FILE = path.join(TEMP_DIR, '.hash_cache.json')

const PLATFORM_MAP = {
  'x86_64-pc-windows-msvc': 'win32',
  'i686-pc-windows-msvc': 'win32',
  'aarch64-pc-windows-msvc': 'win32',
  'x86_64-apple-darwin': 'darwin',
  'aarch64-apple-darwin': 'darwin',
  'x86_64-unknown-linux-gnu': 'linux',
  'i686-unknown-linux-gnu': 'linux',
  'aarch64-unknown-linux-gnu': 'linux',
  'armv7-unknown-linux-gnueabihf': 'linux',
  'riscv64gc-unknown-linux-gnu': 'linux',
  'loongarch64-unknown-linux-gnu': 'linux',
}
const ARCH_MAP = {
  'x86_64-pc-windows-msvc': 'x64',
  'i686-pc-windows-msvc': 'ia32',
  'aarch64-pc-windows-msvc': 'arm64',
  'x86_64-apple-darwin': 'x64',
  'aarch64-apple-darwin': 'arm64',
  'x86_64-unknown-linux-gnu': 'x64',
  'i686-unknown-linux-gnu': 'ia32',
  'aarch64-unknown-linux-gnu': 'arm64',
  'armv7-unknown-linux-gnueabihf': 'arm',
  'riscv64gc-unknown-linux-gnu': 'riscv64',
  'loongarch64-unknown-linux-gnu': 'loong64',
}

/** When `rustc` is not installed (Wails-only dev), infer a Rust triple from Node. */
function defaultRustTripleFromProcess() {
  const key = `${process.platform}-${process.arch}`
  const map = {
    'win32-x64': 'x86_64-pc-windows-msvc',
    'win32-arm64': 'aarch64-pc-windows-msvc',
    'win32-ia32': 'i686-pc-windows-msvc',
    'darwin-x64': 'x86_64-apple-darwin',
    'darwin-arm64': 'aarch64-apple-darwin',
    'linux-x64': 'x86_64-unknown-linux-gnu',
    'linux-arm64': 'aarch64-unknown-linux-gnu',
  }
  return map[key] || 'x86_64-pc-windows-msvc'
}

const arg1 = process.argv.slice(2)[0]
const arg2 = process.argv.slice(2)[1]
const target = arg1 === '--force' || arg1 === '-f' ? arg2 : arg1
const { platform, arch } = target
  ? { platform: PLATFORM_MAP[target], arch: ARCH_MAP[target] }
  : process

const SIDECAR_HOST = target
  ? target
  : (() => {
      try {
        const out = execSync('rustc -vV').toString()
        const m = out.match(/(?<=host: ).+(?=\s*)/g)
        if (m?.[0]) return m[0]
      } catch {
        /* no rustc */
      }
      return defaultRustTripleFromProcess()
    })()

/** Wails desktop only — no src-tauri / Tauri workspace in this repo. */
const desktopRoot = path.join(cwd, 'apps', 'sloth-clash-desktop')
if (!fs.existsSync(desktopRoot)) {
  throw new Error(
    `[prebuild] Missing ${desktopRoot}. Clone or add the Sloth Wails app (apps/sloth-clash-desktop).`,
  )
}

const RESOURCES_DIR = path.join(desktopRoot, 'build', 'resources')
const SIDECAR_DIR = path.join(desktopRoot, 'build', 'sidecar')
// Linux: service binaries live under sidecar; Windows/macOS: under resources (Wails bundle).
const SERVICE_DIR = platform === 'linux' ? SIDECAR_DIR : RESOURCES_DIR

// =======================
// Hash Cache & File Hash
// =======================
async function calculateFileHash(filePath) {
  try {
    const fileBuffer = await fsp.readFile(filePath)
    const hashSum = createHash('sha256')
    hashSum.update(fileBuffer)
    return hashSum.digest('hex')
  } catch {
    return null
  }
}
async function loadHashCache() {
  try {
    if (fs.existsSync(HASH_CACHE_FILE)) {
      const data = await fsp.readFile(HASH_CACHE_FILE, 'utf-8')
      return JSON.parse(data)
    }
  } catch (err) {
    log_debug('Failed to load hash cache:', err.message)
  }
  return {}
}
async function saveHashCache(cache) {
  try {
    await fsp.mkdir(TEMP_DIR, { recursive: true })
    await fsp.writeFile(HASH_CACHE_FILE, JSON.stringify(cache, null, 2))
    log_debug('Hash cache saved')
  } catch (err) {
    log_debug('Failed to save hash cache:', err.message)
  }
}
async function hasFileChanged(filePath, targetPath) {
  if (FORCE) return true
  if (!fs.existsSync(targetPath)) return true
  const hashCache = await loadHashCache()
  const sourceHash = await calculateFileHash(filePath)
  const targetHash = await calculateFileHash(targetPath)
  if (!sourceHash || !targetHash) return true
  const cacheKey = targetPath
  const cachedHash = hashCache[cacheKey]
  if (cachedHash === sourceHash && sourceHash === targetHash) {
    return false
  }
  return true
}
async function updateHashCache(targetPath) {
  const hashCache = await loadHashCache()
  const hash = await calculateFileHash(targetPath)
  if (hash) {
    hashCache[targetPath] = hash
    await saveHashCache(hashCache)
  }
}

// =======================
// Meta maps (stable)
// =======================

// The shipped core is the patched mihomo described by core/mihomo/manifest.json
// (upstream tag + core/patches/mihomo), built by scripts/core-build.mjs:
//   - release CI: the "core" job of desktop-artifacts.yml builds every target
//     and runs the REALITY lab; app jobs get it as SLOTH_CORE_DIR and prebuild
//     only checks it against the manifest (CI without it is an error);
//   - local: prebuild builds the host target (git + Go, no tests), cached by
//     upstream commit + patch hashes + Go version under node_modules/.verge/core.
// See docs/core-patches.md for the bump flow.
//
// Escape hatches (both log loudly and are never used by release CI):
//   SLOTH_CORE_FILE=<path>        use a locally built core as-is
//   MIHOMO_CORE_VERSION=<vX.Y.Z>  stock, unpatched upstream build (comparison/rollback)
const CORE_MANIFEST = readCoreManifest()
const CORE_TARGETS = {
  'win32-x64': 'windows-amd64',
  'win32-arm64': 'windows-arm64',
  'darwin-x64': 'darwin-amd64',
  'darwin-arm64': 'darwin-arm64',
  'linux-x64': 'linux-amd64',
  'linux-arm64': 'linux-arm64',
}
const META_VERSION_PINNED = CORE_MANIFEST.tag
const META_URL_PREFIX = `https://github.com/MetaCubeX/mihomo/releases/download`
let META_VERSION

const META_MAP = {
  'win32-x64': 'mihomo-windows-amd64-v2',
  'win32-ia32': 'mihomo-windows-386',
  'win32-arm64': 'mihomo-windows-arm64',
  'darwin-x64': 'mihomo-darwin-amd64-v2-go122',
  'darwin-arm64': 'mihomo-darwin-arm64-go122',
  'linux-x64': 'mihomo-linux-amd64-v2',
  'linux-ia32': 'mihomo-linux-386',
  'linux-arm64': 'mihomo-linux-arm64',
  'linux-arm': 'mihomo-linux-armv7',
  'linux-riscv64': 'mihomo-linux-riscv64',
  'linux-loong64': 'mihomo-linux-loong64',
}

// =======================
// Resolve pinned core version
// =======================
async function getLatestReleaseVersion() {
  const override = (process.env.MIHOMO_CORE_VERSION || '').trim()
  META_VERSION = override || META_VERSION_PINNED
  log_info(
    override
      ? `Using MIHOMO_CORE_VERSION override: ${META_VERSION}`
      : `Using pinned mihomo core version: ${META_VERSION}`,
  )
}

// =======================
// Validate availability
// =======================
if (!META_MAP[`${platform}-${arch}`]) {
  throw new Error(`clash meta unsupported platform "${platform}-${arch}"`)
}

// =======================
// Patched core (default)
// =======================
async function sha256File(p) {
  return createHash('sha256')
    .update(await fsp.readFile(p))
    .digest('hex')
}

// core-build.json travels with the binary (main.go embeds build/sidecar) so
// About can say exactly what core this build ships: upstream tag + patches.
// ref = the commit the build came from (CI), so the patch links show exactly
// that series; empty for local builds (links fall back to main).
// features = the capability tokens of the series this binary was built from;
// citrusCompat = the Citrus release whose client surface that series covers,
// for the subscription User-Agent. Both only for our own build: a stock core
// has neither, and a SLOTH_CORE_FILE binary's series is unknown.
async function writeCoreBuildInfo(source, sha256) {
  await fsp.writeFile(
    path.join(SIDECAR_DIR, 'core-version.txt'),
    `${source === 'stock' ? META_VERSION : CORE_MANIFEST.tag}\n`,
  )
  const info = {
    version: source === 'stock' ? META_VERSION : CORE_MANIFEST.tag,
    source, // patched | stock | local
    ref:
      source === 'patched' &&
      /^[0-9a-f]{40}$/.test(process.env.GITHUB_SHA || '')
        ? process.env.GITHUB_SHA
        : '',
    patches: source === 'stock' ? [] : CORE_MANIFEST.patches.map((p) => p.file),
    features: source === 'patched' ? coreFeatures(CORE_MANIFEST) : [],
    citrusCompat: source === 'patched' ? coreCitrusCompat(CORE_MANIFEST) : '',
    sha256,
  }
  await fsp.writeFile(
    path.join(SIDECAR_DIR, 'core-build.json'),
    JSON.stringify(info, null, 2) + '\n',
  )
}

async function installCore(from, sidecarPath, isWin) {
  await fsp.copyFile(from, sidecarPath)
  if (!isWin) execSync(`chmod 755 ${sidecarPath}`)
}

// Local build of the host target, reused while the inputs are unchanged.
async function localPatchedCore(target) {
  verifyPatchSeries(CORE_MANIFEST)
  const key = coreBuildKey(CORE_MANIFEST, target)
  const cacheDir = path.join(TEMP_DIR, 'core', key)
  const cached = path.join(cacheDir, CORE_MANIFEST.assets[target].file)
  if (fs.existsSync(path.join(cacheDir, 'SHA256SUMS'))) {
    try {
      const { sha256 } = verifyBuiltCore(cacheDir, target, CORE_MANIFEST)
      log_success(
        `[core] patched ${target} from the local build cache (${key})`,
      )
      return { file: cached, sha256 }
    } catch (err) {
      log_info(
        `[core] build cache ${key} unusable (${err.message}); rebuilding`,
      )
    }
  }
  log_info(
    `[core] building mihomo ${CORE_MANIFEST.tag} + ${CORE_MANIFEST.patches.length} patches for ${target} ` +
      '(git + Go; once per core/patch/Go change; release CI also runs the patch tests and the REALITY lab)',
  )
  await fsp.rm(cacheDir, { recursive: true, force: true })
  buildCore({ outDir: cacheDir, targets: [target], skipTests: true })
  return verifyBuiltCore(cacheDir, target, CORE_MANIFEST)
}

async function resolveCore() {
  await fsp.mkdir(SIDECAR_DIR, { recursive: true })
  const isWin = platform === 'win32'
  const sidecarPath = path.join(
    SIDECAR_DIR,
    `sloth-mihomo-${SIDECAR_HOST}${isWin ? '.exe' : ''}`,
  )

  const local = (process.env.SLOTH_CORE_FILE || '').trim()
  if (local) {
    await installCore(local, sidecarPath, isWin)
    const sha = await sha256File(sidecarPath)
    log_info(
      `[core] SLOTH_CORE_FILE: using local core ${local} (sha256 ${sha}) — not for release`,
    )
    await writeCoreBuildInfo('local', sha)
    return
  }

  if ((process.env.MIHOMO_CORE_VERSION || '').trim()) {
    await getLatestReleaseVersion()
    // resolveSidecar keeps an existing file; drop it so the label can't lie.
    await fsp.rm(sidecarPath, { force: true })
    log_info(
      '[core] MIHOMO_CORE_VERSION set: STOCK upstream core, without the patch series',
    )
    await resolveSidecar(clashMeta())
    await writeCoreBuildInfo('stock', await sha256File(sidecarPath))
    return
  }

  const target = CORE_TARGETS[`${platform}-${arch}`]
  if (!target || !CORE_MANIFEST.assets[target]) {
    throw new Error(
      `[core] no patched core for ${platform}-${arch} in core/mihomo/manifest.json`,
    )
  }

  const dir = (process.env.SLOTH_CORE_DIR || '').trim()
  let core
  if (dir) {
    // The core built and lab-tested earlier in this CI run.
    verifyPatchSeries(CORE_MANIFEST)
    core = verifyBuiltCore(path.resolve(dir), target, CORE_MANIFEST)
    log_success(`[core] patched ${target} from ${dir} (matches the manifest)`)
  } else if (process.env.GITHUB_ACTIONS === 'true') {
    throw new Error(
      '[core] SLOTH_CORE_DIR is not set: release CI must embed the core built and tested ' +
        'by the "core" job (core-build.yml), never an untested local build',
    )
  } else {
    core = await localPatchedCore(target)
  }

  if (
    !fs.existsSync(sidecarPath) ||
    (await sha256File(sidecarPath)) !== core.sha256
  ) {
    await installCore(core.file, sidecarPath, isWin)
    log_success(`[core] installed patched ${target} (sha256 ${core.sha256})`)
  } else {
    log_success(`[core] patched ${target} already in place`)
  }
  await writeCoreBuildInfo('patched', core.sha256)
}

// =======================
// Build meta objects
// =======================
function clashMeta() {
  const name = META_MAP[`${platform}-${arch}`]
  const isWin = platform === 'win32'
  const urlExt = isWin ? 'zip' : 'gz'
  return {
    name: 'sloth-mihomo',
    targetFile: `sloth-mihomo-${SIDECAR_HOST}${isWin ? '.exe' : ''}`,
    exeFile: `${name}${isWin ? '.exe' : ''}`,
    zipFile: `${name}-${META_VERSION}.${urlExt}`,
    downloadURL: `${META_URL_PREFIX}/${META_VERSION}/${name}-${META_VERSION}.${urlExt}`,
  }
}

// =======================
// download helper (增强：status + magic bytes)
// =======================
async function downloadFile(url, outPath) {
  const options = {}
  const httpProxy =
    process.env.HTTP_PROXY ||
    process.env.http_proxy ||
    process.env.HTTPS_PROXY ||
    process.env.https_proxy
  if (httpProxy) options.agent = new HttpsProxyAgent(httpProxy)

  const response = await fetch(url, {
    ...options,
    method: 'GET',
    headers: { 'Content-Type': 'application/octet-stream' },
  })
  if (!response.ok) {
    const body = await response.text().catch(() => '')
    // 将 body 写到文件以便排查（可通过临时目录查看）
    await fsp.mkdir(path.dirname(outPath), { recursive: true })
    await fsp.writeFile(outPath, body)
    throw new Error(`Failed to download ${url}: status ${response.status}`)
  }

  const buf = Buffer.from(await response.arrayBuffer())
  await fsp.mkdir(path.dirname(outPath), { recursive: true })

  // 简单 magic 字节检查
  if (url.endsWith('.gz') || url.endsWith('.tgz')) {
    if (!(buf[0] === 0x1f && buf[1] === 0x8b)) {
      await fsp.writeFile(outPath, buf)
      throw new Error(
        `Downloaded file for ${url} is not a valid gzip (magic mismatch).`,
      )
    }
  } else if (url.endsWith('.zip')) {
    if (!(buf[0] === 0x50 && buf[1] === 0x4b)) {
      await fsp.writeFile(outPath, buf)
      throw new Error(
        `Downloaded file for ${url} is not a valid zip (magic mismatch).`,
      )
    }
  }

  await fsp.writeFile(outPath, buf)
  log_success(`download finished: ${url}`)
}

// =======================
// resolveSidecar (支持 zip / tgz / gz)
// =======================
async function resolveSidecar(binInfo) {
  const { name, targetFile, zipFile, exeFile, downloadURL } = binInfo
  const sidecarPath = path.join(SIDECAR_DIR, targetFile)
  await fsp.mkdir(SIDECAR_DIR, { recursive: true })

  // Record the pinned core version next to the binary. main.go embeds
  // build/sidecar wholesale, so Go can name the exact core (subscription
  // User-Agent: panels gate protocol output on it) without spawning it.
  // Written on every run, including cache hits, so the file can never lag
  // behind the pin.
  if (name === 'sloth-mihomo') {
    await fsp.writeFile(
      path.join(SIDECAR_DIR, 'core-version.txt'),
      `${META_VERSION}
`,
    )
  }

  if (!FORCE && fs.existsSync(sidecarPath)) {
    log_success(`"${name}" already exists, skipping download`)
    return
  }

  const tempDir = path.join(TEMP_DIR, name)
  const tempZip = path.join(tempDir, zipFile)
  const tempExe = path.join(tempDir, exeFile)
  await fsp.mkdir(tempDir, { recursive: true })

  try {
    if (!fs.existsSync(tempZip)) {
      await downloadFile(downloadURL, tempZip)
    }

    if (zipFile.endsWith('.zip')) {
      const zip = new AdmZip(tempZip)
      zip.getEntries().forEach((entry) => {
        log_debug(`"${name}" entry: ${entry.entryName}`)
      })
      zip.extractAllTo(tempDir, true)
      // 尝试按 exeFile 重命名，否则找第一个可执行文件
      if (fs.existsSync(tempExe)) {
        await fsp.rename(tempExe, sidecarPath)
      } else {
        // 搜索候选
        const files = await fsp.readdir(tempDir)
        const candidate = files.find(
          (f) =>
            f === path.basename(exeFile) ||
            f.endsWith('.exe') ||
            !f.includes('.'),
        )
        if (!candidate)
          throw new Error(`Expected binary not found in ${tempDir}`)
        await fsp.rename(path.join(tempDir, candidate), sidecarPath)
      }
      if (platform !== 'win32') execSync(`chmod 755 ${sidecarPath}`)
      log_success(`unzip finished: "${name}"`)
    } else if (zipFile.endsWith('.tgz')) {
      await extract({ cwd: tempDir, file: tempZip })
      const files = await fsp.readdir(tempDir)
      log_debug(`"${name}" extracted files:`, files)
      // 优先寻找给定 exeFile 或已知前缀
      let extracted = files.find(
        (f) =>
          f === path.basename(exeFile) ||
          f.startsWith('虚空终端-') ||
          !f.includes('.'),
      )
      if (!extracted) extracted = files[0]
      if (!extracted) throw new Error(`Expected file not found in ${tempDir}`)
      await fsp.rename(path.join(tempDir, extracted), sidecarPath)
      execSync(`chmod 755 ${sidecarPath}`)
      log_success(`tgz processed: "${name}"`)
    } else {
      // .gz
      const readStream = fs.createReadStream(tempZip)
      const writeStream = fs.createWriteStream(sidecarPath)
      await new Promise((resolve, reject) => {
        readStream
          .pipe(zlib.createGunzip())
          .on('error', (e) => {
            log_error(`gunzip error for ${name}:`, e.message)
            reject(e)
          })
          .pipe(writeStream)
          .on('finish', () => {
            if (platform !== 'win32') execSync(`chmod 755 ${sidecarPath}`)
            resolve()
          })
          .on('error', (e) => {
            log_error(`write stream error for ${name}:`, e.message)
            reject(e)
          })
      })
      log_success(`gz binary processed: "${name}"`)
    }
  } catch (err) {
    await fsp.rm(sidecarPath, { recursive: true, force: true })
    throw err
  } finally {
    await fsp.rm(tempDir, { recursive: true, force: true })
  }
}

async function resolveResource(binInfo) {
  const { file, downloadURL, localPath, dir } = binInfo
  const baseDir = dir ?? RESOURCES_DIR
  const targetPath = path.join(baseDir, file)

  if (!FORCE && fs.existsSync(targetPath) && !downloadURL && !localPath) {
    log_success(`"${file}" already exists, skipping`)
    return
  }

  if (downloadURL) {
    if (!FORCE && fs.existsSync(targetPath)) {
      log_success(`"${file}" already exists, skipping download`)
      return
    }
    await fsp.mkdir(baseDir, { recursive: true })
    await downloadFile(downloadURL, targetPath)
    await updateHashCache(targetPath)
  }

  if (localPath) {
    if (!(await hasFileChanged(localPath, targetPath))) {
      return
    }
    await fsp.mkdir(baseDir, { recursive: true })
    await fsp.copyFile(localPath, targetPath)
    await updateHashCache(targetPath)
    log_success(`Copied file: ${file}`)
  }

  log_success(`${file} finished`)
}

// SimpleSC.dll (win plugin)
const resolvePlugin = async () => {
  const url =
    'https://nsis.sourceforge.io/mediawiki/images/e/ef/NSIS_Simple_Service_Plugin_Unicode_1.30.zip'
  const tempDir = path.join(TEMP_DIR, 'SimpleSC')
  const tempZip = path.join(
    tempDir,
    'NSIS_Simple_Service_Plugin_Unicode_1.30.zip',
  )
  const tempDll = path.join(tempDir, 'SimpleSC.dll')
  const pluginDir = path.join(process.env.APPDATA || '', 'Local/NSIS')
  const pluginPath = path.join(pluginDir, 'SimpleSC.dll')
  await fsp.mkdir(pluginDir, { recursive: true })
  await fsp.mkdir(tempDir, { recursive: true })
  if (!FORCE && fs.existsSync(pluginPath)) return
  try {
    if (!fs.existsSync(tempZip)) {
      await downloadFile(url, tempZip)
    }
    const zip = new AdmZip(tempZip)
    zip
      .getEntries()
      .forEach((entry) => log_debug(`"SimpleSC" entry`, entry.entryName))
    zip.extractAllTo(tempDir, true)
    if (fs.existsSync(tempDll)) {
      await fsp.cp(tempDll, pluginPath, { recursive: true, force: true })
      log_success(`unzip finished: "SimpleSC"`)
    } else {
      // 如果 dll 名称不同，尝试找到 dll
      const files = await fsp.readdir(tempDir)
      const dll = files.find((f) => f.toLowerCase().endsWith('.dll'))
      if (dll) {
        await fsp.cp(path.join(tempDir, dll), pluginPath, {
          recursive: true,
          force: true,
        })
        log_success(`unzip finished: "SimpleSC" (found ${dll})`)
      } else {
        throw new Error('SimpleSC.dll not found in zip')
      }
    }
  } finally {
    await fsp.rm(tempDir, { recursive: true, force: true })
  }
}

// service chmod (保留并使用 glob)
const resolveServicePermission = async () => {
  const serviceExecutables = [
    'sloth-clash-service*',
    'sloth-clash-service-install*',
    'sloth-clash-service-uninstall*',
  ]
  const hashCache = await loadHashCache()
  let hasChanges = false

  for (const f of serviceExecutables) {
    const files = glob.sync(path.join(SERVICE_DIR, f))
    for (const filePath of files) {
      if (fs.existsSync(filePath)) {
        const currentHash = await calculateFileHash(filePath)
        const cacheKey = `${filePath}_chmod`
        if (!FORCE && hashCache[cacheKey] === currentHash) {
          continue
        }
        try {
          execSync(`chmod 755 ${filePath}`)
          log_success(`chmod finished: "${filePath}"`)
        } catch (e) {
          log_error(`chmod failed for ${filePath}:`, e.message)
        }
        hashCache[cacheKey] = currentHash
        hasChanges = true
      }
    }
  }

  if (hasChanges) {
    await saveHashCache(hashCache)
  }
}

// =======================
// Other resource resolvers (service, enableLoopback)
// =======================
// Sloth Windows service IPC binaries (fork of clash-verge-service-ipc).
// Release asset tag is usually the Rust host triple. GNU Windows hosts often
// have no matching GitHub release — use MSVC triple for downloads instead.
// Override with: SLOTH_SERVICE_RELEASE_TAG=v0.1.0 pnpm run prebuild
const SERVICE_DOWNLOAD_TAG =
  process.env.SLOTH_SERVICE_RELEASE_TAG ||
  (platform === 'win32' && SIDECAR_HOST.includes('pc-windows-gnu')
    ? SIDECAR_HOST.replace('pc-windows-gnu', 'pc-windows-msvc')
    : SIDECAR_HOST)

const SERVICE_URL = `https://github.com/Nemu-x/sloth-clash-service-ipc/releases/download/${SERVICE_DOWNLOAD_TAG}`

/** Same filenames as GitHub Release assets (see sloth-clash-service-ipc release.yml). */
const resolveService = () => {
  const ext = platform === 'win32' ? '.exe' : ''
  const name = `sloth-clash-service${ext}`
  return resolveResource({
    file: name,
    dir: SERVICE_DIR,
    downloadURL: `${SERVICE_URL}/${name}`,
  })
}
const resolveInstall = () => {
  const ext = platform === 'win32' ? '.exe' : ''
  const name = `sloth-clash-service-install${ext}`
  return resolveResource({
    file: name,
    dir: SERVICE_DIR,
    downloadURL: `${SERVICE_URL}/${name}`,
  })
}
const resolveUninstall = () => {
  const ext = platform === 'win32' ? '.exe' : ''
  const name = `sloth-clash-service-uninstall${ext}`
  return resolveResource({
    file: name,
    dir: SERVICE_DIR,
    downloadURL: `${SERVICE_URL}/${name}`,
  })
}

// Geo databases are not bundled: the app downloads the ones a profile needs
// (apps/sloth-clash-desktop/internal/geodata). A tree provisioned by an older
// prebuild still holds them, and everything in resources is embedded.
const GEO_DATA_FILES = [
  'country.mmdb',
  'geoip.metadb',
  'geoip.db',
  'geoip.dat',
  'geosite.dat',
  'asn.mmdb',
  'geolite2-asn.mmdb',
]
const removeBundledGeoData = async () => {
  for (const dir of [RESOURCES_DIR, SIDECAR_DIR]) {
    if (!fs.existsSync(dir)) continue
    for (const name of await fsp.readdir(dir)) {
      if (!GEO_DATA_FILES.includes(name.toLowerCase())) continue
      await fsp.rm(path.join(dir, name))
      log_info(`"${name}" removed: geo databases are no longer bundled`)
    }
  }
  // Linux has no other file for resources, and go:embed refuses an empty folder.
  await fsp.mkdir(RESOURCES_DIR, { recursive: true })
  if ((await fsp.readdir(RESOURCES_DIR)).length === 0) {
    await fsp.writeFile(
      path.join(RESOURCES_DIR, '_embed_placeholder.txt'),
      'Placeholder for go:embed: this platform bundles no resources.\n',
    )
  }
}
const resolveEnableLoopback = () =>
  resolveResource({
    file: 'enableLoopback.exe',
    downloadURL: `https://github.com/Kuingsmile/uwp-tool/releases/download/latest/enableLoopback.exe`,
  })

const resolveSetDnsScript = () =>
  resolveResource({
    file: 'set_dns.sh',
    localPath: path.join(cwd, 'scripts/set_dns.sh'),
  })
const resolveUnSetDnsScript = () =>
  resolveResource({
    file: 'unset_dns.sh',
    localPath: path.join(cwd, 'scripts/unset_dns.sh'),
  })

// =======================
// Tasks
// =======================
const tasks = [
  {
    name: 'sloth-mihomo',
    func: resolveCore,
    retry: 5,
  },
  { name: 'plugin', func: resolvePlugin, retry: 5, winOnly: true },
  { name: 'service', func: resolveService, retry: 5 },
  { name: 'install', func: resolveInstall, retry: 5 },
  { name: 'uninstall', func: resolveUninstall, retry: 5 },
  { name: 'geodata', func: removeBundledGeoData, retry: 1 },
  {
    name: 'enableLoopback',
    func: resolveEnableLoopback,
    retry: 5,
    winOnly: true,
  },
  {
    name: 'service_chmod',
    func: resolveServicePermission,
    retry: 5,
    unixOnly: platform === 'linux' || platform === 'darwin',
  },
  {
    name: 'set_dns_script',
    func: resolveSetDnsScript,
    retry: 5,
    macosOnly: true,
  },
  {
    name: 'unset_dns_script',
    func: resolveUnSetDnsScript,
    retry: 5,
    macosOnly: true,
  },
]

async function runTask() {
  const task = tasks.shift()
  if (!task) return
  if (task.unixOnly && platform === 'win32') return runTask()
  if (task.winOnly && platform !== 'win32') return runTask()
  if (task.macosOnly && platform !== 'darwin') return runTask()
  if (task.linuxOnly && platform !== 'linux') return runTask()

  for (let i = 0; i < task.retry; i++) {
    try {
      await task.func()
      break
    } catch (err) {
      log_error(`task::${task.name} try ${i} ==`, err.message)
      if (i === task.retry - 1) throw err
    }
  }
  return runTask()
}

runTask()
