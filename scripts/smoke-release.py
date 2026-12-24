#!/usr/bin/env python3
"""Validate the release archives, unpack this system's one and start it.

The program runs on loopback and contacts no mail server; the real transfer is a
separate step (internal/acceptance) on the directory unpacked here. --desktop also
starts it the way a double click does, with the history of the current user, so
it is meant for disposable CI machines only.
"""

import argparse
import hashlib
from html.parser import HTMLParser
import json
import os
from pathlib import Path, PurePosixPath
import platform
import re
import socket
import stat
import subprocess
import tarfile
import tempfile
import time
import urllib.error
import urllib.request
import zipfile

TARGETS = ("windows/amd64", "linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64")
MAX_UNPACKED = 512 * 1024 * 1024
MAX_FILES = 4000
APP = "MoveMailbox.app/Contents/"
REQUIRED = {"README.txt", "docs/SECURITY.md", "docs/LICENSING.md", "docs/THIRD_PARTY_NOTICES.md",
            "docs/BUILD-INFO.txt", "docs/BUILD-DEPENDENCIES.txt", "docs/licenses/Go-LICENSE"}
RUNTIME_DATA = re.compile(r"(^|/)\.|\.(db|db-wal|db-shm|sqlite|log|lock|address|env|pem|key)$", re.IGNORECASE)


def layout(target):
    """Return the program, the engine directory and other files of one platform."""
    if target.startswith("darwin/"):
        return APP + "MacOS/movemailbox", APP + "Resources/engine/", {
            APP + "Info.plist", APP + "Resources/MoveMailbox.icns", APP + "_CodeSignature/CodeResources"}
    return "movemailbox.exe" if target.startswith("windows/") else "movemailbox", "engine/", set()


def package_name(tag, target):
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?", tag) or target not in TARGETS:
        raise ValueError("invalid release tag or platform")
    return "movemailbox-" + target.replace("/", "-") + "-" + tag


def inventory(path, root):
    """Read regular files only; never use archive extractall on downloaded input."""
    files, total = {}, 0

    def add(name, size, read, executable=False):
        nonlocal total
        parts = PurePosixPath(name).parts
        if "\\" in name or not parts or parts[0] != root or ".." in parts or name.startswith("/"):
            raise ValueError("archive path outside expected package")
        relative = "/".join(parts[1:])
        if not relative or relative in files or len(files) >= MAX_FILES or size < 0:
            raise ValueError("invalid, duplicate or excessive archive members")
        total += size
        if total > MAX_UNPACKED:
            raise ValueError("archive exceeds unpacked size budget")
        data = read()
        if len(data) != size:
            raise ValueError("incomplete archive member")
        files[relative] = (data, executable)

    if path.suffix == ".zip":
        with zipfile.ZipFile(path) as archive:
            for member in archive.infolist():
                mode = member.external_attr >> 16
                if stat.S_ISLNK(mode) or (stat.S_IFMT(mode) not in (0, stat.S_IFREG, stat.S_IFDIR)):
                    raise ValueError("archive contains link or special file")
                if member.is_dir():
                    continue
                add(member.filename, member.file_size, lambda m=member: archive.read(m))
    else:
        with tarfile.open(path, "r:gz") as archive:
            for member in archive:
                if member.isdir():
                    continue
                if not member.isfile():
                    raise ValueError("archive contains link or special file")
                add(member.name, member.size, lambda m=member: archive.extractfile(m).read(),
                    bool(member.mode & 0o111))
    return files


