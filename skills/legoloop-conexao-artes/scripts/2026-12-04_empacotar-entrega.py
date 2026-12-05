#!/usr/bin/env python3
"""Etapa 7 · Pacote de entrega. Monta 07-entrega/ a partir das specs, PSDs, exportações e gates do projeto.
Uso: python empacotar-entrega.py <pasta-do-projeto> <AAAA-MM-DD> <nome-do-projeto>
Gera: folha de seleção (gerada das specs), PSDs, PNG em alta, JPG por canal, storyboard (JPG + PDF), manifesto.json, leia-me.md, .zip (só se < 200 MB) e um leia-me em cada pasta do projeto."""
import sys, os, json, glob, shutil, hashlib, zipfile, datetime
from PIL import Image, ImageDraw, ImageFont
Image.MAX_IMAGE_PIXELS = None
P, D, NOME = sys.argv[1:4]
A, X, AU = (os.path.join(P, p) for p in ('03-arte-final', '05-exportacao', '04-auditoria'))
E = os.path.join(P, '07-entrega'); sub = {k: os.path.join(E, v) for k, v in dict(sel='01-folha-selecao', psd='02-psd', png='03-alta-resolucao', redes='04-redes-sociais', sb='05-storyboard', aud='06-auditoria').items()}
for v in sub.values(): os.makedirs(v, exist_ok=True)
F = lambda s, n: ImageFont.truetype(os.path.join(os.environ.get('ESTEIRA_FONTES', os.path.expanduser('~/.fonts')), n), s)
mono, rob = (lambda s: F(s, 'JetBrainsMono[wght].ttf')), (lambda s: F(s, 'Roboto[wdth,wght].ttf'))
NAVY = (11, 27, 58)
ph = lambda f: hashlib.sha256(Image.open(f).convert('RGBA').tobytes()).hexdigest()[:16]
fh = lambda f: hashlib.sha256(open(f, 'rb').read()).hexdigest()[:16]
# 1. folha de seleção: ativos usados pelas specs
ativos = {}
for s in sorted(glob.glob(os.path.join(A, '*_spec-*.json'))):
    for c in json.load(open(s, encoding='utf-8'))['camadas']:
        pth = c['params'].get('path')
        if pth:
            full = pth if os.path.isabs(pth) else os.path.normpath(os.path.join(A, pth))
            ativos.setdefault(full, c['nome'])
