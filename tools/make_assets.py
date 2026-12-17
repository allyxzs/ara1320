#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif with PIL (vendored tool)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
BG = '#14110d'; ACCENT = '#d8c7a3'; ACCENT2 = '#c0c6ce'
TITLE = 'ARA 1320 · Antique Photography Curator'
SUB = 'A silver-and-sepia wall for the photographs that outlived their century.'
MOTIF = 'wall'
BARS = [('Studio portrait', 87), ('School class', 83), ('Wedding group', 71), ('Beach family', 71), ('Glass negative', 54)]

def hx(c):
    c = c.lstrip("#"); return tuple(int(c[i:i+2], 16) for i in (0, 2, 4))

def font(size, bold=False):
    names = ["DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"]
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        for name in names:
            p = base + name
            if os.path.exists(p):
                return ImageFont.truetype(p, size)
    return ImageFont.load_default()

def motif(d, x, y, w, h, t):
    ac, ac2 = hx(ACCENT), hx(ACCENT2)
    if MOTIF == "folders":
        for i in range(5):
            fw = w // 5 - 12; fh = int(h * (0.55 + 0.1 * ((i * 37) % 4)) * (0.85 + 0.15 * t))
            fx = x + i * (w // 5); fy = y + h - fh
            d.rounded_rectangle([fx, fy, fx + fw, y + h], 10, fill=ac if i % 2 else ac2)
            d.rounded_rectangle([fx, fy - 16, fx + fw // 2, fy + 4], 7, fill=ac if i % 2 else ac2)
    elif MOTIF == "tree":
        cx, cy = x + w // 2, y + h
        d.line([cx, cy, cx, y + h // 2], fill=ac, width=9)
        ends = [(x + 40, y + 40), (x + w - 40, y + 30), (cx - 30, y + 18), (cx + 90, y + 70), (x + 70, y + 110)]
        for ex, ey in ends:
            d.line([cx, y + h // 2 + 20, ex, ey], fill=ac, width=6)
            r = 13 + int(5 * t)
            d.ellipse([ex - r, ey - r, ex + r, ey + r], fill=ac2)
        d.ellipse([cx - 15, y + h // 2 - 15, cx + 15, y + h // 2 + 15], fill=ac)
    elif MOTIF == "collage":
        cols = [ac, ac2, (239, 231, 214), (217, 108, 71)]
        boxes = [(x, y + 40, w * .46, h * .68, -6), (x + w * .5, y + 10, w * .42, h * .58, 5),
                 (x + w * .24, y + h * .44, w * .4, h * .5, -2), (x + w * .62, y + h * .5, w * .28, h * .4, 9)]
        for (bx, by, bw, bh, ang), col in zip(boxes, cols):
            layer = Image.new("RGBA", (int(bw), int(bh)), col + (255,))
            layer = layer.rotate(ang * t, expand=True, resample=Image.BICUBIC)
            d._image.paste(layer, (int(bx), int(by)), layer)
        d.rectangle([x + w * .36, y + 6, x + w * .36 + 110, y + 34], fill=(255, 255, 255))
    else:  # wall
        cols = [(139, 122, 92), (92, 96, 104), (60, 52, 40), (160, 140, 105), (110, 114, 122), (80, 68, 50)]
        for i in range(6):
            fx = x + (i % 3) * (w // 3 + 6); fy = y + (i // 3) * (h // 2 + 6)
            fw, fh = w // 3 - 14, h // 2 - 14
            d.rectangle([fx, fy, fx + fw, fy + fh], fill=cols[i], outline=(233, 226, 210), width=9)
            r = 16 + int(6 * t)
            d.ellipse([fx + fw // 2 - r, fy + fh // 2 - r, fx + fw // 2 + r, fy + fh // 2 + r], fill=(233, 226, 210))

def frame(t):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), hx(BG))
    d = ImageDraw.Draw(img, "RGBA")
    ac, ac2 = hx(ACCENT), hx(ACCENT2)
    d.ellipse([820, -260, 1420, 340], fill=ac + (46,))
    d.ellipse([-220, 480, 380, 1020], fill=ac2 + (36,))
    d.rounded_rectangle([56, 48, 130, 122], 20, fill=ac)
    d.text((93, 85), '1320', font=font(21, True), fill=(16, 16, 16), anchor="mm")
    d.text((150, 58), TITLE, font=font(37 if len(TITLE) <= 40 else 31, True), fill=(244, 241, 234))
    d.text((152, 108), SUB[:88], font=font(20), fill=(207, 201, 189))
    for i, lab in enumerate(("EN", "PT", "ES")):
        bx = 1006 + i * 56
        d.rounded_rectangle([bx, 54, bx + 48, 92], 19, fill=ac if i == 0 else (255, 255, 255, 28))
        d.text((bx + 24, 73), lab, font=font(16, True), fill=(16, 16, 16) if i == 0 else (232, 226, 212), anchor="mm")
    d.rounded_rectangle([56, 160, 700, 470], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 48), width=2)
    motif(d, 92, 196, 572, 238, t)
    stats = BARS[:3]
    for i, (lab, val) in enumerate(stats):
        sx = 56 + i * 222
        d.rounded_rectangle([sx, 500, sx + 202, 636], 24, fill=(255, 255, 255, 16), outline=(255, 255, 255, 40), width=2)
        d.text((sx + 24, 524), str(val), font=font(52, True), fill=ac)
        d.text((sx + 24, 592), lab[:24], font=font(16), fill=(207, 201, 189))
    d.rounded_rectangle([736, 160, 1144, 636], 28, fill=(255, 255, 255, 14), outline=(255, 255, 255, 44), width=2)
    y = 196
    for lab, val in BARS:
        d.text((772, y), lab[:30], font=font(17), fill=(232, 226, 212))
        d.rounded_rectangle([772, y + 28, 1108, y + 42], 7, fill=(255, 255, 255, 36))
        d.rounded_rectangle([772, y + 28, 772 + int(336 * val / 100 * t), y + 42], 7, fill=ac)
        y += 72
    d.text((56, 692), "127.0.0.1:13200  ·  EN / PT / ES  ·  zero dependencies", font=font(17), fill=(170, 162, 148))
    return img

def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(0.25 + 0.75 * i / 11).resize((800, 500)) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets/print.png + assets/demo.gif")

if __name__ == "__main__":
    main()
