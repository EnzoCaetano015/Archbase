"""Build the installable Cursor ZIP from the published CLI checksums."""

import hashlib
import subprocess
import sys
import tempfile
from pathlib import Path
from zipfile import ZipFile, ZipInfo


def package(tag: str, directory: Path) -> None:
    manifest = directory / f"arc_{tag}_SHA256SUMS.txt"
    archive = directory / f"archbase-agent_{tag}_cursor.zip"
    checksum = archive.with_suffix(".zip.sha256")
    if archive.exists() or checksum.exists():
        raise FileExistsError(archive)
    with tempfile.TemporaryDirectory() as temporary:
        plugin = Path(temporary) / "archbase-agent"
        subprocess.run(
            ["node", "plugins/archbase-agent/package.mjs", tag, manifest, plugin],
            check=True,
        )
        # Fixed ZIP metadata keeps the archive independent of the runner.
        with ZipFile(archive, "x") as output:
            for file in sorted(plugin.rglob("*")):
                if file.is_file():
                    entry = ZipInfo(file.relative_to(plugin.parent).as_posix())
                    entry.create_system = 3
                    entry.external_attr = 0o100644 << 16
                    output.writestr(entry, file.read_bytes())
    digest = hashlib.sha256(archive.read_bytes()).hexdigest()
    with checksum.open("x", encoding="ascii", newline="\n") as output:
        output.write(f"{digest}  {archive.name}\n")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("Usage: package_cursor.py <stable tag> <release directory>")
    package(sys.argv[1], Path(sys.argv[2]))
