# Read-only MCP

Use `arc mcp serve` to give an agent access to a project's patterns and rules over stdio. For reviewed writes, use the separate [Cursor Agent](cursor-agent.md).

## Connect a client

Replace the project path with an absolute directory. The client starts `arc` and uses stdout for protocol messages.

```json
{
  "mcpServers": {
    "archbase": {
      "command": "arc",
      "args": ["mcp", "serve", "--project-root", "/absolute/path/to/project"]
    }
  }
}
```

The root defaults to the launch directory. Use a real directory and keep tool paths inside it. Traversal and symlinks are rejected. Add [registry flags](registry.md#git-sources) to the arguments for a public Git catalog.

## Tools

| Tool | Example arguments | Result |
| --- | --- | --- |
| `search_patterns` | `{"query":"page"}` | Case-insensitive matches by ID, name or description |
| `get_pattern` | `{"patternId":"next/page@1234"}` | Validated registry manifest |
| `resolve_pattern` | `{"path":"src/pages/Home.tsx"}` | Nearest active scope and pattern |
| `get_pattern_files` | `{"path":"src/pages/Home.tsx"}` | Files from the resolved bundle |
| `get_scope_rules` | `{"path":"src/pages/Home.tsx"}` | Rules matching the path and pattern or its origin |
| `list_project_scopes` | `{}` | Validated scopes from the root index |

For `get_pattern_files`, supply exactly one of `patternId` or `path`. Use a path for local edits. Typed Markdown returns code without fences and includes the language. Binary content uses base64.

Tool errors identify invalid inputs, missing scopes or corrupt bundles. Registry results can include `stale` and `warnings`. A Git lookup may refresh the local cache. The tools leave project files untouched.
