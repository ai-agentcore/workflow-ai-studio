#!/usr/bin/env python3
"""Build an FC-ready ZIP, or export the clean source tree as a ZIP."""

import argparse
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import tempfile
import zipfile


ROOT = Path(__file__).resolve().parent.parent


def source_files():
    names = [line.strip() for line in (ROOT / "MANIFEST").read_text().splitlines()
             if line.strip() and not line.startswith("#")]
    files = []
    for name in names:
        relative = Path(name)
        source = ROOT / relative
        if relative.is_absolute() or ".." in relative.parts or source.is_symlink():
            raise ValueError(f"Invalid delivery path: {name}")
        if not source.is_file() or source.resolve() != source.absolute():
            raise ValueError(f"Missing or indirect delivery file: {name}")
        files.append((name, source))
    return files


def write_zip(destination, files):
    destination.parent.mkdir(exist_ok=True)
    with zipfile.ZipFile(destination, "w", compression=zipfile.ZIP_DEFLATED) as archive:
        for name, source in sorted(files):
            if source.is_symlink():
                raise ValueError(f"Symlinks are not allowed in the ZIP: {name}")
            info = zipfile.ZipInfo(name)
            info.create_system = 3
            mode = 0o755 if name in {"bootstrap", "build.sh"} or source.stat().st_mode & stat.S_IXUSR else 0o644
            info.external_attr = (stat.S_IFREG | mode) << 16
            info.compress_type = zipfile.ZIP_DEFLATED
            archive.writestr(info, source.read_bytes())
    print(destination)
    print(f"ZIP size: {destination.stat().st_size:,} bytes")


def build_fc_zip(files):
    with tempfile.TemporaryDirectory(prefix="workflow-converter-fc-") as directory:
        staging = Path(directory)
        # Explicit runtime files, with bootstrap at the archive root (/code in FC).
        runtime_names = {"bootstrap", "package.json", "package-lock.json",
                         "requirements.txt"}
        for name, source in files:
            if name not in runtime_names and not name.startswith("src/"):
                continue
            destination = staging / name
            destination.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(source, destination)
        shutil.copyfile(ROOT / "docs/FC_DEPLOY.md", staging / "FC_DEPLOY.md")
        shutil.copyfile(ROOT / "tests/fc-invoke.json", staging / "fc-invoke.json")

        # Never copy macOS site-packages into FC. Download wheels for its Linux/Python ABI.
        subprocess.run([
            sys.executable, "-m", "pip", "install", "--disable-pip-version-check",
            "--only-binary=:all:",
            "--platform", "manylinux2014_x86_64", "--implementation", "cp",
            "--python-version", "3.10", "--abi", "cp310", "--no-compile",
            "--target", str(staging / "python"), "-r", str(ROOT / "requirements.txt"),
        ], check=True)
        # The server starts via python3; generated entrypoint scripts contain build paths.
        shutil.rmtree(staging / "python/bin", ignore_errors=True)
        subprocess.run(["npm", "ci", "--omit=dev", "--ignore-scripts", "--no-audit", "--no-fund",
                        "--registry=https://registry.npmjs.org"], cwd=staging, check=True)
        # npm generates CLI symlinks; the converter loads the modules directly.
        shutil.rmtree(staging / "node_modules/.bin", ignore_errors=True)
        archive_files = [(p.relative_to(staging).as_posix(), p)
                         for p in staging.rglob("*") if p.is_file()]
        write_zip(ROOT / "dist/workflow-dsl-converter-fc.zip", archive_files)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-only", action="store_true", help="export sources without installing dependencies")
    args = parser.parse_args()
    files = source_files()
    if args.source_only:
        write_zip(ROOT / "dist/workflow-dsl-converter-source.zip", files)
    else:
        build_fc_zip(files)


if __name__ == "__main__":
    main()
