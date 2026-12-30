import { readFile, mkdir, cp, writeFile } from "node:fs/promises"
import { fileURLToPath } from "node:url"
import { resolve, join } from "node:path"
import { assetName, platform } from "./scripts/runtime.mjs"

export function runtimeLock(tag, manifest) {
  const assets = {}
  for (const os of ["linux", "darwin", "win32"]) {
    for (const cpu of ["x64", "arm64"]) {
      const filename = assetName(tag, platform(os, cpu))
      const matches = manifest.split(/\r?\n/).filter(line => line.endsWith("  " + filename))
      if (matches.length !== 1 || !/^[a-f0-9]{64}  /.test(matches[0])) {
        throw new Error(`Missing or duplicate checksum for ${filename}`)
      }
      assets[filename] = matches[0].slice(0, 64)
    }
  }
  return { tag, assets }
}

export async function pack(tag, manifest, output) {
  const source = fileURLToPath(new URL(".", import.meta.url))
  const lock = runtimeLock(tag, manifest)
  await mkdir(output, { mode: 0o755 })
  for (const item of [".cursor-plugin", "README.md", "mcp.json", "hooks", "rules", "skills", "scripts"]) {
    await cp(join(source, item), join(output, item), { recursive: true, errorOnExist: true, force: false })
  }
  await writeFile(join(output, "runtime.json"), JSON.stringify(lock, null, 2) + "\n", { flag: "wx" })
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [tag, manifest, output] = process.argv.slice(2)
  if (!tag || !manifest || !output) throw new Error("Usage: node package.mjs <stable tag> <SHA256SUMS.txt> <new directory>")
  await pack(tag, await readFile(manifest, "utf8"), resolve(output))
}
