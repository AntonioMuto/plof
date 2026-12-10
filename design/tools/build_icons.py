"""Genera gli asset del logo Plof! a partire dal disegno in design/logo-source/Plof.dc.html.

Uso:
    python design/tools/build_icons.py --font path/to/Fredoka[wdth,wght].ttf

Richiede fonttools (pip install fonttools). Il font Fredoka (licenza OFL) si scarica da
https://github.com/google/fonts/tree/main/ofl/fredoka

Produce:
    design/logo/*.svg                          logo e icone con il testo convertito in tracciati
    android/app/src/main/res/drawable/...      livelli dell'icona adattiva (sfondo, disegno, monocromatica)
    android/app/src/main/res/mipmap-anydpi-v26 ic_launcher.xml e ic_launcher_round.xml
    design/logo/render/*.html                  pagine da cui si ricavano i PNG (vedi render_png.sh)
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path

from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont

ROOT = Path(__file__).resolve().parents[2]

# Palette (spec §2)
FELT = "#0D4F4B"
FELT_DARK = "#093B38"
TILE = "#FFF4DC"
TILE_EDGE = "#D8C49A"
RUBY = "#E5384F"
RUBY_LIGHT = "#FF6B7D"
GOLD = "#FFD166"
INK = "#1B1A2E"
TILE_INK = "#2B2118"


def num(x: float) -> str:
    s = f"{x:.2f}".rstrip("0").rstrip(".")
    return "0" if s in ("-0", "") else s


# ---------------------------------------------------------------- forme


@dataclass
class Shape:
    d: str  # path data (sintassi SVG, valida anche per i VectorDrawable)
    fill: str | None = None
    stroke: str | None = None
    stroke_width: float = 0
    opacity: float = 1.0
    round_cap: bool = False


def rrect(x: float, y: float, w: float, h: float, r: float) -> str:
    r = min(r, w / 2, h / 2)
    return (
        f"M{num(x + r)},{num(y)}H{num(x + w - r)}"
        f"A{num(r)},{num(r)} 0 0 1 {num(x + w)},{num(y + r)}V{num(y + h - r)}"
        f"A{num(r)},{num(r)} 0 0 1 {num(x + w - r)},{num(y + h)}H{num(x + r)}"
        f"A{num(r)},{num(r)} 0 0 1 {num(x)},{num(y + h - r)}V{num(y + r)}"
        f"A{num(r)},{num(r)} 0 0 1 {num(x + r)},{num(y)}Z"
    )


def line(x1: float, y1: float, x2: float, y2: float) -> str:
    return f"M{num(x1)},{num(y1)}L{num(x2)},{num(y2)}"


class Glyphs:
    def __init__(self, font_path: Path):
        font = TTFont(str(font_path))
        if "fvar" in font:
            font = instantiateVariableFont(font, {"wght": 700, "wdth": 100})
        self.font = font
        self.upm = font["head"].unitsPerEm
        self.cmap = font.getBestCmap()
        self.glyph_set = font.getGlyphSet()
        self.hmtx = font["hmtx"]

    def advance(self, ch: str) -> int:
        return self.hmtx[self.cmap[ord(ch)]][0]

    def path(self, ch: str, x: float, baseline: float, size: float) -> str:
        """Tracciato del carattere con l'origine (bordo sinistro) in x."""
        s = size / self.upm
        pen = SVGPathPen(self.glyph_set, ntos=num)
        tpen = TransformPen(pen, (s, 0, 0, -s, x, baseline))
        self.glyph_set[self.cmap[ord(ch)]].draw(tpen)
        return pen.getCommands()

    def centered(self, ch: str, cx: float, baseline: float, size: float) -> str:
        w = self.advance(ch) * size / self.upm
        return self.path(ch, cx - w / 2, baseline, size)

    def text(self, s: str, x: float, baseline: float, size: float, tracking_em: float) -> tuple[list[str], float]:
        """Tracciati di ogni carattere e larghezza totale (letter-spacing in em)."""
        out, cx = [], x
        for i, ch in enumerate(s):
            out.append(self.path(ch, cx, baseline, size))
            cx += self.advance(ch) * size / self.upm
            if i < len(s) - 1:
                cx += tracking_em * size
        return out, cx - x


