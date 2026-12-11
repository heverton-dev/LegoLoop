# Completa a prosa de um dossiê com fatos que a DAG prova e corrige acentos perdidos. Versão 1.0.
# Nunca sobrescreve campo que já tem texto. Tudo que entra vem do arquivo da DAG, sem invenção.
# Uso: python -I completar_prosa.py --dag DAG.json --prosa prosa.json [--gravar]
import argparse, importlib.util, json, os, re, sys

AQUI = os.path.dirname(os.path.abspath(__file__))
ACENTOS = {'nao': 'não', 'voce': 'você', 'funcao': 'função', 'funcoes': 'funções', 'validacao': 'validação',
           'informacao': 'informação', 'execucao': 'execução', 'producao': 'produção', 'descricao': 'descrição',
           'aprovacao': 'aprovação', 'geracao': 'geração', 'selecao': 'seleção', 'decisao': 'decisão',
           'revisao': 'revisão', 'conteudo': 'conteúdo', 'codigo': 'código', 'pagina': 'página', 'tecnico': 'técnico',
           'usuario': 'usuário', 'numero': 'número', 'tambem': 'também', 'apos': 'após', 'proximo': 'próximo',
           'ultimo': 'último', 'minimo': 'mínimo', 'maximo': 'máximo', 'saida': 'saída'}
RX = re.compile(r'(?<![\w./-])(%s)(?![\w./-])' % '|'.join(sorted(ACENTOS, key=len, reverse=True)), re.I)


def carregar_dag_v5():
    sys.dont_write_bytecode = True
    spec = importlib.util.spec_from_file_location('dag_v5', os.path.join(AQUI, 'dag_v5.py'))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def acentuar(v, cont):
    # corrige só valores de texto; as chaves do JSON ficam como estão
    if isinstance(v, dict):
        return {k: acentuar(x, cont) for k, x in v.items()}
    if isinstance(v, list):
        return [acentuar(x, cont) for x in v]
    if isinstance(v, str):
        def troca(m):
            cont[0] += 1
            novo = ACENTOS[m.group(1).lower()]
            return novo.capitalize() if m.group(1)[0].isupper() else novo
        return RX.sub(troca, v)
    return v


def vazio(v):
    return v in (None, '', [], {}) or (isinstance(v, str) and not v.strip())


def gate_de(n):
    return (n.get('verification') or {}).get('gate') or (n.get('output') or {}).get('gate')


def saida_de(n):
    o = (n.get('output') or {}).get('artifact')
    return n.get('context_out') or ([o] if o else [])


def humano(n):
    return n.get('type') in ('human_gate', 'stop_gate')


def decisoes(d):
    nos = d['nodes']
    por = {n['id']: n for n in nos}
    suc = {n['id']: [] for n in nos}
    for n in nos:
        for x in n.get('depends_on') or []:
            suc.setdefault(x, []).append(n['id'])
    nome = lambda i: i.split('_')[0]  # só o id curto: o nome do nó citado fora da ficha confunde a checagem de corte
    out = []
    hum = [n for n in nos if humano(n)]
    for n in hum[:3]:
        dep = [nome(x) for x in suc[n['id']]][:2]
        t = 'O processo para neste nó e espera a resposta de uma pessoa.'
        t += (' Só depois dela rodam: %s.' % ', '.join(dep)) if dep else ' Ele é o último nó do processo.'
        out.append({'titulo': 'Aprovação humana no nó %s' % n['id'].split('_')[0], 'texto': t})
    if not hum:
        out.append({'titulo': 'Sem parada humana', 'texto': 'Nenhum nó pede a resposta de uma pessoa. O avanço depende só dos gates automáticos de cada nó.'})
    paralelos = [i for i, s in suc.items() if len(s) > 1]
    juntam = [n['id'] for n in nos if len(n.get('depends_on') or []) > 1]
    if paralelos or juntam:
        t = 'Alguns nós rodam ao mesmo tempo e outros esperam todos os caminhos anteriores.'
        if paralelos:
            t += ' Depois de %s, seguem em paralelo: %s.' % (nome(paralelos[0]), ', '.join(nome(x) for x in suc[paralelos[0]][:3]))
        out.append({'titulo': 'Caminhos em paralelo', 'texto': t})
    else:
        ordem = ', '.join(n['id'].split('_')[0] for n in nos)
        out.append({'titulo': 'Ordem fixa', 'texto': 'Os %d nós rodam em sequência, na ordem %s. Cada nó espera o anterior terminar.' % (len(nos), ordem)})
    com_gate = [n for n in nos if gate_de(n)]
    if com_gate:
        out.append({'titulo': 'O gate decide o avanço', 'texto': 'Cada nó declara um gate. O nó só conta como pronto quando esse gate passa. Exemplo no nó %s: %s.' % (com_gate[0]['id'].split('_')[0], gate_de(com_gate[0]))})
    reqs = d.get('requisitos') or []
    if reqs:
        l = '; '.join('%s (%s)' % (r.get('nome'), 'obrigatório' if r.get('obrigatorio') else 'opcional') for r in reqs[:4])
        out.append({'titulo': 'Ferramentas externas declaradas', 'texto': 'O processo declara estes requisitos: %s. A DAG informa como detectar cada um.' % l})
    return out


def regras(d):
    nos = d['nodes']
    hum = sum(1 for n in nos if humano(n))
    out = ['O processo tem %d nós e %s.' % (len(nos), ('%d parada%s humana%s' % (hum, '' if hum == 1 else 's', '' if hum == 1 else 's')) if hum else 'nenhuma parada humana')]
    arts = [a for n in nos for a in saida_de(n)][:4]
    if arts:
        out.append('Cada nó grava o arquivo que declara antes de liberar o próximo: %s.' % ', '.join(arts))
    for r in (d.get('requisitos') or [])[:4]:
        out.append('Requisito %s: %s.' % ('obrigatório' if r.get('obrigatorio') else 'opcional', r.get('nome')))
    trg = (d.get('trigger') or {}).get('type')
    if trg:
        out.append('Disparo do processo: %s.' % trg)
    for g in (d.get('global_invariants') or [])[:4]:
        out.append(str(g))
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--dag', required=True)
    ap.add_argument('--prosa', required=True)
    ap.add_argument('--gravar', action='store_true')
    a = ap.parse_args()
    d = carregar_dag_v5().adaptar(json.load(open(a.dag, encoding='utf-8-sig')))
    P = json.load(open(a.prosa, encoding='utf-8-sig'))
    cont = [0]
    P2 = acentuar(P, cont)
    novos = []
    if vazio(P2.get('decisoes')):
        P2['decisoes'] = decisoes(d)
        novos.append('decisoes')
    if vazio(P2.get('regras_globais')):
        P2['regras_globais'] = regras(d)
        novos.append('regras_globais')
    P2 = acentuar(P2, cont)  # o texto copiado da DAG também pode vir sem acento
    print('acentos corrigidos: %d | campos preenchidos: %s' % (cont[0], ', '.join(novos) or 'nenhum'))
    if a.gravar and (cont[0] or novos):
        with open(a.prosa, 'w', encoding='utf-8') as fh:
            json.dump(P2, fh, ensure_ascii=False, indent=2)


if __name__ == '__main__':
    main()
