#!/usr/bin/env python3
"""Cria um leia-me em cada pasta do projeto, explicando o scaffold. Uso: python gerar-leia-me.py <pasta-do-projeto> [AAAA-MM-DD]
Não apaga nada. Se já existir um leia-me escrito à mão, acrescenta a seção 'Mapa desta pasta' em vez de sobrescrever."""
import os, sys, re, datetime, collections
RAIZ = os.path.abspath(sys.argv[1]); DATA = sys.argv[2] if len(sys.argv) > 2 else datetime.date.today().isoformat()
NOME = f'{DATA}_leia-me.md'; MARCA = '<!-- mapa-gerado -->'
D = {
 '.': ('Raiz do projeto', 'Cada projeto de artes tem esta mesma estrutura, numerada na ordem em que o trabalho acontece: do pedido (00) até a entrega (07). Quem só quer as artes prontas vai direto em **07-entrega**.'),
 '00-briefing': ('Etapa 1 · Briefing: tudo que chegou de fora', 'Pedido, planilhas, textos aprovados e referências. Nada aqui é criado pela esteira: é a matéria-prima. Todo arquivo que chega é renomeado no padrão e guardado aqui antes de qualquer trabalho.'),
 '00-briefing/dados': ('Dados', 'Planilhas e tabelas (preços, combos, condições). Os textos de preço das artes saem daqui automaticamente; ninguém digita preço à mão.'),
 '00-briefing/referencias': ('Referências', 'Artes de terceiros, prints, fotos e originais recebidos. Servem de inspiração ou de fonte; nunca são copiados.'),
 '00-briefing/textos': ('Textos', 'Ficha da campanha (nome, assinatura, copy-mãe) e textos aprovados de cada peça.'),
 '01-conceito': ('Etapa 2 · Conceito', 'Rotas visuais, pilotos e folhas de contato usadas para escolher a direção antes de produzir em série.'),
 '02-key-visual': ('Etapa 3 · Key visual: imagens que entram nas artes', 'Cópias dos produtos da biblioteca oficial, elementos de fundo (luz, textura, sombra) e material de parceiros, já tratados. As artes só usam o que está aqui.'),
 '02-key-visual/produtos': ('Produtos', 'Recortes oficiais copiados de F:\\02--imagens-de-produtos\\00--biblioteca-oficial. São conferidos por pixel-hash: não edite aqui; corrija na biblioteca.'),
 '02-key-visual/elementos': ('Elementos', 'Fundos, texturas, sombras e símbolo usados como camadas de apoio.'),
 '02-key-visual/parceiro-aidite': ('Material do parceiro (Aidite)', 'Logo e fotos do parceiro já tratados para uso.'),
 '02-key-visual/parceiro-aidite/originais': ('Originais do parceiro', 'Arquivos como chegaram, sem tratamento. Guardados para referência.'),
 '03-arte-final': ('Etapa 4 a 6 · Arte final: os PSDs-mestre', 'Aqui ficam os PSDs editáveis de cada peça e as "receitas" que os geram. **Para editar uma arte, abra o .psd daqui.** Arquivos: `.psd` = arte em camadas · `spec-*.json` = receita da peça (a esteira monta o PSD a partir dela) · `.log` = registro da montagem · `regras-gate*.json` = regras de conferência por formato · `previa-*.png` = prévias.'),
 '04-auditoria': ('Conferências (gates)', 'Resultado da conferência automática de cada peça: contraste, dourado, margens, fontes, textos legais, produto oficial. `gate-*.json` = relatório de cada PSD.'),
 '04-auditoria/edicao-humana': ('Edições feitas à mão', 'Comparações entre o PSD gerado e o PSD que você editou. A esteira usa isso para aprender (vira anticorpo e atualiza a receita).'),
 '05-exportacao': ('Exportação por canal (área de trabalho)', 'JPGs gerados dos PSDs, separados por canal. É a versão de trabalho; a versão oficial para enviar está em 07-entrega/04-redes-sociais.'),
 '05-exportacao/whatsapp-story': ('WhatsApp e stories', 'JPG 1080×1920 (9:16).'),
 '05-exportacao/instagram-feed': ('Instagram feed', 'JPG 1080×1350 (4:5) e 1080×1080 (1:1).'),
 '05-exportacao/linkedin': ('LinkedIn', 'JPG 1080×1350 (4:5) e 1080×1080 (1:1).'),
 '06-processo': ('Como a esteira trabalha', 'Documento do processo, ferramentas (scripts) e memória do projeto. Não precisa mexer aqui para usar as artes.'),
 '06-processo/ferramentas': ('Ferramentas', 'Scripts que montam, conferem, exportam e empacotam as artes. São cópias da skill da esteira (F:\\03--campanhas-e-design\\00--skill-esteira-artes).'),
 '06-processo/memoria': ('Memória e aprendizado', '`anticorpos.jsonl` = cada correção sua vira uma regra que a esteira não esquece · `indice-conhecimento.sqlite` = busca rápida em tudo que foi aprendido.'),
 '06-processo/testes': ('Testes', 'Testes da esteira feitos durante o projeto.'),
 '07-entrega': ('Etapa 7 e 8 · ENTREGA: o que vai para as pessoas', '**Comece por aqui.** Tudo pronto para enviar, aprovar e publicar. A pasta inteira é o pacote (os PSDs são grandes demais para zipar).'),
 '07-entrega/01-folha-selecao': ('Folha de seleção', 'Imagens que mostram todo produto, logo e elemento usado nas artes.'),
 '07-entrega/02-psd': ('PSDs finais', 'Cópia dos PSDs aprovados, em camadas, para quem vai editar depois.'),
 '07-entrega/03-alta-resolucao': ('Alta resolução', 'PNG em tamanho total de cada peça: para imprimir, mandar para gráfica ou site.'),
 '07-entrega/04-redes-sociais': ('Redes sociais', 'JPG prontos para postar, separados por canal.'),
 '07-entrega/04-redes-sociais/whatsapp-story': ('WhatsApp e stories', 'Pronto para postar: 1080×1920 (9:16).'),
 '07-entrega/04-redes-sociais/instagram-feed': ('Instagram feed', 'Pronto para postar: 4:5 e 1:1.'),
 '07-entrega/04-redes-sociais/linkedin': ('LinkedIn', 'Pronto para postar: 4:5 e 1:1.'),
 '07-entrega/05-storyboard': ('Storyboard', 'Todas as peças lado a lado, com formato e status da conferência (JPG e PDF).'),
 '07-entrega/06-auditoria': ('Auditoria da entrega', 'Cópia dos relatórios de conferência de cada peça entregue.'),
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
for atual, dirs, _ in os.walk(RAIZ):
    dirs.sort(); rel = os.path.relpath(atual, RAIZ).replace(os.sep, '/')
    tit, txt = D.get(rel, (os.path.basename(atual), 'Pasta do projeto.'))
    subs = [d for d in dirs]
    corpo = [MARCA, f'# {tit}', '', txt, '']
    if rel == '.':
        corpo += ['## Onde está cada coisa', '',
          '| Quero… | Vá em |', '|---|---|',
          '| ver ou postar as artes prontas | `07-entrega/04-redes-sociais/` |',
          '| a capa da campanha | `07-entrega/03-alta-resolucao/` e `03-arte-final/`, arquivos que começam com `…capa-campanha` |',
          '| o PDF para a diretoria | `07-entrega/…apresentacao-diretoria.pdf` |',
          '| editar uma arte no Photoshop/PhotoCraft | `03-arte-final/…psd` |',
          '| mudar preço ou texto | `00-briefing/dados` (planilha) e `00-briefing/textos`; depois a esteira regera |',
          '| retomar o trabalho de onde parou | `…memoria-execucao.json` (campo `proximo_passo`) |', '',
          '## As pastas, na ordem do trabalho', '']
        for d in subs: corpo.append(f'- **{d}/** — {D.get(d, (d, ""))[0]}')
        corpo.append('')
    elif subs:
        corpo += ['## Subpastas', ''] + [f'- **{d}/** — {D.get(rel + "/" + d, (d, ""))[0]}' for d in subs] + ['']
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
