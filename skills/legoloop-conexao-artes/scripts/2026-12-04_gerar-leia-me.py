#!/usr/bin/env python3
"""Cria um leia-me em cada pasta do projeto, explicando o scaffold. Uso: python gerar-leia-me.py <pasta-do-projeto> [AAAA-MM-DD]
Não apaga nada. Se já existir um leia-me escrito à mão, acrescenta a seção 'Mapa desta pasta' em vez de sobrescrever."""
import os, sys, re, datetime, collections
RAIZ = os.path.abspath(sys.argv[1]); DATA = sys.argv[2] if len(sys.argv) > 2 else datetime.date.today().isoformat()
NOME = f'{DATA}_leia-me.md'; MARCA = '<!-- mapa-gerado -->'
D = {
 '.': ('Raiz do projeto', 'Cada projeto de artes segue a ordem cronológica: briefing (00), seleção de ativos (01), conceito (02), produção com 1 PSD de 3 pranchetas por peça (03), entrega final (04) e registro do processo (05).'),
 '00-briefing': ('Etapa 0 e 1 · Briefing e entrada da campanha', 'Entrevista inicial (inputs-entrevista.json), reinterpretação 0R, planilhas de ofertas e textos/título/slogan da capa única.'),
 '00-briefing/dados': ('Dados', 'Planilhas e JSONs de ofertas da campanha.'),
 '00-briefing/referencias': ('Referências', 'Referências recebidas para reinterpretação 0R.'),
 '00-briefing/textos': ('Textos', 'Ficha da campanha e textos oficiais da capa única.'),
 '01-selecao-ativos': ('Etapa 2 · Seleção de ativos oficiais (P3 · Ativos)', 'Folhas de seleção com recomendação técnica e destaque verde (#22C55E) nos ativos escolhidos sobre fundo #0E1522.'),
 '01-selecao-ativos/produtos': ('Produtos', 'Recortes oficiais da biblioteca de produtos.'),
 '01-selecao-ativos/elementos': ('Elementos', 'Texturas, sombras e grafismos de apoio.'),
 '02-conceito': ('Etapa 3 · Anatomia e conceito visual (P4 · Anatomia e P5 · Conceito)', 'Plantas 9:16 de referência (P4 · Anatomia) e três rotas via PhotoCraft CLI usando os ativos aprovados em P3 · Ativos + prancha comparativa.'),
 '03-producao': ('Etapa 4 e 5 · Produção e P6 · Refinamento', 'Oficina única por peça em subpastas com-preco/com-preco-cheio/, com-preco/com-preco-parcelado/ e sem-preco/, contendo PSD com 3 pranchetas (9:16, 4:5, 1:1), specs, auditoria G01-G22 e prancha comparativa antes/depois.'),
 '03-producao/com-preco': ('Versão com preço', 'Subdividida em com-preco-cheio/ e com-preco-parcelado/ para capa e promocionais.'),
 '03-producao/sem-preco': ('Versão sem preço (benefício)', 'Capa (00_capa) e promocionais com foco clínico e institucional.'),
 '04-entrega': ('Etapa 6 · P7 · Entrega Diretoria', 'Pronto para publicar e aprovar: pastas com-preco/com-preco-cheio/, com-preco/com-preco-parcelado/ e sem-preco/ divididas por formato (9x16, 4x5, 1x1) com PNG + JPG Q90, storyboard ampliado, manifesto único datado e apresentação executiva de 7 páginas.'),
 '04-entrega/01-folha-selecao': ('Folha de seleção aprovada', 'Registro visual final dos ativos selecionados.'),
 '04-entrega/02-psd': ('PSDs finais (3 pranchetas cada)', 'Cópia dos PSDs editáveis completos com todas as camadas.'),
 '04-entrega/03-storyboard': ('Storyboard ampliado', 'Pranchas legíveis com todas as peças por versão e formato (JPG e PDF).'),
 '04-entrega/04-auditoria': ('Relatórios de auditoria', 'Relatórios G01-G22 e preservação de P5 · Conceito em cada peça.'),
 '04-entrega/05-apresentacao-preview': ('Prévias da apresentação', 'Imagens das 7 páginas do PDF executivo.'),
 '04-entrega/com-preco': ('Entrega com preço', 'Artes finalizadas (PNG + JPG Q90) separadas em 9x16, 4x5 e 1x1.'),
 '04-entrega/sem-preco': ('Entrega sem preço', 'Artes versão benefício (PNG + JPG Q90) separadas em 9x16, 4x5 e 1x1.'),
 '05-processo': ('Etapa 7 · Processo e aprendizado contínuo', 'Último diretório: ferramentas usadas na execução, memória, diffs absorvidos, anticorpos e promoção ao inventário FTS5.'),
 '05-processo/ferramentas': ('Ferramentas', 'Cópia exata dos scripts usados na campanha.'),
 '05-processo/memoria': ('Memória e índice FTS5', 'Anticorpos e índice local de conhecimento.'),
}
DICAS = {'.': None}
def resumo(pasta):
    fs = sorted(f for f in os.listdir(pasta) if os.path.isfile(os.path.join(pasta, f)) and not f.endswith('_leia-me.md'))
    if not fs: return '_Sem arquivos soltos; veja as subpastas._'
    ext = collections.Counter(os.path.splitext(f)[1].lower() or '(sem extensão)' for f in fs)
    linhas = [f'{len(fs)} arquivo{"s" if len(fs)>1 else ""}: ' + ' · '.join(f'{n} {e}' for e, n in ext.most_common())]
    destaque = [f for f in fs if re.search(r'capa|apresentacao|leia-me|manifesto|storyboard|memoria|planilha|ficha', f)]
    for f in (destaque or fs)[:8]: linhas.append(f'- `{f}`')
    if not destaque and len(fs) > 8: linhas.append(f'- … e mais {len(fs)-8}')
    return '\n'.join(linhas)