# ---------------------------------------------------------------- disegni (viewBox 120x120)


def icon_full(g: Glyphs, bg: bool = True, bg_radius: float = 28) -> list[Shape]:
    shapes = []
    if bg:
        shapes.append(Shape(rrect(0, 0, 120, 120, bg_radius), fill=FELT))
    for x1, y1 in ((47, 14), (60, 10), (73, 14)):
        shapes.append(Shape(line(x1, y1, x1, 26), stroke=TILE, stroke_width=4, opacity=0.55, round_cap=True))
    shapes += [
        Shape(rrect(34, 88, 52, 16, 6), fill=FELT_DARK),
        Shape(rrect(37, 34, 46, 50, 10), fill=TILE_EDGE),
        Shape(rrect(37, 34, 46, 45, 10), fill=TILE),
        Shape(g.centered("P", 60, 70, 34), fill=TILE_INK),
        Shape(line(25, 92, 17, 86), stroke=RUBY, stroke_width=4, round_cap=True),
        Shape(line(95, 92, 103, 86), stroke=RUBY, stroke_width=4, round_cap=True),
    ]
    return shapes


def icon_small(g: Glyphs) -> list[Shape]:
    return [
        Shape(rrect(0, 0, 120, 120, 28), fill=FELT),
        Shape(rrect(28, 24, 64, 66, 14), fill=TILE_EDGE),
        Shape(rrect(28, 24, 64, 60, 14), fill=TILE),
        Shape(g.centered("P", 60, 72, 46), fill=TILE_INK),
        Shape(rrect(36, 96, 48, 10, 5), fill=RUBY),
    ]


def icon_mono(g: Glyphs, color: str) -> list[Shape]:
    shapes = [
        Shape(rrect(37, 34, 46, 45, 10), stroke=color, stroke_width=6),
        Shape(g.centered("P", 60, 70, 32), fill=color),
        Shape(rrect(36, 90, 48, 10, 5), fill=color),
    ]
    for x1, y1 in ((47, 14), (60, 10), (73, 14)):
        shapes.append(Shape(line(x1, y1, x1, 24), stroke=color, stroke_width=5, round_cap=True))
    return shapes


def wordmark(g: Glyphs, ink: str, bang: str, size: float = 72, pad: float = 8) -> tuple[list[Shape], float, float]:
    """"plof!" in Fredoka Bold, letter-spacing -0.03em, punto esclamativo colorato.

    Restituisce forme, larghezza e altezza del riquadro (con un piccolo margine laterale).
    """
    ascent = 0.80 * size  # spazio sopra la linea di base per le aste di l e f
    descent = 0.26 * size  # discendente della p
    paths, width = g.text("plof!", pad, ascent, size, -0.03)
    shapes = [Shape(p, fill=ink) for p in paths[:4]] + [Shape(paths[4], fill=bang)]
    return shapes, width + 2 * pad, ascent + descent


# ---------------------------------------------------------------- uscita SVG


def svg_shape(s: Shape) -> str:
    attrs = [f'd="{s.d}"']
    attrs.append(f'fill="{s.fill}"' if s.fill else 'fill="none"')
    if s.stroke:
        attrs.append(f'stroke="{s.stroke}" stroke-width="{num(s.stroke_width)}"')
        if s.round_cap:
            attrs.append('stroke-linecap="round"')
    if s.opacity != 1:
        attrs.append(f'opacity="{num(s.opacity)}"')
    return f"  <path {' '.join(attrs)}/>"


def svg_doc(shapes: list[Shape], w: float, h: float, label: str) -> str:
    body = "\n".join(svg_shape(s) for s in shapes)
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {num(w)} {num(h)}" '
        f'width="{num(w)}" height="{num(h)}" role="img" aria-label="{label}">\n{body}\n</svg>\n'
    )


