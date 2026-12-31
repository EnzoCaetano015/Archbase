import { spawn } from "node:child_process"
import { provision, runtimeLock, workspaceRoot } from "./runtime.mjs"

try {
  const lock = await runtimeLock()
  // Only the older marketplace runtime needs a root at startup. Release
  // packages use the hook, even if Cursor passes a literal placeholder.
  const root = lock.requiresProjectRoot ? await workspaceRoot(process.argv[2]) : undefined
  const executable = await provision(lock)
  const args = ["mcp", "cursor", "--plugin"]
  if (root) args.push("--project-root", root)
  const server = spawn(executable, args, {
    cwd: root, windowsHide: true, stdio: "inherit",
  })
  server.on("error", error => {
    console.error("Archbase Agent:", error.message)
    process.exitCode = 1
  })
  server.on("exit", code => { process.exitCode = code ?? 1 })
  for (const signal of ["SIGTERM", "SIGINT"]) process.once(signal, () => server.kill(signal))
} catch (error) {
  console.error("Archbase Agent:", error.message, "Check the plugin package, connection and runtime permissions.")
  process.exitCode = 1
}
