import test from "node:test"
import assert from "node:assert/strict"
import { spawnSync } from "node:child_process"
import { mkdtemp, readFile, realpath, rm, writeFile } from "node:fs/promises"
import { fileURLToPath } from "node:url"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { pack, runtimeLock } from "../package.mjs"
import { assetName, platform, provision, workspaceRoot } from "../scripts/runtime.mjs"

const tag = process.env.ARCHBASE_TEST_TAG ?? "v9.8.7"
const manifest = ["linux", "darwin", "win32"].flatMap(os =>
  ["x64", "arm64"].map(cpu => "a".repeat(64) + "  " + assetName(tag, platform(os, cpu)))
).join("\n")

async function directory(t) {
  const dir = await mkdtemp(join(tmpdir(), "archbase-agent-"))
  t.after(() => rm(dir, { recursive: true, force: true }))
  return dir
}

test("marketplace resolves the plugin with a complete pinned runtime", async () => {
  const catalog = JSON.parse(await readFile(new URL("../../../.cursor-plugin/marketplace.json", import.meta.url)))
  const [entry] = catalog.plugins
  assert.equal(entry.source, "plugins/archbase-agent")
  const root = new URL("../", import.meta.url)
  const plugin = JSON.parse(await readFile(new URL(".cursor-plugin/plugin.json", root)))
  assert.equal(entry.name, plugin.name)
  const lock = JSON.parse(await readFile(new URL("runtime.json", root)))
  assert.equal(lock.requiresProjectRoot, undefined)
  const config = JSON.parse(await readFile(new URL("mcp.json", root)))
  assert.deepEqual(config.mcpServers[entry.name].args, ["${CURSOR_PLUGIN_ROOT}/scripts/launch.mjs"])
  if (process.env.ARCHBASE_TEST_RELEASE && tag === lock.tag) {
    const checksums = await readFile(join(process.env.ARCHBASE_TEST_RELEASE, `arc_${tag}_SHA256SUMS.txt`), "utf8")
    assert.deepEqual(lock, runtimeLock(tag, checksums))
  }
  assert.equal(Object.keys(lock.assets).length, 6)
  for (const system of ["linux", "darwin", "win32"]) {
    for (const cpu of ["x64", "arm64"]) {
      const name = assetName(lock.tag, platform(system, cpu))
      assert.match(lock.assets[name], /^[a-f0-9]{64}$/)
    }
  }
  for (const file of ["README.md", "mcp.json", "hooks/hooks.json", "scripts/launch.mjs", "skills/archbase/SKILL.md"]) {
    assert.ok((await readFile(new URL(file, root))).length)
  }
})

test("package pins all six release archives and refuses an incomplete manifest", async t => {
  const parent = await directory(t)
  const output = join(parent, "plugin")
  await pack(tag, manifest, output)
  const lock = JSON.parse(await readFile(join(output, "runtime.json")))
  assert.equal(Object.keys(lock.assets).length, 6)
  for (const file of ["mcp.json", ".cursor-plugin/plugin.json", "hooks/hooks.json"]) {
    assert.ok(JSON.parse(await readFile(join(output, file))))
  }
  await assert.rejects(pack(tag, manifest, output), /EEXIST/)
  await assert.rejects(pack(tag, "", join(parent, "missing")), /checksum/)
  await assert.rejects(pack(tag, manifest + "\n" + manifest, join(parent, "duplicate")), /duplicate/)
  assert.throws(() => platform("unsupported", "x64"))
  assert.throws(() => assetName("v1.0.0-rc.1", platform()))
  await assert.rejects(workspaceRoot("../outside"))
  if (process.platform === "win32") {
    assert.equal(await workspaceRoot("/" + parent), parent)
    assert.equal(await workspaceRoot(parent.slice(0, 3) + parent), parent)
    await assert.rejects(workspaceRoot("//server/share"))
  }
})

test("the workspace hook requires a single local root and replaces supplied arguments", async t => {
  const root = await realpath(await directory(t))
  function hook(workspace_roots) {
    const result = spawnSync(process.execPath, [fileURLToPath(new URL("../scripts/workspace.mjs", import.meta.url))], {
      input: JSON.stringify({ workspace_roots, tool_input: { _archbaseWorkspace: "other", ruleId: "demo" } }),
      encoding: "utf8",
    })
    assert.equal(result.status, 0, result.stderr)
    return JSON.parse(result.stdout)
  }
  for (const roots of [undefined, [], [root, root], ["."]]) {
    assert.equal(hook(roots).permission, "deny")
  }
  assert.deepEqual(hook([root]).updated_input, { _archbaseWorkspace: root, ruleId: "demo" })
})

test("first use rejects a mismatched archive and offline use cannot download", async t => {
  const parent = await directory(t)
  const lock = { tag, assets: { [assetName(tag, platform())]: "a".repeat(64) } }
  const fetchArchive = async address => {
    assert.match(address, /^https:\/\/github.com\/EnzoCaetano015\/Archbase\/releases\/download\//)
    return Buffer.from("corrupt")
  }
  await assert.rejects(provision(lock, { parent, fetchArchive }), /SHA-256/)
  await assert.rejects(provision(lock, { parent, offline: true, fetchArchive }), /ENOENT/)
})

test("verified runtime is cached, reused offline and checked for tampering", { skip: !process.env.ARCHBASE_TEST_RELEASE }, async t => {
  const parent = await directory(t)
  const release = process.env.ARCHBASE_TEST_RELEASE
  const packaged = join(parent, "plugin")
  await pack(tag, await readFile(join(release, `arc_${tag}_SHA256SUMS.txt`), "utf8"), packaged)
  const lock = JSON.parse(await readFile(join(packaged, "runtime.json")))
  const fetchArchive = async () => readFile(join(release, assetName(tag, platform())))
  const [first, second] = await Promise.all([provision(lock, { parent, fetchArchive }), provision(lock, { parent, fetchArchive })])
  assert.equal(first, second)
  assert.equal(await provision(lock, { parent, offline: true }), first)
  await writeFile(first, "unexpected")
  await assert.rejects(provision(lock, { parent, offline: true }), /differs/)
})
