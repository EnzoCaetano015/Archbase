import { execFileSync } from "node:child_process"
import { relative, isAbsolute } from "node:path"
import { runtime, workspaceRoot } from "./runtime.mjs"

async function check() {
  if (process.env.ARCHBASE_WATCH === "0") return {}
  let text = ""
  for await (const chunk of process.stdin) {
    text += chunk
    if (text.length > 1024 * 1024) return {}
  }
  const event = JSON.parse(text)
  if (event.workspace_roots?.length !== 1) return {}
  const root = await workspaceRoot(event.workspace_roots[0])
  const flags = ["verify", "--project-root", root, "--json", "--no-history"]
  const edited = event.tool_input?.file_path ?? event.file_path
  if (edited) {
    if (typeof edited !== "string" || !isAbsolute(edited)) return {}
    const path = process.platform === "win32" ? edited.replace(/^[\\/](?=[a-z]:[\\/])/i, "") : edited
    const file = relative(root, path).replaceAll("\\", "/")
    if (!file || file.startsWith("../") || isAbsolute(file)) return {}
    flags.push("--file", file)
  }
  const binary = await runtime(true)
  let output
  try {
    output = execFileSync(binary, flags, { cwd: root, maxBuffer: 4 * 1024 * 1024, timeout: 15000, windowsHide: true })
  } catch (error) {
    if (![1, 3].includes(error.status)) throw error
    output = error.stdout
  }
  const result = JSON.parse(output)
  if (!result.findings.length) return {}
  const details = result.findings.slice(0, 5).map(f =>
    `${f.evidence.path}:${f.evidence.line ?? "-"} ${f.ruleId}/${f.checkId} (${f.severity})`)
  return { additional_context: `Archbase found ${result.findings.length} violation(s). Use verify_architecture for the evidence.\n${details.join("\n")}` }
}

try {
  process.stdout.write(JSON.stringify(await check()))
} catch (error) {
  console.error("Archbase check unavailable:", error.message)
  process.stdout.write("{}")
}
