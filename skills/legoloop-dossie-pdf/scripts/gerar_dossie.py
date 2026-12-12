# Gera o dossiê em PDF (nó a nó, em prosa) de qualquer processo LegoLoop. Versão 1.1.
# Fonte única: o JSON da DAG. A prosa humana vem de um prosa.json escrito pelo agente.
# Novidades da 1.1: glossário com definição no primeiro uso, ficha em duas camadas, motor explicado
# (quem, o que faz, onde vive, como entrega), exemplo por nó, seção de clusters e diagrama da DAG.
# Uso: python -I gerar_dossie.py --dag DAG.json --prosa prosa.json --saida AAAA-MM-DD_DOSSIE_slug.pdf
import argparse, collections, datetime, hashlib, html, importlib.util, json, os, re, shutil, subprocess, sys, tempfile
import fitz

AQUI = os.path.dirname(os.path.abspath(__file__))


EXT_SCRIPT = re.compile(r'\.(py|ps1|sh|js|ts|go)$')
AVISO_SEM_PERGUNTA = 'A DAG não registra a pergunta feita à pessoa. O gate só confere se o arquivo existe.'


def aviso_comando_ausente(arq):
    return 'O comando aponta para %s, que não existe no repositório.' % arq


def achar_raiz(dag):
    # sobe da DAG até a pasta com go.mod; sem ela, a checagem de arquivo é pulada
    p = os.path.dirname(os.path.abspath(dag))
    while True:
        if os.path.exists(os.path.join(p, 'go.mod')):
            return p
        pai = os.path.dirname(p)
        if pai == p:
            return None
        p = pai


CAMINHO_NO_GATE = re.compile(r"['\"]((?:[\w.-]+/)+[\w.-]+\.\w{1,5})['\"]")


def aviso_cli_desconhecido(toks):
    return 'O CLI não conhece o comando legoloop %s.' % toks


def aviso_gate_arquivo(cam):
    return 'O gate cita %s, que o nó não declara como entrada nem como saída.' % cam


def cli_desconhecido(n, raiz):
    # roda `legoloop <sub> --help` e devolve "sub1 sub2" se o CLI diz que o comando é desconhecido
    cmd = [x for x in (n.get('command') or []) if isinstance(x, str)]
    exe = os.path.join(raiz, 'bin', 'legoloop.exe') if raiz else None
    if not (exe and os.path.exists(exe) and cmd and os.path.basename(cmd[0]).lower().split('.')[0] == 'legoloop'):
        return None
    toks = []
    for x in cmd[1:]:
        if x.startswith('-') or re.search(r'[{}$]', x):
            break
        toks.append(x)
    if not toks:
        return None
    try:
        r = subprocess.run([exe] + toks[:2] + ['--help'], stdin=subprocess.DEVNULL, capture_output=True,
                           text=True, encoding='utf-8', errors='replace', timeout=20)
    except subprocess.TimeoutExpired:
        return None
    if 'desconhecido' in ((r.stdout or '') + (r.stderr or '')).lower():
        return ' '.join(toks[:2])
    return None


def avisos_de_fidelidade(n, raiz):
    # avisos que a DAG e o disco provam sobre um nó; o verificador exige que estejam no PDF
    out = []
    gate = (n.get('verification') or {}).get('gate') or (n.get('output') or {}).get('gate')
    if n.get('type') in ('human_gate', 'stop_gate') and gate and 'prompt(' not in str(gate):
        out.append(AVISO_SEM_PERGUNTA)
    if gate:
        o2 = n.get('output') or {}
        sai = {str(x).replace('\\', '/') for x in (n.get('context_out') or ([o2['artifact']] if o2.get('artifact') else []))}
        ent = {str(x).replace('\\', '/') for x in (n.get('context_in') or [])}
        for cam in CAMINHO_NO_GATE.findall(str(gate)):
            if cam.replace('\\', '/') not in sai | ent:
                out.append(aviso_gate_arquivo(cam))
    tk = cli_desconhecido(n, raiz)
    if tk:
        out.append(aviso_cli_desconhecido(tk))
    if raiz:
        for x in n.get('command') or []:
            if isinstance(x, str) and EXT_SCRIPT.search(x) and not re.search(r'[{}$*]', x) and not os.path.exists(os.path.join(raiz, x)):
                out.append(aviso_comando_ausente(x))
    return out


def carregar_dag_v5():
    # python -I não importa arquivo vizinho: carrega o adaptador por caminho, sem criar __pycache__
    sys.dont_write_bytecode = True
    spec = importlib.util.spec_from_file_location('dag_v5', os.path.join(AQUI, 'dag_v5.py'))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


CHROMES = ['C:/Program Files/Google/Chrome/Application/chrome.exe',
           'C:/Program Files (x86)/Google/Chrome/Application/chrome.exe',
           '/usr/bin/google-chrome', '/usr/bin/chromium', '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome']
TIPO = {'human_gate': 'Parada humana', 'transform': 'Transformação determinística',
        'agent_cluster': 'Grupo de agentes', 'script': 'Script determinístico'}
MODELO_PT = {'best_available_reasoning_model': 'o melhor modelo de raciocínio disponível',
             'best_available_multimodal_model': 'o melhor modelo disponível que entende imagem',
             'multimodal_when_needed': 'modelo que entende imagem, usado só quando necessário'}
e = html.escape


def ler_json(caminho):
    # aceita JSON puro ou JSON dentro de cerca de markdown (modelos costumam cercar com ```json)
    s = open(caminho, encoding='utf-8-sig').read().strip()
    m = re.match(r'^```[a-zA-Z]*\s*\n(.*?)\n?```\s*$', s, re.S)
    if m:
        s = m.group(1)
    return json.loads(s)


