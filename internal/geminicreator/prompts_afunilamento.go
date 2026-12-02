package geminicreator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// SchemaPromptsAfunilamento identifica o contrato v1 do JSON de prompts de melhoria.
	SchemaPromptsAfunilamento = "prompts_afunilamento.v1"
	// SchemaPromptsAfunilamentoV2 identifica o contrato v2 com multiplos grupos e rodadas por prompt.
	SchemaPromptsAfunilamentoV2 = "prompts_afunilamento.v2"
	// CaminhoRelativoPromptsPadrao aponta para o JSON oficial na pasta de referencias.
	CaminhoRelativoPromptsPadrao = "docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json"
)

// ConfigPromptsAfunilamento define rodadas padrao, grupos de prompts e iteracoes configuraveis.
type ConfigPromptsAfunilamento struct {
	SchemaVersion    string        `json:"schema_version"`
	RodadasPadrao    int           `json:"rodadas_padrao"`
	Prompts          []GrupoPrompt `json:"prompts,omitempty"`
	PromptsPorRodada []ItemPrompt  `json:"prompts_por_rodada,omitempty"`
	PromptsFinais    []ItemPrompt  `json:"prompts_finais,omitempty"`
}

// UnmarshalJSON decodifica um ItemPrompt aceitando string simples ou objeto com iteracoes.
func (it *ItemPrompt) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("%w: item de prompt vazio", ErrEntradaInvalida)
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("%w: decodificar prompt texto: %v", ErrEntradaInvalida, err)
		}
		it.Prompt, it.Iteracoes = strings.TrimSpace(s), nil
		return nil
	}
	if trimmed[0] != '{' {
		return fmt.Errorf("%w: item de prompt deve ser texto ou objeto", ErrEntradaInvalida)
	}
	return decodificarItemObjeto(trimmed, it)
}

func decodificarItemObjeto(trimmed []byte, it *ItemPrompt) error {
	var aux struct {
		Prompt    string          `json:"prompt"`
		Iteracoes json.RawMessage `json:"iteracoes"`
		Rodadas   json.RawMessage `json:"rodadas"`
	}
	if err := decodificarEstrito(trimmed, &aux); err != nil {
		return fmt.Errorf("%w: decodificar item prompt: %v", ErrEntradaInvalida, err)
	}
	it.Prompt = strings.TrimSpace(aux.Prompt)
	if it.Prompt == "" {
		return fmt.Errorf("%w: prompt do item nao pode ser vazio", ErrEntradaInvalida)
	}
	temIter := len(bytes.TrimSpace(aux.Iteracoes)) > 0
	temRod := len(bytes.TrimSpace(aux.Rodadas)) > 0
	if temIter && temRod {
		return fmt.Errorf("%w: informe apenas iteracoes ou rodadas no item", ErrEntradaInvalida)
	}
	raw := aux.Iteracoes
	if temRod {
		raw = aux.Rodadas
	}
	n, err := parseRodadasOpcional(raw)
	if err != nil {
		return err
	}
	it.Iteracoes = n
	return nil
}

// UnmarshalJSON decodifica um GrupoPrompt aceitando texto direto ou objeto completo.
func (g *GrupoPrompt) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("%w: grupo de prompt vazio", ErrEntradaInvalida)
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil || strings.TrimSpace(s) == "" {
			return fmt.Errorf("%w: prompt direto invalido no grupo", ErrEntradaInvalida)
		}
		*g = GrupoPrompt{Prompt: strings.TrimSpace(s)}
		return nil
	}
	if trimmed[0] != '{' {
		return fmt.Errorf("%w: grupo de prompt deve ser texto ou objeto", ErrEntradaInvalida)
	}
	return decodificarGrupoObjeto(trimmed, g)
}

func decodificarGrupoObjeto(trimmed []byte, g *GrupoPrompt) error {
	var aux struct {
		Nome             string          `json:"nome"`
		Prompt           string          `json:"prompt"`
		Rodadas          json.RawMessage `json:"rodadas"`
		PromptsPorRodada []ItemPrompt    `json:"prompts_por_rodada"`
		PromptsFinais    []ItemPrompt    `json:"prompts_finais"`
	}
	if err := decodificarEstrito(trimmed, &aux); err != nil {
		return fmt.Errorf("%w: decodificar grupo prompt: %v", ErrEntradaInvalida, err)
	}
	rodadas, err := parseRodadasOpcional(aux.Rodadas)
	if err != nil {
		return err
	}
	*g = GrupoPrompt{
		Nome:             strings.TrimSpace(aux.Nome),
		Prompt:           strings.TrimSpace(aux.Prompt),
		Rodadas:          rodadas,
		PromptsPorRodada: limparItensPrompt(aux.PromptsPorRodada),
		PromptsFinais:    limparItensPrompt(aux.PromptsFinais),
	}
	return nil
}

func decodificarEstrito(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func parseRodadasOpcional(raw json.RawMessage) (*int, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var v int
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, fmt.Errorf("%w: rodadas invalida: %v", ErrEntradaInvalida, err)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, nil
		}
		parsed, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("%w: rodadas %q invalida", ErrEntradaInvalida, s)
		}
		v = parsed
	} else if err := json.Unmarshal(trimmed, &v); err != nil {
		return nil, fmt.Errorf("%w: rodadas deve ser inteiro, null ou vazio", ErrEntradaInvalida)
	}
	if v < 0 {
		return nil, fmt.Errorf("%w: rodadas nao pode ser negativo", ErrEntradaInvalida)
	}
	return &v, nil
}

