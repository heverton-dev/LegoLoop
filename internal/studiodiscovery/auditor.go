package studiodiscovery

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type studioAppManifestStrict struct {
	Schema     json.RawMessage `json:"schema"`
	Slug       string          `json:"slug"`
	Name       json.RawMessage `json:"name"`
	Version    json.RawMessage `json:"version"`
	Category   json.RawMessage `json:"category"`
	Tags       json.RawMessage `json:"tags"`
	API        json.RawMessage `json:"api"`
	Scopes     json.RawMessage `json:"scopes"`
	Operations json.RawMessage `json:"operations"`
	Schemas    json.RawMessage `json:"schemas"`
	MCP        json.RawMessage `json:"mcp"`
	Codemode   json.RawMessage `json:"codemode"`
}

// AuditarLote valida N+1 arquivos, taxonomia, cores AAA e 12 chaves AC-MANIFEST-001.
func AuditarLote(dir string, manifest WaveManifest, paletaBloqueada []string, opts ...OpcoesAuditoria) (DiscoveryReceipt, error) {
	cfg := resolverOpcoesAuditoria(opts)
	arquivosMD, err := listarArquivosMD(dir)
	if err != nil {
		return DiscoveryReceipt{}, err
	}
	violacoes := auditarEstruturaArquivos(dir, manifest, arquivosMD)
	violacoes = append(violacoes, auditarAppsECores(manifest, paletaBloqueada)...)
	violacoes = append(violacoes, auditarConteudoSpecs(dir, manifest)...)
	sort.Strings(violacoes)

	aprovado := len(violacoes) == 0
	codigo := 0
	if !aprovado {
		codigo = 1
	}
	recibo := DiscoveryReceipt{
		SchemaVersion: SchemaDiscoveryReceipt,
		Alvo:          cfg.Alvo,
		DiretorioOnda: filepath.ToSlash(dir),
		Esperados:     len(manifest.Apps) + 1,
		Encontrados:   len(arquivosMD),
		Aprovado:      aprovado,
		CodigoSaida:   codigo,
		Violacoes:     violacoes,
		GeradoEm:      cfg.Agora().UTC().Format(time.RFC3339),
	}
	destino := filepath.Join(dir, NomeArquivoRecibo)
	if err := gravarJSONAtomico(destino, recibo); err != nil {
		return recibo, err
	}
	if !aprovado {
		return recibo, fmt.Errorf("%w: %d violacao(oes)", ErrAuditoriaReprovada, len(violacoes))
	}
	return recibo, nil
}

func resolverOpcoesAuditoria(opts []OpcoesAuditoria) OpcoesAuditoria {
	cfg := OpcoesAuditoria{Alvo: AlvoLocal, Agora: time.Now}
	if len(opts) > 0 {
		if strings.TrimSpace(opts[0].Alvo) != "" {
			cfg.Alvo = strings.TrimSpace(opts[0].Alvo)
		}
		if opts[0].Agora != nil {
			cfg.Agora = opts[0].Agora
		}
	}
	return cfg
}

func listarArquivosMD(dir string) (map[string]bool, error) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("studiodiscovery: ler diretorio %s: %w", filepath.ToSlash(dir), err)
	}
	res := make(map[string]bool)
	for _, e := range entradas {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			res[e.Name()] = true
		}
	}
	return res, nil
}

func auditarEstruturaArquivos(dir string, manifest WaveManifest, encontrados map[string]bool) []string {
	violacoes := make([]string, 0)
	esperados := make(map[string]bool, len(manifest.Apps)+1)
	if len(manifest.Apps) == 0 {
		violacoes = append(violacoes, "AC-BATCH-001: manifesto sem apps")
	}
	for _, app := range manifest.Apps {
		if esperados[app.ArquivoSpec] {
			violacoes = append(violacoes, fmt.Sprintf("AC-BATCH-001: arquivo_spec duplicado %s", app.ArquivoSpec))
		}
		esperados[app.ArquivoSpec] = true
		if !encontrados[app.ArquivoSpec] {
			violacoes = append(violacoes, fmt.Sprintf("AC-BATCH-001: spec ausente %s", app.ArquivoSpec))
		}
	}
	violacoes = append(violacoes, auditarHandoffEExtras(dir, manifest.ArquivoHandoff, esperados, encontrados)...)
	if len(encontrados) != len(manifest.Apps)+1 {
		violacoes = append(violacoes, fmt.Sprintf("AC-BATCH-001: contagem esperada %d, encontrada %d", len(manifest.Apps)+1, len(encontrados)))
	}
	return violacoes
}

