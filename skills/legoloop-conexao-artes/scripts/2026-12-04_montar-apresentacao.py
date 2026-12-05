#!/usr/bin/env python3
"""Etapa final · Apresentação para aprovação da diretoria (PDF diagramado, A4 paisagem).
Uso: python montar-apresentacao.py <pasta-do-projeto>"""
import sys, os, glob
from PIL import Image, ImageDraw, ImageFont
N = sys.argv[1]; W, H = 2480, 1754; NAVY = (11, 27, 58); TXT = (13, 13, 13); SEC = (51, 65, 85); GOLD = (201, 166, 85)
R = lambda s, w=400: (lambda f: (f.set_variation_by_axes([w, 100]), f)[1])(ImageFont.truetype(os.path.join(os.environ.get('ESTEIRA_FONTES', os.path.expanduser('~/.fonts')), 'Roboto[wdth,wght].ttf'), s))
Mo = lambda s: ImageFont.truetype(os.path.join(os.environ.get('ESTEIRA_FONTES', os.path.expanduser('~/.fonts')), 'JetBrainsMono[wght].ttf'), s)
def pagina(titulo, n):
    p = Image.new('RGB', (W, H), (248, 250, 252)); d = ImageDraw.Draw(p)
    d.rectangle((0, 0, W, 14), fill=GOLD); d.rectangle((0, H - 22, W, H), fill=GOLD)
    d.text((140, 110), 'COMBO FLUXO DIGITAL · APRESENTAÇÃO PARA APROVAÇÃO', font=Mo(26), fill=SEC); d.text((W - 140, 110), f'{n:02d}', font=Mo(26), fill=SEC, anchor='ra')
    d.text((140, 170), titulo, font=R(72, 300), fill=TXT); d.line((140, 290, W - 140, 290), fill=(216, 220, 227), width=2); return p, d
def bloco(d, x, y, rot, txt, w=1000, size=34):
    d.text((x, y), rot.upper(), font=Mo(22), fill=SEC); y += 44
    for par in txt.split('\n'):
        linha = ''
        for pal in par.split(' '):
            t = (linha + ' ' + pal).strip()
            if d.textlength(t, font=R(size)) > w: d.text((x, y), linha, font=R(size), fill=TXT); y += size * 1.45; linha = pal
            else: linha = t
        d.text((x, y), linha, font=R(size), fill=TXT); y += size * 1.45
    return y + 30