T = 420; cols = 4; rows = (len(ativos) + cols - 1) // cols
sheet = Image.new('RGB', (cols * (T + 30) + 30, rows * (T + 90) + 100), NAVY); d = ImageDraw.Draw(sheet)
d.text((30, 28), f'Folha de seleção · {NOME} · {D}', font=rob(30), fill='white')
lista_ativos = []
for i, (f, camada) in enumerate(ativos.items()):
    x, y = 30 + (i % cols) * (T + 30), 90 + (i // cols) * (T + 90)
    im = Image.open(f).convert('RGBA'); w, h = im.size; im.thumbnail((T, T))
    t = Image.new('RGBA', (T, T), NAVY + (255,)); t.alpha_composite(im, ((T - im.width) // 2, (T - im.height) // 2)); sheet.paste(t.convert('RGB'), (x, y))
    d.text((x, y + T + 6), camada, font=mono(15), fill=(220, 227, 236)); d.text((x, y + T + 28), f'{os.path.basename(f)[:44]}', font=mono(13), fill=(180, 188, 200)); d.text((x, y + T + 48), f'{w}×{h} · {ph(f)}', font=mono(13), fill=(180, 188, 200))
    lista_ativos.append({'camada': camada, 'arquivo': f.split('/mnt/')[-1], 'tamanho': [w, h], 'pixel_hash': ph(f)})
sheet.save(os.path.join(sub['sel'], f'{D}_folha-selecao.jpg'), quality=90)
for f in glob.glob(os.path.join(P, '**', '*folha-*.jpg'), recursive=True):
    if '07-entrega' not in f: shutil.copy2(f, sub['sel'])
# 2. PSDs, 3. PNG alta, 4. redes
pecas = []
ORDEM = ['story', 'feed', 'quadrado']
for psd in sorted(glob.glob(os.path.join(A, '*.psd')), key=lambda f: (next((i for i, k in enumerate(ORDEM) if k in f), 9), 0 if 'capa' in f else 1, f)):
    base = os.path.splitext(os.path.basename(psd))[0]; dst = os.path.join(sub['psd'], os.path.basename(psd))
    if not (os.path.exists(dst) and os.path.getmtime(dst) >= os.path.getmtime(psd)): shutil.copy2(psd, dst)
    png = os.path.join(sub['png'], base + '.png')
    if not (os.path.exists(png) and os.path.getmtime(png) >= os.path.getmtime(psd)):
        os.system(f'"{os.environ.get("PHOTOCRAFT_CLI", os.path.expanduser("~/pc/x/photocraft-0.23.1-linux-x86_64/bin/photocraft-cli"))}" convert "{psd}" "{png}" >/dev/null 2>&1')
    k = base[len(D) + 1:]; k = k[:-6] if k.endswith('-story') else k
    cands = [os.path.join(AU, f'{D}_gate-{c}.json') for c in (k, k.replace('capa-campanha', 'capa'), k.replace('lancamento-rapid3-', ''))]
    gf = next((c for c in cands if os.path.exists(c)), None); gate = json.load(open(gf, encoding='utf-8')) if gf else None
    pecas.append({'peca': base, 'psd': os.path.basename(psd), 'png': os.path.basename(png), 'tamanho': list(Image.open(png).size), 'sha_psd': fh(psd), 'gate': ('aprovado' if gate and gate.get('aprovado') else 'ver auditoria')})
for f in glob.glob(os.path.join(X, '*', '*.jpg')):
    canal = os.path.basename(os.path.dirname(f)); os.makedirs(os.path.join(sub['redes'], canal), exist_ok=True); shutil.copy2(f, os.path.join(sub['redes'], canal))
for f in glob.glob(os.path.join(AU, '*.json')) + glob.glob(os.path.join(AU, '*.md')): shutil.copy2(f, sub['aud'])
# 5. storyboard (grade por formato)
FMTS = [('9:16', 'story', 520), ('4:5', 'feed', 400), ('1:1', 'quadrado', 320)]; blocos = []
for rot, chave, h in FMTS:
    fs = [p for p in pecas if p['peca'].endswith(chave) or (chave == 'story' and p['tamanho'][1] == 1920)]
    if fs: blocos.append((rot, h, fs))
cols = 9; W = 60 + cols * (round(520 * 9 / 16) + 30); Hs = 170 + sum(((len(fs) + cols - 1) // cols) * (h + 70) + 70 for _, h, fs in blocos)
sb = Image.new('RGB', (W, Hs), (245, 247, 250)); d = ImageDraw.Draw(sb)
d.text((60, 40), f'{NOME}', font=rob(44), fill=(13, 13, 13)); d.text((60, 100), f'Storyboard de entrega · {D} · {len(pecas)} peças', font=mono(20), fill=(51, 65, 85)); y = 170
for rot, h, fs in blocos:
    d.text((60, y), rot, font=rob(30), fill=(13, 13, 13)); y += 50
    for i, p in enumerate(fs):
        t = Image.open(os.path.join(sub['png'], p['png'])).convert('RGB'); t = t.resize((round(t.width * h / t.height), h), Image.LANCZOS)
        x = 60 + (i % cols) * (round(520 * 9 / 16) + 30); yy = y + (i // cols) * (h + 70); sb.paste(t, (x, yy))
        d.text((x, yy + h + 8), p['peca'][len(D) + 1:].replace('-story', '').replace('-feed', '').replace('-quadrado', '')[:24], font=mono(14), fill=(51, 65, 85))
    y += ((len(fs) + cols - 1) // cols) * (h + 70) + 20
sbj = os.path.join(sub['sb'], f'{D}_storyboard-entrega.jpg'); sb.save(sbj, quality=90); sb.save(os.path.join(sub['sb'], f'{D}_storyboard-entrega.pdf'), 'PDF', resolution=150)
# manifesto + leia-me
mem = os.path.join(P, f'{D}_memoria-execucao.json'); m = json.load(open(mem, encoding='utf-8')) if os.path.exists(mem) else {}
man = {'projeto': NOME, 'data': D, 'gerado_em': datetime.datetime.now().isoformat(timespec='seconds'), 'pecas': pecas, 'ativos': lista_ativos,
       'decisoes': m.get('decisoes', []), 'pendencias': m.get('proximo_passo')}
json.dump(man, open(os.path.join(E, f'{D}_manifesto-entrega.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=2)
L = [f'# {NOME} · pacote de entrega ({D})', '', '| Pasta | Conteúdo |', '|---|---|',
     '| 01-folha-selecao | Produtos, logos e elementos usados, com pixel-hash |', '| 02-psd | Arquivos-mestre em camadas (editáveis) |',
     '| 03-alta-resolucao | PNG em resolução total de cada peça |', '| 04-redes-sociais | JPG prontos por canal (WhatsApp/story, Instagram, LinkedIn) |',
     '| 05-storyboard | Visão geral de todas as peças (JPG e PDF) |', '| 06-auditoria | Gates automáticos, checklist humano e diffs de edição |', '',
     '## Peças', ''] + [f"- **{p['peca']}** · {p['tamanho'][0]}×{p['tamanho'][1]} · gate {p['gate']}" for p in pecas] + ['', f"Pendências: {man['pendencias']}"]
open(os.path.join(E, f'{D}_leia-me.md'), 'w', encoding='utf-8').write('\n'.join(L))
# zip: só para pacotes leves (AC-055: PSDs grandes estouram o tempo; a pasta é o pacote)
tam = sum(os.path.getsize(os.path.join(r, f)) for r, _, fs in os.walk(E) for f in fs)
zip_mb = None
if tam < 200 * 2**20:
    z = os.path.join(E, f'{D}_pacote-{NOME}.zip')
    with zipfile.ZipFile(z, 'w', zipfile.ZIP_STORED) as zf:
        for root, _, fs in os.walk(E):
            for f in fs:
                fp = os.path.join(root, f)
                if fp != z: zf.write(fp, os.path.relpath(fp, E))
    zip_mb = round(os.path.getsize(z) / 2**20, 1)
# leia-me em cada pasta do projeto (mapa do scaffold)
import subprocess
subprocess.run([sys.executable, os.path.join(os.path.dirname(os.path.abspath(__file__)), '2026-12-04_gerar-leia-me.py'), P], stdout=subprocess.DEVNULL)
print(json.dumps({'pecas': len(pecas), 'ativos': len(lista_ativos), 'zip_mb': zip_mb, 'pacote_mb': round(tam / 2**20)}, ensure_ascii=False))
