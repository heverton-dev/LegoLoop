# Anticorpos — `legoloop-artes-agnostico`

- **AC-AGN-001 (Marca só pelo BrandSpec):** Nenhuma cor, fonte ou logo de marca fica no código ou na skill. A marca entra só pelo `brandspec.ir.json`. O nó `e02_brandspec` recusa BrandSpec incompleto.
- **AC-AGN-002 (Contraste AAA calculado):** Texto e destaque têm razão de contraste de pelo menos 7:1 contra o fundo, calculada pela fórmula WCAG. O nó `e02_brandspec` recusa a razão menor.
- **AC-AGN-003 (BrandSpec congelado por hash):** O conceito guarda o SHA-256 do BrandSpec. Se o design system mudar depois, o nó `e04_conceito` recusa a divergência.
- **AC-AGN-004 (Aprovar antes do PSD):** O PSD só nasce depois da aprovação humana do conceito. O nó `e05_aprovar_rascunho` fica antes do nó `e06_producao`.
- **AC-AGN-005 (Cache por conteúdo):** A chave de cache é o SHA-256 de BrandSpec, peça, formato e copy. Ela nunca usa `run_id` nem data. O nó `e06_producao` recalcula e compara a chave.
- **AC-AGN-006 (Paralelismo até 3):** A produção roda no máximo 3 PSDs ao mesmo tempo, o limite medido do PhotoCraft. O nó `e06_producao` recusa valor maior.
- **AC-AGN-007 (QA em 4 frentes):** A entrega exige aprovação das frentes visual, marca, técnico e copy. O nó `e07_qa` recusa frente ausente ou reprovada.
- **AC-AGN-008 (Entrega com dimensão e hash):** Cada peça e formato sai com largura, altura e SHA-256 conferidos. O nó `e08_exportar` recusa tamanho errado ou arquivo ausente.
