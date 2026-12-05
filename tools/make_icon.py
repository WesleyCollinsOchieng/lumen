"""Draws Lumen's app icon (a glowing "L" of light on a deep-blue tile) and
writes assets/lumen.ico plus assets/lumen-256.png. Needs Pillow."""
import math, os
from PIL import Image, ImageDraw, ImageFilter, ImageChops

S = 1024
here = os.path.dirname(os.path.abspath(__file__))
out = os.path.join(here, '..', 'assets')

def lerp(a, b, t): return tuple(int(a[i] + (b[i] - a[i]) * t) for i in range(len(a)))

def tile():
    # diagonal gradient: midnight -> royal blue -> cyan glow at the bottom right
    g = Image.new('RGBA', (S, S))
    px = g.load()
    c0, c1, c2 = (8, 12, 32), (28, 52, 140), (64, 150, 255)
    for y in range(S):
        for x in range(S):
            t = (x * .45 + y * .55) / S
            px[x, y] = (*lerp(c0, c1, t / .7), 255) if t < .7 else (*lerp(c1, c2, (t - .7) / .3), 255)
    mask = Image.new('L', (S, S), 0)
    ImageDraw.Draw(mask).rounded_rectangle((0, 0, S - 1, S - 1), radius=int(S * .225), fill=255)
    g.putalpha(mask)
    return g, mask

def ring(width_scale=1.0):
    """The mark: a rounded "L" drawn in light, with a four-point spark beside it."""
    layer = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(layer)
    w = S * .125 * width_scale
    x0, y0, y1, x1 = S * .33, S * .25, S * .73, S * .69
    d.rounded_rectangle((x0, y0, x0 + w, y1), radius=w / 2, fill=(255, 255, 255, 255))
    d.rounded_rectangle((x0, y1 - w, x1, y1), radius=w / 2, fill=(255, 255, 255, 255))
    sx, sy, L, k = S * .655, S * .37, S * .135 * (1.15 if width_scale > 1 else 1), S * .03 * width_scale
    d.polygon([(sx, sy - L), (sx + k, sy - k), (sx + L, sy), (sx + k, sy + k), (sx, sy + L), (sx - k, sy + k), (sx - L, sy), (sx - k, sy - k)], fill=(255, 255, 255, 255))
    return layer

def render(size):
    g, mask = tile()
    big = size >= 48
    rl = ring(1.0 if big else 1.35)
    glow = rl.filter(ImageFilter.GaussianBlur(S * .04))
    glow = Image.merge('RGBA', (*[Image.new('L', (S, S), v) for v in (150, 205, 255)], glow.split()[3].point(lambda a: int(a * .85))))
    g = Image.alpha_composite(g, glow)
    g = Image.alpha_composite(g, rl)
    # soft top highlight
    hi = Image.new('L', (S, S), 0)
    ImageDraw.Draw(hi).ellipse((-S * .3, -S * .75, S * 1.3, S * .42), fill=40)
    hi = ImageChops.multiply(hi.filter(ImageFilter.GaussianBlur(S * .05)), mask)
    g = Image.alpha_composite(g, Image.merge('RGBA', (*[Image.new('L', (S, S), 255)] * 3, hi)))
    a = ImageChops.multiply(g.split()[3], mask)
    g.putalpha(a)
    return g.resize((size, size), Image.LANCZOS)

if __name__ == '__main__':
    os.makedirs(out, exist_ok=True)
    sizes = [16, 20, 24, 32, 40, 48, 64, 96, 128, 256]
    imgs = {s: render(s) for s in sizes}
    for s, im in imgs.items():
        im.save(os.path.join(out, f'icon-{s}.png'))
    imgs[256].save(os.path.join(out, 'lumen-256.png'))
    imgs[256].save(os.path.join(out, 'lumen.ico'), sizes=[(s, s) for s in sizes], append_images=[imgs[s] for s in sizes[:-1]])
    print('icon written')
