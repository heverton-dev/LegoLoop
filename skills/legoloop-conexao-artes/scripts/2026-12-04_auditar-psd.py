#!/usr/bin/env python3
"""Gate determinístico de uma arte em PSD (regras da marca + anticorpos). Uso:
python auditar-psd.py <arte.psd> <regras.json> <relatorio.json>  → código 0 = aprovado, 1 = reprovado"""
import json, sys, os, re, subprocess, tempfile, hashlib, colorsys, warnings, shutil
warnings.filterwarnings("ignore")
from PIL import Image
psd, regras_p, rel_p = sys.argv[1:4]
prod_arg = sys.argv[4] if len(sys.argv) > 4 else os.environ.get('PRODUTO_ORIGINAL')
R = json.load(open(regras_p, encoding='utf-8'))
def achar_cli(cfg):
    if os.environ.get('PHOTOCRAFT_CLI'): return os.environ['PHOTOCRAFT_CLI']
    w = shutil.which('photocraft-cli') or shutil.which('photocraft-cli.exe')
    if w: return w
    win = r'C:\Program Files\ArtCraft\PhotoCraft\photocraft-cli.exe'
    if os.path.exists(win): return win
    return os.path.expanduser(cfg or '~/pc/x/photocraft-0.23.1-linux-x86_64/bin/photocraft-cli')
CLI = achar_cli(R.get('cli'))
def run(args): return subprocess.run([CLI] + args, capture_output=True, text=True)
info = json.loads(run(['info', psd]).stdout)
W, H = info['width'], info['height']
def achata(ls):
    for l in ls:
        yield l
        yield from achata(l.get('children') or [])
L = list(achata(info['layers']))
res = []
def chk(id_, nome, ok, det='', ac=None): res.append({'id': id_, 'regra': nome, 'ok': bool(ok), 'detalhe': det, 'anticorpo': ac})
nomes = [l['name'] for l in L if l['name'] != 'Background']
ruins = [n for n in nomes if not re.match(R['padrao_nome_camada'], n)]
chk('G01', 'Camadas nomeadas no padrão NN_NOME', not ruins, ', '.join(ruins))
pref = {n.split('_')[0] for n in nomes}
falt = [p for p in R['camadas_obrigatorias'] if not any(n.startswith(p) for n in nomes)]
chk('G02', 'Camadas obrigatórias presentes', not falt, 'faltando: ' + ', '.join(falt), 'AC-011')
tipo = [l for l in L if l['name'].startswith(('04_', '05_'))]
mortos = [l['name'] for l in tipo if l['kind'] != 'Type']
chk('G03', 'Texto vivo (não rasterizado)', not mortos, ', '.join(mortos))
# detalhes tipográficos via type.info
cmds = []
for l in tipo: cmds += ['--cmd', 'layer.select', '--params', json.dumps({'layer': l['id']}), '--cmd', 'type.info', '--params', '{}']
out = run(['run', psd] + cmds).stdout.splitlines()
infos = [json.loads(x)['result'] for x in out if x.startswith('{') and '"type.info"' in x]
fontes, italicos, viuvas, cores = [], [], [], set()
for l, ti in zip(tipo, infos):
    for rn in ti['runs']:
        st = rn['style']; fontes.append(st['font_family'])
        if st['italic'] or st.get('faux_italic'): italicos.append(l['name'])
        c = st['color']['c']; cores.add('#%02X%02X%02X' % tuple(round(v * 255) for v in c[:3]))
    linhas = [ti['text'][a['start']:a['end']].split() for a in ti['lines']]
    if len(linhas) > 1:
        minimo = R['viuvas']['titulo'] if l['name'].startswith('04_') else R['viuvas']['texto']
        curtas = [' '.join(x) for x in linhas if 0 < len(x) < minimo]
        if curtas: viuvas.append(f"{l['name']}: {curtas}")
ruins = sorted(set(f for f in fontes if f not in R['fontes']))
chk('G04', 'Só fontes homologadas', not ruins, ', '.join(ruins), 'AC-006')
chk('G05', 'Sem itálico em título/texto', not italicos, ', '.join(italicos), 'AC-004')
chk('G06', 'Sem palavras isoladas (viúvas)', not viuvas, '; '.join(viuvas), 'AC-009')
fora = sorted(c for c in cores if c not in R['cores_texto'] + R.get('legal', {}).get('cores', []))
chk('G07', 'Cores de texto da paleta', not fora, ', '.join(fora))
m = round(W * R['margem_pct']); zs = R['zona_segura_y']
fora = []
for l in L:
    if not l['name'].startswith(tuple(R['margem_aplica_a'])) or not l.get('bounds'): continue
    x, y, w, h = l['bounds']
    if x < m or x + w > W - m or y < zs[0] or y + h > zs[1]: fora.append(f"{l['name']} {l['bounds']}")
