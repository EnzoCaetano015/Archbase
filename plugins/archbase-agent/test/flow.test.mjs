import test from "node:test"
import assert from "node:assert/strict"
import { spawn, spawnSync } from "node:child_process"
import { mkdtemp, mkdir, readFile, writeFile, rm, realpath } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { createInterface } from "node:readline"
import { once } from "node:events"
import { pack } from "../package.mjs"
import { assetName, platform, provision } from "../scripts/runtime.mjs"

// A local protocol fixture exercises the packaged launcher and the same
// elicitation flow as the IDE. No model, credentials or remote Git service.
test("packaged agent, confirmation, restart, verification and pre-push", {
  skip: !process.env.ARCHBASE_TEST_RELEASE, timeout: 90000,
}, async t => {
  const parent = await mkdtemp(join(await realpath(tmpdir()), "archbase-agent-flow-"))
  const root = join(parent, "workspace")
  const remote = join(parent, "remote.git")
  const plugin = join(parent, "package")
  const release = process.env.ARCHBASE_TEST_RELEASE
  const env = { ...process.env, HOME: parent, USERPROFILE: parent, ARCHBASE_WATCH: "0",
    GIT_CONFIG_NOSYSTEM: "1", GIT_CONFIG_GLOBAL: join(parent, "gitconfig") }
  let server
  async function close() {
    if (!server || server.exitCode !== null) return
    const ended = once(server, "exit")
    server.stdin.end()
    await ended
  }
  t.after(async () => {
    await close()
    await rm(parent, { recursive: true, force: true })
  })
  await mkdir(root)
  const tag = process.env.ARCHBASE_TEST_TAG ?? "v9.8.7"
  await pack(tag, await readFile(join(release, `arc_${tag}_SHA256SUMS.txt`), "utf8"), plugin)
  const lock = JSON.parse(await readFile(join(plugin, "runtime.json")))
  await provision(lock, { parent, fetchArchive: () => readFile(join(release, assetName(lock.tag, platform()))) })
  function git(args, expected = 0, extra = {}) {
    const result = spawnSync("git", args, { cwd: root, env: { ...env, ...extra }, encoding: "utf8", timeout: 15000 })
    assert.equal(result.status, expected, result.stderr || result.error?.message)
    return result.stderr
  }
  git(["init", "-b", "main"])
  git(["init", "--bare", remote])
  git(["config", "user.name", "Archbase test"])
  git(["config", "user.email", "test@archbase.local"])
  git(["config", "core.hooksPath", ".hooks"])
  git(["remote", "add", "origin", remote])
  await mkdir(join(root, ".hooks"))
  const hook = join(root, ".hooks", "pre-push")
  const existing = "#!/bin/sh\necho existing-hook >&2\n"
  await writeFile(hook, existing, { mode: 0o755 })
  const source = join(root, "main.go")
  await writeFile(source, 'package demo\nimport _ "example.com/storage"\n')

  let nextID = 0
  let lines
  function send(message) {
    server.stdin.write(JSON.stringify({ jsonrpc: "2.0", ...message }) + "\n")
  }
  async function request(method, params, approve = false) {
    const id = ++nextID
    send({ id, method, params })
    for (;;) {
      const { value, done } = await lines.next()
      assert.ok(!done, "server exited before responding")
      const reply = JSON.parse(value)
      if (reply.method === "elicitation/create") {
        assert.match(reply.params.message, /fingerprint/)
        assert.deepEqual(reply.params.requestedSchema.properties, {})
        const result = approve ? { action: "accept", content: {} } : { action: "decline" }
        send({ id: reply.id, result })
      } else if (reply.id === id) {
        assert.ok(!reply.error, JSON.stringify(reply.error))
        return reply.result
      }
    }
  }
  async function start() {
    const config = JSON.parse(await readFile(join(plugin, "mcp.json")))
    const { command, args } = config.mcpServers["archbase-agent"]
    server = spawn(command, args.map(arg => arg.replace("${CURSOR_PLUGIN_ROOT}", plugin)), {
      cwd: parent, env, stdio: ["pipe", "pipe", "inherit"], windowsHide: true,
    })
    lines = createInterface({ input: server.stdout })[Symbol.asyncIterator]()
    await request("initialize", { protocolVersion: "2025-06-18", capabilities: { elicitation: { form: {} } }, clientInfo: { name: "test", version: "1" } })
    send({ method: "notifications/initialized" })
  }
  async function tool(name, args, approve = false, workspace = root) {
    const hook = spawnSync(process.execPath, [join(plugin, "scripts", "workspace.mjs")], {
      cwd: root, env, encoding: "utf8", timeout: 10000,
      input: JSON.stringify({
        workspace_roots: [process.platform === "win32" ? workspace.slice(0, 3) + workspace : workspace],
        tool_name: `MCP:${name}`,
        tool_input: Object.keys(args).length ? args : undefined,
      }),
    })
    assert.equal(hook.status, 0, hook.stderr)
    return request("tools/call", { name, arguments: JSON.parse(hook.stdout).updated_input }, approve)
  }
  async function change(args, approve = true) {
    const preview = await tool("preview_change", args)
    assert.ok(!preview.isError, JSON.stringify(preview.content))
    assert.ok(preview.structuredContent.changes.length)
    const result = await tool("apply_change", { reviewId: preview.structuredContent.reviewId }, approve)
    assert.equal(Boolean(result.isError), !approve, JSON.stringify(result.content))
    if (!approve) {
      assert.equal(result.structuredContent, undefined)
      assert.equal(JSON.parse(result.content[0].text).code, "approval_required")
    }
    return result.structuredContent
  }

  function feedback(event, watch = "1") {
    const result = spawnSync(process.execPath, [join(plugin, "scripts", "check.mjs")], {
      cwd: root, env: { ...env, ARCHBASE_WATCH: watch }, encoding: "utf8", timeout: 20000,
      input: JSON.stringify({ workspace_roots: [root], ...event }),
    })
    assert.equal(result.status, 0, result.stderr || result.error?.message)
    assert.equal(result.stderr, "")
    return JSON.parse(result.stdout)
  }
  const edit = { hook_event_name: "postToolUse", tool_name: "Write", tool_input: { file_path: source } }
  await start()
  const available = await request("tools/list", {})
  assert.ok(available.tools.some(tool => tool.name === "list_project_scopes"))
  for (const args of [{}, { _archbaseWorkspace: "." }, { _archbaseWorkspace: join(root, "missing") }]) {
    const rejected = await request("tools/call", { name: "list_project_scopes", arguments: args })
    assert.equal(rejected.isError, true)
    assert.equal(JSON.parse(rejected.content[0].text).code, "workspace_mismatch")
  }
  const scopes = await tool("list_project_scopes", { _archbaseWorkspace: remote })
  assert.deepEqual(scopes.structuredContent.scopes, [])
  const previous = await tool("preview_change", { action: "create_pattern", name: "demo", scope: "." })
  const other = await tool("list_project_scopes", {}, false, remote)
  assert.deepEqual(other.structuredContent.scopes, [])
  const expired = await tool("apply_change", { reviewId: previous.structuredContent.reviewId }, true)
  assert.equal(JSON.parse(expired.content[0].text).code, "approval_required")
  await assert.rejects(readFile(join(root, ".archbase", "scopes.yaml")), /ENOENT/)
  await change({ action: "create_pattern", name: "demo", scope: "." }, false)
  await assert.rejects(readFile(join(root, ".archbase", "scopes.yaml")), /ENOENT/)
  await change({ action: "create_pattern", name: "demo", scope: "." })
  await change({ action: "create_rule", rule: "local/demo@1", yaml: `schemaVersion: 1
id: local/demo@1
name: Demo
version: 1.0.0
scopes:
  - path: "**"
    pattern: local/demo@1
rules:
  - Keep storage separate.
checks:
  - id: storage
    kind: go-import
    files: "**/*.go"
    value: example.com/storage
    severity: high
` })
  await close()
  await start()
  const verified = await tool("verify_architecture", { files: ["main.go"] })
  assert.equal(verified.structuredContent.findings.length, 1)
  assert.match(feedback(edit).additional_context, /main\.go:2 local\/demo@1\/storage \(high\)/)
  assert.match(feedback({ hook_event_name: "sessionStart" }).additional_context, /main\.go:2/)
  assert.deepEqual(feedback(edit, "0"), {})
  const plan = await tool("plan_migration", {})
  assert.equal(plan.structuredContent.target.steps.length, 1)
  await change({ action: "install_guard" })
  await close()
  git(["add", "main.go"])
  git(["commit", "-m", "fixture"])
  assert.match(git(["push", "origin", "main"], 1), /push blocked/)
  assert.match(git(["push", "origin", "main"], 0, { ARCHBASE_SKIP_VERIFY: "1" }), /existing-hook/)
  await start()
  const fixed = await change({ action: "correct", file: "main.go", before: "example.com/storage", after: "example.com/port" })
  assert.equal(fixed.verification.findings.length, 0)
  assert.deepEqual(feedback(edit), {})
  await close()
  git(["add", "main.go"])
  git(["commit", "-m", "corrected"])
  assert.match(git(["push", "origin", "main"]), /existing-hook/)
  await start()
  await change({ action: "remove_guard" })
  assert.equal(await readFile(hook, "utf8"), existing)
})
