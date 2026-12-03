# Espelho Canônico — Refatoração do `legoloop-studio-apps`

- **Data:** 2026-12-03
- **Tema:** `REFATORACAO_STUDIO_APPS`
- **Sessão da Entrevista:** `intv_1796308391582911900`
- **Confiança:** 96% (meta: 95%)
- **Status:** CONSOLIDADO

## 1. Resultado Esperado
O macroprocesso `legoloop-studio-apps` refatorado com trigger tripartido (CLI com flags, agente de IA por linguagem natural ou slash command, botão Executar no Studio). Cada gatilho gera um único aplicativo denso, de porte médio (Tier 2 SQLite) ou macro (Tier 3 Postgres), até o pacote auditado. A entrada aceita, no mesmo campo, página comercial ou repositório GitHub, e pede caminho local ou descrição quando o link não é acessível na rede. Para página comercial, extrai funcionalidades visíveis e proposta. Para repositório acessível, extrai estrutura e fluxos. Quando há referência ou pedido de app único, o Discovery não busca Top 10: valida a aplicação de referência e pesquisa concorrentes e funcionalidades de mercado que faltam nela, para enriquecer a especificação do novo app. Mantém compatibilidade com as ondas micro.

## 2. Quem se Beneficia
Quem aciona o macroprocesso por qualquer dos três gatilhos (terminal, agente de IA, Studio) e passa a obter apps densos a partir de uma referência.

## 3. Por que Agora
Hoje o macroprocesso não cobre apps únicos e densos (`medio`/`macro`) partindo de uma referência externa.

## 4. Critério de Sucesso
Os três gatilhos (CLI, agente/slash e Studio) geram o app completo e denso até o pacote auditado.

## 5. Restrições Inegociáveis
1. Não copiar código de repositórios sem licença permissiva (MIT ou equivalente).
2. Manter todos os gates intactos.
3. Manter a jaula de pasta única intacta.
4. Manter compatibilidade com as ondas `micro`.

## 6. Fora de Escopo
- Cópia de código não-MIT.
- Engenharia reversa.