// CarregarPromptsAfunilamento le e valida um arquivo JSON de prompts de afunilamento.
func CarregarPromptsAfunilamento(caminho string) (ConfigPromptsAfunilamento, error) {
	var cfg ConfigPromptsAfunilamento
	dados, err := os.ReadFile(strings.TrimSpace(caminho))
	if err != nil {
		return cfg, fmt.Errorf("%w: ler prompts afunilamento %q: %v", ErrEntradaInvalida, caminho, err)
	}
	if err := decodificarEstrito(dados, &cfg); err != nil {
		return cfg, fmt.Errorf("%w: decodificar prompts afunilamento %q: %v", ErrEntradaInvalida, caminho, err)
	}
	if cfg.SchemaVersion != "" && cfg.SchemaVersion != SchemaPromptsAfunilamento && cfg.SchemaVersion != SchemaPromptsAfunilamentoV2 {
		return cfg, fmt.Errorf("%w: schema_version %q nao suportado", ErrEntradaInvalida, cfg.SchemaVersion)
	}
	if cfg.RodadasPadrao < 0 {
		return cfg, fmt.Errorf("%w: rodadas_padrao nao pode ser negativo", ErrEntradaInvalida)
	}
	cfg.PromptsPorRodada = limparItensPrompt(cfg.PromptsPorRodada)
	cfg.PromptsFinais = limparItensPrompt(cfg.PromptsFinais)
	for i, g := range cfg.Prompts {
		if g.Prompt == "" && len(g.PromptsPorRodada) == 0 && len(g.PromptsFinais) == 0 {
			if g.PromptsPorRodada != nil || len(cfg.PromptsPorRodada) == 0 {
				return cfg, fmt.Errorf("%w: grupo %d deve definir prompt, prompts_por_rodada ou prompts_finais", ErrEntradaInvalida, i+1)
			}
		}
	}
	return cfg, nil
}

// ResolverCaminhoPromptsPadrao retorna o JSON oficial se existir na raiz informada.
func ResolverCaminhoPromptsPadrao(raiz string) string {
	candidato := filepath.Join(raiz, filepath.FromSlash(CaminhoRelativoPromptsPadrao))
	if info, err := os.Stat(candidato); err == nil && !info.IsDir() {
		return candidato
	}
	return ""
}

func limparListaPrompts(itens []string) []string {
	limpos := make([]string, 0, len(itens))
	for _, p := range itens {
		if t := strings.TrimSpace(p); t != "" {
			limpos = append(limpos, t)
		}
	}
	return limpos
}

func limparItensPrompt(itens []ItemPrompt) []ItemPrompt {
	if itens == nil {
		return nil
	}
	limpos := make([]ItemPrompt, 0, len(itens))
	for _, it := range itens {
		if t := strings.TrimSpace(it.Prompt); t != "" {
			limpos = append(limpos, ItemPrompt{Prompt: t, Iteracoes: it.Iteracoes})
		}
	}
	return limpos
}

func textosParaItens(itens []string) []ItemPrompt {
	limpos := limparListaPrompts(itens)
	out := make([]ItemPrompt, len(limpos))
	for i, s := range limpos {
		out[i] = ItemPrompt{Prompt: s}
	}
	return out
}

func itensParaTextos(itens []ItemPrompt) []string {
	out := make([]string, len(itens))
	for i, it := range itens {
		out[i] = it.Prompt
	}
	return out
}

func itensRodadaEfetivos(custom []string) []ItemPrompt {
	if len(limparListaPrompts(custom)) > 0 {
		return textosParaItens(custom)
	}
	return []ItemPrompt{{Prompt: PromptSolicitarIdeias}, {Prompt: PromptImplementarIdeias}}
}

func aplicarPromptsAfunilamento(cfg *Config) error {
	arq := strings.TrimSpace(cfg.PromptsAfunilamento)
	if arq == "" {
		arq = ResolverCaminhoPromptsPadrao(".")
		if arq == "" {
			return nil
		}
	}
	pCfg, err := CarregarPromptsAfunilamento(arq)
	if err != nil {
		return err
	}
	if cfg.RodadasAprimoramento < 0 {
		cfg.RodadasAprimoramento = pCfg.RodadasPadrao
	}
	if len(cfg.PromptsPorRodada) == 0 {
		cfg.PromptsPorRodada = itensParaTextos(pCfg.PromptsPorRodada)
	}
	if len(cfg.PromptsFinais) == 0 {
		cfg.PromptsFinais = itensParaTextos(pCfg.PromptsFinais)
	}
	if len(cfg.GruposPrompts) == 0 {
		cfg.GruposPrompts = gruposDoArquivo(pCfg)
	}
	return nil
}

func gruposDoArquivo(pCfg ConfigPromptsAfunilamento) []GrupoPrompt {
	if len(pCfg.Prompts) == 0 {
		if len(pCfg.PromptsPorRodada) == 0 && len(pCfg.PromptsFinais) == 0 {
			return nil
		}
		return []GrupoPrompt{{
			PromptsPorRodada: pCfg.PromptsPorRodada,
			PromptsFinais:    pCfg.PromptsFinais,
		}}
	}
	grupos := make([]GrupoPrompt, len(pCfg.Prompts))
	for i, g := range pCfg.Prompts {
		if g.Prompt == "" && g.PromptsPorRodada == nil && len(pCfg.PromptsPorRodada) > 0 {
			g.PromptsPorRodada = pCfg.PromptsPorRodada
		}
		grupos[i] = g
	}
	if len(pCfg.PromptsFinais) > 0 {
		zero := 0
		grupos = append(grupos, GrupoPrompt{Rodadas: &zero, PromptsFinais: pCfg.PromptsFinais})
	}
	return grupos
}
