import { createHash } from "node:crypto"
import { execFileSync } from "node:child_process"
import { mkdir, mkdtemp, readFile, writeFile, lstat, link, rm, realpath } from "node:fs/promises"
import { homedir } from "node:os"
import { join, resolve, isAbsolute } from "node:path"

const repository = "https://github.com/EnzoCaetano015/Archbase/releases/download"
const limit = 128 * 1024 * 1024
const digest = bytes => createHash("sha256").update(bytes).digest("hex")
const versionPattern = /^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/

export function platform(os = process.platform, arch = process.arch) {
  const system = { linux: "linux", darwin: "darwin", win32: "windows" }[os]
  const cpu = { x64: "amd64", arm64: "arm64" }[arch]
  if (!system || !cpu) throw new Error("Unsupported Archbase runtime platform")
  return { system, cpu, binary: system === "windows" ? "arc.exe" : "arc" }
}

export function assetName(tag, target) {
  if (!versionPattern.test(tag)) throw new Error("Expected a stable Archbase release tag")
  const suffix = target.system === "windows" ? ".zip" : ".tar.gz"
  return `arc_${tag}_${target.system}_${target.cpu}${suffix}`
}

export async function download(address) {
  const signal = AbortSignal.timeout(90000)
  for (let redirects = 0; redirects < 5; redirects++) {
    const url = new URL(address)
    if (url.protocol !== "https:" || !["github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com"].includes(url.hostname)) {
      throw new Error("Unexpected runtime download host")
    }
    const response = await fetch(url, { signal, redirect: "manual" })
    if (response.status >= 300 && response.status < 400) {
      const destination = response.headers.get("location")
      await response.body?.cancel()
      if (!destination) throw new Error("Missing runtime redirect")
      address = new URL(destination, url).href
      continue
    }
    if (!response.ok || !response.body) throw new Error(`Runtime unavailable (HTTP ${response.status})`)
    const parts = []
    let size = 0
    for await (const chunk of response.body) {
      size += chunk.length
      if (size > limit) throw new Error("Runtime archive exceeds the size limit")
      parts.push(chunk)
    }
    return Buffer.concat(parts)
  }
  throw new Error("Too many runtime redirects")
}

async function privateDirectory(parent, name) {
  const dir = join(parent, name)
  try {
    await mkdir(dir, { mode: 0o700 })
  } catch (error) {
    if (error.code !== "EEXIST") throw error
  }
  const info = await lstat(dir)
  if (!info.isDirectory() || info.isSymbolicLink() || (process.platform !== "win32" && (info.mode & 0o022))) {
    throw new Error("Unsafe Archbase cache directory")
  }
  return dir
}

async function regularBytes(file) {
  const info = await lstat(file)
  if (!info.isFile() || info.isSymbolicLink() || info.size > limit) throw new Error("Invalid cached runtime")
  return readFile(file)
}

function extract(archive, target) {
  const tar = target.system === "windows" ? join(process.env.SystemRoot, "System32", "tar.exe") : "/usr/bin/tar"
  return execFileSync(tar, ["-xOf", archive, target.binary], {
    maxBuffer: limit, timeout: 30000, windowsHide: true,
    env: { PATH: process.env.PATH, SystemRoot: process.env.SystemRoot },
  })
}

function checkVersion(executable, tag) {
  const result = execFileSync(executable, ["version"], {
    timeout: 15000, maxBuffer: 4096, encoding: "utf8", windowsHide: true,
  })
  if (result.trim() !== `arc ${tag.slice(1)}`) throw new Error("Downloaded executable reports a different version")
}

async function publish(from, to) {
  try {
    await link(from, to)
  } catch (error) {
    if (error.code !== "EEXIST") throw error
  }
}

export async function provision(lock, { parent = homedir(), fetchArchive = download, offline = false } = {}) {
  const target = platform()
  const asset = assetName(lock.tag, target)
  const expected = lock.assets[asset]
  if (!/^[a-f0-9]{64}$/.test(expected)) throw new Error("Missing pinned runtime checksum")
  const cache = await privateDirectory(await realpath(parent), ".archbase-cursor")
  const dir = await privateDirectory(cache, `${lock.tag}-${target.system}-${target.cpu}`)
  const archivePath = join(dir, asset)
  const executable = join(dir, target.binary)
  let archive
  try {
    archive = await regularBytes(archivePath)
  } catch (error) {
    if (error.code !== "ENOENT" || offline) throw error
    archive = await fetchArchive(`${repository}/${lock.tag}/${asset}`)
  }
  if (digest(archive) !== expected) throw new Error("Archbase runtime SHA-256 mismatch")
  const stage = await mkdtemp(join(dir, ".install-"))
  try {
    // ZIP readers on Windows need a seekable file for the central directory.
    const stagedArchive = join(stage, asset)
    await writeFile(stagedArchive, archive, { flag: "wx", mode: 0o600 })
    const binary = extract(stagedArchive, target)
    if (!binary.length) throw new Error("Empty runtime binary")
    try {
      const cached = await regularBytes(executable)
      if (!cached.equals(binary)) throw new Error("Cached executable differs from the verified release")
      checkVersion(executable, lock.tag)
      return executable
    } catch (error) {
      if (error.code !== "ENOENT" || offline) throw error
    }
    const candidate = join(stage, target.binary)
    await writeFile(candidate, binary, { flag: "wx", mode: 0o700 })
    checkVersion(candidate, lock.tag)
    await publish(stagedArchive, archivePath)
    if (digest(await regularBytes(archivePath)) !== expected) throw new Error("Runtime archive changed during installation")
    await publish(candidate, executable)
    if (!(await regularBytes(executable)).equals(binary)) throw new Error("Runtime changed during installation")
    return executable
  } finally {
    await rm(stage, { recursive: true, force: true })
  }
}

export async function workspaceRoot(value) {
  // Windows hook events can contain a file URI path (/C:/...) or repeat
  // the same drive (C:\C:\...). Leave UNC and mixed drives invalid.
  if (process.platform === "win32" && typeof value === "string") {
    value = value.replace(/^[\\/](?=[a-z]:[\\/])/i, "").replace(/^([a-z]:)[\\/]\1(?=[\\/])/i, "$1")
  }
  if (!value || !isAbsolute(value) || value.startsWith("\\\\") || value.startsWith("//") || value.split(/[\\/]/).includes("..")) {
    throw new Error("Open a single local workspace in Cursor")
  }
  const root = resolve(value)
  if (!(await lstat(root)).isDirectory()) throw new Error("Expected a project directory")
  return root
}

export async function runtimeLock() {
  return JSON.parse(await readFile(new URL("../runtime.json", import.meta.url), "utf8"))
}

export async function runtime(offline = false) {
  return provision(await runtimeLock(), { offline })
}
