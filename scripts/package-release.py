"""Package the six make cross executables and record exact release sizes."""

import gzip
import hashlib
import io
import json
from pathlib import Path
import plistlib
import re
import subprocess
import sys
import tarfile
import tempfile
import zipfile


LIMIT = 20_000_000
PLATFORMS = {"darwin": "macOS", "windows": "Windows", "linux": "Linux"}


def check_size(name, size):
    if not 0 < size < LIMIT:
        raise SystemExit(f"{name}: {size:,} bytes, expected 1 to {LIMIT - 1:,}")


def notices(go):
    def run(*args):
        return subprocess.check_output([go, *args], text=True).strip()

    version = run("env", "GOVERSION")
    if version != "go1.27.5":
        raise SystemExit(f"Release packaging requires go1.27.5, found {version}")
    licenses = [(version, Path(run("env", "GOROOT")) / "LICENSE")]
    modules = json.loads(run("mod", "edit", "-json"))["Require"]
    for module in modules:
        name = module["Path"]
        root = Path(run("list", "-m", "-f", "{{.Dir}}", name))
        if not root.is_absolute():
            raise SystemExit(f"Missing module {name}. Run go mod download first.")
        licenses.append((name + " " + module["Version"], root / "LICENSE"))
        if name == "github.com/egoist/mygo":
            licenses.append(("Ebitengine shader compiler, modified by MyGo",
                             root / "internal/shader/LICENSE"))
    return "\n\n".join(f"{name}\n\n{path.read_text().strip()}\n"
                       for name, path in licenses).encode()


def app_info(version):
    return plistlib.dumps({
        "CFBundleIdentifier": "com.lgqfhwy.silkpane",
        "CFBundleExecutable": "Silkpane",
        "CFBundleIconFile": "Silkpane",
        "CFBundleName": "Silkpane",
        "CFBundlePackageType": "APPL",
        "CFBundleShortVersionString": version,
        "CFBundleVersion": version,
        "NSHighResolutionCapable": True,
        "CFBundleDocumentTypes": [{
            "CFBundleTypeName": "Local files",
            "CFBundleTypeRole": "Viewer",
            "LSHandlerRank": "Alternate",
            "LSItemContentTypes": ["public.data", "public.folder"],
        }],
    })


def archive(path, files):
    # Use fixed timestamps and permissions. Never include host paths or owners.
    if path.suffix == ".gz":
        with gzip.GzipFile(path, "wb", mtime=0) as stream:
            with tarfile.open(mode="w", fileobj=stream) as tar:
                for name, data, mode in files:
                    entry = tarfile.TarInfo(name)
                    entry.mode = mode
                    entry.size = len(data)
                    tar.addfile(entry, io.BytesIO(data))
    else:
        with zipfile.ZipFile(path, "w") as z:
            for name, data, mode in files:
                entry = zipfile.ZipInfo(name)
                entry.create_system = 3
                entry.external_attr = (0o100000 | mode) << 16
                z.writestr(entry, data, compress_type=zipfile.ZIP_DEFLATED)


def build_icns(root):
    src = Path("assets/icon-1024.png")
    iconset = root / "Silkpane.iconset"
    iconset.mkdir()
    for size in (16, 32, 128, 256, 512):
        for scale in (1, 2):
            px = size * scale
            suffix = "" if scale == 1 else "@2x"
            out = iconset / f"icon_{size}x{size}{suffix}.png"
            subprocess.run(
                ["sips", "-z", str(px), str(px), str(src), "--out", str(out)],
                check=True,
                stdout=subprocess.DEVNULL,
            )
    icns = root / "Silkpane.icns"
    subprocess.run(["iconutil", "-c", "icns", str(iconset), "-o", str(icns)], check=True)
    return icns.read_bytes()


def mac_archive(target, binary, version, docs, icns):
    # Sign the whole bundle after writing Info.plist and bundle resources.
    # A linker signature on the raw Mach-O does not seal them.
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        app = root / "Silkpane.app"
        executable = Path("Contents/MacOS/Silkpane")
        (app / executable).parent.mkdir(parents=True)
        (app / executable).write_bytes(binary)
        (app / executable).chmod(0o755)
        (app / "Contents/Resources").mkdir(parents=True)
        (app / "Contents/Resources/Silkpane.icns").write_bytes(icns)
        (app / "Contents/Info.plist").write_bytes(app_info(version))
        subprocess.run(["codesign", "--force", "--sign", "-", "--timestamp=none", app], check=True)
        files = [
            (p.relative_to(root).as_posix(), p.read_bytes(), p.stat().st_mode & 0o777)
            for p in sorted(app.rglob("*")) if p.is_file()
        ]
        archive(target, files + docs)

        # Check exactly what a user extracts, including the resource seal.
        extracted = root / "unpacked"
        subprocess.run(["ditto", "-x", "-k", target, extracted], check=True)
        bundle = extracted / app.name
        subprocess.run(["codesign", "--verify", "--strict", "--all-architectures", bundle], check=True)
        return (bundle / executable).stat().st_size


def main(go):
    if sys.platform != "darwin":
        raise SystemExit("Packaging requires macOS for codesign. Use make cross for raw binaries.")
    version = Path("VERSION").read_text().strip()
    if not re.fullmatch(r"(?:0|[1-9][0-9]*)(?:\.(?:0|[1-9][0-9]*)){2}", version):
        raise SystemExit("VERSION must contain a numeric major.minor.patch version")
    heading, _, notes = Path("CHANGELOG.md").read_text().partition("\n## ")[2].partition("\n")
    notes = notes.split("\n## ")[0].strip()
    if heading != version or not notes:
        raise SystemExit("The first CHANGELOG.md entry must match VERSION")
    output = Path("dist") / f"v{version}"
    output.mkdir(parents=True, exist_ok=True)
    docs = [("LICENSE", Path("LICENSE").read_bytes(), 0o644),
            ("THIRD_PARTY_NOTICES.txt", notices(go), 0o644)]
    with tempfile.TemporaryDirectory() as tmp:
        icns = build_icns(Path(tmp))
    checksums = []
    rows = ["| Package | Executable (bytes) | Download (bytes) |", "| --- | ---: | ---: |"]
    for system, label in PLATFORMS.items():
        for arch, cpu in [("amd64", "x64"), ("arm64", "arm64")]:
            ext = ".exe" if system == "windows" else ""
            src = Path("dist") / f"silkpane-{system}-{arch}{ext}"
            suffix = "tar.gz" if system == "linux" else "zip"
            target = output / f"Silkpane-v{version}-{label}-{cpu}.{suffix}"
            binary = src.read_bytes()
            if system == "darwin":
                size = mac_archive(target, binary, version, docs, icns)
            else:
                size = len(binary)
                files = [("Silkpane.exe" if ext else "silkpane", binary, 0o755)]
                archive(target, files + docs)
            check_size(src, size)
            packed = target.stat().st_size
            check_size(target, packed)
            digest = hashlib.sha256(target.read_bytes()).hexdigest()
            checksums.append(f"{digest}  {target.name}\n")
            rows.append(f"| {target.name} | {size:,} | {packed:,} |")
    table = "\n".join(rows)
    (output / "SHA256SUMS").write_text("".join(checksums))
    (output / "notes.md").write_text(f"{notes}\n\n{table}\n\nEach executable and archive is under {LIMIT:,} bytes. macOS sizes include the ad hoc signature.\n")
    print(table)


if __name__ == "__main__":
    main(sys.argv[1])
