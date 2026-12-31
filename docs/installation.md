# Install Archbase

| Platform | Channel | Default executable |
| --- | --- | --- |
| Linux | Official | `~/.local/bin/arc` |
| macOS | Unsigned preview | `~/.local/bin/arc` |
| Windows | Unsigned preview | `%LOCALAPPDATA%\Programs\Archbase\arc.exe` |

All three support AMD64 and ARM64. Inspect the [shell installer](../site/install.sh) or [PowerShell installer](../site/install.ps1) before running it.

## Linux (official)

```sh
curl -fsSL https://archbase.caetanodev.com/install.sh | sh
```

Open a new terminal and run `arc version`. If the directory is missing from `PATH`, the installer adds a marked `# Archbase CLI` entry to the detected shell's configuration.

## macOS preview (unsigned)

Use the Linux command on Intel or Apple silicon. Gatekeeper may block the unsigned, unnotarized preview. Keep platform protections enabled.

## Windows preview (unsigned)

Run in PowerShell if your security policy allows unsigned executables.

```powershell
irm https://archbase.caetanodev.com/install.ps1 | iex
```

The installer updates the current user's `PATH` when needed. Open a new terminal and run `arc version`.

## Installer options

| Goal | Shell | PowerShell |
| --- | --- | --- |
| Select a stable tag | `--version v0.12.4` | `-Version v0.12.4` |
| Choose a directory | `--install-dir "$HOME/bin"` | `-InstallDir "$HOME\bin"` |
| Replace an existing binary | `--force` | `-Force` |
| Show help | `--help` | `-Help` |

Pass shell options after `sh -s --`. For PowerShell options, load the script first.

```powershell
$install = [scriptblock]::Create((irm https://archbase.caetanodev.com/install.ps1))
& $install -Version v0.12.4
```

Both installers check the release SHA-256 and executable version before replacement. See [release integrity](code-signing-policy.md).

## Updating an installed CLI

```sh
arc update --check
arc update
arc version
```

- `--check` reads release metadata only. `arc update` explicitly replaces the invoked installation with a verified stable release. Restart running CLI and MCP processes afterward.
- `--version` selects a stable tag. `--force` permits a same-version reinstall or replacement of a development build. Downgrades are refused.
- The installation directory must be writable. The updater stages beside the executable, locks the installation and leaves project files and `PATH` untouched.
- If `update` is unknown, reinstall once with the installer's force option.

**Recovery.** If Windows rollback fails, keep the recovery copy at the reported path. After a forced termination, confirm no update is running before clearing a stale `.update.lock` or temporary directory.

## Manual installation

Download the archive and checksum manifest from [GitHub Releases](https://github.com/EnzoCaetano015/Archbase/releases/latest).

| Platform | Archive suffix |
| --- | --- |
| Linux | `linux_amd64.tar.gz` or `linux_arm64.tar.gz` |
| macOS | `darwin_amd64.tar.gz` or `darwin_arm64.tar.gz` |
| Windows | `windows_amd64.zip` or `windows_arm64.zip` |

Compare the archive hash with the matching entry in `arc_<tag>_SHA256SUMS.txt` using `sha256sum`, `shasum -a 256` or `Get-FileHash`. Extract the executable to a directory on `PATH` and run `arc version`. For a source build, see [Contributing](../CONTRIBUTING.md).

## Uninstall

1. Close running CLI and MCP processes.
2. Remove the executable at the installed path.
3. If the installer added a dedicated `PATH` entry, remove it from the shell profile or Windows user environment. Keep shared directories used by other tools.
4. Open a new terminal. Project files stay in place.
