#!/usr/bin/env python3
"""Desdobra uma spec 9:16 de combo para 4:5 ou 1:1 (determinístico). Uso: python desdobrar-formato.py <spec-story.json> <feed|quadrado> <saida.json>"""
import json, sys, copy
src, fmt, out = sys.argv[1:4]
F = {'feed': dict(H=1350, k=0.86, yg=370, t=0.82, yt=736, M=96, logo=230, top=64, num=60, card_h=175),
     'quadrado': dict(H=1080, k=0.78, yg=302, t=0.72, yt=612, M=96, logo=205, top=54, num=52, card_h=148)}[fmt]
H, k, t, M = F['H'], F['k'], F['t'], F['M']; W = 1080
s = json.load(open(src, encoding='utf-8')); s = copy.deepcopy(s)
s['documento'].update(height=H, name=s['documento']['name'].replace('-story', f'-{fmt}')); s['peca'] = s['peca'].replace('1080×1920', f'1080×{H}')
py = lambda y: F['yt'] + (y - 1088) * t
px = lambda x, al='left': (W - M - (984 - x) * t) if al == 'right' else (M + (x - 96) * t)
for c in s['camadas']:
    n, p = c['nome'], c['params']
    if n == '01_FUNDO': p.update({'from': [540, 0], 'to': [540, H]})
    elif n == '01_TEXTURA-GRAO': p['center'] = [540, H / 2]
    elif n == '01_MARCA-DAGUA': p.update(scale=round(591.6 * H / 1920, 2), center=[1180.5, round(825.5 * H / 1920, 1)])
    elif n.startswith(('02_', '03_')):
        cx, cy = p['center']; p['center'] = [round(540 + (cx - 540) * k, 1), round(F['yg'] + (cy - 258) * k, 1)]; p['scale'] = round(p['scale'] * k, 4)
    elif n == '06_LOGO-CONEXAO': p.update(scale=round(F['logo'] / 3344 * 100, 4), center=[M + F['logo'] / 2, F['top'] + F['logo'] * 815 / 3344 / 2])
    elif n == '05_COMBO-LABEL': p.update(x=W - M, y=F['top'] + 14, size=16)
    elif n == '05_COMBO-NUMERO': p.update(x=W - M, y=F['top'] + 14 + F['num'] * 0.95, size=F['num'])
    elif n == '07_FILETE-TOPO': p['rect'] = [0, 0, W, round(9 * H / 1920)]
    elif n == '07_FILETE-DOURADO': fb = round(19 * H / 1920); p['rect'] = [0, H - fb, W, fb]
    elif n == '08_LEGAL-DISCLAIMER': p['y'] = H - 70
    elif n in ('08_LEGAL-DATA', '08_LEGAL-COPYRIGHT'): p['y'] = H - 46
    elif c['cmd'] == 'type.create':
        p['x'] = round(px(p['x'], p.get('align', 'left'))); p['y'] = round(py(p['y'])); p['size'] = round(p['size'] * t, 1)
        if 'leading' in p: p['leading'] = round(p['leading'] * t, 1)
    elif c['cmd'] == 'shape.create' and 'rect' in p:
        x, y, w, h = p['rect']; p['rect'] = [round(px(x)), round(py(y)), round(w * t), round(h * t)]
        if 'radii' in p: p['radii'] = round(p['radii'] * t, 1)
json.dump(s, open(out, 'w', encoding='utf-8'), ensure_ascii=False, indent=2); print('ok', out)
