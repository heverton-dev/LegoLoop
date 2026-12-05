#!/usr/bin/env python3
"""Gera a spec de PSD de um combo a partir da planilha (determinístico: mesmos dados → mesma arte).
Uso: python gerar-spec-combo.py <planilha.xlsx> <numero 1-8> <preco|beneficio> <saida.json>"""
import sys, os, json, re, openpyxl
from PIL import ImageFont
X, num, versao, out = sys.argv[1], int(sys.argv[2]), sys.argv[3], sys.argv[4]
def achar_fontes():
    if os.environ.get('ESTEIRA_FONTES'): return os.environ['ESTEIRA_FONTES']
    win = r'F:\03--campanhas-e-design\00--skill-esteira-artes\fontes'
    if os.path.isdir(win): return win
    return os.path.expanduser('~/.fonts')
_FDIR = achar_fontes()
FT = {'r': os.path.join(_FDIR, 'Roboto[wdth,wght].ttf'), 'm': os.path.join(_FDIR, 'JetBrainsMono[wght].ttf')}
def largura(txt, size, peso=400, fam='r', track=0):
    f = ImageFont.truetype(FT[fam], size)
    try: f.set_variation_by_axes([peso, 100] if fam == 'r' else [peso])
    except Exception: pass
    return f.getlength(txt) + track / 1000 * size * len(txt)
ws = openpyxl.load_workbook(X, data_only=True).active
lin = [r for r in ws.iter_rows(values_only=True) if r[0] == f'#{num}'][0]
_, scan, impl, comp, inlego, sg, preco, bonus, pagto, presente = lin
fam, qtd = ('implantes', impl) if impl else ('componentes', comp)
W, H, M, UTIL = 1080, 1920, 96, 888
NN = f'{num:02d}'
pr = f'{int(preco):,}'.replace(',', '.')
cartao = '18x no cartão' in (pagto or '')
L = []; add = lambda nome, cmd, params, **kw: L.append(dict(nome=nome, cmd=cmd, params=params, **kw))
P = '../02-key-visual/'
# fundo, textura, luz
add('01_FUNDO', 'gradient.fill.create', {'from': [540, 0], 'to': [540, H], 'style': 'linear', 'stops': [[0, '#0A3A7A'], [1, '#0D0D0D']], 'dither': True})
add('01_MARCA-DAGUA', 'file.placeEmbedded', {'path': P + 'produtos/2026-12-04_simbolo-conexao.png', 'scale': 591.6, 'fit': False, 'smartObject': True, 'center': [1180.5, 825.5]}, depois=[{'cmd': 'edit.transform', 'params': {'rotate': -9.1, 'reference': 'center'}}], props={'opacity': 0.039})  # AC-052: de filete a filete, −9,1°
add('01_TEXTURA-GRAO', 'file.placeEmbedded', {'path': P + 'elementos/2026-12-04_textura-grao.png', 'scale': 100, 'fit': False, 'smartObject': True, 'center': [540, 960]})
add('02_LUZ-AZUL', 'file.placeEmbedded', {'path': P + 'elementos/2026-12-04_luz-azul-suave.png', 'scale': 164.0, 'fit': False, 'smartObject': True, 'center': [610, 640]}, depois=[{'cmd': 'filter.blur.gaussianBlur', 'params': {'radius': 30}}], props={'opacity': 0.7})
def sombra(nome, cx, cy, w, op=0.58):
    add(nome, 'file.placeEmbedded', {'path': P + 'elementos/2026-12-04_sombra-contato.png', 'scale': round(w / 540 * 100, 2), 'fit': False, 'smartObject': True, 'center': [cx, cy]}, depois=[{'cmd': 'filter.blur.gaussianBlur', 'params': {'radius': 7}}], props={'opacity': op, 'blend': 'Multiply'})
def prod(nome, arq, largura_px, larg_orig, cx, cy):
    add(nome, 'file.placeEmbedded', {'path': P + 'produtos/' + arq, 'scale': round(largura_px / larg_orig * 100, 4), 'fit': False, 'smartObject': True, 'center': [cx, cy]})
