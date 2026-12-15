#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): balança de
laboratório com os pratos A/B da demo (5,10% x 5,71%)."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460


def fonte(tamanho):
    for caminho in ("/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
                    "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"):
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def cena(angulo_graus):
    img = Image.new("RGB", (W, H), (32, 23, 14))
    d = ImageDraw.Draw(img)
    for y in range(H):  # bancada escura em degradê
        tom = int(46 - y / H * 26)
        d.line([(0, y), (W, y)], fill=(tom + 14, tom, max(0, tom - 14)))
    d.rectangle([0, 392, W, H], fill=(58, 40, 20))
    d.line([(0, 392), (W, 392)], fill=(120, 88, 44), width=3)
    d.text((36, 26), "ARA 727 · Experimentos", font=fonte(30), fill=(240, 226, 196))
    d.text((36, 64), "balança A/B — estatística honesta", font=fonte(17), fill=(201, 168, 106))
    cx, cy, meio = W // 2, 128, 300
    ang = math.radians(angulo_graus)
    ax, ay = cx - meio * math.cos(ang), cy - meio * math.sin(ang)
    bx, by = cx + meio * math.cos(ang), cy + meio * math.sin(ang)
    # coluna e base
    d.rectangle([cx - 9, cy, cx + 9, 380], fill=(169, 127, 46))
    d.rectangle([cx - 9, cy, cx - 2, 380], fill=(217, 180, 92))
    d.rounded_rectangle([cx - 150, 378, cx + 150, 404], 6, fill=(90, 61, 30))
    # travessão
    d.line([(ax, ay), (bx, by)], fill=(232, 200, 119), width=9)
    d.ellipse([cx - 18, cy - 18, cx + 18, cy + 18], fill=(217, 180, 92), outline=(90, 69, 23), width=3)
    for (px, py, rotulo, taxa, cor) in (
            (ax, ay, "A controle", "5,10%", (138, 109, 59)),
            (bx, by, "B tratamento", "5,71%", (46, 107, 79))):
        prato_y = py + 118
        d.line([(px, py), (px - 78, prato_y)], fill=(201, 168, 106), width=2)
        d.line([(px, py), (px + 78, prato_y)], fill=(201, 168, 106), width=2)
        d.line([(px, py), (px, prato_y)], fill=(201, 168, 106), width=2)
        d.ellipse([px - 105, prato_y - 14, px + 105, prato_y + 22], fill=(217, 180, 92),
                  outline=(90, 69, 23), width=3)
        d.ellipse([px - 105, prato_y - 14, px + 105, prato_y + 8], fill=cor)
        tw = d.textlength(taxa, font=fonte(24))
        d.text((px - tw / 2, prato_y - 44), taxa, font=fonte(24), fill=(255, 238, 194))
        tw = d.textlength(rotulo, font=fonte(16))
        d.text((px - tw / 2, prato_y + 30), rotulo, font=fonte(16), fill=(216, 196, 145))
    # pesos de confiança sobre a bancada
    for i, rotulo in enumerate(("IC95", "z", "p", "SRM")):
        x = 596 + i * 56
        d.ellipse([x, 402, x + 48, 450], fill=(217, 180, 92), outline=(90, 69, 23), width=2)
        tw = d.textlength(rotulo, font=fonte(13))
        d.text((x + 24 - tw / 2, 418), rotulo, font=fonte(13), fill=(51, 39, 12))
    d.text((36, 420), "diferença +0,61 p.p. · p=0,0369", font=fonte(17), fill=(240, 226, 196))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    cena(5.5).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = [cena(-7 + 12.5 * (0.5 - 0.5 * math.cos(math.pi * i / 11))) for i in range(12)]
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
