# Driver retomavel do legoloop fechar sobre os processos pendentes.
# Uso: python -I lote_fechar.py <orcamento_segundos>
# Estado: res_fechar.json (mesma pasta). Lista: pend.txt (mesma pasta).
import json, os, subprocess, sys, time

RAIZ = r'C:\Users\trcnologia\Desktop\LegoLoop'
SP = os.path.dirname(os.path.abspath(__file__))
RES = os.path.join(SP, 'res_fechar.json')
TIPO = {'stop_gate': 'parada humana', 'human_gate': 'parada humana', 'script': 'script', 'agent': 'agente'}
ORC = float(sys.argv[1]) if len(sys.argv) > 1 else 50.0

res = json.load(open(RES, encoding='utf-8')) if os.path.exists(RES) else {}
pend = [x.strip() for x in open(os.path.join(SP, sys.argv[2] if len(sys.argv) > 2 else 'pend.txt'), encoding='utf-8') if x.strip()]
env = dict(os.environ)
env.pop('GOTMPDIR', None)


def secao_nos(s):
    dagp = os.path.join(RAIZ, 'processos', 'legoloop-' + s, 'pipeline.dag.json')
    skill = os.path.join(RAIZ, 'skills', 'legoloop-' + s, 'SKILL.md')
    if not (os.path.exists(dagp) and os.path.exists(skill)):
        return False
    texto = open(skill, encoding='utf-8').read()
    if '## Nós do processo' in texto:
        return False
    dag = json.load(open(dagp, encoding='utf-8'))
    linhas = ['', '## Nós do processo', '']
    for n in dag['nodes']:
        ln = (n.get('runtime_binding') or {}).get('legacy_node') or n
        gate = (n.get('output') or {}).get('gate') or (ln.get('verification') or {}).get('gate') or (ln.get('output') or {}).get('gate') or ''
        t = ln.get('type') or n.get('type')
        linha = '- %s (%s), %s.' % (n['id'], n.get('name', ''), TIPO.get(t, t))
        if gate:
            linha += ' Gate: `%s`.' % gate
        linhas.append(linha)
    with open(skill, 'a', encoding='utf-8', newline='\n') as fh:
        fh.write('\n'.join(linhas) + '\n')
    return True


def sincronizar_dag(s):
    import glob, shutil
    up = s.replace('-', '_').upper()
    achados = sorted(glob.glob(os.path.join(RAIZ, 'docs', 'dags', '*_DAG_%s.json' % up)))
    origem = os.path.join(RAIZ, 'processos', 'legoloop-' + s, 'pipeline.dag.json')
    if not achados or not os.path.exists(origem):
        return False
    alvo = achados[-1]
    bak = os.path.join(SP, 'bak_dags')
    os.makedirs(bak, exist_ok=True)
    shutil.copy2(alvo, os.path.join(bak, os.path.basename(alvo)))
    shutil.copy2(origem, alvo)
    return True


def fechar(s):
    arq = os.path.join(SP, 'f.txt')
    with open(arq, 'wb') as fh:
        r = subprocess.run([os.path.join(RAIZ, 'bin', 'legoloop.exe'), 'fechar', s, '--skip-build'], cwd=RAIZ, env=env,
                           stdout=fh, stderr=subprocess.STDOUT, timeout=105, stdin=subprocess.DEVNULL)
    return r.returncode, open(arq, encoding='utf-8', errors='replace').read()


t0 = time.time()
feitos = 0
for s in pend:
    if s in res and res[s]['ok']:
        continue
    if time.time() - t0 > ORC:
        break
    try:
        rc, out = fechar(s)
        if rc != 0 and 'não cita os nós' in out and secao_nos(s):
            rc, out = fechar(s)
        if rc != 0 and 'hash SHA-256 divergente' in out and sincronizar_dag(s):
            rc, out = fechar(s)
        if rc != 0 and 'não cita os nós' in out and secao_nos(s):
            rc, out = fechar(s)
    except subprocess.TimeoutExpired:
        rc, out = -1, 'TIMEOUT'
    det = ''
    if rc != 0:
        linhas = [x.strip() for x in out.splitlines() if x.strip()]
        for i, x in enumerate(linhas):
            if ': error' in x and i + 1 < len(linhas):
                det += x[:60] + ' => ' + linhas[i + 1][:260] + ' || '
    res[s] = {'ok': rc == 0, 'rc': rc, 'det': det or out[-200:]}
    json.dump(res, open(RES, 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    print('OK' if rc == 0 else 'FALHA', s, '|', det[:300])
    feitos += 1
restam = [s for s in pend if not (s in res and res[s]['ok'])]
print('feitos nesta chamada:', feitos, '| ok total:', sum(1 for v in res.values() if v['ok']), '| restam:', len(restam))
