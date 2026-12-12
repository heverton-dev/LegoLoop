# Verifica o dossiê gerado, por texto e geometria (não por imagem). Versão 1.1.
# Uso: python -I verificar_dossie.py DOSSIE.pdf DAG.json [prosa.json]  (exit 0 = tudo certo)
import importlib.util, json, os, re, subprocess, sys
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


SEM_ACENTO = ['nao', 'voce', 'funcao', 'funcoes', 'validacao', 'informacao', 'execucao', 'producao', 'descricao',
              'aprovacao', 'geracao', 'selecao', 'decisao', 'revisao', 'conteudo', 'codigo', 'pagina', 'tecnico',
              'usuario', 'numero', 'tambem', 'apos', 'proximo', 'ultimo', 'minimo', 'maximo', 'saida']
TRIVIAL = ('echo', 'true', ':', 'exit', 'pass', 'noop')
EXT_SCRIPT = re.compile(r'\.(py|ps1|sh|js|ts|go)$')
CAMINHO_NO_GATE = re.compile(r"['\"]((?:[\w.-]+/)+[\w.-]+\.\w{1,5})['\"]")


AVISO_SEM_PERGUNTA = 'A DAG não registra a pergunta feita à pessoa. O gate só confere se o arquivo existe.'


def aviso_comando_ausente(arq):
    return 'O comando aponta para %s, que não existe no repositório.' % arq


def achar_raiz(dag):
    # sobe da DAG até a pasta com go.mod; sem ela, as checagens de arquivo são puladas
    p = os.path.dirname(os.path.abspath(dag))
    while True:
        if os.path.exists(os.path.join(p, 'go.mod')):
            return p
        pai = os.path.dirname(p)
        if pai == p:
            return None
        p = pai


def vazio(v):
    return v in (None, '', [], {}) or (isinstance(v, str) and not v.strip())


def folhas(v):
    if isinstance(v, dict):
        for x in v.values():
            yield from folhas(x)
    elif isinstance(v, (list, tuple)):
        for x in v:
            yield from folhas(x)
    elif isinstance(v, str):
        yield v


