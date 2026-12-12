# Gera a prosa-base de um dossiê só com fatos que a DAG prova. Versão 1.0.
# Nada é inventado: cada frase vem de um campo da DAG (nome, comando, gate, arquivos, dependências, limites).
# Uso: python -I gerar_prosa_base.py --dag DAG.json --saida prosa.json [--forcar]
import argparse, importlib.util, json, os, re, sys

AQUI = os.path.dirname(os.path.abspath(__file__))
EXT = re.compile(r'\.(py|ps1|sh|js|ts|go)$')


def carregar(nome):
    sys.dont_write_bytecode = True
    spec = importlib.util.spec_from_file_location(nome, os.path.join(AQUI, nome + '.py'))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def raiz_do(dag):
    p = os.path.dirname(os.path.abspath(dag))
    while True:
        if os.path.exists(os.path.join(p, 'go.mod')):
            return p
        pai = os.path.dirname(p)
        if pai == p:
            return None
        p = pai


def lista(v):
    return ', '.join(str(x) for x in v) if v else ''


def pergunta(gate):
    m = re.match(r"prompt\('(.*)'\)\s*$", str(gate or ''), re.S)
    return m.group(1) if m else None


def script_do(n, raiz):
    for x in n.get('command') or []:
        if isinstance(x, str) and EXT.search(x) and not re.search(r'[{}$*]', x):
            if raiz and os.path.exists(os.path.join(raiz, x)):
                return x
    ref = n.get('ref')
    if isinstance(ref, str) and raiz and os.path.exists(os.path.join(raiz, ref)):
        return ref
    return None


def profundidade(nos):
    por = {n['id']: n for n in nos}
    memo = {}

    def prof(i):
        if i not in memo:
            memo[i] = 0
            ds = [x for x in (por[i].get('depends_on') or []) if x in por]
            memo[i] = 1 + max([prof(x) for x in ds]) if ds else 0
        return memo[i]
    return {n['id']: prof(n['id']) for n in nos}


