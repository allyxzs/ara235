"""Gera print.png e demo.gif do ARA 235 com PIL (azul-noite + laranja)."""
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "assets")
os.makedirs(RAIZ, exist_ok=True)
FUNDO, CARTAO, LARANJA, AMARELO, TEXTO, SUAVE = (
    (7, 13, 31), (23, 37, 84), (255, 122, 26), (255, 209, 102),
    (238, 242, 255), (165, 180, 232))


def fonte(tamanho, negrito=False):
    nome = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
            else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    return ImageFont.truetype(nome, tamanho) if os.path.exists(nome) \
        else ImageFont.load_default()


COLUNAS = [
    ("Pendentes 4", [("MARCAÇÃO", "Linhas da quadra", "Gabi"),
                     ("COZINHA", "Lanche coletivo", "Cida"),
                     ("REGISTRO", "Fotos antes/depois", "sem responsável")]),
    ("Em andamento 1", [("PINTURA", "Fundo azul", "Davi · falta 1")]),
    ("Concluídas 1", [("PREPARAÇÃO", "Lixar as paredes", "Ana")]),
]
MATERIAIS = [("Tinta azul", "6/6", True), ("Rolinhos", "9/12", False),
             ("Fita crepe", "8/8", True), ("Lonas", "2/4", False)]


def cena(progresso=1.0):
    img = Image.new("RGB", (1200, 750), FUNDO)
    d = ImageDraw.Draw(img)
    d.ellipse([820, -320, 1440, 260], fill=(29, 58, 138))
    d.ellipse([-280, 520, 340, 980], fill=(124, 45, 18))
    d.text((48, 36), "ARA 235 · Mutirões Organizados",
           font=fonte(30, True), fill=TEXTO)
    for i, rotulo in enumerate(["Quadro", "Materiais", "Voluntários"]):
        x = 800 + i * 130
        d.rounded_rectangle([x, 30, x + 118, 74], 22,
                            fill=LARANJA if i == 0 else CARTAO)
        d.text((x + 59, 52), rotulo, font=fonte(16, i == 0),
               fill=(42, 18, 0) if i == 0 else SUAVE, anchor="mm")
    d.rounded_rectangle([48, 104, 1152, 252], 28, fill=CARTAO)
    d.text((84, 126), "PINTURA DA QUADRA · PRONTIDÃO", font=fonte(19), fill=SUAVE)
    d.text((84, 150), f"{round(55 * progresso)}%",
           font=fonte(76, True), fill=LARANJA)
    d.rounded_rectangle([420, 196, 1080, 218], 11, fill=(40, 56, 110))
    d.rounded_rectangle([420, 196, 420 + 660 * 0.55 * progresso, 218], 11,
                        fill=LARANJA)
    reveladas = round(5 * progresso)
    conta = 0
    for ci, (titulo, tarefas) in enumerate(COLUNAS):
        x = 48 + ci * 376
        d.rounded_rectangle([x, 280, x + 356, 566], 26, fill=CARTAO)
        d.text((x + 26, 302), titulo, font=fonte(21, True), fill=TEXTO)
        for ti, (papel, nome, quem) in enumerate(tarefas):
            conta += 1
            if conta > reveladas:
                continue
            y = 348 + ti * 70
            d.rounded_rectangle([x + 22, y, x + 334, y + 58], 16,
                                fill=(35, 52, 110))
            d.text((x + 40, y + 8), papel, font=fonte(14, True), fill=AMARELO)
            d.text((x + 40, y + 28), f"{nome} · {quem}",
                   font=fonte(17), fill=TEXTO)
    d.rounded_rectangle([48, 592, 1152, 712], 26, fill=CARTAO)
    for i, (item, qtd, feito) in enumerate(MATERIAIS):
        x = 84 + i * 272
        d.rounded_rectangle([x, 632, x + 34, 666], 9,
                            fill=AMARELO if feito else CARTAO,
                            outline=LARANJA, width=2)
        if feito:
            d.text((x + 17, 649), "✓", font=fonte(22, True),
                   fill=(42, 18, 0), anchor="mm")
        d.text((x + 48, 630), item, font=fonte(19), fill=TEXTO)
        d.text((x + 48, 656), qtd, font=fonte(17, True), fill=AMARELO)
    return img


cena(1.0).save(os.path.join(RAIZ, "print.png"))
quadros = [cena(p / 11) for p in range(12)]
quadros[0].save(os.path.join(RAIZ, "demo.gif"), save_all=True,
                append_images=quadros[1:], duration=140, loop=0)
print("print.png e demo.gif gerados")