# plano de fundo: kits simétricos (AC-041)
sombra('03_SOMBRA-STARTGUIDE', 300, 656, 500, 0.5); prod('03_KIT-STARTGUIDE', '2026-12-04_kit-startguide-angulado.png', 520, 3711, 300, 496.5)
sombra('03_SOMBRA-INLEGO', 780, 656, 500, 0.5); prod('03_KIT-INLEGO', '2026-12-04_kit-inlego-angulado.png', 520, 1557, 780, 456.5)
# herói
sombra('03_SOMBRA-SCANNER', 612, 984, 560, 0.62); prod('03_KEY-VISUAL_RAPID3', '2026-12-04_scanner-aidite-rapid3.png', 1190, 2980, 805, 755)
# primeiro plano: família (AC-045/046)
if fam == 'implantes':
    sombra('03_SOMBRA-IMPLANTE-TRAS', 285, 940, 108, 0.55); prod('03_IMPLANTE-TRAS', '2026-12-04_implante-flex-gold-dir.png', 84, 808, 285, 826)
    sombra('03_SOMBRA-IMPLANTE-FRENTE', 134, 1012, 168, 0.7); prod('03_IMPLANTE-FRENTE', '2026-12-04_implante-flex-gold-esq.png', 124, 808, 134, 850)
else:
    from PIL import Image as _I
    def prod_h(nome, arq, alt, cx, cy):
        w0, h0 = _I.open(os.path.join(os.path.dirname(os.path.abspath(out)), P, 'produtos', arq)).size
        add(nome, 'file.placeEmbedded', {'path': P + 'produtos/' + arq, 'scale': round(alt / h0 * 100, 4), 'fit': False, 'smartObject': True, 'center': [cx, cy]})
    # mesmo arranjo dos implantes (AC-045/046): Ti-Base L na frente, Ti-Base S atrás
    sombra('03_SOMBRA-COMPONENTE-TRAS', 285, 940, 108, 0.55); prod_h('03_COMPONENTE-TRAS', '2026-12-04_componente-tibase-2.png', 228, 285, 826)
    sombra('03_SOMBRA-COMPONENTE-FRENTE', 134, 1012, 168, 0.7); prod_h('03_COMPONENTE-FRENTE', '2026-12-04_componente-tibase-4.png', 300, 134, 860)
# cabeçalho
add('06_LOGO-CONEXAO', 'file.placeEmbedded', {'path': P + 'produtos/2026-12-04_logo-horizontal-negativo.png', 'scale': round(280 / 3344 * 100, 4), 'fit': False, 'smartObject': True, 'center': [236, 146]})
T = lambda nome, x, y, txt, size, peso, cor, fam_='r', align='left', track=0, **k: add(nome, 'type.create', dict(x=x, y=y, text=txt, name=nome, align=align, font='Roboto' if fam_ == 'r' else 'JetBrains Mono', weight=peso, size=size, color=cor, tracking=track, **k))
T('05_COMBO-LABEL', W - M, 130, 'COMBOS' if versao == 'capa' else 'COMBO', 18, 500, '#FFFFFF', 'm', 'right', 240)
T('05_COMBO-NUMERO', W - M, 198, '8' if versao == 'capa' else NN, 72, 800, '#FFFFFF', 'r', 'right', -10)
runs = []
if versao == 'capa':
    t1, t2, kw = 'Seu fluxo digital completo,', 'do escaneamento ao implante.', ['escaneamento', 'implante']
elif versao == 'preco':
    t1, t2, kw = 'Seu fluxo digital completo,', 'pronto para começar.', ['fluxo digital']
else:
    t1, t2, kw = 'Do escaneamento ao implante,', 'tudo em um só combo.', ['escaneamento', 'implante']
# AC-042: mede e reduz o corpo até sobrar ≥ 8%
corpo = 62
TODOS = [('Seu fluxo digital completo,', ['fluxo digital']), ('pronto para começar.', []), ('Do escaneamento ao implante,', ['escaneamento', 'implante']), ('tudo em um só combo.', []), ('do escaneamento ao implante.', ['escaneamento', 'implante'])]
def larg_titulo(linha, kws, c):
    total, resto = 0, linha
    for k in kws:
        a, _, resto = resto.partition(k); total += largura(a, c, 300) + largura(k, c, 700)
    return total + largura(resto, c, 300)