def validate_package(path, tag, commit, target):
    if not re.fullmatch(r"[0-9a-f]{40}", commit):
        raise ValueError("expected full source commit")
    files = inventory(path, package_name(tag, target))
    binary, engine, platform_files = layout(target)
    launcher = engine + ("imapsync.exe" if target.startswith("windows/") else "imapsync")
    required = REQUIRED | platform_files | {binary, launcher, engine + "SOURCES.txt", engine + "licenses/imapsync.txt"}
    if required - files.keys():
        raise ValueError("release is missing: " + ", ".join(sorted(required - files.keys())))
    for name in files.keys() - required - {"LICENSE.txt"}:
        # The public list of trusted certificate authorities is the one PEM file.
        inside = name.startswith(engine) and (name.endswith("/Mozilla/CA/cacert.pem") or
                                              not RUNTIME_DATA.search(name[len(engine):]))
        if not inside and not re.fullmatch(r"docs/licenses/[A-Za-z0-9_][A-Za-z0-9_.-]*", name):
            raise ValueError("release contains an unexpected file (possibly runtime data): " + name)
    if files[engine + "SOURCES.txt"][0] != Path(__file__).with_name("engine.lock").read_bytes():
        raise ValueError("the engine was not built from the locked sources")
    expected = f"Version: {tag}\nCommit: {commit}\nPlatform: {target}\n"
    if files["docs/BUILD-INFO.txt"][0].decode() != expected:
        raise ValueError("release identity does not match tag, commit and platform")
    dependencies = files["docs/BUILD-DEPENDENCIES.txt"][0].decode()
    for required in ("github.com/Anton-Babaskin/MoveMailbox", "modernc.org/sqlite",
                     "GOOS=" + target.split("/")[0], "GOARCH=" + target.split("/")[1]):
        if required not in dependencies:
            raise ValueError("binary build metadata does not match platform/dependencies")
    if "vcs.modified=true" in dependencies:
        raise ValueError("the program was built from changed sources")
    if not target.startswith("windows/") and not (files[binary][1] and files[launcher][1]):
        raise ValueError("the program or its engine is not executable")
    return files


def unpack(files, directory):
    for name, (data, executable) in files.items():
        path = directory.joinpath(*name.split("/"))
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)
        path.chmod(0o755 if executable else 0o644)


def verify_checksums(directory, tag):
    expected = {package_name(tag, t) + (".zip" if t.startswith("windows/") else ".tar.gz")
                for t in TARGETS}
    recorded = {}
    for line in (directory / "SHA256SUMS.txt").read_text().splitlines():
        match = re.fullmatch(r"([0-9a-f]{64})  ([A-Za-z0-9_.-]+)", line)
        if not match or match[2] in recorded:
            raise ValueError("invalid or duplicate published checksum")
        recorded[match[2]] = match[1]
    if recorded.keys() != expected:
        raise ValueError("checksum inventory must cover exactly five native packages")
    for name, expected_hash in recorded.items():
        with (directory / name).open("rb") as source:
            if hashlib.file_digest(source, "sha256").hexdigest() != expected_hash:
                raise ValueError("archive checksum mismatch")
    return recorded


class Assets(HTMLParser):
    def __init__(self):
        super().__init__()
        self.paths = set()

    def handle_starttag(self, tag, attributes):
        for name, value in attributes:
            if tag in ("script", "link") and name in ("src", "href") and value and value.startswith("/_next/static/"):
                self.paths.add(value)


