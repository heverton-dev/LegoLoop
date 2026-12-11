# Verifica o dossiê gerado, por texto e geometria (não por imagem). Versão 1.1.
# Uso: python -I verificar_dossie.py DOSSIE.pdf DAG.json [prosa.json]  (exit 0 = tudo certo)
import importlib.util, json, os, re, sys
import fitz

AQUI = os.path.dirname(os.path.abspath(__file__))


def carregar_dag_v5():
    # python -I não importa arquivo vizinho: carrega o adaptador por caminho, sem criar __pycache__
    sys.dont_write_bytecode = True
    spec = importlib.util.spec_from_file_location('dag_v5', os.path.join(AQUI, 'dag_v5.py'))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod
ROTULOS = ['Em uma frase', 'O que recebe', 'Gatilho', 'Como processa', 'Dependências', 'Motor', 'Regras e validações',
           'Linters', 'Gate da Etapa', 'O que entrega', 'No processo atual']
# termos técnicos que nunca podem aparecer sem entrada no glossário
RISCO = ['payload', 'endpoint', 'webhook', 'runtime', 'sandbox', 'latência', 'throughput', 'middleware']


def ler_json(caminho):
    s = open(caminho, encoding='utf-8-sig').read().strip()
    m = re.match(r'^```[a-zA-Z]*\s*\n(.*?)\n?```\s*$', s, re.S)
    if m:
        s = m.group(1)
    return json.loads(s)


def norm(s):
    return re.sub(r'\s+', ' ', s)


def rx_termo(t):
    pad = re.escape(t)
    return re.compile(r'(?<![\w-])' + (('(?i:%s)' % pad) if t == t.lower() else pad) + r'(?![\w-])')


def main():
    pdf, dag = sys.argv[1], sys.argv[2]
    prosa = ler_json(sys.argv[3]) if len(sys.argv) > 3 else {}
    d = carregar_dag_v5().adaptar(json.load(open(dag, encoding='utf-8')))
    nos = d['nodes']
    doc = fitz.open(pdf)
    total = len(doc)
    erros = []
    txt = [p.get_text() for p in doc]
    todo = '\n'.join(txt)
    flat = norm(todo)
    # o rodapé carimbado não faz parte do corpo explicado
    txt_corpo = [re.sub(r'SHA-256 da fonte: \S+', '', t) for t in txt]

    for n in nos:
        if n['name'] not in flat:
            erros.append('nó ausente: %s' % n['id'])
    for r in ROTULOS:
        padrao = re.sub(r'\\ ', r'\\s+', re.escape(r.upper()))
        c = len(re.findall(padrao, todo, flags=re.I))
        if c < len(nos):
            erros.append('rótulo "%s" aparece %d vezes, esperado >= %d' % (r, c, len(nos)))
    for ch in ('�', '□'):
        if ch in todo:
            erros.append('caractere inválido %r' % ch)
    for i in range(1, total):
        if 'DOSSIÊ DE PROCESSO' not in txt[i]:
            erros.append('pág. %d sem cabeçalho' % (i + 1))
        if 'Página %d de %d' % (i + 1, total) not in txt[i]:
            erros.append('pág. %d sem rodapé correto' % (i + 1))
    for n in nos:
        pg_ini = [i for i, t in enumerate(txt) if n['name'] in t]
        if not pg_ini:
            continue
        i = pg_ini[-1]
        if not re.search(r'NO\s+PROCESSO\s+ATUAL', txt[i], flags=re.I):
            erros.append('ficha %s possivelmente cortada na pág. %d' % (n['id'].split('_')[0], i + 1))

    # diagrama da DAG
    if 'O grafo inteiro numa página' not in flat:
        erros.append('página do mapa do processo ausente')
    else:
        pg = [i for i, t in enumerate(txt) if 'O grafo inteiro numa' in norm(t)][0]
        faltam = [n['id'].split('_')[0] for n in nos if not re.search(r'(?<![\w])%s(?![\w])' % re.escape(n['id'].split('_')[0]), txt[pg])]
        if faltam:
            erros.append('mapa sem os nós: %s' % ', '.join(faltam))
    # clusters
    if d.get('clusters') and 'Os clusters e seus especialistas' not in flat:
        erros.append('seção de clusters ausente')

    # glossário
    gpg = [i for i, t in enumerate(txt) if 'Os termos técnicos deste dossiê' in norm(t)]
    if not gpg:
        erros.append('glossário ausente')
        corpo, glos_txt = flat, ''
    else:
        corpo = norm('\n'.join(txt_corpo[:gpg[0]]))
        glos_txt = norm('\n'.join(txt_corpo[gpg[0]:]))
        base = json.load(open(os.path.join(AQUI, '..', 'modelos', 'glossario_base.json'), encoding='utf-8'))
        base.update(prosa.get('glossario', {}))
        usados = 0
        lado = os.path.join(os.path.dirname(os.path.abspath(pdf)), 'dados', os.path.splitext(os.path.basename(pdf))[0] + '.glossario.json')
        so_rotulo = set(json.load(open(lado, encoding='utf-8')).get('so_rotulo_ou_codigo', [])) if os.path.exists(lado) else set()
        for k, v in base.items():
            termos = [k] + list(v.get('variantes', []))
            if not any(rx_termo(t).search(corpo) for t in termos):
                continue
            usados += 1
            pref = norm(v['curto'])[:28]
            if pref not in corpo and k not in so_rotulo:
                erros.append('termo "%s" aparece sem definição inline' % k)
            if k not in glos_txt or pref not in glos_txt:
                erros.append('termo "%s" ausente do glossário final' % k)
        print('termos do glossário em uso: %d' % usados)
        for t in RISCO:
            if rx_termo(t).search(corpo) and not any(t.lower() == k.lower() for k in base):
                erros.append('termo técnico sem entrada no glossário: %s' % t)

    print('páginas: %d | nós: %d | palavras: ~%d' % (total, len(nos), len(flat.split())))
    if erros:
        print('FALHOU:')
        for x in erros: print(' -', x)
        sys.exit(1)
    print('OK: nós, rótulos, mapa, clusters, glossário, cabeçalho e rodapé conferem.')


if __name__ == '__main__':
    main()
