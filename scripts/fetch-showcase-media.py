"""Restore the original images and videos for the Night Shift showcase."""

import hashlib
import json
import re
import tempfile
import urllib.request
from pathlib import Path

SHOWCASE = Path(__file__).resolve().parents[1] / "test_file"


def copy_checked(source, item, target=None):
    digest = hashlib.sha256()
    size = 0
    for block in iter(lambda: source.read(1024 * 1024), b""):
        size += len(block)
        if size > item["bytes"]:
            raise ValueError(f"{item['file']} exceeds the expected size")
        digest.update(block)
        if target:
            target.write(block)
    if size != item["bytes"] or digest.hexdigest() != item["sha256"]:
        raise ValueError(f"Unexpected contents of {item['file']}")


def restore(item):
    name, url = item["file"], item["download"]
    if not re.fullmatch(r"(Images/\w+\.jpg|Films/\w+\.mp4)", name):
        raise ValueError(f"Invalid file name {name}")
    if not re.fullmatch(
        r"https://(cdn\.eso\.org/(images/publicationjpg/[\w-]+\.jpg|videos/ultra_hd/[\w-]+\.mp4)"
        r"|www\.nps\.gov/nps-audiovideo/audiovideo/[a-f0-9-]+1080p\.mp4"
        r"|upload\.wikimedia\.org/wikipedia/commons/5/55/Moraine_Lake\.jpg)",
        url,
    ):
        raise ValueError(f"Unexpected source for {name}")
    path = SHOWCASE / name
    if path.parent.is_symlink() or path.is_symlink():
        raise ValueError(f"Expected a local file at {name}")
    if path.exists():
        with path.open("rb") as source:
            copy_checked(source, item)
        print(f"Verified {name}")
        return

    path.parent.mkdir(exist_ok=True)
    print(f"Downloading {name}", flush=True)
    with tempfile.TemporaryDirectory(dir=path.parent) as folder:
        pending = Path(folder) / path.name
        request = urllib.request.Request(url, headers={
            "User-Agent": "SilkpaneShowcase/1.0 (https://github.com/lgqfhwy/silkpane)",
        })
        with urllib.request.urlopen(request, timeout=90) as source, pending.open("xb") as out:
            copy_checked(source, item, out)
        pending.rename(path)


if __name__ == "__main__":
    for asset in json.loads((SHOWCASE / "Data/Media.json").read_text(encoding="utf-8")):
        restore(asset)
