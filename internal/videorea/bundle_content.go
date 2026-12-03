package videorea

import (
	"context"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/brain"
	"github.com/heverton-dev/LegoLoop/internal/caminhos"
)

type bundleInsight struct {
	VideoURL      string
	Platform      string
	VideoTitle    string
	Summary       string
	Steps         []string
	Concepts      []string
	Prompts       []string
	Repositories  []string
	BrainAnalysis string
}

func extractBundleInsight(ctx context.Context, b brain.Brain, r *CurationReport) bundleInsight {
	in := bundleInsight{VideoTitle: r.VideoTitle, Platform: "youtube"}
	if r.Dossier != nil {
		if r.Dossier.Title != "" {
			in.VideoTitle = r.Dossier.Title
		}
		in.VideoURL = r.Dossier.VideoURL
		if r.Dossier.Platform != "" {
			in.Platform = string(r.Dossier.Platform)
		}
		in.Summary = summarizeTranscript(r.Dossier.TranscribedText, 480)
		in.Steps = append([]string{}, r.Dossier.Processes...)
		in.Concepts = append([]string{}, r.Dossier.Concepts...)
		in.Prompts = append(append([]string{}, r.Dossier.ExplicitPrompts...), r.Dossier.HiddenPrompts...)
		in.Repositories = append([]string{}, r.Dossier.Repositories...)
	}
	if in.VideoTitle == "" {
		in.VideoTitle = r.SuggestedName
	}
	if b != nil && r.Dossier != nil && strings.TrimSpace(r.Dossier.TranscribedText) != "" {
		in.BrainAnalysis = inferDeepInsight(ctx, b, in, r)
	}
	return in
}

func inferDeepInsight(ctx context.Context, b brain.Brain, in bundleInsight, r *CurationReport) string {
	prompt := fmt.Sprintf(
		"Sintetize em português (máximo 12 linhas objetivas, sem usar linhas '---') o método real do vídeo %q (%s), "+
			"as etapas replicáveis, o público-alvo e como substituir %v por custo zero. Baseie-se exclusivamente nos fatos da transcrição abaixo, sem inventar exemplos fictícios.\n\nTranscrição:\n%s",
		in.VideoTitle, in.VideoURL, r.Replacements, summarizeTranscript(r.Dossier.TranscribedText, 6000))
	resp, err := b.Infer(ctx, prompt)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(resp)
}

func summarizeTranscript(text string, maxRunes int) string {
	clean := strings.Join(strings.Fields(text), " ")
	if clean == "" {
		return ""
	}
	runes := []rune(clean)
	if len(runes) <= maxRunes {
		return clean
	}
	return strings.TrimSpace(string(runes[:maxRunes])) + "..."
}

func formatBulletSection(title string, items []string, emptyMsg string) string {
	var sb strings.Builder
	sb.WriteString(title + "\n")
	if len(items) == 0 {
		sb.WriteString("* " + emptyMsg + "\n")
		return sb.String()
	}
	for _, it := range items {
		sb.WriteString("* " + it + "\n")
	}
	return sb.String()
}

func formatToolSummaryLines(r *CurationReport) []string {
	var lines []string
	for _, s := range r.SubstitutedTools {
		lines = append(lines, fmt.Sprintf("**%s** (%s, %s) -> **%s** (`%s`)",
			s.Original.Name, s.Original.CostTier, s.Original.LicenseType, s.Replacement.Name, s.Diagnosis.FitStatus))
	}
	for _, a := range r.AdoptedTools {
		lines = append(lines, fmt.Sprintf("**%s** (%s) mantida (`%s`)",
			a.Adopted.Name, a.Adopted.CostTier, a.Diagnosis.FitStatus))
	}
	return lines
}

func formatDiagnosisLines(r *CurationReport) []string {
	var lines []string
	for _, s := range r.SubstitutedTools {
		line := fmt.Sprintf("`%s`: `%s` — %s", s.Replacement.Name, s.Diagnosis.FitStatus, s.Diagnosis.FitSolution)
		if s.Diagnosis.InstallCommand != "" {
			line += fmt.Sprintf(" (`%s`)", s.Diagnosis.InstallCommand)
		}
		lines = append(lines, line)
	}
	for _, a := range r.AdoptedTools {
		line := fmt.Sprintf("`%s`: `%s` — %s", a.Adopted.Name, a.Diagnosis.FitStatus, a.Diagnosis.FitSolution)
		if a.Diagnosis.InstallCommand != "" {
			line += fmt.Sprintf(" (`%s`)", a.Diagnosis.InstallCommand)
		}
		lines = append(lines, line)
	}
	return lines
}

