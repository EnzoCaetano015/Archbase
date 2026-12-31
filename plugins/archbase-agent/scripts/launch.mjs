import { spawn } from "node:child_process"
import { runtime } from "./runtime.mjs"

try {
  const executable = await runtime()
  const server = spawn(executable, ["mcp", "cursor", "--plugin"], {
    windowsHide: true, stdio: "inherit",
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
