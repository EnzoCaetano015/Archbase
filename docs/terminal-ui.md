# Terminal UI

Run `arc` in a terminal with interactive input and output. Open **Patterns** or **Rules** to search by ID, name or description.

## Keyboard shortcuts

| Context | Keys | Action |
| --- | --- | --- |
| Navigation | ↑ ↓ · Enter | Select and open |
| Anywhere outside a write | Ctrl+P | Toggle the command palette |
| Catalog | `/` · Ctrl+R · `w` | Search · refresh · show warnings |
| Details | `a` · `e` | Add the selected pattern · export the selected rule |
| Lists and details | Page Up · Page Down | Move five catalog rows or scroll the document |
| Forms | Tab · Shift+Tab | Move between fields and the button |
| Controls | Enter · Space · ← → | Advance text fields, toggle checkboxes or change choices |
| Form | Ctrl+S | Validate and review |
| Review | Enter · Esc | Apply · return to editing |
| Navigation | Esc | Close the palette, leave search or go back |
| Home | `q` | Quit |
| Anywhere | Ctrl+C | Cancel a read or request exit |

Check the destination and options before confirming a write. During a write, Ctrl+C waits for completion or rollback. After an error, Esc returns to the form with your values intact.

## Session settings

**Project & registry** changes the root and [catalog settings](registry.md#git-sources) for the current session. Form paths use the displayed project directory. **MCP connection** shows the [client configuration](mcp.md).

## Output controls

| Setting | Effect |
| --- | --- |
| `arc --plain` | Show the welcome screen |
| `arc --plain rules list` | Print plain command output |
| `TERM=dumb` | Use plain presentation |
| Nonempty `NO_COLOR` | Keep navigation and symbols without color |
| Pipe or redirection | Use plain output automatically |

Long interactive commands show progress on stderr after 200 ms. JSON and MCP streams stay undecorated.
