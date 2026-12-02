package geminicreator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// SchemaPromptsAfunilamento identifica o contrato do JSON de prompts de melhoria.
	SchemaPromptsAfunilamento = "prompts_afunilamento.v1"
	// CaminhoRelativoPromptsPadrao aponta para o JSON oficial na pasta de referencias.
	CaminhoRelativoPromptsPadrao = "docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json"
)

// ConfigPromptsAfunilamento define rodadas e prompts configuraveis para aprimoramento.
type ConfigPromptsAfunilamento struct {
	SchemaVersion    string   `json:"schema_version"`
	RodadasPadrao    int      `json:"rodadas_padrao"`
	PromptsPorRodada []string `json:"prompts_por_rodada"`
	PromptsFinais    []string `json:"prompts_finais"`
}

// CarregarPromptsAfunilamento le e valida um arquivo JSON de prompts de afunilamento.
func CarregarPromptsAfunilamento(caminho string) (ConfigPromptsAfunilamento, error) {
	var cfg ConfigPromptsAfunilamento
	dados, err := os.ReadFile(strings.TrimSpace(caminho))
	if err != nil {
		return cfg, fmt.Errorf("%w: ler prompts afunilamento %q: %v", ErrEntradaInvalida, caminho, err)
	}
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(dados, []byte("\xef\xbb\xbf"))))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("%w: decodificar prompts afunilamento %q: %v", ErrEntradaInvalida, caminho, err)
	}
	if cfg.RodadasPadrao < 0 {
		return cfg, fmt.Errorf("%w: rodadas_padrao nao pode ser negativo", ErrEntradaInvalida)
	}
	cfg.PromptsPorRodada = limparListaPrompts(cfg.PromptsPorRodada)
	cfg.PromptsFinais = limparListaPrompts(cfg.PromptsFinais)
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

func promptsRodadaEfetivos(custom []string) []string {
	limpos := limparListaPrompts(custom)
	if len(limpos) > 0 {
		return limpos
	}
	return []string{PromptSolicitarIdeias, PromptImplementarIdeias}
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
		cfg.PromptsPorRodada = pCfg.PromptsPorRodada
	}
	if len(cfg.PromptsFinais) == 0 {
		cfg.PromptsFinais = pCfg.PromptsFinais
	}
	return nil
}
