package studioapps

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

type manifestoAppStudio struct {
	Schema     string           `json:"schema"`
	Slug       string           `json:"slug"`
	Name       string           `json:"name"`
	Version    string           `json:"version"`
	Category   string           `json:"category"`
	Tags       []string         `json:"tags"`
	API        map[string]any   `json:"api"`
	Scopes     []string         `json:"scopes"`
	Operations []map[string]any `json:"operations"`
	Schemas    map[string]any   `json:"schemas"`
	MCP        map[string]any   `json:"mcp"`
	Codemode   map[string]any   `json:"codemode"`
}

// InferirPorte estima o porte (micro, medio, complexo) e o tier (1, 2, 3) a partir do DAG do Processo.
func InferirPorte(grafo *dag.DAG) (string, int) {
	if grafo == nil || len(grafo.Nodes) == 0 {
		return "micro", 1
	}
	temSubOuMCP := false
	comArtefato := 0
	for _, no := range grafo.Nodes {
		if no.Type == dag.TypeSubprocesso || no.Type == dag.TypeMCP {
			temSubOuMCP = true
		}
		if strings.TrimSpace(no.Output.Artifact) != "" {
			comArtefato++
		}
	}
	if len(grafo.Nodes) >= 6 || temSubOuMCP {
		return "complexo", 3
	}
	if len(grafo.Nodes) >= 2 || comArtefato > 0 {
		return "medio", 2
	}
	return "micro", 1
}

func renderizarSpecStudio(cfg ConfigAdaptarSpec, specProcesso string, grafo *dag.DAG, app studiodiscovery.AppOnda, categoria, porte string, tier int) (string, error) {
	manifestoJSON, err := montarStudioAppJSON(grafo, app, categoria)
	if err != nil {
		return "", err
	}
	criterios := extrairLinhasCriterio(specProcesso)
	resumo := extrairResumoProcesso(specProcesso, grafo)

	var b strings.Builder
	escreverCabecalhoSpecStudio(&b, cfg, grafo, app, categoria, porte, tier, resumo)
	escreverSecaoArvoreVSA(&b, grafo)
	escreverSecaoEntidades(&b, grafo)
	escreverSecaoPersistencia(&b, grafo, porte, tier)
	escreverSecaoRotasEManifesto(&b, grafo, app, manifestoJSON)
	escreverSecaoCriterios(&b, grafo, criterios)
	return b.String(), nil
}

func escreverCabecalhoSpecStudio(b *strings.Builder, cfg ConfigAdaptarSpec, grafo *dag.DAG, app studiodiscovery.AppOnda, categoria, porte string, tier int, resumo string) {
	fmt.Fprintf(b, "# Especificação — %s (`%s`)\n\n", app.Nome, app.Slug)
	fmt.Fprintf(b, "> **Origem (Processo):** `%s`\n", nomeDoProcesso(grafo))
	fmt.Fprintf(b, "> **SPEC de Origem:** `%s`\n", filepath.ToSlash(cfg.SpecProcesso))
	fmt.Fprintf(b, "> **DAG de Origem:** `%s`\n", filepath.ToSlash(cfg.DAGProcesso))
	fmt.Fprintf(b, "> **Categoria:** `%s` | **Porte:** `%s` (Tier %d) | **Cor:** `%s` / `%s` | **Pacote:** `%s`\n\n", categoria, porte, tier, app.CorHex, app.BrandTextHex, app.Pacote)
	fmt.Fprintf(b, "%s\n\n", resumo)
}

func escreverSecaoArvoreVSA(b *strings.Builder, grafo *dag.DAG) {
	b.WriteString("## 1. Árvore VSA\n\n")
	b.WriteString("```text\n")
	b.WriteString("cmd/server/main.go\n")
	b.WriteString("internal/platform/httpserver/\n")
	b.WriteString("internal/platform/sqlite/\n")
	b.WriteString("internal/features/execucoes/\n")
	for _, no := range grafo.Nodes {
		fmt.Fprintf(b, "internal/features/%s/\n", slugSegura(no.ID, no.Name))
	}
	b.WriteString("web/templates/\n")
	b.WriteString("studio-app.json\n")
	b.WriteString("```\n\n")
}

