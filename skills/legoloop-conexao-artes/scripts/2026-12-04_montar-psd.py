#!/usr/bin/env python3
"""Monta um PSD em camadas a partir de uma especificação JSON (determinístico).
Uso: python montar-psd.py <spec.json> <saida.psd> [--cli caminho/photocraft-cli] [--png previa.png]
A especificação lista o documento e as camadas na ordem de baixo para cima. Caminhos relativos partem da pasta da spec."""
import json, sys, os, subprocess, argparse, shutil
def achar_cli():
    if os.environ.get('PHOTOCRAFT_CLI'): return os.environ['PHOTOCRAFT_CLI']
    w = shutil.which('photocraft-cli') or shutil.which('photocraft-cli.exe')
    if w: return w
    win = r'C:\Program Files\ArtCraft\PhotoCraft\photocraft-cli.exe'
    if os.path.exists(win): return win
    return os.path.expanduser('~/pc/x/photocraft-0.23.1-linux-x86_64/bin/photocraft-cli')
ap = argparse.ArgumentParser(); ap.add_argument('spec'); ap.add_argument('out')
ap.add_argument('--cli', default=achar_cli())
ap.add_argument('--png'); a = ap.parse_args()
spec = json.load(open(a.spec, encoding='utf-8')); base = os.path.dirname(os.path.abspath(a.spec))
args = [a.cli, 'run', '--new', json.dumps(spec['documento'])]
for c in spec['camadas']:
    p = dict(c['params'])
    if 'path' in p and not os.path.isabs(p['path']): p['path'] = os.path.normpath(os.path.join(base, p['path']))
    args += ['--cmd', c['cmd'], '--params', json.dumps(p, ensure_ascii=False)]
    for d in c.get('depois', []): args += ['--cmd', d['cmd'], '--params', json.dumps(d['params'])]
    props = {'name': c['nome']}; props.update(c.get('props', {}))
    if c['cmd'] != 'type.create' or c.get('props'):
        args += ['--cmd', 'layer.setProps', '--params', json.dumps(props, ensure_ascii=False)]
for t in spec.get('pos_texto', []):
    args += ['--cmd', 'layer.select', '--params', json.dumps({'name': t['camada']})]
    for run in t['runs']:
        st = dict(run); args += ['--cmd', 'type.setStyle', '--params', json.dumps(st, ensure_ascii=False)]
for g in spec.get('grupos', []):
    for i, n in enumerate(g['camadas']): args += ['--cmd', 'layer.select', '--params', json.dumps({'name': n, 'mode': 'replace' if i == 0 else 'add'})]
    args += ['--cmd', 'layer.groupLayers', '--params', json.dumps({'name': g['nome']})]
args += ['--out', a.out]
r = subprocess.run(args, capture_output=True, text=True)
log = r.stdout + r.stderr
open(os.path.splitext(a.out)[0] + '.log', 'w', encoding='utf-8').write(log)
avisos = [l for l in log.splitlines() if 'warning' in l.lower() or 'error' in l.lower()]
print('codigo', r.returncode, '| avisos', len(avisos)); [print(' ', l[:200]) for l in avisos[:20]]
if r.returncode == 0 and a.png:
    subprocess.run([a.cli, 'convert', a.out, a.png], capture_output=True)
sys.exit(r.returncode)