while max(larg_titulo(t, k, corpo) for t, k in TODOS) * 1.03 > UTIL * 0.92: corpo -= 1   # mesmo corpo nas duas versões (AC-042 + série coerente)
texto = t1 + '\r' + t2
runs = [{'range': [0, len(texto)], 'weight': 300, 'color': '#DCE3EC'}] + [{'range': [texto.index(k), texto.index(k) + len(k)], 'weight': 700, 'color': '#FFFFFF'} for k in kw]
T('04_TITULO', M, 1131 if versao == 'preco' else 1143, texto, corpo, 300, '#DCE3EC', track=-5, leading=round(corpo * 1.12))
y = 1200
if versao == 'capa':
    vals = [r[6] for r in ws.iter_rows(values_only=True) if isinstance(r[6], (int, float))]
    mn = f'{int(min(vals)):,}'.replace(',', '.')
    T('05_CAPA-SUBTITULO', M, 1282, f'{len(vals)} combos com o scanner Aidite Rapid 3', 40, 500, '#FFFFFF')
    T('05_CAPA-ASSINATURA', M, 1330, 'DO ESCANEAMENTO AO IMPLANTE', 18, 500, '#DCE3EC', 'm', track=180)
    tot = largura('R$', 30, 500) + 8 + largura(mn, 96, 800, track=-20) + largura(',00', 34, 700)
    x0 = W - M - tot   # capa: preço alinhado à direita, equilibra o título à esquerda (AC-053)
    T('05_PRECO-APARTIR', W - M, 1420, 'a partir de', 24, 400, '#DCE3EC', align='right')
    T('05_PRECO-MOEDA', round(x0), 1472, 'R$', 30, 500, '#FFFFFF')
    xn = x0 + largura('R$', 30, 500) + 8
    T('05_PRECO-VALOR', round(xn), 1506, mn, 96, 800, '#FFFFFF', track=-20)
    T('05_PRECO-CENTAVOS', round(xn + largura(mn, 96, 800, track=-20)), 1472, ',00', 34, 700, '#FFFFFF')
    bonus = None; yb = 0
elif versao == 'preco':
    T('05_ITENS', M, 1257, f'Rapid 3 · {qtd} {fam} · Kit inLego · Kit Start Guide', 20, 400, '#DCE3EC', 'm', track=40)
    T('05_PRECO-MOEDA', M, 1372, 'R$', 30, 500, '#FFFFFF')
    xn = M + largura('R$', 30, 500) + 8
    T('05_PRECO-VALOR', round(xn), 1406, pr, 96, 800, '#FFFFFF', track=-20)
    T('05_PRECO-CENTAVOS', round(xn + largura(pr, 96, 800, track=-20)), 1372, ',00', 34, 700, '#FFFFFF')
    if cartao:
        T('05_PAGAMENTO-1', W - M, 1372, 'em até 18x no cartão', 22, 400, '#DCE3EC', align='right'); T('05_PAGAMENTO-2', W - M, 1402, 'ou 10x no boleto', 22, 400, '#DCE3EC', align='right')
    else:
        T('05_PAGAMENTO-1', W - M, 1402, 'em até 10x no boleto', 22, 400, '#DCE3EC', align='right')
    yb = 1472
else:
    for i, txt in enumerate([' Diagnóstico digital com o Rapid 3', f' {qtd} {fam} para a sua rotina', ' Kits inLego e Start Guide inclusos']):
        n = f'0{i + 1} '; s = n + txt
        T(f'05_BENEFICIO-0{i + 1}', M, 1276 + 38 * i, s, 21, 400, '#DCE3EC', 'm', track=40)
        L[-1]['runs'] = [{'range': [0, 2], 'weight': 700, 'color': '#FFFFFF'}]
    T('05_PAGAMENTO-1', M, 1432, 'Condições especiais de pagamento', 40, 500, '#FFFFFF')
    yb = 1492
