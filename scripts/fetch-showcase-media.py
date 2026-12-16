"""Restore Daylight photographs and make local clips with FFmpeg."""

import hashlib
import json
import re
import subprocess
import tempfile
import urllib.request
from pathlib import Path

SHOWCASE = Path(__file__).resolve().parents[1] / "test_file"


def copy_checked(source, item, target=None, prefix=""):
    digest = hashlib.sha256()
    size = 0
    for block in iter(lambda: source.read(1024 * 1024), b""):
        size += len(block)
        if size > item[prefix + "bytes"]:
            raise ValueError(f"{item['file']} exceeds the expected size")
        digest.update(block)
        if target:
            target.write(block)
    if size != item[prefix + "bytes"] or digest.hexdigest() != item[prefix + "sha256"]:
        raise ValueError(f"Unexpected contents of {item['file']}")


def make_clip(source, item, target):
    fps, gamma = int(item["fps"]), float(item["gamma"])
    subprocess.run([
        "ffmpeg", "-nostdin", "-loglevel", "error", "-xerror",
        "-ss", str(int(item["start"])), "-i", str(source), "-map", "0:v:0", "-an",
        "-vf", f"fps={fps},eq=gamma={gamma}:saturation=1.08,format=yuv420p",
        "-frames:v", str(int(item["frames"])), "-c:v", "libx264", "-threads", "5",
        "-preset", "veryfast", "-crf", "19", "-movflags", "+faststart",
        "-map_metadata", "-1", str(target),
    ], check=True)


def verify_local(path, item):
    try:
        with path.open("rb") as source:
            copy_checked(source, item)
    except ValueError:
        if path.suffix != ".mp4":
            raise
        # Different FFmpeg/libx264 builds can produce different encodings.
        print(f"Warning: {item['file']} differs from the reference. Keeping the local clip.")
    else:
        print(f"Verified {item['file']}")


def restore(item):
    name, url = item["file"], item["download"]
    if not re.fullmatch(r"(Images/\w+\.jpg|Films/\w+\.mp4)", name):
        raise ValueError(f"Invalid file name {name}")
    if not re.fullmatch(
        r"https://(cdn\.eso\.org/videos/ultra_hd/[\w-]+\.mp4"
        r"|www\.nps\.gov/nps-audiovideo/audiovideo/[a-f0-9-]+1080p\.mp4"
        r"|upload\.wikimedia\.org/wikipedia/commons/[0-9a-f]/[0-9a-f]{2}/[\w.%-]+\.(?:jpg|webm))",
        url,
    ):
        raise ValueError(f"Unexpected source for {name}")
    path = SHOWCASE / name
    if path.parent.is_symlink() or path.is_symlink():
        raise ValueError(f"Expected a local file at {name}")
    if path.exists():
        verify_local(path, item)
        return

    path.parent.mkdir(exist_ok=True)
    print(f"Downloading {name}", flush=True)
    with tempfile.TemporaryDirectory(dir=path.parent) as folder:
        pending = Path(folder) / path.name
        video = path.suffix == ".mp4"
        download = Path(folder) / ("source" + Path(url).suffix) if video else pending
        request = urllib.request.Request(url, headers={
            "User-Agent": "SilkpaneShowcase/1.0 (https://github.com/lgqfhwy/silkpane)",
        })
        with urllib.request.urlopen(request, timeout=90) as source, download.open("xb") as out:
            copy_checked(source, item, out, "source_" if video else "")
        if video:
            make_clip(download, item, pending)
            verify_local(pending, item)
        pending.rename(path)


if __name__ == "__main__":
    for asset in json.loads((SHOWCASE / "Data/Media.json").read_text(encoding="utf-8")):
        restore(asset)
