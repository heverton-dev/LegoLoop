package videorea

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/artefato"
	"github.com/heverton-dev/LegoLoop/internal/brain"
)

const processoDirField = 8

func (b *TargetBundle) ProcessoDir() string {
	return reflect.ValueOf(b).Elem().Field(processoDirField).String()
}

// MaterializeAndProject cria o bundle isolado e projeta pontes na raiz canônica.
func MaterializeAndProject(report *CurationReport, baseDir, repoRoot string) (*TargetBundle, error) {
	return MaterializeAndProjectWithBrain(context.Background(), report, baseDir, repoRoot, nil)
}

// MaterializeAndProjectWithBrain cria o bundle integrando inferência do cérebro cognitivo.
func MaterializeAndProjectWithBrain(ctx context.Context, report *CurationReport, baseDir, repoRoot string, b brain.Brain) (*TargetBundle, error) {
	if report == nil || !report.Approved {
		return nil, ErrGateRejected
	}
	bundle, err := NewTargetBundle(baseDir, report.SuggestedName)
	if err != nil {
		return nil, err
	}
	if err := bundle.Materialize(); err != nil {
		return nil, err
	}
	if err := writeBundleArtifactsWithBrain(ctx, bundle, report, repoRoot, b); err != nil {
		return nil, err
	}
	if strings.TrimSpace(repoRoot) != "" {
		if err := projectCanonical(bundle, repoRoot); err != nil {
			return nil, err
		}
	}
	return bundle, nil
}

func writeBundleArtifactsWithBrain(ctx context.Context, b *TargetBundle, r *CurationReport, repoRoot string, brain brain.Brain) error {
	insight := extractBundleInsight(ctx, brain, r)
	if err := os.WriteFile(filepath.Join(b.ScratchDir, "briefing_metodo.md"), []byte(buildMethodBriefingMD(b.Slug, r, insight)), 0o644); err != nil {
		return err
	}
	if err := writeLocalGovernance(b, r, insight); err != nil {
		return err
	}
	if err := writeLocalBook(b, r, repoRoot, insight); err != nil {
		return err
	}
	nodes, err := writeLocalProcesso(b, r, insight)
	if err != nil {
		return err
	}
	if err := writeLocalOriginalMatrix(b, r); err != nil {
		return err
	}
	return writeLocalSkill(b, r, insight, nodes)
}

