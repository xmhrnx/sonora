"""Draws the installer artwork in assets/installer from the app icon and
the brand gradient (ui/theme: #8b5cf6 to #22d3ee), with Inter for type:

  python3 tools/installerart/make.py

welcome.png and header.png are the Windows setup program's pictures
(giode.toml [windows.installer]); dmg.png and dmg@2x.png the macOS disk
image's window ([macos.dmg]). Needs Pillow.
"""
import os
from PIL import Image, ImageDraw, ImageFont, ImageFilter

ROOT = os.path.join(os.path.dirname(__file__), "..", "..")
OUT = os.path.join(ROOT, "assets", "installer")
ICON = Image.open(os.path.join(ROOT, "assets", "icon", "icon.png")).convert("RGBA")
FONTS = os.path.join(ROOT, "assets", "fonts")
FROM, TO = (0x8B, 0x5C, 0xF6), (0x22, 0xD3, 0xEE)
DARK, LIGHT, MUTED_DARK, MUTED_LIGHT = (0x0B, 0x0C, 0x12), (0xF4, 0xF5, 0xFA), (0x8A, 0x8F, 0xA6), (0x5B, 0x60, 0x75)


def font(weight, size):
    return ImageFont.truetype(os.path.join(FONTS, f"Inter-{weight}.ttf"), size)


def mix(a, b, t):
    return tuple(round(x + (y - x) * t) for x, y in zip(a, b))


def glow(size, center, radius, color, alpha):
    """A soft round light of color, for the backgrounds."""
    layer = Image.new("RGBA", size, color + (0,))
    d = ImageDraw.Draw(layer)
    x, y = center
    d.ellipse((x - radius, y - radius, x + radius, y + radius), fill=color + (alpha,))
    return layer.filter(ImageFilter.GaussianBlur(radius * 0.6))


def icon(px):
    return ICON.resize((px, px), Image.LANCZOS)


def centered(d, cx, y, text, f, fill):
    w = d.textlength(text, font=f)
    d.text((cx - w / 2, y), text, font=f, fill=fill)


def welcome():
    # Left of the welcome and finish pages: 164x314, drawn at 3x.
    s = 3
    w, h = 164 * s, 314 * s
    im = Image.new("RGBA", (w, h), DARK + (255,))
    im.alpha_composite(glow((w, h), (w * 0.2, h * 0.25), 150 * s // 2, FROM, 150))
    im.alpha_composite(glow((w, h), (w * 0.85, h * 0.8), 150 * s // 2, TO, 110))
    ic = icon(84 * s)
    im.alpha_composite(ic, ((w - ic.width) // 2, 92 * s))
    d = ImageDraw.Draw(im)
    centered(d, w / 2, 190 * s, "Sonora", font("Bold", 22 * s), (0xEC, 0xEE, 0xF6))
    centered(d, w / 2, 220 * s, "Speech studio", font("Medium", 11 * s), MUTED_DARK)
    # The brand bar along the bottom.
    for x in range(w):
        d.line([(x, h - 5 * s), (x, h)], fill=mix(FROM, TO, x / w))
    im.convert("RGB").resize((164, 314), Image.LANCZOS).save(os.path.join(OUT, "welcome.png"))


def header():
    # Top right of the other pages: 150x57 on the page's white.
    s = 3
    w, h = 150 * s, 57 * s
    im = Image.new("RGBA", (w, h), (255, 255, 255, 255))
    ic = icon(38 * s)
    im.alpha_composite(ic, (w - ic.width - 10 * s, (h - ic.height) // 2))
    im.convert("RGB").resize((150, 57), Image.LANCZOS).save(os.path.join(OUT, "header.png"))


def dmg(scale, name):
    # The disk image's window, 660x400 points: the app at (165, 200) and
    # the Applications link at (495, 200), an arrow between them.
    w, h = 660 * scale, 400 * scale
    im = Image.new("RGBA", (w, h), LIGHT + (255,))
    im.alpha_composite(glow((w, h), (w * 0.12, h * 0.1), 180 * scale, FROM, 60))
    im.alpha_composite(glow((w, h), (w * 0.9, h * 0.95), 180 * scale, TO, 55))
    d = ImageDraw.Draw(im)
    centered(d, w / 2, 44 * scale, "Drag Sonora to Applications", font("SemiBold", 20 * scale), (0x13, 0x14, 0x1C))
    centered(d, w / 2, 74 * scale, "Then open it from Launchpad or the Applications folder.",
             font("Regular", 12 * scale), MUTED_LIGHT)
    # The arrow, in the brand gradient.
    x0, x1, y = 250 * scale, 400 * scale, 200 * scale
    t = 4 * scale
    for x in range(x0, x1):
        d.line([(x, y - t // 2), (x, y + t // 2)], fill=mix(FROM, TO, (x - x0) / (x1 - x0 + 20 * scale)))
    head = 14 * scale
    d.polygon([(x1 + head, y), (x1 - 2, y - head), (x1 - 2, y + head)], fill=mix(FROM, TO, 0.95))
    im.convert("RGB").save(os.path.join(OUT, name))


os.makedirs(OUT, exist_ok=True)
welcome()
header()
dmg(1, "dmg.png")
dmg(2, "dmg@2x.png")
