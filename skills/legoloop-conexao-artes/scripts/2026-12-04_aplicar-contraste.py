#!/usr/bin/env python3
"""Troca as cores de texto pelos tokens de alto contraste (≥ 8:1 em fundo escuro), só nas camadas de texto, no próprio PSD e na spec.
Uso: python aplicar-contraste.py <arte.psd> [spec.json]"""
import json, sys, os, subprocess, shutil
def achar_cli():
    if os.environ.get('PHOTOCRAFT_CLI'): return os.environ['PHOTOCRAFT_CLI']
    w = shutil.which('photocraft-cli') or shutil.which('photocraft-cli.exe')
    if w: return w
    win = r'C:\Program Files\ArtCraft\PhotoCraft\photocraft-cli.exe'
    return win if os.path.exists(win) else os.path.expanduser('~/pc/x/photocraft-0.23.1-linux-x86_64/bin/photocraft-cli')
CLI = achar_cli()
MAPA = {'#94A3B8': '#DCE3EC', '#C9A655': '#D9BC6E', '#393939': '#B4BCC8'}
psd = sys.argv[1]
info = json.loads(subprocess.run([CLI, 'info', psd], capture_output=True, text=True).stdout)
def achata(ls):
    for l in ls:
        yield l; yield from achata(l.get('children') or [])
tipos = [l for l in achata(info['layers']) if l['kind'] == 'Type']
cmds = []
for l in tipos: cmds += ['--cmd', 'layer.select', '--params', json.dumps({'layer': l['id']}), '--cmd', 'type.info', '--params', '{}']
tis = [json.loads(x)['result'] for x in subprocess.run([CLI, 'run', psd] + cmds, capture_output=True, text=True).stdout.splitlines() if x.startswith('{') and '"type.info"' in x]
edits = []; log = []
for l, ti in zip(tipos, tis):
    for rn in ti['runs']:
        h = '#%02X%02X%02X' % tuple(round(v * 255) for v in rn['style']['color']['c'][:3])
        if h in MAPA:
            edits += ['--cmd', 'layer.select', '--params', json.dumps({'layer': l['id']}), '--cmd', 'type.setStyle', '--params', json.dumps({'range': [rn['start'], rn['end']], 'color': MAPA[h]})]
            log.append(f"{l['name']} [{rn['start']}:{rn['end']}] {h} → {MAPA[h]}")
if edits:
    r = subprocess.run([CLI, 'run', psd] + edits + ['--out', psd, '--in-place'], capture_output=True, text=True); print('codigo', r.returncode)
print('\n'.join(log))
if len(sys.argv) > 2:
    s = open(sys.argv[2], encoding='utf-8').read()
    for a, b in MAPA.items(): s = s.replace(f'"{a}"', f'"{b}"')
    open(sys.argv[2], 'w', encoding='utf-8').write(s)