if bonus:
    lab, val = 'BÔNUS · 10 PRIMEIROS', 'Dongle Exoplan + 1ª anuidade'
    wl, wv = largura(lab, 16, 700, 'm', 180), largura(val, 22, 500)
    add('07_SELO-CONTORNO', 'shape.create', {'kind': 'roundedRect', 'rect': [M, yb, round(26 + wl + 16 + wv + 26), 52], 'radii': 26, 'fill': None, 'stroke': {'width': 1.5, 'color': '#DCE3EC', 'opacity': 55}, 'name': '07_SELO-CONTORNO'})
    T('05_SELO-ROTULO', M + 26, yb + 32, lab, 16, 700, '#DCE3EC', 'm', track=180)
    T('05_SELO-TEXTO', round(M + 26 + wl + 16), yb + 34, val, 22, 500, '#FFFFFF')
    yi = yb + 52 + 36
else:
    yi = 1560
yi = max(yi, 1560)
if versao != 'capa': T('05_INDICACAO', M + 4, yi, f'Indicou, ganhou: {presente} para quem indicou.', 21, 400, '#DCE3EC')
yc = 1640   # CTA ancorado (AC-050)
cta = 'FALE COM SEU CONSULTOR CONEXÃO'; wc = largura(cta, 17, 700, 'm', 200)
add('07_CTA-PILULA', 'shape.create', {'kind': 'roundedRect', 'rect': [M, yc, round(wc + 68), 60], 'radii': 30, 'fill': '#D9BC6E', 'name': '07_CTA-PILULA'})
T('05_CTA-TEXTO', M + 34, yc + 36, cta, 17, 700, '#0B1B3A', 'm', track=200)
T('05_ASSINATURA', W - M, yc + 37, 'COMBO FLUXO DIGITAL' if versao == 'capa' else 'DO ESCANEAMENTO AO IMPLANTE', 15, 500, '#DCE3EC', 'm', 'right', 200)
# legal (AC-033: #393939) e filete
disc = 'Imagens meramente ilustrativas. Válido em dezembro de 2026 ou enquanto durarem os estoques.'
T('08_LEGAL-DISCLAIMER', 540, 1812, disc, 16, 400, '#393939', align='center')
cop = '© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.'; dat = 'dez • 2026'
wcop, wdat = largura(cop, 16, 300), largura(dat, 16, 400); x0 = 540 - (wcop + wdat + 24) / 2
T('08_LEGAL-DATA', round(x0 + wdat), 1836, dat, 16, 400, '#393939', align='right')
T('08_LEGAL-COPYRIGHT', round(x0 + wdat + 24), 1836, cop, 16, 300, '#393939', italic=True)
add('07_FILETE-TOPO', 'shape.create', {'kind': 'rect', 'rect': [0, 0, 1080, 9], 'fill': {'gradient': {'stops': [[0, '#A8873A'], [0.4, '#E8D48B'], [0.7, '#A8873A'], [1, '#C9A655']], 'angle': 0, 'style': 'linear'}}, 'name': '07_FILETE-TOPO'})
add('07_FILETE-DOURADO', 'shape.create', {'kind': 'rect', 'rect': [0, 1901, 1080, 19], 'fill': {'gradient': {'stops': [[0, '#A8873A'], [0.4, '#E8D48B'], [0.7, '#A8873A'], [1, '#C9A655']], 'angle': 0, 'style': 'linear'}}, 'name': '07_FILETE-DOURADO'})
pos = [{'camada': '04_TITULO', 'runs': runs}] + [{'camada': c['nome'], 'runs': c.pop('runs')} for c in L if 'runs' in c]
pos.append({'camada': '08_LEGAL-COPYRIGHT', 'runs': [{'italic': True, 'weight': 300}]})
spec = {'peca': f'Combo {NN} · {versao} · 1080×1920', 'fonte_dados': {'planilha': os.path.basename(X), 'linha': list(map(lambda v: v if v is None or isinstance(v, (int, float, str)) else str(v), lin))},
        'documento': {'width': W, 'height': H, 'background': '#0D0D0D', 'name': f'2026-12-04_combo{NN}-{versao}-story', 'resolution': 72}, 'camadas': L, 'pos_texto': pos,
        'grupos': [{'nome': '08_LEGAL', 'camadas': ['08_LEGAL-DISCLAIMER', '08_LEGAL-DATA', '08_LEGAL-COPYRIGHT']}]}
json.dump(spec, open(out, 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
print('ok', out, 'corpo do título', corpo)
