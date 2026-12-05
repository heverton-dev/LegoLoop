#!/usr/bin/env python3
"""Indexa memória, anticorpos, aprendizados e regras (md/json/jsonl) num SQLite FTS5. Uso: python indexar-conhecimento.py <pasta> <saida.sqlite>"""
import os, sys, json, sqlite3, shutil, tempfile
raiz, saida = sys.argv[1], sys.argv[2]
# SQLite direto em pasta sincronizada/rede falha (disk I/O): monta em pasta temporária e copia.
tmp = os.path.join(tempfile.mkdtemp(), 'indice.sqlite')
c = sqlite3.connect(tmp)
c.executescript("DROP TABLE IF EXISTS doc; CREATE VIRTUAL TABLE doc USING fts5(caminho, tipo, chave, texto, tokenize='unicode61 remove_diacritics 2');")
n = 0
for dp, _, fns in os.walk(raiz):
    for fn in fns:
        p = os.path.join(dp, fn); rel = os.path.relpath(p, raiz)
        if fn.endswith('.jsonl'):
            for linha in open(p, encoding='utf-8'):
                if linha.strip():
                    o = json.loads(linha); c.execute('INSERT INTO doc VALUES (?,?,?,?)', (rel, 'anticorpo', o.get('id',''), ' | '.join(str(v) for v in o.values()))); n += 1
        elif fn.endswith('.json'):
            c.execute('INSERT INTO doc VALUES (?,?,?,?)', (rel, 'memoria', fn, open(p, encoding='utf-8').read())); n += 1
        elif fn.endswith('.md'):
            c.execute('INSERT INTO doc VALUES (?,?,?,?)', (rel, 'documento', fn, open(p, encoding='utf-8').read())); n += 1
c.commit(); c.close(); shutil.copyfile(tmp, saida); print(f'{n} registros indexados em {saida}')
