# Gera prosa-base e dossiê PDF para cada processo da lista. Retomável: pula quem já tem PDF e prosa.
# Uso: python -I lote_dossie.py <orçamento_s> <lista.txt>   (rodar na raiz do repositório)
# Saída de cada passo vai para arquivo (pipe pendura neste host). Resultado em res_dossie.json.
import json, os, subprocess, sys, time

RAIZ = os.getcwd()
FERR = os.path.join(RAIZ, 'docs', 'canonizacao', 'ferramentas')
SCR = os.path.join(RAIZ, 'skills', 'legoloop-dossie-pdf', 'scripts')
DATA = '2026-12-11'
RES = os.path.join(FERR, 'res_dossie.json')
LOG = os.path.join(FERR, 'd.txt')


def passo(args, t):
    with open(LOG, 'wb') as fh:
        try:
            r = subprocess.run(args, stdin=subprocess.DEVNULL, stdout=fh, stderr=subprocess.STDOUT, timeout=t, cwd=RAIZ)
            rc = r.returncode
        except subprocess.TimeoutExpired:
            rc = 124
    s = open(LOG, encoding='utf-8', errors='replace').read()
    return rc, s[-900:]


def um(s):
    dag = 'processos/legoloop-%s/pipeline.dag.json' % s
    prosa = 'docs/dags/%s_PROSA_%s.json' % (DATA, s)
    pdf = 'docs/dossies/%s_DOSSIE_%s.pdf' % (DATA, s)
    if os.path.exists(os.path.join(RAIZ, pdf)) and os.path.exists(os.path.join(RAIZ, prosa)):
        return True, 'já existia'
    if not os.path.exists(os.path.join(RAIZ, prosa)):
        rc, o = passo(['python', '-I', os.path.join(SCR, 'gerar_prosa_base.py'), '--dag', dag, '--saida', prosa], 60)
        if rc:
            return False, 'prosa-base: ' + o
        rc, o = passo(['python', '-I', os.path.join(SCR, 'completar_prosa.py'), '--dag', dag, '--prosa', prosa, '--gravar'], 60)
        if rc:
            return False, 'completar: ' + o
    rc, o = passo(['uv', 'run', '--with', 'pymupdf', 'python', '-I', os.path.join(SCR, 'gerar_dossie.py'), '--dag', dag, '--prosa', prosa, '--saida', pdf], 110)
    return rc == 0, o


def main():
    orc = float(sys.argv[1])
    lista = [l.strip() for l in open(sys.argv[2], encoding='utf-8') if l.strip()]
    res = json.load(open(RES, encoding='utf-8')) if os.path.exists(RES) else {}
    ini = time.time()
    for s in lista:
        if res.get(s, {}).get('ok'):
            continue
        if time.time() - ini > orc:
            break
        ok, det = um(s)
        res[s] = {'ok': ok, 'det': det}
        with open(RES, 'w', encoding='utf-8') as fh:
            json.dump(res, fh, ensure_ascii=False, indent=1)
    print('feitos: %d ok de %d' % (sum(1 for v in res.values() if v['ok']), len(res)))


main()