func writeLocalOriginalMatrix(b *TargetBundle, r *CurationReport) error {
	matrix := r.OriginalMatrix
	if matrix == nil {
		matrix = &OriginalMatrix{
			VideoTitle:       r.VideoTitle,
			TotalMonthlyCost: r.OriginalCost,
			Tools:            []OriginalTool{},
			OriginalSteps:    []string{},
		}
	}
	data, err := json.MarshalIndent(matrix, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(b.OriginalMatrixPath, append(data, '\n'), 0o644)
}

func writeLocalGovernance(b *TargetBundle, r *CurationReport, in bundleInsight) error {
	items := buildGovernanceArtifacts(b.Slug, r, in)
	for p, content := range items {
		target := filepath.Join(b.GovernanceDir, p)
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// buildGovernanceArtifacts monta os arquivos de governança do bundle, todos com nome datado (YYYY-MM-DD_TIPO_TEMA).
func buildGovernanceArtifacts(slug string, r *CurationReport, in bundleInsight) map[string]string {
	hoje := time.Now()
	return map[string]string{
		artefato.Nome(hoje, "INTENT", slug, ".md"):  buildIntentMD(slug, r, in),
		artefato.Nome(hoje, "SPEC", slug, ".md"):    buildSpecMD(slug, r, in),
		artefato.Nome(hoje, "PLAN", slug, ".md"):    buildPlanMD(slug, r, in),
		artefato.Nome(hoje, "ROUTE", slug, ".json"): buildDynamicRouteJSON(slug, r, in),
	}
}

func writeLocalBook(b *TargetBundle, r *CurationReport, repoRoot string, in bundleInsight) error {
	partesDir := filepath.Join(b.BookDir, "partes")
	if err := os.MkdirAll(partesDir, 0o755); err != nil {
		return err
	}
	if err := writeBookParts(partesDir, b.Slug, r, in); err != nil {
		return err
	}
	if err := writeBookManifest(b.BookDir, b.Slug, r); err != nil {
		return err
	}
	return compileBookPDF(b.BookDir, b.Slug, repoRoot)
}

func writeBookParts(partesDir, slug string, r *CurationReport, in bundleInsight) error {
	parts := map[string]string{
		"00-frontmatter.md":         buildBookFrontmatter(slug, r),
		"01-fundacao.md":            buildBookFundacaoWithInsight(slug, r, in),
		"02-matriz-original.md":     buildBookMatriz(r),
		"03-guias-autorais.md":      buildBookGuiasWithInsight(slug, r, in),
		"04-arquitetura-dag.md":     buildBookDAG(slug),
		"05-operacao-e-execucao.md": buildBookOperacao(slug),
	}
	for filename, content := range parts {
		if err := os.WriteFile(filepath.Join(partesDir, filename), []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeBookManifest(bookDir, slug string, r *CurationReport) error {
	manifest := fmt.Sprintf(`{
  "versao_manifesto": "1.0",
  "titulo": "Processo Canônico de %s",
  "nome_base": %q,
  "pasta_partes": "partes",
  "template": "ativos/livro.typst",
  "partes": [
    "00-frontmatter.md",
    "01-fundacao.md",
    "02-matriz-original.md",
    "03-guias-autorais.md",
    "04-arquitetura-dag.md",
    "05-operacao-e-execucao.md"
  ],
  "revisoes": [],
  "hash_fonte": %q,
  "ultima_compilacao": "2026-11-08"
}
`, r.SuggestedName, slug, slug)
	return os.WriteFile(filepath.Join(bookDir, "livro.json"), []byte(manifest), 0o644)
}

func buildBookFrontmatter(slug string, r *CurationReport) string {
	return fmt.Sprintf(`---
title: "Processo Canônico de %s"
subtitle: "Engenharia Reversa Audiovisual e Governança Soberana LegoLoop"
author:
  - Ecossistema LegoLoop
date: "08/11/2026"
lang: pt-BR
institute: "LegoLoop Foundation"
eyebrow: "MANUAL OPERACIONAL DIDÁTICO · VIDEO AS CODE"
cover-title: "%s"
cover-accent: "Engenharia Reversa e Adoção Soberana"
cover-caption: "LIVRO DIDÁTICO LEGOPRESS"
accent: "16a34a"
header-mark: "LEGOLOOP VIDEO-REA"
tagline: |
  A matemática do corte perfeito: separação rígida entre a tomada de decisão semântica por LLM e o cálculo de frames por scripts determinísticos.
toc: true
toc-depth: 2
---
# Introdução
Manual técnico do Processo %s compilado pelo ecossistema LegoLoop sob o padrão industrial de livros didáticos LegoPress.
`, r.SuggestedName, slug, slug)
}

func buildBookFundacao(slug string, r *CurationReport) string {
	return fmt.Sprintf(`# 1. Fundação e Princípios Soberanos

Este volume documenta a engenharia reversa metódica do processo %s no padrão industrial LegoPress.
A produção de conteúdo audiovisual em escala exige a substituição de assinaturas de SaaS proprietários em nuvem por motores determinísticos locais em conformidade com as Leis Invioláveis do LegoLoop.

* **Custo Original Identificado:** %s.
* **Custo Soberano LegoLoop:** %s.
* **Paradigma Operacional:** Separação estrita entre decisão cognitiva de alto nível e manipulação matemática pesada de frames no host local.
`, slug, r.OriginalCost, r.SovereignCost)
}

func buildBookMatriz(r *CurationReport) string {
	var rows []string
	for _, s := range r.SubstitutedTools {
		rows = append(rows, fmt.Sprintf("| %s | %s | %s | **%s** | **%s** |",
			s.Original.Name, s.Original.Category, s.Original.CostTier, s.Replacement.Name, s.Replacement.Cost))
	}
	for _, a := range r.AdoptedTools {
		rows = append(rows, fmt.Sprintf("| %s | %s | %s | **%s (Adotada)** | **R$ 0,00** |",
			a.Adopted.Name, a.Adopted.Category, a.Adopted.CostTier, a.Adopted.Name))
	}
	if len(rows) == 0 {
		rows = append(rows, fmt.Sprintf("| Pilha Proprietária | SaaS Pago | %s | **Peças Tier Ouro** | **%s** |",
			r.OriginalCost, r.SovereignCost))
	}
	return fmt.Sprintf(`# 2. Matriz Original e Substituições Soberanas

A engenharia reversa desconstruiu a pilha de ferramentas comerciais utilizadas pelo criador original e substituiu cada ferramenta por peças locais Tier Ouro do cofre:

| Ferramenta Original | Categoria | Custo Original | Substituto Tier Ouro | Custo Soberano |
| :------------------ | :-------- | :------------- | :------------------- | :------------- |
%s

Todas as substituições operam com custo mensal zero, sem dependência de chaves de API pagas ou limites de uso por minuto.
`, strings.Join(rows, "\n"))
}

func buildBookGuias(slug string) string {
	return fmt.Sprintf(`# 3. Guias Autorais e Metodologia

Detalhamento dos princípios de edição, sincronia fonética e governança estrita de %s:

1. **Alinhamento Fonético:** Marcação precisa de sentenças completas sem permitir que modelos probabilísticos alucinem timestamps absolutos.
2. **Folga de Pré-Roll (+40ms):** Proteção auditiva obrigatória contra cortes mastigados em consoantes oclusivas.
3. **Isolamento em Scratch:** Todo arquivo intermediário de renderização reside estritamente na pasta temporária efêmera do workspace.
`, slug)
}

func buildBookDAG(slug string) string {
	return fmt.Sprintf(`# 4. Arquitetura do Processo DAG

Estrutura topológica, isolamento em scratch e stop-gates de revisão humana para %s:

* **Grafo Acíclico Dirigido:** Execução por nós independentes em contexto estéril, onde cada passo consome um artefato tipado e produz uma saída validada.
* **Stop-Gates Obrigatórios:** Nenhuma etapa de produção avança sem aprovação mecânica ou humana do operador.
* **Golden Fixture:** Cada Processo é acompanhado de uma fixture determinística de 3 segundos em 1080p60.
`, slug)
}

func buildBookOperacao(slug string) string {
	return fmt.Sprintf(`# 5. Operação e Execução

Comandos de execução via CLI legoloop, triggers cognitivos e telemetria de produção para o processo %s:

`+"```bash"+`
legoloop run %s/%s/%s --workdir docs/videorea/%s/scratch
`+"```"+`

A telemetria de cada execução é gravada no formato padrão ISO com rastreabilidade auditável de tokens, tempo de CPU e custos financeiros.
`, slug, caminhos.DirProcessos, slug, caminhos.ArquivoDAG, slug)
}

func writeLocalProcesso(b *TargetBundle, r *CurationReport, in bundleInsight) ([]dynamicNode, error) {
	dagJSON, nodes, err := buildDynamicDAG(b.Slug, r.SuggestedName, r, in)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(caminhos.CaminhoDAG(b.ProcessoDir()), dagJSON, 0o644); err != nil {
		return nil, err
	}
	if err := writeProcessoAuxFiles(b.ProcessoDir(), b.Slug, nodes); err != nil {
		return nil, err
	}
	_, err = SynthesizeGoldenFixture(3.0, b.ProcessoDir())
	return nodes, err
}

func writeLocalSkill(b *TargetBundle, r *CurationReport, in bundleInsight, nodes []dynamicNode) error {
	skillMD := buildSkillMD(b.Slug, r, in)
	if err := os.WriteFile(filepath.Join(b.SkillDir, "SKILL.md"), []byte(skillMD), 0o644); err != nil {
		return err
	}
	for _, n := range nodes {
		if n.Type != "skill" || n.Ref == "" {
			continue
		}
		dir := filepath.Join(b.SkillDir, n.Ref)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		content := buildNodeSubSkillMD(b.Slug, n, r, in)
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func projectCanonical(b *TargetBundle, repoRoot string) error {
	if err := copyFile(caminhos.CaminhoDAG(b.ProcessoDir()), filepath.Join(repoRoot, caminhos.DirProcessos, b.Slug, caminhos.ArquivoDAG)); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(b.SkillDir, "SKILL.md"), filepath.Join(repoRoot, "skills", b.Slug, "SKILL.md")); err != nil {
		return err
	}
	return projectCanonicalBook(b.BookDir, filepath.Join(repoRoot, "docs", "books", b.Slug))
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

func projectCanonicalBook(srcDir, dstDir string) error {
	if err := copyFile(filepath.Join(srcDir, "livro.json"), filepath.Join(dstDir, "livro.json")); err != nil {
		return err
	}
	srcPartes := filepath.Join(srcDir, "partes")
	dstPartes := filepath.Join(dstDir, "partes")
	entries, err := os.ReadDir(srcPartes)
	if err != nil {
		return nil
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			if err := copyFile(filepath.Join(srcPartes, entry.Name()), filepath.Join(dstPartes, entry.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}