def no_prosa(n, raiz):
    gate = (n.get('verification') or {}).get('gate') or (n.get('output') or {}).get('gate') or ''
    ent = n.get('context_in') or []
    sai = n.get('context_out') or []
    humano = n.get('type') in ('human_gate', 'stop_gate')
    nome = n.get('name') or n['id']
    cmd = [str(x) for x in (n.get('command') or [])]
    pg = pergunta(gate)
    scr = script_do(n, raiz)
    dep = n.get('depends_on') or []
    if humano:
        leigo = 'Uma pessoa decide neste nó: %s.' % nome
        como = 'O processo para e espera a resposta da pessoa.'
        if pg:
            como += ' A pergunta é: %s' % pg
        motor = {'faz': 'Pergunta à pessoa e registra a decisão.', 'onde': 'Conversa com o usuário no harness.', 'como': 'Parada obrigatória do tipo %s.' % n.get('type')}
        gate_txt = ('A pessoa responde sim à pergunta do nó.' if pg else 'O gate declarado é: %s.' % gate)
    else:
        leigo = 'O sistema executa este nó: %s.' % nome
        if cmd:
            como = 'Executa o comando %s.' % ' '.join(cmd)
        elif n.get('ref'):
            como = 'Executa a referência %s.' % n['ref']
        else:
            como = 'O nó do tipo %s executa o que o nome declara.' % (n.get('type') or 'não declarado')
        if ent:
            como += ' Lê %s.' % lista(ent)
        if sai:
            como += ' Grava %s.' % lista(sai)
        motor = {'faz': nome + '.', 'onde': scr or (('Comando %s.' % ' '.join(cmd[:3])) if cmd else 'Nó do tipo %s.' % (n.get('type') or 'não declarado')),
                 'como': 'O orquestrador executa o nó e confere o gate.'}
        gate_txt = 'O gate declarado é: %s.' % gate if gate else 'A DAG não declara gate para este nó.'
    prof = []
    if dep:
        prof.append('Depende de %s.' % lista(dep))
    else:
        prof.append('Este nó não depende de outro nó.')
    t = n.get('timeout_sec') or (n.get('limits') or {}).get('timeout_seconds')
    if t:
        prof.append('O limite de tempo é de %s segundos.' % t)
    return {
        'leigo': leigo,
        'como': como,
        'aprofundando': ' '.join(prof),
        'exemplo': {'entra': ('Os arquivos %s.' % lista(ent)) if ent else 'Nenhum arquivo de entrada declarado.',
                    'sai': ('Os arquivos %s.' % lista(sai)) if sai else 'Nenhum arquivo de saída declarado.'},
        'motor': motor,
        'gate': gate_txt,
        'atual': 'Nó %s do processo, do tipo %s.' % (n['id'], n.get('type') or 'não declarado'),
        'atencao': [],
        'regras': ('Escreve %s.' % lista(sai)) if sai else 'Nenhuma escrita declarada.',
        'linters': 'Nenhum linter declarado.',
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--dag', required=True)
    ap.add_argument('--saida', required=True)
    ap.add_argument('--forcar', action='store_true')
    a = ap.parse_args()
    if os.path.exists(a.saida) and not a.forcar:
        print('prosa já existe, nada feito: %s' % a.saida)
        return
    raiz = raiz_do(a.dag)
    bruto = json.load(open(a.dag, encoding='utf-8-sig'))
    d = carregar('dag_v5').adaptar(bruto)
    nos = d['nodes']
    slug = os.path.basename(os.path.dirname(os.path.abspath(a.dag)))
    slug = slug[len('legoloop-'):] if slug.startswith('legoloop-') else slug
    nome = slug.replace('-', ' ')
    ncl = bruto.get('clusters') if isinstance(bruto.get('clusters'), dict) else {}
    clusters = {k: k.replace('cluster_', '').replace('_', ' ').capitalize() for k in ncl}
    cl_expl = {}
    for k in ncl:
        papel = (ncl[k] or {}).get('role') if isinstance(ncl[k], dict) else None
        cl_expl[k] = (papel + '.') if papel else 'Grupo de nós declarado na DAG.'
    contratos = {}
    reg = ((d.get('ir') or {}).get('contract_registry')) or {}
    for k, v in reg.items():
        campos = lista((v or {}).get('required_fields'))
        contratos[k] = 'O contrato declara estes campos obrigatórios: %s.' % campos if campos else 'Contrato declarado na DAG.'
    prof = profundidade(nos)
    etapas = []
    for k in sorted(set(prof.values())):
        ids = [n['id'] for n in nos if prof[n['id']] == k]
        nm = [next(n for n in nos if n['id'] == i).get('name') or i for i in ids]
        etapas.append({'secao': 'SEÇÃO 02 · ETAPA %d' % (k + 1), 'titulo': nm[0][:60],
                       'resumo': ('; '.join(nm))[:200] + '.', 'nos': ids})
    prosa = {
        'titulo': 'O processo %s explicado nó a nó' % nome,
        'marca': 'LegoLoop',
        'subtitulo': 'Para cada um dos %d nós: o que recebe, como roda, qual gate vale e o que entrega. Só com o que está escrito na DAG.' % len(nos),
        'comparado_com': 'Sem comparação: primeiro desenho canônico deste processo.',
        'cabecalho_direita': 'LegoLoop · Processo %s' % nome,
        'clusters': clusters,
        'clusters_explica': cl_expl,
        'especialistas': {},
        'contratos_explica': contratos,
        'decisoes': [],
        'regras_globais': [],
        'limite': 'O dossiê descreve o que está escrito no arquivo do processo. Este dossiê não executou o grafo.',
        'etapas': etapas,
        'nos': {n['id']: no_prosa(n, raiz) for n in nos},
        'glossario': {},
    }
    with open(a.saida, 'w', encoding='utf-8') as fh:
        json.dump(prosa, fh, ensure_ascii=False, indent=2)
    print('prosa gerada: %s (%d nós)' % (a.saida, len(nos)))


if __name__ == '__main__':
    main()