def normalizar(P, avisos):
    # aceita as variações de formato que modelos costumam produzir e avisa do que ignorou
    def como_dict(nome, v):
        if isinstance(v, dict):
            return v
        if isinstance(v, list) and v and all(isinstance(x, dict) for x in v):
            out = {}
            for x in v:
                k = x.get('id') or x.get('termo') or x.get('nome')
                t = x.get('texto') or x.get('explica') or x.get('definicao') or x.get('curto') or x.get('descricao')
                if k and (t or nome == 'glossario'):
                    out[k] = x if nome == 'glossario' else t
            return out
        if v:
            avisos.append('o campo %s deveria ser um objeto (id para texto); veio %s e foi ignorado' % (nome, type(v).__name__))
        return {}
    for k in ('clusters', 'clusters_explica', 'especialistas', 'contratos_explica', 'glossario'):
        if k in P:
            P[k] = como_dict(k, P[k])
    g = {}
    for t, v in (P.get('glossario') or {}).items():
        if isinstance(v, str):
            g[t] = {'curto': v, 'longo': ''}
        elif isinstance(v, dict):
            curto = v.get('curto') or v.get('definicao') or v.get('explicacao') or v.get('descricao')
            if curto:
                g[t] = dict(v, curto=str(curto), longo=str(v.get('longo') or v.get('analogia') or ''))
            else:
                avisos.append('termo %s do glossário sem campo curto; ignorado' % t)
    P['glossario'] = g
    if 'etapas' not in P and 'fases' in P:  # chave antiga, aceita por compatibilidade
        P['etapas'] = P.pop('fases')
    for i, f in enumerate(P.get('etapas') or [], 1):
        if isinstance(f, dict):
            if not f.get('titulo'):
                f['titulo'] = f.get('nome') or f.get('title') or 'Etapa %d' % i
            if not f.get('resumo'):
                f['resumo'] = f.get('texto') or f.get('explica') or f.get('descricao') or ''
    if not isinstance(P.get('nos'), dict):
        raise ValueError('o campo nos deve ser um objeto com um item por nó')


def texto(v):
    if isinstance(v, (list, tuple)):
        return ' '.join(str(x) for x in v)
    return str(v)


def rx_termo(t):
    pad = re.escape(t)
    return re.compile(r'(?<![\w-])' + (('(?i:%s)' % pad) if t == t.lower() else pad) + r'(?![\w-])')


SPLIT = re.compile(r'(<code>.*?</code>|<span class="gt">.*?</span>|<span class="gl">.*?</span>|<[^>]+>)', re.S)
REGIAO = re.compile(r'(<(?:td|li)(?:\s[^>]*)?>|<p class="(?:sub|meta)">|<div class="box">)(.*?)(</(?:td|li|p|div)>)', re.S)


