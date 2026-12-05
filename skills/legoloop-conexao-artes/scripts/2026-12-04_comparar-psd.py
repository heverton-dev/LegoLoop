#!/usr/bin/env python3
"""Compara a arte gerada (referência) com a versão editada por uma pessoa e lista cada mudança por camada.
Uso: python comparar-psd.py <gerado.psd> <editado.psd> <saida.json>  (as mudanças viram anticorpos)"""
import json, sys, os, subprocess, tempfile, hashlib, warnings, shutil
from PIL import Image, ImageChops
warnings.filterwarnings('ignore')
def achar_cli():
    if os.environ.get('PHOTOCRAFT_CLI'): return os.environ['PHOTOCRAFT_CLI']
    w = shutil.which('photocraft-cli') or shutil.which('photocraft-cli.exe')
    if w: return w
    win = r'C:\Program Files\ArtCraft\PhotoCraft\photocraft-cli.exe'
    return win if os.path.exists(win) else os.path.expanduser('~/pc/x/photocraft-0.23.1-linux-x86_64/bin/photocraft-cli')
CLI = achar_cli()
run = lambda a: subprocess.run([CLI] + a, capture_output=True, text=True)
def carrega(psd):
    info = json.loads(run(['info', psd]).stdout); camadas = {}
    def achata(ls, pai=None):
        for l in ls:
            l['_grupo'] = pai; yield l
            yield from achata(l.get('children') or [], l['name'])
    info['layers'] = list(achata(info['layers']))
    cmds = []
    for l in info['layers']:
        if l['kind'] == 'Type': cmds += ['--cmd', 'layer.select', '--params', json.dumps({'layer': l['id']}), '--cmd', 'type.info', '--params', '{}']
        if l['kind'] == 'Fill': cmds += ['--cmd', 'layer.select', '--params', json.dumps({'layer': l['id']}), '--cmd', 'gradient.fill.get', '--params', '{}']
        if l['kind'] in ('Pixel', 'Shape', 'Smart Object', 'Fill', 'Type', 'Group'): cmds += ['--cmd', 'layer.select', '--params', json.dumps({'layer': l['id']}), '--cmd', 'layer.layerStyle.get', '--params', '{}']
    res = [json.loads(x) for x in run(['run', psd] + cmds).stdout.splitlines() if x.startswith('{')]
    extra = {}; atual = None
    for r in res:
        if r['command'] == 'layer.select': atual = (r.get('result') or {}).get('selected', [None])[0]
        else: extra.setdefault(atual, {})[r['command']] = r.get('result')
    tmp = tempfile.mkdtemp()
    for i, l in enumerate(info['layers']):
        d = dict(l); d['_pos'] = i; d.update(extra.get(l['id'], {}))
        if l['kind'] == 'Smart Object':
            f = os.path.join(tmp, f"{l['id']}.png"); run(['run', psd, '--cmd', 'layer.select', '--params', json.dumps({'layer': l['id']}), '--cmd', 'layer.smartObjects.exportContents', '--params', json.dumps({'path': f})])
            d['_conteudo'] = hashlib.sha256(Image.open(f).convert('RGBA').tobytes()).hexdigest()[:16] if os.path.exists(f) else None
        camadas.setdefault(l['name'], d)
    png = os.path.join(tmp, 'r.png'); run(['convert', psd, png])
    return info, camadas, png
def estilo(ti):
    if not ti: return None
    return {'texto': ti['text'], 'runs': [{k: r['style'].get(k) for k in ('font_family', 'weight', 'size_pt', 'leading_pt', 'tracking', 'italic', 'caps')} | {'cor': '#%02X%02X%02X' % tuple(round(v * 255) for v in r['style']['color']['c'][:3]), 'intervalo': [r['start'], r['end']]} for r in ti['runs']],
            'alinhamento': [p['style']['align'] for p in ti['paragraphs']], 'transform': ti.get('transform')}
gi, G, gpng = carrega(sys.argv[1]); ei, E, epng = carrega(sys.argv[2])
mud = []
for n in G:
    if n not in E: mud.append({'camada': n, 'tipo': 'removida'})
for n in E:
    if n not in G: mud.append({'camada': n, 'tipo': 'adicionada', 'kind': E[n]['kind'], 'bounds': E[n].get('bounds'), 'texto': (E[n].get('text') or {}).get('text')})
for n in G:
    if n not in E: continue
    g, e = G[n], E[n]; d = {}
    for k in ('kind', 'bounds', 'visible', 'opacity', 'fill', 'blend', 'clipped', '_conteudo', '_grupo'):
        if g.get(k) != e.get(k): d[k] = [g.get(k), e.get(k)]
    if g['kind'] == 'Type':
        sg, se = estilo(g.get('type.info')), estilo(e.get('type.info'))
        if sg != se: d['tipografia'] = {'antes': sg, 'depois': se}
    for k in ('gradient.fill.get', 'layer.layerStyle.get'):
        if g.get(k) != e.get(k): d[k] = {'antes': g.get(k), 'depois': e.get(k)}
    if d: mud.append({'camada': n, 'tipo': 'alterada', 'diferencas': d})
a, b = Image.open(gpng).convert('RGB'), Image.open(epng).convert('RGB')
diff = ImageChops.difference(a, b).convert('L').point(lambda v: 255 if v > 12 else 0)
pct = 100 * sum(1 for v in diff.getdata() if v) / (a.width * a.height)
saida = {'gerado': sys.argv[1], 'editado': sys.argv[2], 'pixels_alterados_pct': round(pct, 2), 'regiao_alterada': diff.getbbox(), 'mudancas': mud}
json.dump(saida, open(sys.argv[3], 'w', encoding='utf-8'), ensure_ascii=False, indent=2, default=str)
diff.save(os.path.splitext(sys.argv[3])[0] + '-mapa.png'); b.save(os.path.splitext(sys.argv[3])[0] + '-editado.png')
print(json.dumps(saida, ensure_ascii=False, indent=1, default=str)[:9000])