func escreverSecaoEntidades(b *strings.Builder, grafo *dag.DAG) {
	b.WriteString("## 2. Entidades, Erros e Interfaces\n\n")
	b.WriteString("- `Execucao`: identifica cada rodada do Processo (`id`, `status`, `criado_em`, `concluido_em`, `erro`).\n")
	b.WriteString("- `EtapaExecucao`: registra entrada, artefato de saída, gate e duração de cada nó do DAG.\n")
	b.WriteString("- Erros de domínio: `ErrEntradaInvalida`, `ErrExecucaoNaoEncontrada`, `ErrGateReprovado`.\n")
	b.WriteString("- Interfaces: `RepositorioExecucoes`, `ExecutorEtapa`, `ValidadorGate`.\n\n")
	b.WriteString("### Etapas derivadas do DAG\n\n")
	for _, no := range grafo.Nodes {
		rotulo := rotuloNo(no)
		artefato := strings.TrimSpace(no.Output.Artifact)
		if artefato == "" {
			artefato = "sem artefato declarado"
		}
		fmt.Fprintf(b, "- `%s` (`%s`, tipo `%s`): artefato `%s`, gate `%s`.\n", no.ID, rotulo, no.Type, artefato, no.Output.Gate)
	}
	b.WriteString("\n")
}

func escreverSecaoPersistencia(b *strings.Builder, grafo *dag.DAG, porte string, tier int) {
	b.WriteString("## 3. Persistência e Migrações\n\n")
	fmt.Fprintf(b, "- Porte inferido do DAG: `%s` (Tier %d).\n", porte, tier)
	b.WriteString("- Banco SQLite em modo WAL com chaves estrangeiras ativadas (`PRAGMA foreign_keys = ON`).\n")
	b.WriteString("- Migração `001_init.sql`: cria `execucoes` (`id`, `processo`, `status`, `payload_json`, `criado_em`) e `etapas_execucao` (`id`, `execucao_id`, `no_id`, `artefato`, `gate_ok`, `saida_json`, `executado_em`).\n")
	fmt.Fprintf(b, "- Total de etapas mapeadas para trilha auditável: %d.\n\n", len(grafo.Nodes))
}

func escreverSecaoRotasEManifesto(b *strings.Builder, grafo *dag.DAG, app studiodiscovery.AppOnda, manifestoJSON string) {
	b.WriteString("## 4. Rotas e studio-app.json\n\n")
	b.WriteString("- `GET /health` — saúde do serviço e status do SQLite.\n")
	b.WriteString("- `GET /` — painel operacional das execuções e artefatos do Processo.\n")
	b.WriteString("- `POST /api/v1/execucoes` — dispara uma nova execução completa do Processo.\n")
	b.WriteString("- `GET /api/v1/execucoes/{id}` — consulta estado, etapas e artefatos da execução.\n")
	for _, no := range grafo.Nodes {
		slugNo := slugSegura(no.ID, no.Name)
		fmt.Fprintf(b, "- `POST /api/v1/etapas/%s` — executa a etapa `%s` (`%s`) e valida seu gate.\n", slugNo, no.ID, rotuloNo(no))
	}
	fmt.Fprintf(b, "\n### Contrato `studio-app.json` (`%s`)\n\n", app.Slug)
	b.WriteString("```json\n")
	b.WriteString(manifestoJSON)
	b.WriteString("\n```\n\n")
}

func escreverSecaoCriterios(b *strings.Builder, grafo *dag.DAG, criterios []string) {
	b.WriteString("## 5. Critérios de Aceite Herdáveis do Processo\n\n")
	if len(criterios) == 0 {
		for _, no := range grafo.Nodes {
			fmt.Fprintf(b, "- Etapa `%s` (`%s`) deve satisfazer o gate `%s`.\n", no.ID, rotuloNo(no), no.Output.Gate)
		}
		return
	}
	for _, linha := range criterios {
		fmt.Fprintf(b, "%s\n", linha)
	}
}

// operacoesDoApp lista as 2 operações fixas e 1 operação por nó do grafo.
func operacoesDoApp(grafo *dag.DAG) []map[string]any {
	ops := make([]map[string]any, 0, len(grafo.Nodes)+2)
	ops = append(ops,
		map[string]any{"id": "executar_processo", "method": "POST", "path": "/api/v1/execucoes", "summary": "Executa o Processo completo"},
		map[string]any{"id": "consultar_execucao", "method": "GET", "path": "/api/v1/execucoes/{id}", "summary": "Consulta o estado da execução"},
	)
	for _, no := range grafo.Nodes {
		slugNo := slugSegura(no.ID, no.Name)
		ops = append(ops, map[string]any{
			"id":      "etapa_" + slugNo,
			"method":  "POST",
			"path":    "/api/v1/etapas/" + slugNo,
			"summary": fmt.Sprintf("Executa a etapa %s (%s)", no.ID, rotuloNo(no)),
		})
	}
	return ops
}