class Glossador:
    # Define cada termo técnico na primeira vez que ele aparece no corpo do documento.
    def __init__(self, g):
        self.g = g
        self.seen = {}
        self.ent = []
        self.mapa = {}
        for k, v in g.items():
            for t in [k] + list(v.get('variantes', [])):
                self.ent.append(t)
                self.mapa[t if t != t.lower() else t.lower()] = k
        self.ent.sort(key=lambda t: -len(t))
        self._cache = (None, None)

    def _rx(self):
        if self._cache[0] == len(self.seen):
            return self._cache[1]
        alts = []
        for t in self.ent:
            k = self.mapa.get(t if t != t.lower() else t.lower())
            if k in self.seen:
                continue
            alts.append(('(?i:%s)' % re.escape(t)) if t == t.lower() else re.escape(t))
        rx = re.compile(r'(?<![\w-])(' + '|'.join(alts) + r')(?![\w-])') if alts else None
        self._cache = (len(self.seen), rx)
        return rx

    def _chave(self, achado):
        return self.mapa.get(achado) or self.mapa.get(achado.lower())

    def _texto(self, seg):
        pos, res = 0, []
        while True:
            rx = self._rx()
            if rx is None:
                break
            m = rx.search(seg, pos)
            if not m:
                break
            k = self._chave(m.group(1))
            if not k:
                break
            self.seen[k] = len(self.seen)
            res.append(seg[pos:m.start()])
            res.append('<span class="gt">%s</span> <span class="gl">(%s)</span>' % (m.group(1), e(self.g[k]['curto'])))
            pos = m.end()
        res.append(seg[pos:])
        return ''.join(res)

    def aplicar(self, inner):
        partes = SPLIT.split(inner)
        for i in range(0, len(partes), 2):
            if partes[i]:
                partes[i] = self._texto(partes[i])
        return ''.join(partes)

    def documento(self, corpo):
        return REGIAO.sub(lambda m: m.group(1) + self.aplicar(m.group(2)) + m.group(3), corpo)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--dag', required=True)
    ap.add_argument('--prosa', required=True)
    ap.add_argument('--saida', required=True, help='PDF final, nome datado AAAA-MM-DD_DOSSIE_<slug>.pdf')
    ap.add_argument('--dados', help='pasta para HTML e PDF bruto (padrão: <saida>/../dados)')
    ap.add_argument('--chrome')
    ap.add_argument('--sem-verificar', action='store_true', help='não roda verificar_dossie.py no fim')
    a = ap.parse_args()

    RAIZ_REPO = achar_raiz(a.dag)
    raw_bytes = open(a.dag, 'rb').read()
    SHA = hashlib.sha256(raw_bytes).hexdigest()
    DV5 = carregar_dag_v5()
    d = DV5.adaptar(json.loads(raw_bytes.decode('utf-8')))
    P = ler_json(a.prosa)
    avisos = []
    normalizar(P, avisos)
    avisos += DV5.ajustar_prosa(P, d)
    for x in avisos:
        print('AVISO:', x)
    NOS = d['nodes']
    for n in NOS:  # DAG legado (v2) guarda gate e saída em output; sem isto o PDF diria "nada" e omitiria o gate real
        o = n.get('output') or {}
        if o.get('artifact') and not n.get('context_out'):
            n['context_out'] = [o['artifact']]
        if o.get('gate') and not (n.get('verification') or {}).get('gate'):
            n['verification'] = dict(n.get('verification') or {}, gate=o['gate'])
    POR_ID = {n['id']: n for n in NOS}
    CONTR = (d.get('ir') or {}).get('contract_registry') or {}
    ES = d.get('execution_strategy') or {}
    PN = P.get('nos', {})
    ESPEC = P.get('especialistas', {})

    faltam = [n['id'] for n in NOS if n['id'] not in PN or not PN[n['id']].get('como')]
    if faltam:
        print('PROSA INCOMPLETA, faltam nós:', ', '.join(faltam)); sys.exit(2)
    etapas_ids = [i for f in P['etapas'] for i in f['nos']]
    if sorted(etapas_ids) != sorted(POR_ID):
        print('As etapas não cobrem exatamente os nós da DAG.'); sys.exit(2)

    glos = json.load(open(os.path.join(AQUI, '..', 'modelos', 'glossario_base.json'), encoding='utf-8'))
    glos.update(P.get('glossario', {}))
    G = Glossador(glos)

    saida = os.path.abspath(a.saida)
    dados = os.path.abspath(a.dados or os.path.join(os.path.dirname(saida), 'dados'))
    os.makedirs(dados, exist_ok=True)
    base = os.path.splitext(os.path.basename(saida))[0]
    HTML = os.path.join(dados, base + '.html')
    RAW = os.path.join(dados, base + '.raw.pdf')

    suc = collections.defaultdict(list)
    for n in NOS:
        for x in n.get('depends_on') or []:
            suc[x].append(n['id'])

    def nome(i):
        return POR_ID[i]['name'] if i in POR_ID else i

    def curto(i):
        return i.split('_')[0]

    def lista_arq(v):
        return ', '.join('<code>%s</code>' % e(x) for x in v) if v else 'nada'

    def com_expl(i):
        ex = ESPEC.get(i)
        return ('<code>%s</code> (%s)' % (e(i), e(ex))) if ex else '<code>%s</code>' % e(i)

    def script_do_no(n):
        cmd = n.get('command') or []
        for x in cmd:
            if isinstance(x, str) and re.search(r'\.(py|ps1|sh|js|go)$', x):
                return x
        return n.get('ref')

    def motor(n):
        pn = PN[n['id']]
        mo = pn.get('motor') or {}
        if not isinstance(mo, dict):
            mo = {'faz': texto(mo)}
        cp = n.get('cluster_policy') or {}
        t = n.get('type')
        sc = script_do_no(n)
        L = []
        # quem executa
        if t == 'human_gate' and not cp:
            quem = 'Uma pessoa. Nenhum programa decide: o processo para e espera a resposta.'
        else:
            q = []
            if cp.get('leader') or cp.get('specialists') or cp.get('parallel_workers'):
                q.append('Grupo de agentes de IA.')
                if cp.get('leader'): q.append('Líder: %s.' % com_expl(cp['leader']))
                esp = cp.get('specialists') or cp.get('parallel_workers')
                if esp: q.append('Especialistas: %s.' % '; '.join(com_expl(x) for x in esp))
            elif cp.get('specialty'):
                q.append('Agente de IA especialista em %s.' % com_expl(cp['specialty']))
            if sc:
                q.append('Script <code>%s</code>.' % e(os.path.basename(sc)))
            if cp.get('model_policy'):
                q.append('Modelo: %s.' % e(MODELO_PT.get(cp['model_policy'], cp['model_policy'])))
            if cp.get('tools_allowlist'):
                q.append('Ferramentas que pode usar: %s.' % ', '.join('<code>%s</code>' % e(x) for x in cp['tools_allowlist']))
            if not q:
                q.append('Regra interna do orquestrador, sem programa próprio declarado.' if t == 'transform' else 'Nenhum motor declarado na DAG.')
            quem = ' '.join(q)
        L.append('<b>Quem executa:</b> %s' % quem)
        if mo.get('faz'):
            L.append('<b>O que faz:</b> %s' % e(texto(mo['faz'])))
        # onde vive
        if mo.get('onde'):
            onde = e(texto(mo['onde']))
        elif sc:
            onde = 'No arquivo <code>%s</code>, dentro do repositório do processo.' % e(sc)
        elif t == 'agent_cluster':
            onde = 'Não é um arquivo: a equipe é descrita no campo <code>cluster_policy</code> deste nó e roda sob o orquestrador.'
        elif t == 'human_gate':
            onde = 'Fora do sistema: a pessoa responde pela tela ou pelo terminal.'
        else:
            onde = 'Ainda não existe: a DAG declara o nó, mas não aponta programa. Precisa de um adaptador.'
        L.append('<b>Onde vive:</b> %s' % onde)
        # como entrega
        c = (n.get('ir_contract') or {}).get('output')
        co = n.get('context_out')
        ent = 'Grava %s' % lista_arq(co) if co else 'Não grava arquivo'
        if c:
            ent += ' e o orquestrador confere o contrato <code>%s</code> antes de liberar os nós seguintes' % e(c)
        ent += '.'
        if mo.get('como'):
            ent += ' ' + e(texto(mo['como']))
        L.append('<b>Como entrega:</b> %s' % ent)
        return '<br>'.join(L)

    def gatilho(n):
        deps = n.get('depends_on') or []
        if not deps:
            return 'É o primeiro nó. Começa quando você inicia a rodada e, por ser parada humana, espera a confirmação.'
        ds = ', '.join('<b>%s</b>' % e(curto(x)) for x in deps)
        t = 'Começa quando %s terminam e seus contratos validam.' % ds
        if len(deps) > 1:
            t += ' É um fan-in: o nó espera todos os caminhos anteriores.'
        elif len(suc[deps[0]]) > 1:
            irm = [curto(x) for x in suc[deps[0]] if x != n['id']]
            t += ' É um fan-out: roda ao mesmo tempo que %s.' % e(', '.join(irm))
        if n.get('type') == 'human_gate':
            t += ' Depois para e espera a confirmação explícita do humano, que retoma o processo do mesmo ponto.'
        return t

    def regras(n):
        c = n.get('ir_contract') or {}
        p = []
        if c:
            p.append('Validação: esquema JSON mais regras de significado do contrato.')
        if c.get('output') and c['output'] in CONTR:
            inv = CONTR[c['output']].get('invariants') or []
            if inv:
                p.append('Invariantes de <code>%s</code>: %s.' % (e(c['output']), '; '.join(e(x) for x in inv)))
        L = n.get('limits') or {}
        if L.get('timeout_seconds'):
            p.append('Limite de tempo (timeout): %d s por tentativa, até %d tentativa(s).' % (L['timeout_seconds'], L.get('max_attempts', 1)))
        elif L:
            p.append('Sem limite de tempo: espera o humano. Uma tentativa.')
        if n.get('loop_policy'):
            lp = n['loop_policy']
            p.append('Laço: até %s iterações; sai quando <code>%s</code>.' % (lp.get('max_iterations'), e(str(lp.get('exit_when')))))
        if n.get('learning_policy'):
            p.append('Aprendizado: grava só candidatos; promoção exige revisão humana.')
        cp = n.get('cluster_policy') or {}
        if cp.get('independence'): p.append('Independência entre quem cria e quem critica.')
        if cp.get('independent_review') or cp.get('independent_verification'): p.append('Revisão independente exigida.')
        extra = PN[n['id']].get('regras')
        if extra: p.append(e(texto(extra)))
        return ' '.join(p) or 'Nenhuma regra declarada na DAG.'

    def linters(n):
        l = n.get('linters') or (n.get('verification') or {}).get('linters')
        if l:
            return ', '.join('<code>%s</code>' % e(x if isinstance(x, str) else json.dumps(x, ensure_ascii=False)) for x in l)
        pl = PN[n['id']].get('linters')
        return e(texto(pl)) if pl else 'Nenhum linter declarado na DAG. Só há validação de contrato.'

    def avisos_do_no(n):
        return avisos_de_fidelidade(n, RAIZ_REPO)

    def primeira_frase(s):
        m = re.match(r'(.+?[.!?])(\s|$)', s.strip())
        return m.group(1) if m else s

    def card(n):
        c = n.get('ir_contract') or {}
        pn = PN[n['id']]
        deps = ', '.join('<b>%s</b> %s' % (e(curto(x)), e(nome(x))) for x in n.get('depends_on') or []) or 'nenhuma'
        inp = ('Contrato de entrada <code>%s</code>.' % e(c['input'])) if c.get('input') else 'Sem contrato de entrada.'
        gate_code = (n.get('verification') or {}).get('gate')
        gate = e(texto(pn.get('gate', 'Gate não descrito em prosa.')))
        if gate_code: gate += '<br><code>%s</code>' % e(str(gate_code))
        cl = n.get('cluster', '')
        cl_txt = e(P.get('clusters', {}).get(cl, cl))
        h = ['<section class="no">',
             '<div class="nh"><span class="id">%s</span><span class="nn">%s</span><span class="tp %s">%s</span></div>' % (e(curto(n['id'])), e(n['name']), 'hum' if n.get('type') == 'human_gate' else '', e(TIPO.get(n.get('type'), str(n.get('type'))))),
             '<div class="cl">Cluster: %s%s</div>' % (cl_txt, (' · Contrato de saída: <code>%s</code>' % e(c['output'])) if c.get('output') else '')]
        leigo = texto(pn.get('leigo') or primeira_frase(texto(pn['como'])))
        rows = [('Em uma frase', '<b>%s</b>' % e(leigo)),
                ('O que recebe', '%s Arquivos: %s.' % (inp, lista_arq(n.get('context_in')) if n.get('context_in') else 'nenhum')),
                ('Gatilho', gatilho(n)),
                ('Como processa', e(texto(pn['como']))),
                ('Dependências', deps),
                ('Motor', motor(n)),
                ('Regras e validações', regras(n)),
                ('Linters', linters(n)),
                ('Gate da Etapa', gate),
                ('O que entrega', 'Arquivos: %s.%s' % (lista_arq(n.get('context_out')), (' Contrato <code>%s</code>.' % e(c['output'])) if c.get('output') else ''))]
        ex = pn.get('exemplo')
        if ex and not isinstance(ex, dict):
            ex = {'entra': texto(ex), 'sai': '(não informado)'}
        if ex:
            rows.append(('Exemplo', '<b>Entra:</b> %s<br><b>Sai:</b> %s<br><i>Exemplo ilustrativo, não é um dado real da rodada.</i>' % (e(texto(ex.get('entra', ''))), e(texto(ex.get('sai', ''))))))
        rows.append(('No processo atual', e(texto(pn.get('atual', 'Não informado.')))))
        if pn.get('aprofundando'):
            rows.append(('Aprofundando', e(texto(pn['aprofundando']))))
        aten = texto(pn['atencao']) if pn.get('atencao') else ''
        for av in avisos_do_no(n):  # defeitos que a DAG e o disco provam; o dossiê não os esconde
            aten = (aten + ' ' if aten else '') + av
        if aten:
            rows.append(('Atenção', e(aten)))
        h.append('<table>')
        for k, v in rows:
            cls = ' class="att"' if k == 'Atenção' else (' class="leigo"' if k == 'Em uma frase' else (' class="prof"' if k == 'Aprofundando' else ''))
            h.append('<tr%s><th>%s</th><td>%s</td></tr>' % (cls, e(k), v))
        h.append('</table></section>')
        return '\n'.join(h)

    def diagrama():
        nivel = {}

        def lv(i):
            if i in nivel: return nivel[i]
            ds = POR_ID[i].get('depends_on') or []
            nivel[i] = 0 if not ds else 1 + max(lv(x) for x in ds)
            return nivel[i]
        for n in NOS: lv(n['id'])
        camadas = collections.defaultdict(list)
        for n in NOS: camadas[nivel[n['id']]].append(n['id'])
        W, PASSO, ALT, TOPO = 720, 42, 28, 40
        pos = {}
        for ni, ids in camadas.items():
            w = min(132, (W - 30) / len(ids) - 8)
            total = len(ids) * (w + 8) - 8
            x0 = (W - total) / 2
            for k, i in enumerate(ids):
                pos[i] = (x0 + k * (w + 8), TOPO + ni * PASSO, w)
        H = TOPO + (max(camadas) + 1) * PASSO + 10
        s = ['<svg viewBox="0 0 %d %d" xmlns="http://www.w3.org/2000/svg" style="width:100%%;height:205mm;font-family:Segoe UI,Arial,sans-serif">' % (W, H)]
        for n in NOS:
            for dp in n.get('depends_on') or []:
                x1, y1, w1 = pos[dp]; x2, y2, w2 = pos[n['id']]
                s.append('<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#94A3B8" stroke-width="0.8" opacity="0.75"/>' % (x1 + w1 / 2, y1 + ALT, x2 + w2 / 2, y2))
        cor = {'human_gate': ('#99F6E4', '#0B534C', 1.6), 'agent_cluster': ('#FFFFFF', '#0F172A', 1.0)}
        for n in NOS:
            x, y, w = pos[n['id']]
            f, st, sw = cor.get(n.get('type'), ('#E2E8F0', '#475569', 1.0))
            s.append('<rect x="%.1f" y="%d" width="%.1f" height="%d" rx="5" fill="%s" stroke="%s" stroke-width="%s"/>' % (x, y, w, ALT, f, st, sw))
            s.append('<text x="%.1f" y="%d" font-size="8" font-weight="700" fill="#0F172A">%s</text>' % (x + 5, y + 12, e(curto(n['id']))))
            nm = n['name']; mx = max(8, int(w / 3.9))
            nm = nm if len(nm) <= mx else nm[:mx - 1] + '…'
            s.append('<text x="%.1f" y="%d" font-size="6.6" fill="#334155">%s</text>' % (x + 5, y + 23, e(nm)))
            if n.get('loop_policy'):
                s.append('<text x="%.1f" y="%d" font-size="6.5" fill="#7A4E00">laço: até %s vezes</text>' % (x + w + 4, y + 18, e(str(n['loop_policy'].get('max_iterations')))))
        lx = 10
        for rot, (f, st) in [('Parada humana', ('#99F6E4', '#0B534C')), ('Grupo de agentes de IA', ('#FFFFFF', '#0F172A')), ('Script ou regra do orquestrador', ('#E2E8F0', '#475569'))]:
            s.append('<rect x="%d" y="12" width="14" height="10" rx="2" fill="%s" stroke="%s"/>' % (lx, f, st))
            s.append('<text x="%d" y="21" font-size="8" fill="#334155">%s</text>' % (lx + 19, e(rot)))
            lx += 30 + len(rot) * 4.4
        s.append('</svg>')
        return ''.join(s)

    prod = collections.defaultdict(list)
    for n in NOS:
        o = (n.get('ir_contract') or {}).get('output')
        if o: prod[o].append(curto(n['id']))
    MULTI = {k: v for k, v in prod.items() if len(v) > 1}
    N_HUM = sum(1 for n in NOS if n.get('type') == 'human_gate')
    N_CMD = sum(1 for n in NOS if n.get('command'))
    N_AGENT = sum(1 for n in NOS if n.get('type') == 'agent_cluster')
    HOJE = datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%d %H:%M UTC')
    titulo = P['titulo']; marca = P.get('marca', 'Lego Loop')
    fonte_nome = os.path.basename(a.dag)

    CSS = '''
@page { size: A4; margin: 20mm 14mm 17mm 14mm; }
* { box-sizing: border-box; }
body { font-family: 'Segoe UI', Arial, sans-serif; font-size: 8.5pt; line-height: 1.3; color: #0F172A; margin: 0; }
code { font-family: Consolas, monospace; font-size: 8pt; background: #F1F5F9; padding: 0 3px; border-radius: 3px; color: #0B534C; word-break: break-all; }
h1 { font-size: 30pt; line-height: 1.1; margin: 0 0 8px; color: #0F172A; }
h2 { font-size: 16pt; margin: 0 0 4px; color: #0F172A; }
h3 { font-size: 11pt; margin: 12px 0 4px; color: #0B534C; }
.eyebrow { font-size: 8pt; letter-spacing: .12em; color: #0B534C; font-weight: 700; text-transform: uppercase; }
.sub { color: #475569; font-size: 10pt; margin: 0 0 12px; }
.cover { page-break-after: always; padding-top: 30mm; }
.kpis { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; margin: 18px 0; }
.kpi { background: #F8FAFC; border: 1px solid #E2E8F0; border-radius: 8px; padding: 10px 12px; }
.kpi b { display: block; font-size: 20pt; color: #0B534C; line-height: 1.1; }
.kpi span { font-size: 8pt; color: #475569; }
.meta { font-size: 8.2pt; color: #475569; margin-top: 14px; }
.box { background: #EAF4F2; border: 1px solid #0B534C33; border-radius: 8px; padding: 9px 12px; margin: 10px 0; }
.sec { page-break-before: always; }
.fase { margin: 0 0 10px; padding-bottom: 6px; border-bottom: 2px solid #0B534C; }
.no { break-inside: avoid; border: 1px solid #E2E8F0; border-radius: 8px; margin: 0 0 11px; overflow: hidden; }
.nh { background: #0F172A; color: #fff; padding: 6px 10px; display: flex; align-items: center; gap: 8px; }
.nh .id { background: #99F6E4; color: #0F172A; font-weight: 700; font-size: 8.5pt; padding: 1px 7px; border-radius: 10px; }
.nh .nn { font-weight: 600; font-size: 10pt; flex: 1; }
.nh .tp { font-size: 7.5pt; color: #CBD5E1; }
.nh .tp.hum { color: #99F6E4; font-weight: 700; }
.cl { background: #F1F5F9; font-size: 7.8pt; color: #475569; padding: 3px 10px; }
table { width: 100%; border-collapse: collapse; }
th { width: 17%; text-align: left; vertical-align: top; font-size: 7.2pt; color: #0B534C; text-transform: uppercase; letter-spacing: .03em; padding: 3px 6px 3px 9px; border-top: 1px solid #E2E8F0; background: #F8FAFC; }
td { vertical-align: top; padding: 3px 9px 3px 6px; border-top: 1px solid #E2E8F0; }
tr.att td, tr.att th { background: #FFF7E6; color: #5B3A00; }
tr.att th { color: #7A4E00; }
tr.leigo td, tr.leigo th { background: #EAF4F2; }
tr.prof td, tr.prof th { background: #F1F5F9; }
.gt { font-weight: 600; }
.gl { color: #0B534C; font-style: italic; font-size: 7.8pt; }
.tb th { width: auto; text-transform: none; font-size: 8pt; }
.tb td { font-size: 8.4pt; }
.diag { break-inside: avoid; }
ul { margin: 4px 0 4px 16px; padding: 0; }
li { margin: 2px 0; }
'''
    N = len(NOS)
    h = ['<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><title>%s</title><style>%s</style></head><body>' % (e(titulo), CSS)]
    h.append('<div class="cover"><div class="eyebrow">Lego Loop · Dossiê de processo · %s</div><h1>%s</h1>' % (e(marca), e(titulo)))
    h.append('<p class="sub">%s</p><div class="kpis">' % e(P.get('subtitulo', 'Para cada nó: o que recebe, o que dispara, como processa, de quem depende, qual motor usa, quais regras e gates vigoram e o que entrega.')))
    kp = [(N, 'nós no grafo'), (len(d.get('clusters') or []), 'clusters declarados'), (len(CONTR), 'contratos IR'),
          (N_HUM, 'paradas humanas'), (N_AGENT, 'nós de grupo de agentes'), ('%d de %d' % (N_CMD, N), 'nós com script declarado')]
    for v, t in kp:
        h.append('<div class="kpi"><b>%s</b><span>%s</span></div>' % (v, t))
    h.append('</div>')
    status = (d.get('compatibility') or {}).get('status')
    aviso = P.get('aviso') or (('A DAG é uma proposta. O campo <code>compatibility.status</code> diz <code>%s</code>. Este dossiê descreve o que está escrito no arquivo, sem afirmar que o executor roda esse grafo.' % e(status)) if status else None)
    if aviso: h.append('<div class="box"><b>Aviso de status.</b> %s</div>' % aviso)
    h.append('<div class="box"><b>Como este documento foi escrito.</b> Cada termo técnico é explicado na primeira vez que aparece, em itálico e entre parênteses, e todos reaparecem no glossário final. Cada ficha começa com uma frase em linguagem comum e termina com um bloco “Aprofundando” para quem quer o detalhe técnico.</div>')
    h.append('<p class="meta">Fonte: <code>%s</code> · SHA-256 <code>%s</code><br>Gerado em %s%s</p></div>' % (e(fonte_nome), SHA, HOJE, (' · ' + e(P['comparado_com'])) if P.get('comparado_com') else ''))

    h.append('<div class="sec" style="page-break-before:auto"><div class="eyebrow">SEÇÃO 01 · COMO LER</div><h2>Os campos de cada nó</h2>')
    h.append('<p class="sub">Todo nó tem a mesma ficha. Assim você compara um nó com outro sem reaprender o formato.</p><table class="tb">')
    for k, v in [('Em uma frase', 'O nó explicado em linguagem comum, para qualquer leitor.'),
                 ('O que recebe', 'Os arquivos de entrada e o contrato que eles precisam cumprir.'),
                 ('Gatilho', 'O evento que inicia o nó: o fim das dependências ou a ação humana.'),
                 ('Como processa', 'O trabalho do nó, em palavras simples.'),
                 ('Dependências', 'Os nós que precisam terminar antes.'),
                 ('Motor', 'O motor é quem executa o trabalho. A ficha diz quem é, o que faz, onde vive e como entrega o resultado.'),
                 ('Regras e validações', 'Contrato, limite de tempo, tentativas e o que acontece na falha.'),
                 ('Linters', 'Cada linter é um verificador automático de forma. Se a DAG não declara nenhum, o campo diz isso.'),
                 ('Gate da Etapa', 'O gate é a condição que precisa ser verdadeira para o nó contar como pronto.'),
                 ('O que entrega', 'Os arquivos de saída e o contrato que eles cumprem.'),
                 ('Exemplo', 'Uma entrada e uma saída ilustrativas, para enxergar o nó funcionando.'),
                 ('No processo atual', 'Como esse nó existe hoje.'),
                 ('Aprofundando', 'O detalhe técnico para quem quer ir além da explicação comum.'),
                 ('Atenção', 'Pontos que pedem decisão ou correção antes de implementar.')]:
        h.append('<tr><th>%s</th><td>%s</td></tr>' % (e(k), e(v)))
    h.append('</table><h3>Regras que valem para todos os nós</h3><ul>')
    conc = ES.get('concurrency') or {}; rel = ES.get('reliability') or {}
    if conc: h.append('<li>Paralelismo limitado: até %s nós ao mesmo tempo e %s trabalhadores por cluster.</li>' % (conc.get('max_parallel_nodes'), conc.get('per_cluster_worker_limit')))
    if rel: h.append('<li>Tempo padrão de %s s por nó, até %s tentativas, com espera crescente entre elas. Chave de idempotência: <code>%s</code>.</li>' % (rel.get('default_timeout_sec'), rel.get('max_attempts_default'), e(str(rel.get('idempotency_key')))))
    for t in P.get('regras_globais', []): h.append('<li>%s</li>' % e(t))
    h.append('</ul>')
    if d.get('global_invariants'):
        h.append('<h3>Invariantes globais</h3><ul>')
        for g in d['global_invariants']: h.append('<li>%s</li>' % e(g))
        h.append('</ul>')
    h.append('</div>')

    h.append('<div class="sec diag"><div class="eyebrow">SEÇÃO 01 · MAPA DO PROCESSO</div><h2>O grafo inteiro numa página</h2>')
    h.append('<p class="sub">Cada caixa é um nó. As linhas mostram quem precisa terminar antes de quem. Os nós na mesma linha horizontal podem rodar ao mesmo tempo.</p>')
    h.append(diagrama())
    h.append('</div>')

    if d.get('clusters'):
        h.append('<div class="sec"><div class="eyebrow">SEÇÃO 01 · QUEM FAZ O QUÊ</div><h2>Os clusters e seus especialistas</h2>')
        h.append('<p class="sub">Um cluster é uma equipe de agentes de IA dedicada a um tema. Cada nó de grupo de agentes chama o cluster certo. Abaixo, o que cada equipe faz e o que cada especialista faz dentro dela.</p><table class="tb"><tr><th>Cluster</th><th>O que faz</th><th>Líder e especialistas</th></tr>')
        for c in d['clusters']:
            ids = [x for x in [c.get('leader')] + list(c.get('specialists') or []) if x]
            lista = '<br>'.join(('<b>Líder</b> ' if x == c.get('leader') else '') + com_expl(x) for x in ids)
            h.append('<tr><td><b>%s</b></td><td>%s</td><td>%s</td></tr>' % (e(P.get('clusters', {}).get(c['id'], c['id'])), e(P.get('clusters_explica', {}).get(c['id'], c.get('role', ''))), lista))
        h.append('</table></div>')

    if CONTR:
        h.append('<div class="sec"><div class="eyebrow">SEÇÃO 01 · CONTRATOS IR</div><h2>Os %d contratos e quem os produz</h2>' % len(CONTR))
        h.append('<p class="sub">Um contrato é o formato combinado de um arquivo. Quando vários nós escrevem o mesmo contrato, fica difícil saber quem é o dono do dado.</p><table class="tb"><tr><th>Contrato</th><th>O que é</th><th>Campos obrigatórios</th><th>Nós que produzem</th></tr>')
        for k, v in CONTR.items():
            ps = prod.get(k, [])
            h.append('<tr><td><code>%s</code></td><td>%s</td><td>%d</td><td>%s%s</td></tr>' % (e(k), e(P.get('contratos_explica', {}).get(k, '')), len(v.get('required') or []), e(', '.join(ps)), ' <b>(vários)</b>' if len(ps) > 1 else ''))
        h.append('</table></div>')

    for fi, f in enumerate(P['etapas'], 1):
        h.append('<div class="sec"><div class="fase"><div class="eyebrow">%s</div><h2>%s</h2><div class="sub" style="margin:0">%s</div></div>' % (e(f.get('secao', 'ETAPA %d' % fi)), e(f.get('titulo', 'Etapa %d' % fi)), e(texto(f.get('resumo') or f.get('texto') or ''))))
        for i in f['nos']: h.append(card(POR_ID[i]))
        h.append('</div>')

    h.append('<div class="sec"><div class="eyebrow">LEITURA PARA A DECISÃO</div><h2>O que lapidar antes de fabricar</h2><p class="sub">Estes pontos saem da leitura nó a nó. Cada um precisa de uma decisão.</p><ul>')
    if MULTI:
        mv = ', '.join('%s (%d)' % (k, len(v)) for k, v in MULTI.items())
        h.append('<li><b>Dono do dado.</b> %d dos %d contratos têm vários produtores: %s.</li>' % (len(MULTI), len(CONTR), e(mv)))
    if N_CMD < N:
        h.append('<li><b>Motores ausentes.</b> Só %d dos %d nós declaram script. Os outros %d precisam de adaptador.</li>' % (N_CMD, N, N - N_CMD))
    for it in P.get('decisoes', []):
        if isinstance(it, dict):
            h.append('<li><b>%s.</b> %s</li>' % (e(texto(it.get('titulo', 'Decisão'))), e(texto(it.get('texto', '')))))
        else:
            h.append('<li>%s</li>' % e(texto(it)))
    h.append('</ul><div class="box"><b>Limite deste dossiê.</b> %s</div></div>' % e(P.get('limite', 'Ele descreve o arquivo da DAG. Não executei o grafo, e o texto “no processo atual” vem da prosa informada.')))

    corpo = G.documento('\n'.join(h))
    visivel = html.unescape(re.sub(r'<[^>]+>', ' ', re.sub(r'<style.*?</style>', '', corpo, flags=re.S)))
    extras = []
    for k, v in glos.items():
        if k in G.seen:
            continue
        if any(rx_termo(t).search(visivel) for t in [k] + list(v.get('variantes', []))):
            extras.append(k)
    todos = sorted(set(G.seen) | set(extras), key=lambda x: x.lower())
    json.dump({'definidos_no_texto': sorted(G.seen), 'so_rotulo_ou_codigo': sorted(extras)}, open(os.path.join(dados, base + '.glossario.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    gl = ['<div class="sec"><div class="eyebrow">GLOSSÁRIO</div><h2>Os termos técnicos deste dossiê</h2><p class="sub">Todo termo explicado entre parênteses no texto aparece aqui, em ordem alfabética, com uma explicação mais completa.</p><table class="tb"><tr><th>Termo</th><th>Em uma frase</th><th>Explicação</th></tr>']
    for k in todos:
        nota = '' if k in G.seen else '<br><span class="gl">aparece em rótulo, mapa ou código</span>'
        gl.append('<tr><td><b>%s</b>%s</td><td>%s</td><td>%s</td></tr>' % (e(k), nota, e(glos[k]['curto']), e(glos[k].get('longo', ''))))
    gl.append('</table></div></body></html>')
    open(HTML, 'w', encoding='utf-8').write(corpo + '\n'.join(gl))
    print('html:', HTML, os.path.getsize(HTML), 'bytes | termos definidos no texto:', len(G.seen), '| só em rótulo ou código:', len(extras))

    chrome = a.chrome or next((c for c in CHROMES if os.path.exists(c)), None)
    if not chrome:
        print('CHROME NÃO ENCONTRADO'); sys.exit(1)
    perfil = tempfile.mkdtemp(prefix='chrome-dossie-')
    if os.path.exists(RAW): os.remove(RAW)
    cmd = [chrome, '--headless=new', '--disable-gpu', '--no-sandbox', '--no-pdf-header-footer', '--user-data-dir=' + perfil,
           '--print-to-pdf=' + RAW, 'file:///' + HTML.replace('\\', '/')]
    try:
        r = subprocess.run(cmd, stdin=subprocess.DEVNULL, capture_output=True, timeout=90)
        print('chrome saiu com', r.returncode)
    except subprocess.TimeoutExpired:
        print('chrome estourou 90 s')
    shutil.rmtree(perfil, ignore_errors=True)
    if not os.path.exists(RAW):
        print('SEM PDF BRUTO'); sys.exit(1)

    doc = fitz.open(RAW)
    total = len(doc)
    cinza = (0.28, 0.33, 0.41); teal = (0.043, 0.325, 0.298)
    for i, pg in enumerate(doc):
        if i == 0: continue
        w, hh = pg.rect.width, pg.rect.height
        pg.insert_text((40, 36), 'LEGO LOOP · DOSSIÊ DE PROCESSO', fontsize=7, fontname='hebo', color=teal)
        t = P.get('cabecalho_direita', '%s · %s' % (marca, titulo))
        pg.insert_text((w - 40 - fitz.get_text_length(t, fontname='helv', fontsize=7), 36), t, fontsize=7, fontname='helv', color=cinza)
        pg.draw_line((40, 42), (w - 40, 42), color=(0.886, 0.91, 0.941), width=0.6)
        pg.draw_line((40, hh - 36), (w - 40, hh - 36), color=(0.886, 0.91, 0.941), width=0.6)
        pg.insert_text((40, hh - 24), 'SHA-256 da fonte: %s…' % SHA[:16], fontsize=6.5, fontname='helv', color=cinza)
        t = 'Página %d de %d' % (i + 1, total)
        pg.insert_text((w - 40 - fitz.get_text_length(t, fontname='helv', fontsize=7), hh - 24), t, fontsize=7, fontname='helv', color=cinza)
    doc.set_metadata({'title': '%s · %s' % (titulo, marca), 'author': 'Lego Loop', 'subject': 'Dossiê em prosa de %d nós' % N})
    doc.save(saida, garbage=3, deflate=True)
    print('pdf:', saida, total, 'paginas', os.path.getsize(saida), 'bytes')
    if a.sem_verificar:
        return
    ver = os.path.join(AQUI, 'verificar_dossie.py')
    r = subprocess.run([sys.executable, '-I', ver, saida, a.dag, a.prosa], stdin=subprocess.DEVNULL, capture_output=True, text=True, encoding='utf-8', timeout=120)
    print((r.stdout or '').strip())
    if r.returncode != 0:
        print((r.stderr or '').strip()[-400:])
        sys.exit(r.returncode)


if __name__ == '__main__':
    try:
        main()
    except (KeyError, AttributeError, TypeError, ValueError, IndexError) as exc:
        print('PROSA COM FORMATO INESPERADO: %s: %s' % (type(exc).__name__, exc))
        print('Compare com skills/legoloop-dossie-pdf/modelos/prosa.exemplo-dag-v3.json e corrija o prosa.json.')
        sys.exit(2)