func formatFindingLines(r *CurationReport) []string {
	var lines []string
	for _, f := range r.Findings {
		lines = append(lines, fmt.Sprintf("[%s] **%s** (%s): %s Como: %s", f.Class, f.Name, f.Kind, f.Why, f.How))
	}
	for _, vp := range r.MatchedVaultPieces {
		lines = append(lines, fmt.Sprintf("[VAULT] **%s** (`%s`, aptidão %.2f): %s", vp.Ref, vp.Tipo, vp.Aptidao, vp.Motivo))
	}
	for _, lk := range r.ExternalLinks {
		status := "referência"
		if lk.Downloaded {
			status = "baixado em `" + lk.LocalPath + "`"
		}
		lines = append(lines, fmt.Sprintf("[LINK] %s (`%s`): %s", lk.URL, lk.Kind, status))
	}
	return lines
}

func intentContextText(in bundleInsight) string {
	if in.BrainAnalysis != "" {
		return in.BrainAnalysis
	}
	if in.Summary != "" {
		return in.Summary
	}
	return "Conversão do método audiovisual em Processo determinístico e soberano."
}

func buildIntentMD(slug string, r *CurationReport, in bundleInsight) string {
	toolsSec := formatBulletSection("## 3. Ferramentas e Substituições Soberanas",
		formatToolSummaryLines(r), "Nenhuma ferramenta externa identificada; Processo puramente metodológico.")
	stepsSec := formatBulletSection("## 4. Processos e Etapas Extraídas do Vídeo",
		append(append([]string{}, in.Steps...), in.Concepts...), "Etapas extraídas diretamente da transcrição e metadados do vídeo.")
	return fmt.Sprintf(`# 🎯 INTENT: %s

> **Status:** APPROVED
> **Alvo:** %s
> **Vídeo:** %s (%s)
> **Custo Original:** %s
> **Custo Soberano:** %s
> **Template:** TEMPLATE_INTENT.md v2.0.0

## 1. Contexto e Motivação
* **O Problema Real:** O método de %q depende de stack proprietária (%s) e execução manual.
* **Síntese do Conteúdo:** %s
* **O Porquê:** Transformar o método em Processo reprodutível com custo zero e gates mecânicos.

## 2. Escopo Inegociável
* [x] Substituir ferramentas pagas por peças Tier Ouro do cofre LegoLoop.
* [x] Preservar todas as etapas práticas do vídeo em nós executáveis.
* [x] Isolar intermediários em `+"`docs/videorea/%s/scratch/`"+`.

%s
%s`, in.VideoTitle, slug, in.VideoURL, in.Platform, r.OriginalCost, r.SovereignCost,
		in.VideoTitle, r.OriginalCost, intentContextText(in), slug, toolsSec, stepsSec)
}

func buildSpecMD(slug string, r *CurationReport, in bundleInsight) string {
	diagSec := formatBulletSection("## 2. Diagnóstico Real de Encaixe no Host",
		formatDiagnosisLines(r), "Nenhuma dependência externa pendente no host.")
	findSec := formatBulletSection("## 3. Classificação de Achados (DEVE / PODE / NÃO PODE)",
		formatFindingLines(r), "Sem achados externos adicionais.")
	criteria := buildSpecCriteria(r, in)
	return fmt.Sprintf(`# 📋 SPEC: %s

> **Status:** APPROVED
> **Alvo:** %s
> **Vídeo:** %s
> **Template:** TEMPLATE_SPEC.md v2.0.0

---

## 1. Visão Geral e Contrato de Entrada/Saída
* **Entrada:** VideoInput (`+"`%s`"+`), transcrição integral e metadados do vídeo %q.
* **Saída:** Bundle completo em `+"`docs/videorea/%s/`"+` com governança datada, livro LegoPress PDF e DAG validado.
* **Economia Comprovada:** %s -> %s.

---

%s
---

%s
---

%s`, in.VideoTitle, slug, in.VideoURL, in.VideoURL, in.VideoTitle, slug, r.OriginalCost, r.SovereignCost, diagSec, findSec, criteria)
}

func buildSpecCriteria(r *CurationReport, in bundleInsight) string {
	items := []string{
		fmt.Sprintf("**CA-01 (DAG):** O arquivo `processo/%s` valida sem ciclos com `legoloop validate`.", caminhos.ArquivoDAG),
		fmt.Sprintf("**CA-02 (Soberania):** Custo operacional comprovado de %s (frente a %s original).", r.SovereignCost, r.OriginalCost),
		fmt.Sprintf("**CA-03 (Editorial):** Livro LegoPress compilado em PDF legível com matriz completa de ferramentas."),
	}
	for i, s := range r.SubstitutedTools {
		items = append(items, fmt.Sprintf("**CA-%02d (%s):** Substituir `%s` por `%s` (%s).",
			i+4, s.Original.Name, s.Original.Name, s.Replacement.Name, s.Diagnosis.FitStatus))
	}
	for i, p := range in.Prompts {
		items = append(items, fmt.Sprintf("**CA-P%02d (Prompt):** Parametrizar prompt extraído: %q.", i+1, p))
	}
	return formatBulletSection("## 4. Critérios de Aceite Binários", items, "")
}