st = lambda f, h: (lambda i: i.resize((round(i.width * h / i.height), h), Image.LANCZOS))(Image.open(f).convert('RGB'))
X = os.path.join(N, '05-exportacao', 'whatsapp-story'); capa = os.path.join(X, '2026-12-04_capa-campanha-story.jpg')
pags = []
# 1 · abertura
p = Image.new('RGB', (W, H), NAVY); d = ImageDraw.Draw(p); d.rectangle((0, 0, W, 14), fill=GOLD); d.rectangle((0, H - 22, W, H), fill=GOLD)
d.text((160, 520), 'COMBO FLUXO DIGITAL', font=Mo(34), fill=(220, 227, 236)); d.text((160, 600), 'Do escaneamento', font=R(130, 300), fill='white'); d.text((160, 760), 'ao implante.', font=R(130, 700), fill='white')
d.text((160, 1000), 'Campanha de 8 combos com o scanner Aidite Rapid 3 · capa + 16 peças', font=R(40), fill=(220, 227, 236)); d.text((160, 1070), 'Apresentação para aprovação da diretoria · dezembro de 2026', font=R(34), fill=(220, 227, 236))
c = st(capa, 1350); p.paste(c, (W - 160 - c.width, 200)); pags.append(p)
# 2 · conceito e copies
p, d = pagina('A campanha', 2)
y = bloco(d, 140, 350, 'Nome', 'Combo Fluxo Digital')
y = bloco(d, 140, y, 'Assinatura', 'Do escaneamento ao implante.')
y = bloco(d, 140, y, 'Copy-mãe (capa)', 'Seu fluxo digital completo, do escaneamento ao implante. 8 combos com o scanner Aidite Rapid 3, a partir de R$ 39.990,00.')
y = bloco(d, 140, y, 'Formatos', '9:16 (WhatsApp e stories, principal) · 4:5 (feed) · 1:1 (feed e LinkedIn)')
y2 = bloco(d, 1300, 350, 'Versão com preço · copy 1', 'Seu fluxo digital completo, pronto para começar.\nComunica a CONDIÇÃO: preço do combo, parcelamento (até 18x no cartão ou 10x no boleto), bônus para os 10 primeiros e presente por indicação. Para quem já decidiu e compara valores.', 1040)
y2 = bloco(d, 1300, y2, 'Versão sem preço · copy 2', 'Do escaneamento ao implante, tudo em um só combo.\nComunica o BENEFÍCIO: o que o combo resolve na rotina (diagnóstico digital, implantes ou componentes, kits). Para abrir conversa; o consultor apresenta a condição.', 1040)
bloco(d, 1300, y2, 'Padrões aplicados', 'Azul domina, dourado só no botão e nos filetes · texto com contraste ≥ 8:1 · produtos oficiais da biblioteca, sem alteração · marca-d\'água do símbolo · rodapé legal discreto.', 1040, 30)
pags.append(p)
# 3 e 4 · peças
for n, (tit, chave) in enumerate((('Peças com preço · 8 combos', 'preco'), ('Peças sem preço · 8 combos', 'beneficio')), 3):
    p, d = pagina(tit, n); fs = sorted(glob.glob(os.path.join(X, f'*combo0*-{chave}-story.jpg')))
    for i, f in enumerate(fs):
        t = st(f, 580); xx = 140 + (i % 4) * (t.width + 260); yy = 330 + (i // 4) * 650
        p.paste(t, (xx, yy)); d.text((xx + t.width + 24, yy + 20), f'COMBO {i + 1:02d}', font=Mo(26), fill=SEC)
    pags.append(p)
# 5 · formatos (9:16 · 4:5 · 1:1)
p, d = pagina('Formatos · 9:16 · 4:5 · 1:1', 5); A = os.path.join(N, '07-entrega', '03-alta-resolucao')
for r, (rot, base) in enumerate((('Capa da campanha', 'capa-campanha'), ('Combo 01 · com preço', 'combo01-preco'))):
    yy = 340 + r * 680; d.text((140, yy), rot.upper(), font=Mo(24), fill=SEC); xx = 140
    for fmt, lab in (('story', '9:16 · WhatsApp e stories'), ('feed', '4:5 · Instagram feed'), ('quadrado', '1:1 · feed e LinkedIn')):
        t = st(os.path.join(A, f'2026-12-04_{base}-{fmt}.png'), 560); p.paste(t, (xx, yy + 50)); d.text((xx, yy + 620), lab, font=R(26), fill=SEC); xx += t.width + 120
pags.append(p)
# 6 · aprovação
p, d = pagina('Aprovação', 6)
y = bloco(d, 140, 350, 'Conferido automaticamente em todas as peças', 'Preços, quantidades, pagamento e bônus gerados direto da planilha · contraste ≥ 8:1 · dourado ≤ 5% · sem palavra isolada em título · produto idêntico ao arquivo oficial · rodapé legal e validade.', 2100)
y = bloco(d, 140, y, 'Pendências antes de publicar', 'Logo Aidite em versão provisória (pedir vetor e versão negativa ao parceiro) · foto do Rapid 3 do site do parceiro (pedir arquivo em alta) · aprovação do parceiro para uso de marca e imagem.', 2100)
for i, rot in enumerate(('Diretoria', 'Marketing', 'Comercial')):
    xx = 140 + i * 760; d.line((xx, 1450, xx + 640, 1450), fill=TXT, width=2); d.text((xx, 1470), f'{rot} · nome, data e assinatura', font=R(28), fill=SEC)
d.text((140, 1300), '(  ) Aprovado     (  ) Aprovado com ajustes     (  ) Reprovado', font=R(38), fill=TXT)
pags.append(p)
out = os.path.join(N, '07-entrega', '2026-12-04_apresentacao-diretoria.pdf'); os.makedirs(os.path.dirname(out), exist_ok=True)
pags[0].save(out, 'PDF', resolution=300, save_all=True, append_images=pags[1:]); print(out, len(pags), 'páginas', os.path.getsize(out) // 1024, 'KB')
import subprocess; subprocess.run([sys.executable, os.path.join(os.path.dirname(os.path.abspath(__file__)), '2026-12-04_gerar-leia-me.py'), N], stdout=subprocess.DEVNULL)