chk('G08', f'Margem ≥ {m}px e zona segura y {zs[0]}–{zs[1]}', not fora, '; '.join(fora))
lg = [l for l in L if l['name'].startswith('06_LOGO-CONEXAO')]
chk('G09', 'Logo Conexão presente, visível, ≥ 120 px', lg and lg[0]['visible'] and lg[0]['bounds'][2] >= 120, str(lg[0]['bounds'] if lg else 'ausente'), 'AC-016')
kv = [l for l in L if l['name'].startswith('03_KEY-VISUAL')]
util = W - 2 * m
chk('G10', 'Produto herói ≥ 90% da largura útil', kv and kv[0]['bounds'][2] >= R.get('produto_min_frac', 0.9) * util, str(kv[0]['bounds'] if kv else 'ausente'), 'AC-015')
# identidade do produto: pixels do objeto inteligente = arquivo do acervo
tmp = tempfile.mkdtemp(); exp = os.path.join(tmp, 'kv.png')
prod_ref = prod_arg or R['produto_original']
if not os.path.isabs(prod_ref): prod_ref = os.path.join(os.path.dirname(regras_p), prod_ref)
if kv:
    run(['run', psd, '--cmd', 'layer.select', '--params', json.dumps({'layer': kv[0]['id']}), '--cmd', 'layer.smartObjects.exportContents', '--params', json.dumps({'path': exp})])
