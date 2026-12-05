#!/usr/bin/env python3
"""Absorve na especificação as mudanças de posição/escala que uma pessoa fez no PSD (a partir do diff do comparar-psd.py).
Uso: python absorver-edicao.py <spec.json> <diff.json>  → regrava a spec (cópia .bak ao lado)"""
import json, sys, shutil
sp_p, df_p = sys.argv[1:3]
sp = json.load(open(sp_p, encoding='utf-8')); df = json.load(open(df_p, encoding='utf-8'))
shutil.copyfile(sp_p, sp_p + '.bak')
cam = {c['nome']: c for c in sp['camadas']}; log = []
for m in df['mudancas']:
    c = cam.get(m['camada']); d = m.get('diferencas') or {}
    if not c or 'bounds' not in d or not d['bounds'][0] or not d['bounds'][1]: continue
    (x0, y0, w0, h0), (x1, y1, w1, h1) = d['bounds']
    dx, dy = (x1 + w1 / 2) - (x0 + w0 / 2), (y1 + h1 / 2) - (y0 + h0 / 2); p = c['params']
    if c['cmd'] == 'file.placeEmbedded':
        k = w1 / w0; p['scale'] = round(p['scale'] * k, 4); p['center'] = [round(p['center'][0] + dx, 1), round(p['center'][1] + dy, 1)]
    elif c['cmd'] == 'type.create':
        p['x'] = round(p['x'] + (x1 - x0), 1); p['y'] = round(p['y'] + (y1 - y0), 1)
    elif c['cmd'] == 'shape.create' and 'rect' in p:
        p['rect'] = [x1, y1, w1, h1]
    elif c['cmd'] == 'gradient.fill.create':
        p['from'] = [p['from'][0] + dx, p['from'][1] + dy]; p['to'] = [p['to'][0] + dx, p['to'][1] + dy]
    for k2 in ('opacity', 'blend'):
        if k2 in d: c.setdefault('props', {})[k2] = d[k2][1]
    log.append(f"{m['camada']}: Δcentro=({dx:+.0f},{dy:+.0f}) escala×{w1 / w0:.3f}")
json.dump(sp, open(sp_p, 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
print('\n'.join(log))