func buildPlanMD(slug string, r *CurationReport, in bundleInsight) string {
	tickets := buildRealTickets(slug, r, in)
	slices := []string{
		fmt.Sprintf("**TB-01 (Forense):** Ingestão, transcrição local e extração de evidências de %q.", in.VideoTitle),
		fmt.Sprintf("**TB-02 (Soberania):** Substituição de %d ferramenta(s) paga(s) e adoção de %d peça(s) gratuita(s).", len(r.SubstitutedTools), len(r.AdoptedTools)),
		fmt.Sprintf("**TB-03 (Materialização):** Governança ISO, Skill canônica, DAG executável e livro PDF LegoPress."),
	}
	return fmt.Sprintf(`# 🗺️ PLAN: %s

> **Status:** UNDER_REVIEW
> **Alvo:** %s
> **Vídeo:** %s
> **Template:** TEMPLATE_PLAN.md v2.0.0

---

%s
---

%s`, in.VideoTitle, slug, in.VideoURL,
		formatBulletSection("## 1. Decomposição em Fatias Verticais (Tracer Bullets)", slices, ""),
		formatBulletSection("## 2. Tickets de Execução", tickets, ""))
}

func buildRealTickets(slug string, r *CurationReport, in bundleInsight) []string {
	var tickets []string
	idx := 1
	for _, s := range r.SubstitutedTools {
		tickets = append(tickets, fmt.Sprintf("**T-%02d:** Configurar substituto `%s` no lugar de `%s` (%s).",
			idx, s.Replacement.Name, s.Original.Name, s.Diagnosis.FitStatus))
		idx++
	}
	for _, a := range r.AdoptedTools {
		tickets = append(tickets, fmt.Sprintf("**T-%02d:** Validar peça gratuita `%s` no host (%s).",
			idx, a.Adopted.Name, a.Diagnosis.FitStatus))
		idx++
	}
	for _, step := range in.Steps {
		tickets = append(tickets, fmt.Sprintf("**T-%02d:** Automatizar etapa do método: %s.", idx, step))
		idx++
	}
	tickets = append(tickets,
		fmt.Sprintf("**T-%02d:** Validar DAG `processos/%s/%s` e Golden Fixture `fixture_3s.mp4`.", idx, slug, caminhos.ArquivoDAG),
		fmt.Sprintf("**T-%02d:** Compilar e auditar livro LegoPress `docs/videorea/%s/book/%s.pdf`.", idx+1, slug, slug),
	)
	return tickets
}

func buildSkillMD(slug string, r *CurationReport, in bundleInsight) string {
	toolsList := formatBulletSection("## Ferramentas e Substituições Soberanas", formatToolSummaryLines(r), "Sem dependências externas obrigatórias.")
	diagList := formatBulletSection("## Pré-requisitos no Host", formatDiagnosisLines(r), "Host pronto sem pendências.")
	stepsList := formatBulletSection("## Procedimento de Execução", buildSkillProcedure(slug, r, in), "")
	return fmt.Sprintf(`---
name: %s
description: Use quando precisar executar o Processo %q extraído de %s com stack soberana (%s).
consumes: Artifact:VideoURL
produces: Artifact:Processo
artifact: processos/%s/%s
gate: exit_code == 0
---
# Skill Canônica: %s

## 1. Contexto & Contratos de I/O
* **Origem:** %s (%s)
* **Resumo:** %s
* **Economia:** %s -> %s

%s
%s
%s
## Invariantes e Regras Negativas
1. **NUNCA** reintroduzir SaaS pago listado na Matriz Original sem substituição Tier Ouro.
2. **NUNCA** avançar após Stop-Gate sem aprovação explícita do operador.
3. **NUNCA** gravar arquivos temporários fora de `+"`docs/videorea/%s/scratch/`"+`.

## Verificação
`+"```bash"+`
legoloop validate processos/%s/%s
`+"```"+`
`, slug, in.VideoTitle, in.VideoURL, r.SovereignCost, slug, caminhos.ArquivoDAG, in.VideoTitle,
		in.VideoTitle, in.VideoURL, fallbackSummary(in), r.OriginalCost, r.SovereignCost,
		toolsList, diagList, stepsList, slug, slug, caminhos.ArquivoDAG)
}

func fallbackSummary(in bundleInsight) string {
	if in.BrainAnalysis != "" {
		return in.BrainAnalysis
	}
	if in.Summary != "" {
		return in.Summary
	}
	return "Processo extraído via engenharia reversa audiovisual LegoLoop."
}