# ---------------------------------------------------------------- uscita VectorDrawable


def vd_color(c: str, alpha: float = 1.0) -> str:
    a = round(alpha * 255)
    return f"#{a:02X}{c.lstrip('#').upper()}"


def vd_shape(s: Shape, indent: str) -> str:
    attrs = [f'android:pathData="{s.d}"']
    if s.fill:
        attrs.append(f'android:fillColor="{vd_color(s.fill)}"')
        if s.opacity != 1:
            attrs.append(f'android:fillAlpha="{num(s.opacity)}"')
    if s.stroke:
        attrs.append(f'android:strokeColor="{vd_color(s.stroke)}"')
        attrs.append(f'android:strokeWidth="{num(s.stroke_width)}"')
        if s.round_cap:
            attrs.append('android:strokeLineCap="round"')
        if s.opacity != 1:
            attrs.append(f'android:strokeAlpha="{num(s.opacity)}"')
    sep = "\n" + indent + "    "
    return f"{indent}<path{sep}{sep.join(attrs)} />"


def vector_drawable(shapes: list[Shape], scale: float, center: tuple[float, float]) -> str:
    """Livello da 108dp per l'icona adattiva: il disegno (viewBox 120) viene scalato e centrato.

    La zona sicura è un cerchio di 66dp al centro: con scale 0.57 tutto il disegno,
    segni d'impatto compresi, resta entro i 33dp di raggio.
    """
    tx = 54 - center[0] * scale
    ty = 54 - center[1] * scale
    paths = "\n".join(vd_shape(s, "        ") for s in shapes)
    return f"""<?xml version="1.0" encoding="utf-8"?>
<!-- Generato da design/tools/build_icons.py: non modificare a mano. -->
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="108dp"
    android:height="108dp"
    android:viewportWidth="108"
    android:viewportHeight="108">
    <group
        android:translateX="{num(tx)}"
        android:translateY="{num(ty)}"
        android:scaleX="{num(scale)}"
        android:scaleY="{num(scale)}">
{paths}
    </group>
</vector>
"""


BACKGROUND_XML = f"""<?xml version="1.0" encoding="utf-8"?>
<!-- Generato da design/tools/build_icons.py: non modificare a mano. -->
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="108dp"
    android:height="108dp"
    android:viewportWidth="108"
    android:viewportHeight="108">
    <path
        android:pathData="M0,0h108v108h-108z"
        android:fillColor="{vd_color(FELT)}" />
</vector>
"""

ADAPTIVE_XML = """<?xml version="1.0" encoding="utf-8"?>
<!-- Generato da design/tools/build_icons.py: non modificare a mano. -->
<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">
    <background android:drawable="@drawable/ic_launcher_background" />
    <foreground android:drawable="@drawable/ic_launcher_foreground" />
    <monochrome android:drawable="@drawable/ic_launcher_monochrome" />
</adaptive-icon>
"""

# ---------------------------------------------------------------- pagine per il render PNG


def render_page(svg: str, size: int, bg: str = "transparent") -> str:
    svg = svg.replace("<svg ", f'<svg style="display:block;width:{size}px;height:{size}px" ', 1)
    return (
        "<!doctype html><html><head><meta charset='utf-8'><style>"
        f"html,body{{margin:0;padding:0;background:{bg};overflow:hidden}}"
        f"</style></head><body>{svg}</body></html>\n"
    )