def smoke(executable, tag, directory):
    database = directory / "history.db"
    environment = {k: v for k, v in os.environ.items() if not k.startswith(("MOVEMAILBOX_", "MM_", "NEXT_PUBLIC_"))}
    # Ignore proxy settings: the only HTTP target is this newly started process.
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    process = None
    base = ""

    def request(path, payload=None, expected=200):
        data = None if payload is None else json.dumps(payload).encode()
        req = urllib.request.Request(base + path, data=data,
                                     headers={"Content-Type": "application/json"} if data else {})
        try:
            response = opener.open(req, timeout=3)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            if response.status != expected:
                raise RuntimeError(f"packaged endpoint {path} returned {response.status}, expected {expected}")
            return response.read(), response.headers

    def stop():
        nonlocal process
        if process is not None:
            if process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=25)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait(timeout=5)
            process = None

    def start():
        nonlocal process, base
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        base = f"http://127.0.0.1:{port}"
        process = subprocess.Popen([str(executable), "--open=false", f"--addr=127.0.0.1:{port}",
                                    "--database=" + str(database)], cwd=directory, env=environment,
                                   stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        # The first start of the Windows engine unpacks itself.
        deadline = time.monotonic() + 90
        while time.monotonic() < deadline:
            if process.poll() is not None:
                raise RuntimeError("packaged process exited during startup")
            try:
                raw, _ = request("/api/health")
                health = json.loads(raw)
                if (health["product"], health["version"], health["engine"], health["available"]) != \
                        ("movemailbox", tag[1:], "imapsync", True):
                    raise RuntimeError("packaged process identity mismatch")
                return
            except (urllib.error.URLError, ConnectionError, TimeoutError):
                time.sleep(0.1)
        raise RuntimeError("packaged process startup timeout")

    try:
        start()
        for route in ("/", "/en", "/uk"):
            html, headers = request(route)
            assets = Assets()
            assets.feed(html.decode())
            if not assets.paths or "text/html" not in headers.get("Content-Type", ""):
                raise RuntimeError("release lacks the embedded exported interface")
            policy = headers.get("Content-Security-Policy", "")
            if "script-src 'self' 'sha256-" not in policy:
                raise RuntimeError("embedded interface lacks hashed inline script permission")
            for asset in sorted(assets.paths):
                body, _ = request(asset)
                if not body:
                    raise RuntimeError("empty embedded asset")
        request("/release-smoke-missing-page", expected=404)
        raw, _ = request("/api/session")
        if json.loads(raw)["mode"] != "local":
            raise RuntimeError("the local program must not require guest registration")
        stop()
        # The page people get must not be able to pretend: no simulation inside.
        refused = subprocess.run([str(executable), "--demo", "--open=false"], cwd=directory, env=environment,
                                 capture_output=True, timeout=30)
        if refused.returncode == 0 or b"-demo" not in refused.stderr:
            raise RuntimeError("the packaged program accepts a simulation")
    finally:
        stop()


def desktop_start(executable):
    """Start like a double click, wait for the page and close it from there."""
    base = "http://127.0.0.1:8080"
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    if os.name == "nt":
        os.startfile(executable)
    elif platform.system() == "Darwin":
        subprocess.run(["open", str(executable.parents[2])], check=True)
    else:
        subprocess.Popen([str(executable)], cwd="/", start_new_session=True, stdin=subprocess.DEVNULL,
                         stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    deadline = time.monotonic() + 90
    while True:
        try:
            with opener.open(base + "/api/health", timeout=3) as response:
                health = json.load(response)
            break
        except OSError:
            if time.monotonic() > deadline:
                raise RuntimeError("the program did not start from the desktop")
            time.sleep(0.2)
    if (health["engine"], health["available"], health["canQuit"]) != ("imapsync", True, True):
        raise RuntimeError("the program started from the desktop is not ready")
    request = urllib.request.Request(base + "/api/quit", b"{}", {"Content-Type": "application/json"})
    with opener.open(request, timeout=10) as response:
        if response.status != 202:
            raise RuntimeError("the program refused to quit")
    deadline = time.monotonic() + 30
    while True:
        try:
            opener.open(base + "/api/health", timeout=3).close()
        except OSError:
            return
        if time.monotonic() > deadline:
            raise RuntimeError("the program did not quit")
        time.sleep(0.2)


def host_target():
    system = {"Windows": "windows", "Darwin": "darwin", "Linux": "linux"}.get(platform.system())
    machine = {"amd64": "amd64", "x86_64": "amd64", "arm64": "arm64", "aarch64": "arm64"}.get(platform.machine().lower())
    return f"{system}/{machine}"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dist", required=True, type=Path)
    parser.add_argument("--tag", required=True)
    parser.add_argument("--commit", required=True)
    parser.add_argument("--unpack", required=True, type=Path, help="new directory that receives this system's package")
    parser.add_argument("--desktop", action="store_true", help="also start it like a double click (disposable machine)")
    args = parser.parse_args()
    host = host_target()
    if host not in TARGETS:
        parser.error("no release package for this system")
    verify_checksums(args.dist, args.tag)
    for target in TARGETS:
        path = args.dist / (package_name(args.tag, target) + (".zip" if target.startswith("windows/") else ".tar.gz"))
        files = validate_package(path, args.tag, args.commit, target)
        if target == host:
            args.unpack.mkdir(parents=True)
            unpack(files, args.unpack.resolve())
    executable = args.unpack.resolve() / layout(host)[0]
    if platform.system() == "Darwin":
        subprocess.run(["codesign", "--verify", "--strict", str(executable.parents[2])], check=True)
    with tempfile.TemporaryDirectory(prefix="movemailbox-release-") as temporary:
        smoke(executable, args.tag, Path(temporary))
    if args.desktop:
        desktop_start(executable)
    if os.environ.get("GITHUB_OUTPUT"):
        with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
            output.write(f"program={executable}\n")
    print(f"PASS: five archives/checksums/build identities; {host} starts with its own engine, serves RU/EN/UK "
          f"pages, refuses a simulation{', starts and quits from the desktop' if args.desktop else ''}. No IMAP contacted.")


if __name__ == "__main__":
    main()
