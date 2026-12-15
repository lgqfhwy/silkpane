"""Find the strongest cuts in Night Shift and audit the window measurements."""

import csv
import json
from collections import Counter
from pathlib import Path

DATA = Path(__file__).resolve().parent


def rows(name):
    with (DATA / name).open(encoding="utf-8", newline="") as stream:
        yield from csv.DictReader(stream)


def strongest_cut(clip, measurements):
    """Return the largest frame-to-frame change in mean gray level."""
    samples = [row for row in measurements if row["Clip"] == clip["name"]]
    if len(samples) != clip["frames"]:
        raise ValueError(f"Missing frames in {clip['name']}")
    return max(samples, key=lambda row: abs(float(row["Change"])))


def inspect_films():
    catalog = json.loads((DATA / "Media.json").read_text(encoding="utf-8"))
    measurements = list(rows("Frames.csv"))
    print("Clip         Frame    Time (s)    Change")
    for asset in catalog:
        if "gray" in asset:
            frame = strongest_cut(asset, measurements)
            print(f"{asset['name']:<12} {int(frame['Frame']):>5} "
                  f"{float(frame['Seconds']):>11.2f} {float(frame['Change']):>9.3f}")


def inspect_layout():
    counts = Counter((row["Kind"], row["Route"]) for row in rows("Layout.csv"))
    print("\nDocument     Title     More    Direct")
    for kind in sorted({kind for kind, _ in counts}):
        direct = counts[kind, "Title"]
        more = counts[kind, "More"]
        print(f"{kind:<10} {direct:>7} {more:>8} {direct / (direct + more):>9.1%}")


if __name__ == "__main__":
    inspect_films()
    inspect_layout()