def fidelidade(d, nos, prosa, todo, raiz):
    # confere o que o PDF afirma contra o que a DAG e o disco provam
    erros = []
    sem_esp = re.sub(r'\s+', '', todo)
    pn = prosa.get('nos') or {}
    for n in nos:
        c = n['id'].split('_')[0]
        t = n.get('type')
        saida_v2 = n.get('output') or {}
        gate = (n.get('verification') or {}).get('gate') or saida_v2.get('gate')
        saidas = {str(x).replace('\\', '/') for x in (n.get('context_out') or ([saida_v2['artifact']] if saida_v2.get('artifact') else []))}
        entradas = {str(x).replace('\\', '/') for x in (n.get('context_in') or [])}
        if gate:
            if re.sub(r'\s+', '', str(gate)) not in sem_esp:
                erros.append('%s: o gate da DAG não aparece no PDF' % c)
            for cam in CAMINHO_NO_GATE.findall(str(gate)):
                if cam.replace('\\', '/') not in saidas | entradas:
                    decl = 'O gate cita %s, que o nó não declara como entrada nem como saída.' % cam
                    if re.sub(r'\s+', '', decl) not in sem_esp:
                        erros.append('%s: o gate cita %s, que o nó não declara em context_in nem context_out, e o PDF não declara o defeito' % (c, cam))
        elif t in ('script', 'transform'):
            erros.append('%s: nó de %s sem gate verificável' % (c, t))
        if t in ('human_gate', 'stop_gate') and gate and 'prompt(' not in str(gate):
            if re.sub(r'\s+', '', AVISO_SEM_PERGUNTA) not in sem_esp:
                erros.append('%s: parada humana sem pergunta prompt() e o PDF não declara o defeito' % c)
        cmd = [x for x in (n.get('command') or []) if isinstance(x, str)]
        if t == 'script':
            if not cmd:
                erros.append('%s: nó de script sem comando' % c)
            elif os.path.basename(cmd[0]).lower().split('.')[0] in TRIVIAL:
                erros.append('%s: o comando %r não executa trabalho real' % (c, cmd[0]))
        exe = os.path.join(raiz, 'bin', 'legoloop.exe') if raiz else None
        if exe and os.path.exists(exe) and cmd and os.path.basename(cmd[0]).lower().split('.')[0] == 'legoloop':
            toks = []
            for x in cmd[1:]:
                if x.startswith('-') or re.search(r'[{}$]', x):
                    break
                toks.append(x)
            if toks:
                try:
                    r = subprocess.run([exe] + toks[:2] + ['--help'], stdin=subprocess.DEVNULL, capture_output=True,
                                       text=True, encoding='utf-8', errors='replace', timeout=20)
                    if 'desconhecido' in ((r.stdout or '') + (r.stderr or '')).lower():
                        decl = 'O CLI não conhece o comando legoloop %s.' % ' '.join(toks[:2])
                        if re.sub(r'\s+', '', decl) not in sem_esp:
                            erros.append('%s: o CLI não conhece o comando legoloop %s, e o PDF não declara o defeito' % (c, ' '.join(toks[:2])))
                except subprocess.TimeoutExpired:
                    erros.append('%s: o comando legoloop %s não respondeu a --help em 20 s' % (c, ' '.join(toks[:2])))
        if raiz:
            for x in cmd:
                if EXT_SCRIPT.search(x) and not re.search(r'[{}$*]', x):
                    if not os.path.exists(os.path.join(raiz, x)):
                        if re.sub(r'\s+', '', aviso_comando_ausente(x)) not in sem_esp:
                            erros.append('%s: o comando aponta para %s, que não existe, e o PDF não declara o defeito' % (c, x))
            onde = ((pn.get(n['id']) or {}).get('motor') or {})
            onde = onde.get('onde') if isinstance(onde, dict) else None
            if isinstance(onde, str) and ' ' not in onde.strip() and re.search(r'[/\\]', onde) and EXT_SCRIPT.search(onde):
                if not os.path.exists(os.path.join(raiz, onde)):
                    erros.append('%s: a prosa diz que o motor vive em %s, que não existe' % (c, onde))
        p = pn.get(n['id']) or {}
        for k in ('leigo', 'como', 'gate', 'atual'):
            if vazio(p.get(k)):
                erros.append('%s: prosa sem o campo %s' % (c, k))
        ex = p.get('exemplo')
        if not isinstance(ex, dict) or vazio(ex.get('entra')) or vazio(ex.get('sai')):
            erros.append('%s: prosa sem exemplo com entra e sai' % c)
        mo = p.get('motor')
        if not isinstance(mo, dict) or vazio(mo.get('faz')):
            erros.append('%s: prosa sem motor.faz' % c)
    for k in ('subtitulo', 'decisoes', 'regras_globais', 'limite'):
        if vazio(prosa.get(k)):
            erros.append('prosa com a seção %s vazia' % k)
    contr = (d.get('ir') or {}).get('contract_registry') or {}
    ce = prosa.get('contratos_explica') or {}
    for k in contr:
        if vazio(ce.get(k)):
            erros.append('contrato %s sem explicação na prosa' % k)
    cle = prosa.get('clusters_explica') or {}
    for c in d.get('clusters') or []:
        if vazio(cle.get(c['id'])):
            erros.append('cluster %s sem explicação na prosa' % c['id'])
    texto_prosa = ' '.join(folhas(prosa))
    for w in SEM_ACENTO:
        m = re.search(r'(?<![\w./-])%s(?![\w./-])' % w, texto_prosa, flags=re.I)
        if m:
            erros.append('acento perdido na prosa: "%s"' % m.group(0))
    return erros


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

    if prosa:
        dv5 = carregar_dag_v5()
        dv5.ajustar_prosa(prosa, d)
        erros += fidelidade(d, nos, prosa, todo, achar_raiz(dag))

    print('páginas: %d | nós: %d | palavras: ~%d' % (total, len(nos), len(flat.split())))
    if erros:
        print('FALHOU:')
        for x in erros: print(' -', x)
        sys.exit(1)
    print('OK: nós, rótulos, mapa, clusters, glossário, cabeçalho, rodapé' + (', gate, comando e prosa conferem.' if prosa else ' conferem.'))


if __name__ == '__main__':
    main()