def preview_page(files: dict[str, str]) -> str:
    def cell(name: str, w: int, bg: str) -> str:
        return (
            f"<div style='background:{bg};border-radius:16px;padding:20px;display:flex;"
            f"align-items:center;justify-content:center'>"
            f"<img src='../{name}' style='width:{w}px'></div>"
        )

    return (
        "<!doctype html><html><head><meta charset='utf-8'><style>"
        "html,body{margin:0;background:#F4F1EA;font-family:sans-serif}"
        ".g{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;padding:24px;width:1152px}"
        "</style></head><body><div class='g'>"
        + cell("plof-icon.svg", 200, "#FFFFFF")
        + cell("plof-icon.svg", 72, "#FFFFFF")
        + cell("plof-icon-small.svg", 40, "#FFFFFF")
        + cell("plof-icon-small.svg", 24, "#FFFFFF")
        + cell("plof-wordmark.svg", 240, "#FFFFFF")
        + cell("plof-wordmark-on-felt.svg", 240, FELT)
        + cell("plof-wordmark-on-ink.svg", 240, INK)
        + cell("plof-wordmark-on-ruby.svg", 240, RUBY)
        + cell("plof-icon-mono.svg", 80, "#DCE7E4")
        + cell("plof-icon-store.svg", 160, "#FFFFFF")
        + "</div></body></html>\n"
    )


# ---------------------------------------------------------------- main


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--font", required=True, type=Path, help="Fredoka (variabile o Bold) .ttf")
    args = ap.parse_args()

    g = Glyphs(args.font)
    logo = ROOT / "design" / "logo"
    render = logo / "render"
    res = ROOT / "android" / "app" / "src" / "main" / "res"
    for d in (logo, render, res / "drawable", res / "mipmap-anydpi-v26"):
        d.mkdir(parents=True, exist_ok=True)

    files: dict[str, str] = {
        "plof-icon.svg": svg_doc(icon_full(g), 120, 120, "Icona Plof"),
        "plof-icon-small.svg": svg_doc(icon_small(g), 120, 120, "Icona Plof, versione piccola"),
        "plof-icon-mono.svg": svg_doc(icon_mono(g, FELT), 120, 120, "Icona Plof, versione a un colore"),
        # Google Play: quadrato pieno, gli angoli li arrotonda lo store
        "plof-icon-store.svg": svg_doc(icon_full(g, bg_radius=0), 120, 120, "Icona Plof per lo store"),
    }
    # Scritta su fondo trasparente, nei colori previsti per ciascun fondo (spec §2)
    for name, ink, bang in (
        ("plof-wordmark.svg", INK, RUBY),  # fondi chiari
        ("plof-wordmark-on-felt.svg", TILE, RUBY_LIGHT),
        ("plof-wordmark-on-ink.svg", "#FFFFFF", GOLD),
        ("plof-wordmark-on-ruby.svg", "#FFFFFF", "#FFFFFF"),
    ):
        shapes, w, h = wordmark(g, ink, bang)
        files[name] = svg_doc(shapes, w, h, "plof!")

    for name, content in files.items():
        (logo / name).write_text(content, encoding="utf-8", newline="\n")

    (render / "store-512.html").write_text(render_page(files["plof-icon-store.svg"], 512), encoding="utf-8", newline="\n")
    (render / "icon-1024.html").write_text(render_page(files["plof-icon.svg"], 1024), encoding="utf-8", newline="\n")
    (render / "preview.html").write_text(preview_page(files), encoding="utf-8", newline="\n")

    center = (60, 57)
    scale = 0.57
    fg = icon_full(g, bg=False)
    mono = icon_mono(g, "#FFFFFF")
    (res / "drawable" / "ic_launcher_background.xml").write_text(BACKGROUND_XML, encoding="utf-8", newline="\n")
    (res / "drawable" / "ic_launcher_foreground.xml").write_text(vector_drawable(fg, scale, center), encoding="utf-8", newline="\n")
    (res / "drawable" / "ic_launcher_monochrome.xml").write_text(vector_drawable(mono, scale, center), encoding="utf-8", newline="\n")
    for name in ("ic_launcher.xml", "ic_launcher_round.xml"):
        (res / "mipmap-anydpi-v26" / name).write_text(ADAPTIVE_XML, encoding="utf-8", newline="\n")

    print("ok:", ", ".join(sorted(files)))


if __name__ == "__main__":
    main()
