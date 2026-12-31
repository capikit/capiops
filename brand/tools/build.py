"""Make every picture the product shows from the masters in brand/mascot.

    python3 brand/tools/build.py

Run it from the repository root after a master changes, then look at the
results (brand/README.md) and commit them with the
master. Needs Pillow.
"""

import base64
import io
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[2]
MASCOT = ROOT / "brand" / "mascot"
ASSETS = ROOT / "internal/ui/web/src/lib/assets"
STATIC = ROOT / "internal/ui/web/static"
DOCS = ROOT / "docs/images"

# The graphite of the dark theme and of the app's window (manifest.webmanifest).
GRAPHITE = (23, 24, 28, 255)

# Poses the interface uses (Mascot.svelte): file in the product <- master.
POSES = {
    "mascot-oops.webp": "oops",
    "mascot-waving.webp": "waving",
}

# The mark of the product (top bar, tab, app icon, README): the mascot's head.
MARK = "head"


def master(name):
    return Image.open(MASCOT / f"{name}.webp").convert("RGBA")


def sized(im, side):
    return im.resize((side, side), Image.LANCZOS)


def png(im):
    out = io.BytesIO()
    im.save(out, "PNG", optimize=True)
    return out.getvalue()


def on_graphite(im, side, scale):
    """The mark centred on a graphite square, scale of the side (app icons)."""
    bg = Image.new("RGBA", (side, side), GRAPHITE)
    inner = sized(im, round(side * scale))
    off = (side - inner.width) // 2
    bg.paste(inner, (off, off), inner)
    return bg.convert("RGB")


def main():
    for file, name in POSES.items():
        sized(master(name), 512).save(ASSETS / file, quality=90, method=6)

    mark = master(MARK)
    sized(mark, 160).save(ASSETS / "logo.png", optimize=True)
    sized(mark, 280).save(DOCS / "logo.png", optimize=True)

    # The tab icon: an SVG holding a 64 px PNG, so browsers scale it cleanly.
    data = base64.b64encode(png(sized(mark, 64))).decode()
    svg = (
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">'
        f'<image width="64" height="64" href="data:image/png;base64,{data}"/></svg>\n'
    )
    (ASSETS / "favicon.svg").write_text(svg)  # of the page
    (STATIC / "favicon.svg").write_text(svg)  # of the manifest

    # App icons are full squares (the system rounds them). 0.7 keeps the
    # capybara inside the safe circle of a maskable icon.
    on_graphite(mark, 192, 0.7).save(STATIC / "icon-192.png", optimize=True)
    on_graphite(mark, 512, 0.7).save(STATIC / "icon-512.png", optimize=True)
    on_graphite(mark, 180, 0.78).save(STATIC / "apple-touch-icon.png", optimize=True)

    print("done")


if __name__ == "__main__":
    main()
