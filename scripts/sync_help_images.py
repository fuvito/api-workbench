#!/usr/bin/env python3
"""Copies the pictures the user guide names into the app (apps/desktop/frontend/public/help/).

    python scripts/sync_help_images.py           copy them, and remove copies the guide no longer names
    python scripts/sync_help_images.py --check   change nothing; exit 1 when a copy is missing, different or unused

The guide names a picture by its path in docs/images (the dark one, which GitHub shows). The app shows
the copy in the user's theme: NAME.png (dark) and NAME-light.png (light). The pictures themselves come
from the Playwright suites (`npx playwright test --grep "@screenshot"` in apps/desktop/e2e).
"""
import pathlib
import re
import shutil
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
GUIDE = ROOT / "apps/desktop/wails/help/user-guide.md"
SOURCE = ROOT / "docs/images"
TARGET = ROOT / "apps/desktop/frontend/public/help"

PICTURE = re.compile(r"!\[[^\]]*\]\([^)\s]*docs/images/([\w-]+)\.png\)")


def targets():
    out = {}
    for n in sorted(set(PICTURE.findall(GUIDE.read_text(encoding="utf-8")))):
        out[f"{n}-dark.png"] = SOURCE / f"{n}.png"
        out[f"{n}-light.png"] = SOURCE / f"{n}-light.png"
    return out


def main(argv):
    check = "--check" in argv
    problems = []
    want = targets()
    for name, src in want.items():
        dst = TARGET / name
        if not src.exists():
            problems.append(f"{src.relative_to(ROOT)} does not exist (the guide needs it in both themes)")
        elif not dst.exists() or dst.read_bytes() != src.read_bytes():
            problems.append(f"{dst.relative_to(ROOT)} is missing or differs from {src.relative_to(ROOT)}")
            if not check:
                TARGET.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(src, dst)
    for extra in sorted(TARGET.glob("*.png")) if TARGET.exists() else []:
        if extra.name not in want:
            problems.append(f"{extra.relative_to(ROOT)} is not named by the guide")
            if not check:
                extra.unlink()
    for p in problems:
        print(("" if check else "fixed: ") + p)
    if check and problems:
        print("run: python scripts/sync_help_images.py")
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