ESTRATEGIAS = {'.', '00-briefing', '01-selecao-ativos', '02-conceito', '03-producao', '04-entrega', '05-processo'}
for atual, dirs, _ in os.walk(RAIZ):
    dirs.sort(); rel = os.path.relpath(atual, RAIZ).replace(os.sep, '/')
    if rel not in ESTRATEGIAS:
        continue
    tit, txt = D.get(rel, (os.path.basename(atual), 'Pasta do projeto.'))
    subs = [d for d in dirs]
    corpo = [MARCA, f'# {tit}', '', txt, '']
    if rel == '.':
        corpo += ['## Onde está cada coisa', '',
          '| Quero… | Vá em |', '|---|---|',
          '| ver ou postar as artes prontas | `04-entrega/com-preco/{com-preco-cheio,com-preco-parcelado}/` e `04-entrega/sem-preco/` (`9x16`, `4x5`, `1x1`) |',
          '| a capa da campanha | arquivos `00_capa` em `04-entrega/` e `03-producao/` |',
          '| o PDF para a diretoria | `04-entrega/apresentacao-diretoria.pdf` |',
          '| editar uma arte no Photoshop/PhotoCraft | `03-producao/<versao>/<peca>/*.psd` (3 pranchetas) |',
          '| mudar preço ou texto | `00-briefing/dados/` e `00-briefing/textos/`; depois o Processo regera |',
          '| retomar o trabalho de onde parou | `…memoria-execucao.json` (campo `proximo_passo`) |', '',
          '## As pastas, na ordem do trabalho', '']
        for d in subs: corpo.append(f'- **{d}/** • {D.get(d, (d, ""))[0]}')
        corpo.append('')
    elif subs:
        corpo += ['## Subpastas', ''] + [f'- **{d}/** • {D.get(rel + "/" + d, (d, ""))[0]}' for d in subs] + ['']
    corpo += ['## O que tem aqui agora', '', resumo(atual), '', '_Nomes de arquivo: `AAAA-MM-DD_nome-do-arquivo.ext`, até 4 palavras._', '']
    texto = '\n'.join(corpo)
    destino = os.path.join(atual, NOME)
    existentes = [f for f in os.listdir(atual) if f.endswith('_leia-me.md')]
    if existentes:
        alvo = os.path.join(atual, existentes[0]); s = open(alvo, encoding='utf-8').read()
        antes = s.split(MARCA)[0].rstrip()
        s = (antes + '\n\n' + texto.replace('# ' + tit, '## Mapa desta pasta · ' + tit, 1)) if antes else texto
        open(alvo, 'w', encoding='utf-8').write(s); print('atualizado', os.path.relpath(alvo, RAIZ))
    else:
        open(destino, 'w', encoding='utf-8').write(texto); print('criado   ', os.path.relpath(destino, RAIZ))
