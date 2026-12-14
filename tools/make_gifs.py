#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) com PIL.

Desenha o caderno pautado de argolas do ARA 453: mesa de madeira, folha
pautada, margem vermelha, argolas, adesivos de status e anotações de
caneta vermelha. Sem fontes externas: usa as fontes DejaVu do sistema,
com reserva para a fonte padrão do PIL.
"""
import pathlib

from PIL import Image, ImageDraw, ImageFont

ROOT = pathlib.Path(__file__).resolve().parent.parent
W, H = 820, 460

DESK = (122, 92, 62)
PAPER = (253, 252, 244)
RULE = (185, 207, 232)
MARGIN = (214, 69, 65)
INK = (30, 58, 138)
RED = (185, 28, 28)
TEXT = (43, 50, 69)
GRAY = (91, 100, 120)


def font(size, bold=False):
    names = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
    ]
    for name in names:
        try:
            return ImageFont.truetype(name, size)
        except OSError:
            continue
    return ImageFont.load_default()


def sticker(img, xy, text, fill, angle):
    pad = 12
    tmp = Image.new("RGBA", (260, 56), (0, 0, 0, 0))
    d = ImageDraw.Draw(tmp)
    f = font(19, bold=True)
    tw = d.textlength(text, font=f)
    w = int(tw + pad * 2)
    d.rounded_rectangle([2, 6, w, 48], radius=21, fill=fill + (255,),
                        outline=(255, 255, 255, 255), width=3)
    d.text((pad, 15), text, font=f, fill=(255, 255, 255, 255))
    tmp = tmp.crop((0, 0, w + 4, 56)).rotate(angle, expand=True,
                                              resample=Image.BICUBIC)
    img.paste(tmp, xy, tmp)


def page(step):
    img = Image.new("RGB", (W, H), DESK)
    d = ImageDraw.Draw(img)
    for x in range(0, W, 90):
        d.line([(x, 0), (x - 30, H)], fill=(110, 82, 54), width=2)
    d.rounded_rectangle([46, 18, 786, 442], radius=8, fill=PAPER)
    for y in range(58, 442, 31):
        d.line([(46, y), (786, y)], fill=RULE, width=1)
    d.line([(128, 18), (128, 442)], fill=MARGIN, width=2)
    d.line([(133, 18), (133, 442)], fill=(232, 150, 148), width=1)
    for y in range(56, 442, 42):
        d.ellipse([104, y - 7, 118, y + 7], fill=DESK)
        d.ellipse([52, y - 12, 112, y + 12], outline=(139, 149, 161), width=5)

    d.text((152, 34), "Caderno ★ ARA 453", font=font(38, bold=True), fill=INK)
    d.text((154, 82), "cada decisão, na sua página", font=font(20), fill=RED)

    rows = [
        ("0001", "Usar PostgreSQL", "aceita", (22, 163, 74)),
        ("0002", "Monolito modular", "substituída → 0005", (107, 114, 128)),
        ("0003", "Cache em memória", "proposta", (217, 119, 6)),
        ("0005", "Serviços por domínio", "aceita", (22, 163, 74)),
        ("0005", "Fila de mensagens", "aceita", (22, 163, 74)),
        ("0006", "Feature flags", "em revisão?", RED),
    ]
    y = 126
    for i, (num, title, status, color) in enumerate(rows):
        if i < step:
            d.text((152, y), num, font=font(19, bold=True), fill=RED)
            d.text((212, y), title, font=font(19), fill=TEXT)
            d.text((520, y), "[" + status + "]", font=font(17), fill=color)
        y += 31

    if step >= 7:
        sticker(img, (150, 322), "nota 72/100", INK, 2)
        sticker(img, (330, 326), "6 páginas", (22, 163, 74), -2)
        sticker(img, (500, 320), "próxima: 0007", (217, 119, 6), 3)
    if step >= 8:
        d = ImageDraw.Draw(img)
        d.text((152, 382), "✎ 0005 duplicado · falta o 0004 · 0003 sem consequências",
               font=font(17), fill=RED)
        d.text((152, 410), "100% local · 127.0.0.1:4530 · nada sai desta máquina",
               font=font(15), fill=GRAY)
    return img


def main():
    assets = ROOT / "assets"
    assets.mkdir(exist_ok=True)
    page(8).save(assets / "print.png")
    frames = [page(s) for s in range(0, 9)]
    frames += [page(8)] * 5  # segura o quadro final
    frames[0].save(assets / "demo.gif", save_all=True,
                   append_images=frames[1:], duration=420, loop=0)
    print("print.png e demo.gif gerados em", assets)


if __name__ == "__main__":
    main()
