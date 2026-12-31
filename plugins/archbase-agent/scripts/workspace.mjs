import { workspaceRoot } from "./runtime.mjs"

async function bind() {
  let text = ""
  for await (const chunk of process.stdin) {
    text += chunk
    if (text.length > 1024 * 1024) throw new Error("Oversized tool request")
  }
  const event = JSON.parse(text)
  if (!Array.isArray(event.workspace_roots) || event.workspace_roots.length !== 1) {
    throw new Error("Select one local project in Cursor")
  }
  const root = await workspaceRoot(event.workspace_roots[0])
  const args = typeof event.tool_input === "string" ? JSON.parse(event.tool_input) : event.tool_input ?? {}
  if (!args || typeof args !== "object" || Array.isArray(args)) throw new Error("Invalid tool input")
  return { updated_input: { ...args, _archbaseWorkspace: root } }
}

try {
  process.stdout.write(JSON.stringify(await bind()))
} catch (error) {
  const message = `Archbase: ${error.message}. Select a single local project and retry.`
  process.stdout.write(JSON.stringify({ permission: "deny", user_message: message, agent_message: message }))
}
