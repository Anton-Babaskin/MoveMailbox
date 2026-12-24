#!/usr/bin/env python3
"""Put a built program and its engine into one release archive.

Called by scripts/build-release.sh on the system the archive is meant for. The
same inputs give the same archive: names are sorted, times and owners are fixed.
"""

import argparse
import io
import json
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parent.parent
MOMENT = 946684800  # 2000-01-01, so that archives do not depend on build time


def go_licenses(destination, target):
    """Copy the licence files of every module compiled into the program."""
    goos, goarch = target.split("/")
    output = subprocess.run(["go", "list", "-deps", "-json=Module", "./cmd/mailbox-migrator"], cwd=ROOT, check=True,
                            capture_output=True, env=environment(goos, goarch)).stdout.decode()
    decoder, position, modules = json.JSONDecoder(), 0, {}
    while position < len(output):
        value, position = decoder.raw_decode(output, position)
        while position < len(output) and output[position].isspace():
            position += 1
        module = value.get("Module")
        if module and not module.get("Main"):
            modules[module["Path"]] = module
    for path, module in sorted(modules.items()):
        found = [item for item in Path(module["Dir"]).iterdir()
                 if item.is_file() and item.name.upper().startswith(("LICENSE", "LICENCE", "COPYING", "NOTICE"))]
        if not found:
            raise RuntimeError(f"no licence file in {path}")
        for item in found:
            shutil.copyfile(item, destination / f"{path.replace('/', '_')}-{item.name}")
    goroot = Path(subprocess.run(["go", "env", "GOROOT"], cwd=ROOT, check=True, capture_output=True, text=True).stdout.strip())
    # Homebrew keeps the licence one level above GOROOT.
    source = next(path for path in (goroot / "LICENSE", goroot.parent / "LICENSE") if path.is_file())
    shutil.copyfile(source, destination / "Go-LICENSE")


def environment(goos, goarch):
    import os
    return os.environ | {"GOOS": goos, "GOARCH": goarch, "CGO_ENABLED": "0"}


def assemble(package, options):
    system = options.target.split("/")[0]
    package.mkdir()
    name = "movemailbox.exe" if system == "windows" else "movemailbox"
    if system == "darwin":
        contents = package / "MoveMailbox.app" / "Contents"
        (contents / "MacOS").mkdir(parents=True)
        (contents / "Resources").mkdir()
        plist = (ROOT / "packaging/macos/Info.plist").read_text()
        # Apple accepts only numbers here; the full tag stays in BUILD-INFO.txt.
        (contents / "Info.plist").write_text(plist.replace("@VERSION@", options.tag[1:].split("-")[0]))
        shutil.copyfile(ROOT / "packaging/macos/MoveMailbox.icns", contents / "Resources/MoveMailbox.icns")
        program, engine = contents / "MacOS" / name, contents / "Resources/engine"
    else:
        program, engine = package / name, package / "engine"
    shutil.copyfile(options.binary, program)
    program.chmod(0o755)
    shutil.copytree(options.engine, engine)
    if system == "darwin":
        # No paid identity: this seals the bundle, otherwise macOS calls a
        # downloaded copy damaged instead of offering to open it.
        application = package / "MoveMailbox.app"
        subprocess.run(["codesign", "--force", "--sign", "-", "--timestamp=none", str(application)], check=True)
        subprocess.run(["codesign", "--verify", "--strict", str(application)], check=True)

    text = (ROOT / "packaging" / {"darwin": "macos"}.get(system, system) / "README.txt").read_text(encoding="utf-8")
    # The mark and line ends let every Windows editor show the text correctly.
    (package / "README.txt").write_bytes(b"\xef\xbb\xbf" + text.replace("\n", "\r\n").encode() if system == "windows" else text.encode())
    documents = package / "docs"
    (documents / "licenses").mkdir(parents=True)
    for source in ("SECURITY.md", "THIRD_PARTY_NOTICES.md", "docs/LICENSING.md"):
        shutil.copyfile(ROOT / source, documents / Path(source).name)
    if (ROOT / "LICENSE").is_file():
        shutil.copyfile(ROOT / "LICENSE", package / "LICENSE.txt")
    go_licenses(documents / "licenses", options.target)
    (documents / "BUILD-INFO.txt").write_bytes(
        f"Version: {options.tag}\nCommit: {options.commit}\nPlatform: {options.target}\n".encode())
    metadata = subprocess.run(["go", "version", "-m", str(options.binary)], check=True, capture_output=True, text=True).stdout
    # The first line starts with the build machine's path.
    (documents / "BUILD-DEPENDENCIES.txt").write_bytes((name + ": " + metadata.split(": ", 1)[1]).encode())


def archive(package, output):
    files = sorted(path for path in package.rglob("*") if not path.is_dir())
    for path in files:
        if path.is_symlink() or not path.is_file():
            raise RuntimeError(f"links and special files are not allowed: {path}")
    if output.suffix == ".zip":
        with zipfile.ZipFile(output, "x", zipfile.ZIP_DEFLATED, compresslevel=9) as target:
            for path in files:
                target.writestr(zipfile.ZipInfo(path.relative_to(package.parent).as_posix(), (2000, 1, 1, 0, 0, 0)),
                                path.read_bytes(), zipfile.ZIP_DEFLATED)
        return
    import gzip
    with output.open("xb") as raw, gzip.GzipFile("", "wb", 9, raw, MOMENT) as packed, \
            tarfile.open(fileobj=packed, mode="w", format=tarfile.PAX_FORMAT) as target:
        for path in files:
            member = tarfile.TarInfo(path.relative_to(package.parent).as_posix())
            data = path.read_bytes()
            member.size, member.mtime = len(data), MOMENT
            member.mode = 0o755 if path.stat().st_mode & 0o100 else 0o644
            target.addfile(member, io.BytesIO(data))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag", required=True)
    parser.add_argument("--commit", required=True)
    parser.add_argument("--target", required=True)
    parser.add_argument("--binary", required=True, type=Path)
    parser.add_argument("--engine", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    options = parser.parse_args()
    name = f"movemailbox-{options.target.replace('/', '-')}-{options.tag}"
    with tempfile.TemporaryDirectory(prefix="movemailbox-package-") as directory:
        package = Path(directory).resolve() / name
        assemble(package, options)
        archive(package, options.output / (name + (".zip" if options.target.startswith("windows/") else ".tar.gz")))


if __name__ == "__main__":
    main()
