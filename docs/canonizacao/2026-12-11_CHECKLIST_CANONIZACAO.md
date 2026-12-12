# Checklist de canonização (temporário)

Legenda: ✅ pronto | 🔧 existe, precisa de correção | ⬜ a fazer
Dossiê: 📄 PDF gerado e verificado | ⏳ sem PDF

| # | Processo | Papel | Canonização | Dossiê PDF |
|---|----------|-------|-------------|-----------|
| 1 | legoloop-layers-to-landing | Peça 3: layers vira landing | ✅ (fechar 2026-12-11) | 📄 `docs/dossies/2026-12-11_DOSSIE_layers-to-landing.pdf` (aguarda aprovação humana) |
| 2 | legoloop-layers-extract | Peça 2: extração de layers | ✅ (fechar 9/9, 2026-12-11) | 📄 `docs/dossies/2026-12-11_DOSSIE_layers-extract.pdf` (aguarda aprovação humana) |
| 3 | legoloop-conexao-artes | Peça 1: artes da Conexão | ✅ (fechar 9/9, 2026-12-11; seção de nós na SKILL; prosa nova) | 📄 `docs/dossies/2026-12-11_DOSSIE_conexao-artes.pdf` (17 pág.; aguarda aprovação humana) |
| 4 | legoloop-studio-deploy | Peça 4: deploy no Launcher pessoal | ✅ (fechar 9/9; DAG de docs/dags sincronizado com processos/; seção de nós na SKILL) | 📄 `docs/dossies/2026-12-11_DOSSIE_studio-deploy.pdf` |
| 5 | legoloop-kraften-deploy | Peça 4: deploy no Launcher empresarial | ✅ (fechar 9/9) | 📄 `docs/dossies/2026-12-11_DOSSIE_kraften-deploy.pdf` |
| 6 | legoloop-dossie-pdf | Dossiê em PDF | ✅ (fechar 9/9) | 📄 `docs/dossies/2026-12-11_DOSSIE_dossie-pdf.pdf` |
| 7 | legoloop-github-publisher | Publicação limpa no GitHub (sessão 2ff4962f) | ✅ (fechar 9/9, 2026-12-11) | 📄 `docs/dossies/2026-12-11_DOSSIE_github-publisher.pdf` (aguarda aprovação humana) |
| 8 | legoloop-video-generativo | Vídeo generativo agnóstico por contrato IR (sessão 1fb3d4ff) | ✅ | ⬜ |
| 9 | legoloop-artes-agnostico | Artes agnósticas à marca (sessão 49cbd42c) | ✅ | ⬜ |
| 10 | legoloop-video-tutorial | Tutorial e showroom de app, sem IA generativa (sessão bffa61c0; PDF e DAG de 17 nós como proposta) | ✅ | `fechar` 9/9; gate com 17 contratos; dossiê `docs/dossies/2026-12-11_DOSSIE_video-tutorial.pdf` (25 pág.) aguarda aprovação humana |

Regra nova (decisão do usuário, 2026-12-11): todo Processo nasce com dossiê PDF, no lugar de manual e livro.
Lote de dossiês dos outros 77 Processos: prompt em `docs/canonizacao/2026-12-11_PROMPT_DOSSIES_EM_LOTE.md`.
A decisão de trocar manual e livro pelo dossiê no `fechar` está aprovada. O código do `fechar` já mudou: a etapa 1 exige `docs/dossies/AAAA-MM-DD_DOSSIE_<slug>.pdf` e a etapa 2 exige `docs/dags/AAAA-MM-DD_PROSA_<slug>.json`.
A skill e o DAG do `legoloop-fechar` já estão alinhados. Os ids `n01_manual_check` e `n03_book_legopress` mantêm o nome antigo, porque renomear exige regerar o v5.

Depois de todos ✅: compor macro processo, macro-macro e hiper processo.