ph = lambda f: hashlib.sha256(Image.open(f).convert('RGBA').tobytes()).hexdigest()
ok = bool(kv) and os.path.exists(exp) and os.path.exists(prod_ref) and ph(exp) == ph(prod_ref)
chk('G11', 'Produto idêntico ao arquivo do acervo (pixel-hash)', ok, '', 'AC-008/AC-012')
png = os.path.join(tmp, 'r.png'); run(['convert', psd, png])
im = Image.open(png).convert('RGB'); sm = im.resize((W // 4, H // 4)); px = list(sm.getdata())
def dourado(p):
    h, s, v = colorsys.rgb_to_hsv(*(c / 255 for c in p)); return 0.08 <= h <= 0.15 and s >= 0.35 and v >= 0.45
g = 100 * sum(dourado(p) for p in px) / len(px)
lim = R['dourado_pct']
chk('G12', f'Dourado ≤ {lim[0]}% (≤ {lim[1]}% com justificativa)', g <= lim[1], f'{g:.2f}%' + (' • exige justificativa' if g > lim[0] else ''), 'AC-003')
# G13: fundo em gradiente uniforme (sem ponto de luz no topo): perfil vertical das bordas laterais
col = im.convert('L')
perfil = []
bloq = [l['bounds'] for l in L if l['name'].startswith(('03_', '07_')) and l.get('bounds') and l['bounds'][0] < 40]
livre = lambda y: not any(b[1] - 20 <= y <= b[1] + b[3] + 20 for b in bloq)
for y in [y for y in range(0, H - 60, 40) if livre(y)]:   # faixa da margem esquerda; exclui filete e produto que sangra à direita
    faixa = [col.getpixel((x, y)) for x in range(0, 32, 4)]
    perfil.append(sum(faixa) / len(faixa))
n = len(perfil); xs = list(range(n)); mx = sum(xs) / n; my = sum(perfil) / n
inc = sum((x - mx) * (v - my) for x, v in zip(xs, perfil)) / sum((x - mx) ** 2 for x in xs)
desvio = max(abs(v - (my + inc * (x - mx))) for x, v in zip(xs, perfil))
subidas = sum(1 for a_, b_ in zip(perfil, perfil[1:]) if b_ - a_ > 2)
perfil_h2 = R.get('gradiente_perfil') == '3_paradas'
ok_g13 = (perfil[0] <= perfil[len(perfil) // 2] and perfil[-1] <= perfil[len(perfil) // 2]) if perfil_h2 else (inc < 0 and desvio <= R['gradiente_desvio_max'] and subidas == 0)
chk('G13', 'Fundo em gradiente compatível com P5 · Conceito aprovado', ok_g13, f'perfil={R.get("gradiente_perfil", "linear")} · inclinação {inc:.2f}/passo · desvio máx {desvio:.1f} · subidas {subidas}', 'AC-001/AC-063')
q = []
for (x0, y0) in [(0, 0), (W // 2, 0), (0, H // 2), (W // 2, H // 2)]:
    c = im.crop((x0, y0, x0 + W // 2, y0 + H // 2)).convert('L').resize((135, 240))
    hist = c.getdata(); base = sorted(hist)[len(hist) // 2]
    q.append(round(100 * sum(abs(v - base) > 18 for v in hist) / len(hist), 1))
chk('G14', f"Peso visual por quadrante ≥ {R['quadrante_min_pct']}%", min(q) >= R['quadrante_min_pct'], f'quadrantes (SE, SD, IE, ID): {q}', 'AC-017')
lc = [l for l in L if l['name'] == '08_LEGAL-COPYRIGHT']; ld = [l for l in L if l['name'] == '08_LEGAL-DATA']
tx = lambda l: l[0].get('text', {}).get('text', '') if l else ''
okc = tx(lc) == R['legal']['copyright']; okd = bool(re.match(R['legal']['data_regex'], tx(ld)))
oks = all(l[0].get('text', {}).get('sizePt', 0) >= R['legal']['tamanho_min_pt'] for l in (lc, ld) if l)
fy = R['legal'].get('faixa_y'); okp = True
if fy and lc and ld:
    bb = [l[0]['bounds'] for l in (lc, ld)]; x0 = min(b[0] for b in bb); x1 = max(b[0] + b[2] for b in bb)
    okp = all(fy[0] <= b[1] and b[1] + b[3] <= fy[1] for b in bb) and (not R['legal'].get('centralizado') or abs((x0 + x1) / 2 - W / 2) <= 6)
oks = oks and okp
chk('G15', 'Textos legais: copyright exato + "mês • ano", legíveis', okc and okd and oks, f"copyright={'ok' if okc else repr(tx(lc))} · data={tx(ld)!r}")
# G22: contraste de cada texto contra o fundo real por trás dele (pior caso) — mínimo do usuário: 8:1
textos = [l for l in L if l['kind'] == 'Type' and l.get('bounds') and not l['name'].startswith(tuple(R.get('contraste_isentas', [])))]
ids = [l['id'] for l in textos]
fundo_psd = os.path.join(tmp, 'fundo.psd'); fundo_png = os.path.join(tmp, 'fundo.png')
run(['run', psd, '--cmd', 'layer.setProps', '--params', json.dumps({'layers': ids, 'visible': False}), '--out', fundo_psd]); run(['convert', fundo_psd, fundo_png])
fb = Image.open(fundo_png).convert('RGB')
lin = lambda c: c / 12.92 if c <= 0.03928 else ((c + 0.055) / 1.055) ** 2.4
lum = lambda rgb: 0.2126 * lin(rgb[0] / 255) + 0.7152 * lin(rgb[1] / 255) + 0.0722 * lin(rgb[2] / 255)
cmds = []
for l in textos: cmds += ['--cmd', 'layer.select', '--params', json.dumps({'layer': l['id']}), '--cmd', 'type.info', '--params', '{}']
tis = [json.loads(x)['result'] for x in run(['run', psd] + cmds).stdout.splitlines() if x.startswith('{') and '"type.info"' in x]
ruins = []; minimo = R.get('contraste_min', 8.0); pior_geral = 99
for l, ti in zip(textos, tis):
    x, y, w, h = l['bounds']; caixa = fb.crop((max(0, x - 4), max(0, y - 4), min(W, x + w + 4), min(H, y + h + 4))).resize((64, 32))
    lb = [lum(p) for p in caixa.getdata()]
    for rn in ti['runs']:
        c = rn['style']['color']['c'][:3]; lt = lum([v * 255 for v in c])
        bg = max(lb) if lt > min(lb) else min(lb)
        cr = (max(lt, bg) + 0.05) / (min(lt, bg) + 0.05); pior_geral = min(pior_geral, cr)
        if cr < minimo: ruins.append(f"{l['name']} {'#%02X%02X%02X' % tuple(round(v*255) for v in c)} = {cr:.1f}:1")
chk('G22', f'Contraste de texto ≥ {minimo}:1 (pior caso sobre o fundo real)', not ruins, '; '.join(ruins) or f'pior {pior_geral:.1f}:1', 'AC-032')
apr = all(r['ok'] for r in res)
rel = {'arte': os.path.basename(psd), 'aprovado': apr, 'dourado_pct': round(g, 2), 'checagens': res}
json.dump(rel, open(rel_p, 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
for r in res: print(('OK   ' if r['ok'] else 'FALHA'), r['id'], r['regra'], '·', r['detalhe'])
print('RESULTADO:', 'APROVADO' if apr else 'REPROVADO'); sys.exit(0 if apr else 1)