func montarStudioAppJSON(grafo *dag.DAG, app studiodiscovery.AppOnda, categoria string) (string, error) {
	versao := strings.TrimSpace(grafo.Version)
	if versao == "" {
		versao = "1.0.0"
	}
	m := manifestoAppStudio{
		Schema:     "studio-app/1",
		Slug:       app.Slug,
		Name:       app.Nome,
		Version:    versao,
		Category:   categoria,
		Tags:       []string{"legoloop", strings.ToLower(categoria), app.Slug},
		API:        map[string]any{"base_path": "/api/v1", "health": "/health", "cookie": app.Cookie},
		Scopes:     []string{"execucoes:read", "execucoes:write"},
		Operations: operacoesDoApp(grafo),
		Schemas: map[string]any{
			"Execucao": map[string]any{"type": "object", "required": []string{"id", "status"}},
		},
		MCP:      map[string]any{"enabled": true, "transport": "http", "endpoint": "/mcp"},
		Codemode: map[string]any{"enabled": true, "language": "go"},
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", fmt.Errorf("%w: serializar studio-app.json: %w", ErrAdaptarSpec, err)
	}
	return string(raw), nil
}

func renderizarHandoffStudio(cfg ConfigAdaptarSpec, grafo *dag.DAG, app studiodiscovery.AppOnda, manifest studiodiscovery.WaveManifest, porte string, tier int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Handoff Studio Apps — %s\n\n", app.Nome)
	fmt.Fprintf(&b, "- **Processo de origem:** `%s`\n", nomeDoProcesso(grafo))
	fmt.Fprintf(&b, "- **SPEC de origem:** `%s`\n", filepath.ToSlash(cfg.SpecProcesso))
	fmt.Fprintf(&b, "- **DAG de origem:** `%s`\n", filepath.ToSlash(cfg.DAGProcesso))
	fmt.Fprintf(&b, "- **App gerado:** `%s` (`%s`) | Porte `%s` (Tier %d) | Cor `%s` / `%s`\n", app.Nome, app.Slug, porte, tier, app.CorHex, app.BrandTextHex)
	fmt.Fprintf(&b, "- **SPEC Studio:** `%s`\n", app.ArquivoSpec)
	fmt.Fprintf(&b, "- **Manifesto da onda:** `%s` (%d app)\n\n", studiodiscovery.NomeArquivoWaveManifest, len(manifest.Apps))
	b.WriteString("## Etapas do Processo Convertidas\n\n")
	for i, no := range grafo.Nodes {
		fmt.Fprintf(&b, "%d. `%s` — %s (saída `%s`)\n", i+1, no.ID, rotuloNo(no), no.Output.Artifact)
	}
	return b.String()
}

func extrairResumoProcesso(specTexto string, grafo *dag.DAG) string {
	if desc := strings.TrimSpace(grafo.Description); desc != "" {
		return desc
	}
	for _, linha := range strings.Split(specTexto, "\n") {
		l := strings.TrimSpace(linha)
		if l != "" && !strings.HasPrefix(l, "#") && !strings.HasPrefix(l, ">") {
			return l
		}
	}
	return fmt.Sprintf("Aplicação Studio derivada do Processo %s.", nomeDoProcesso(grafo))
}

func extrairLinhasCriterio(specTexto string) []string {
	var out []string
	for _, linha := range strings.Split(specTexto, "\n") {
		l := strings.TrimSpace(linha)
		if strings.Contains(l, "AC-") && (strings.HasPrefix(l, "*") || strings.HasPrefix(l, "-")) {
			out = append(out, l)
		}
	}
	return out
}

func rotuloNo(no dag.Node) string {
	if strings.TrimSpace(no.Name) != "" {
		return strings.TrimSpace(no.Name)
	}
	return strings.TrimSpace(no.ID)
}

func slugSegura(id, nome string) string {
	base := strings.TrimSpace(nome)
	if base == "" {
		base = strings.TrimSpace(id)
	}
	var b strings.Builder
	anteriorSep := false
	for _, r := range strings.ToLower(base) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			anteriorSep = false
			continue
		}
		if !anteriorSep && b.Len() > 0 && (unicode.IsSpace(r) || r == '-' || r == '_' || r == '.') {
			b.WriteByte('_')
			anteriorSep = true
		}
	}
	res := strings.Trim(b.String(), "_")
	if res == "" {
		return "etapa"
	}
	return res
}