func buildSkillProcedure(slug string, r *CurationReport, in bundleInsight) []string {
	var steps []string
	for i, s := range in.Steps {
		steps = append(steps, fmt.Sprintf("%d. Executar etapa extraída: %s.", i+1, s))
	}
	if len(steps) == 0 {
		steps = append(steps, fmt.Sprintf("1. Executar o Processo principal de %q usando as peças soberanas configuradas.", in.VideoTitle))
	}
	steps = append(steps, fmt.Sprintf("%d. Validar o grafo em `%s/%s/%s`.", len(steps)+1, caminhos.DirProcessos, slug, caminhos.ArquivoDAG))
	return steps
}

func buildBookFundacaoWithInsight(slug string, r *CurationReport, in bundleInsight) string {
	extra := formatBulletSection("## Conceitos, Processos e Repositórios Extraídos",
		append(append(append([]string{}, in.Steps...), in.Concepts...), in.Repositories...),
		"Sem repositórios externos adicionais citados.")
	return fmt.Sprintf(`# 1. Fundação e Contexto do Vídeo

Este volume documenta a engenharia reversa do vídeo **%s** (%s) no padrão editorial LegoPress.

* **Resumo do Conteúdo:** %s
* **Custo Original Identificado:** %s
* **Custo Soberano LegoLoop:** %s

%s`, in.VideoTitle, in.VideoURL, fallbackSummary(in), r.OriginalCost, r.SovereignCost, extra)
}

func buildBookGuiasWithInsight(slug string, r *CurationReport, in bundleInsight) string {
	promptsSec := formatBulletSection("## Prompts e Regras Extraídas", in.Prompts, "Nenhum prompt literal explícito; regras aplicadas via workflow determinístico.")
	diagSec := formatBulletSection("## Diagnóstico de Instalação no Host", formatDiagnosisLines(r), "Host pronto sem pendências.")
	return fmt.Sprintf(`# 3. Guias Autorais e Diagnóstico de Host

Diretrizes técnicas para operar **%s** sem dependência comercial:

%s
%s`, slug, promptsSec, diagSec)
}

func buildNodeSubSkillMD(slug string, n dynamicNode, r *CurationReport, in bundleInsight) string {
	toolsSec := formatBulletSection("## Ferramentas Soberanas Aplicáveis", formatToolSummaryLines(r), "Usar peças nativas do LegoLoop.")
	ctxIn := strings.Join(n.ContextIn, ", ")
	return fmt.Sprintf(`---
name: %s
description: Etapa executável %q do Processo %s.
consumes: %s
produces: %s
---
# Executor de Etapa: %s

## Papel desta Etapa
Você NÃO está resumindo um vídeo — você está **EXECUTANDO** esta etapa para produzir o entregável final pronto para uso, seguindo o método de **%s** (%s).
Caso nenhum tema específico tenha sido fornecido em variáveis, aplique o método para um projeto real de demonstração no nicho principal identificado no briefing (ex.: canal de criação audiovisual e automação com IA soberana).

## Etapa Alvo
* **Etapa:** %s
* **Peça do Cofre Associada:** %s
* **Entradas em Contexto:** %s

%s
## Regras Obrigatórias da Entrega
1. Escreva **exclusivamente em português (PT-BR)**, direto para o arquivo `+"`%s`"+`.
2. Produza **material prático completo e pronto para execução** (ex.: blueprint com nicho, persona e formatos; ou roteiro completo com gancho de 15s e pontes; ou 3 títulos pesquisáveis + prompts detalhados de imagem 3D e SVG procedural de thumbnail; ou plano estruturado de Teste A/B).
3. Mínimo de **150 palavras** em seções estruturadas com Markdown limpo, sem nenhum TODO ou placeholder.
`, n.ID, n.Name, slug, ctxIn, n.Output["artifact"], n.Name,
		in.VideoTitle, in.VideoURL, n.Name, n.Peca, ctxIn, toolsSec, n.Output["artifact"])
}

func buildMethodBriefingMD(slug string, r *CurationReport, in bundleInsight) string {
	stepsSec := formatBulletSection("## Etapas Sequenciais do Método", in.Steps, "Executar método principal do vídeo.")
	promptsSec := formatBulletSection("## Prompts e Regras Ocultas Extraídas", in.Prompts, "Aplicar boas práticas descritas na síntese.")
	toolsSec := formatBulletSection("## Stack Soberana Disponível (R$ 0,00/mes)", formatToolSummaryLines(r), "Usar peças locais LegoLoop.")
	return fmt.Sprintf(`# Briefing Técnico do Método: %s

* **Vídeo de Origem:** %s (%s)
* **Processo:** %s

## Síntese Executiva do Método
%s

%s
%s
%s`, in.VideoTitle, in.VideoTitle, in.VideoURL, slug, fallbackSummary(in), stepsSec, promptsSec, toolsSec)
}