func auditarHandoffEExtras(dir, handoff string, esperados, encontrados map[string]bool) []string {
	violacoes := make([]string, 0)
	if strings.TrimSpace(handoff) == "" {
		violacoes = append(violacoes, "AC-BATCH-001: arquivo_handoff ausente no manifesto")
	} else {
		esperados[handoff] = true
		if !encontrados[handoff] {
			violacoes = append(violacoes, fmt.Sprintf("AC-BATCH-001: handoff ausente %s", handoff))
		} else if dados, err := os.ReadFile(filepath.Join(dir, handoff)); err != nil || strings.TrimSpace(string(dados)) == "" {
			violacoes = append(violacoes, fmt.Sprintf("AC-BATCH-001: handoff vazio ou ilegivel %s", handoff))
		}
	}
	for nome := range encontrados {
		if !esperados[nome] {
			violacoes = append(violacoes, fmt.Sprintf("AC-BATCH-001: artefato solto %s", nome))
		}
	}
	return violacoes
}

func auditarAppsECores(manifest WaveManifest, paletaBloqueada []string) []string {
	violacoes := make([]string, 0)
	paleta := append([]string(nil), paletaBloqueada...)
	slugs := make(map[string]bool, len(manifest.Apps))
	for _, app := range manifest.Apps {
		if slugs[app.Slug] {
			violacoes = append(violacoes, fmt.Sprintf("AC-TAXONOMY-001: slug duplicado %s", app.Slug))
		}
		slugs[app.Slug] = true
		id, err := NormalizarIdentidade(app.Nome, manifest.Categoria)
		if err != nil {
			violacoes = append(violacoes, fmt.Sprintf("AC-TAXONOMY-001: %s: %v", app.Nome, err))
		} else if id.Nome != app.Nome || id.Slug != app.Slug || id.Cookie != app.Cookie || id.Pacote != app.Pacote {
			violacoes = append(violacoes, fmt.Sprintf("AC-TAXONOMY-001: identidade divergente em %s", app.Nome))
		}
		par, err := ValidarParCores(app.CorHex, app.BrandTextHex, paleta)
		if err != nil {
			violacoes = append(violacoes, fmt.Sprintf("AC-PALETTE-LOCK-001: %s: %v", app.Slug, err))
			continue
		}
		paleta = append(paleta, par.CorHex, par.BrandTextHex)
	}
	return violacoes
}

func auditarConteudoSpecs(dir string, manifest WaveManifest) []string {
	violacoes := make([]string, 0)
	for _, app := range manifest.Apps {
		caminho := filepath.Join(dir, app.ArquivoSpec)
		dados, err := os.ReadFile(caminho)
		if err != nil {
			continue
		}
		trechos := extrairTrechosJSON(string(dados))
		for idx, trecho := range trechos {
			if !pareceStudioAppJSON(trecho) {
				continue
			}
			if err := validarStudioAppJSON(trecho, app.Slug); err != nil {
				violacoes = append(violacoes, fmt.Sprintf("AC-MANIFEST-001: %s (trecho %d): %v", app.ArquivoSpec, idx+1, err))
			}
		}
	}
	return violacoes
}

func extrairTrechosJSON(markdown string) []string {
	linhas := strings.Split(markdown, "\n")
	trechos := make([]string, 0)
	dentro := false
	var atual strings.Builder
	for _, linha := range linhas {
		trim := strings.TrimSpace(linha)
		if !dentro && strings.HasPrefix(strings.ToLower(trim), "```json") {
			dentro = true
			atual.Reset()
			continue
		}
		if dentro && strings.HasPrefix(trim, "```") {
			dentro = false
			trechos = append(trechos, strings.TrimSpace(atual.String()))
			continue
		}
		if dentro {
			atual.WriteString(linha)
			atual.WriteByte('\n')
		}
	}
	return trechos
}

func pareceStudioAppJSON(trecho string) bool {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(trecho), &raw); err != nil {
		return strings.Contains(trecho, `"schema"`) || strings.Contains(trecho, `"slug"`)
	}
	for _, chave := range []string{"schema", "slug", "codemode", "operations", "mcp"} {
		if _, ok := raw[chave]; ok {
			return true
		}
	}
	return false
}

func validarStudioAppJSON(trecho, slugEsperado string) error {
	dec := json.NewDecoder(bytes.NewBufferString(trecho))
	dec.DisallowUnknownFields()
	var m studioAppManifestStrict
	if err := dec.Decode(&m); err != nil {
		return err
	}
	if strings.TrimSpace(m.Slug) != "" && strings.TrimSpace(m.Slug) != slugEsperado {
		return fmt.Errorf("slug %q difere do esperado %q", m.Slug, slugEsperado)
	}
	return nil
}
