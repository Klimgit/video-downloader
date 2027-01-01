"""Package the Wails binary with private, checksum-verified command-line tools."""
import gzip
import hashlib
import json
import shutil
import subprocess
import sys
from pathlib import Path
from zipfile import ZipFile

BUILD = Path(__file__).resolve().parent
BIN = BUILD / "bin"
DIST = BIN / "release"
CACHE = BIN / "downloads"
SOURCES = json.loads((BUILD / "tools.json").read_text())


def run(*args):
    subprocess.run(args, check=True)


def download(name):
    path = CACHE / name
    base, digest = next((url, files[name]) for url, files in SOURCES.items() if name in files)
    if not path.exists():
        run("curl", "-fsSL", "--retry", "3", "-o", path, f"{base}/{name}")
    if hashlib.sha256(path.read_bytes()).hexdigest() != digest:
        path.unlink()
        raise SystemExit(f"SHA-256 mismatch: {name}")
    return path


def tools(folder, platform):
    folder.mkdir(parents=True, exist_ok=True)
    windows = platform == "windows"
    ext = ".exe" if windows else ""
    yt = {"windows": "yt-dlp.exe", "linux": "yt-dlp_linux", "macos": "yt-dlp_macos"}
    shutil.copyfile(download(yt[platform]), folder / ("yt-dlp" + ext))
    targets = {
        "macos": [("darwin-arm64", "aarch64-apple-darwin"), ("darwin-x64", "x86_64-apple-darwin")],
        "windows": [("win32-x64", "x86_64-pc-windows-msvc")],
        "linux": [("linux-x64", "x86_64-unknown-linux-gnu")],
    }[platform]
    for arch, triple in targets:
        stage = CACHE / arch
        stage.mkdir(exist_ok=True)
        with ZipFile(download(f"deno-{triple}.zip")) as archive:
            archive.extract("deno" + ext, stage)
        for name in ("ffmpeg", "ffprobe"):
            with gzip.open(download(f"{name}-{arch}.gz")) as src, (stage / (name + ext)).open("wb") as dst:
                shutil.copyfileobj(src, dst)
    for name in ("deno", "ffmpeg", "ffprobe"):
        paths = [CACHE / arch / (name + ext) for arch, _ in targets]
        if platform == "macos":
            run("lipo", "-create", *paths, "-output", folder / name)
        else:
            shutil.copyfile(paths[0], folder / (name + ext))
    for tool in folder.iterdir():
        tool.chmod(0o755)
        if platform == "macos":
            run("lipo", tool, "-verify_arch", "arm64", "x86_64")
            run("codesign", "--force", "--sign", "-", tool)


def package(platform, version):
    DIST.mkdir(exist_ok=True)
    CACHE.mkdir(exist_ok=True)
    if platform == "macos":
        app = BIN / "VDL.app"
        tools(app / "Contents/Helpers", platform)
        shutil.copytree(BUILD / "licenses", app / "Contents/Resources/licenses", dirs_exist_ok=True)
        run("codesign", "--force", "--sign", "-", app)
        run("codesign", "--verify", "--deep", "--strict", app)
        run("ditto", "-c", "-k", "--keepParent", app, DIST / "VDL-Desktop-macOS-universal.zip")
        return

    root = BIN / "package"
    app = root / ("VDL" if platform == "windows" else "opt/vdl")
    tools(app / "tools", platform)
    shutil.copytree(BUILD / "licenses", app / "licenses", dirs_exist_ok=True)
    if platform == "windows":
        shutil.copy2(BIN / "VDL.exe", app)
        shutil.make_archive(str(DIST / "VDL-Desktop-Windows-x64"), "zip", root, "VDL")
        return

    shutil.copy2(BIN / "VDL", app)
    shutil.copy2(BUILD / "appicon.png", app)
    entries = root / "usr/share/applications"
    entries.mkdir(parents=True, exist_ok=True)
    shutil.copy2(BUILD / "linux/vdl.desktop", entries)
    control = root / "DEBIAN/control"
    control.parent.mkdir(exist_ok=True)
    control.write_text(f"""Package: vdl-desktop
Version: {version.replace('-', '~', 1)}
Architecture: amd64
Maintainer: Klimgit <Klimgit@users.noreply.github.com>
Depends: libgtk-3-0, libwebkit2gtk-4.1-0, ca-certificates, xdg-utils
Description: Video and audio downloader with a graphical interface
""")
    run("dpkg-deb", "--root-owner-group", "-Zxz", "-z2", "--build", root, DIST / "VDL-Desktop-Linux-x64.deb")


if __name__ == "__main__":
    package(*sys.argv[1:])
