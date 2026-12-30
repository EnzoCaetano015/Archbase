import assert from "node:assert/strict"
import { copyFile, mkdir, readFile } from "node:fs/promises"

const site = new URL("../", import.meta.url)
const files = new Map([
  ["install.sh", "install.sh"],
  ["install.ps1", "install.ps1"],
  ["assets/logo.jpg", "../docs/img/logo.jpg"],
  ["assets/logo_full.jpg", "../docs/img/logo_full.jpg"],
  ["assets/logo_without_background.png", "../docs/img/logo_without_background.png"],
])

if (process.argv.includes("--check")) {
  for (const [published, source] of files) {
    const original = await readFile(new URL(source, site))
    const output = await readFile(new URL(`dist/${published}`, site))
    assert(original.equals(output), `Published file differs from source: ${published}`)
  }
} else {
  await mkdir(new URL("public/assets/", site), { recursive: true })
  for (const [published, source] of files) {
    await copyFile(new URL(source, site), new URL(`public/${published}`, site))
  }
}
