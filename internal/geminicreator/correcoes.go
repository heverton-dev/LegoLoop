package geminicreator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PromptCorrecoes é o prompt inicial da execução de correção (AC-E06.9).
func PromptCorrecoes(arquivo string) string {
	return fmt.Sprintf("Aplique todas as correções do arquivo anexo %s ao app da conversa e entregue o zip completo do app corrigido.", filepath.Base(arquivo))
}

// prepararConfig aplica o projeto padrão, as correções e o afunilamento, nessa ordem.
func prepararConfig(cfg *Config) error {
	if err := aplicarProjetoPadrao(cfg); err != nil {
		return err
	}
	if err := prepararCorrecoes(cfg); err != nil {
		return err
	}
	if cfg.semAfunilamento {
		return nil
	}
	return aplicarPromptsAfunilamento(cfg)
}

// prepararCorrecoes valida o arquivo de correções. Sem --rodadas explícito, a execução usa 0 rodadas
// e dispensa o afunilamento, para não repetir o que o creator já fez.
func prepararCorrecoes(cfg *Config) error {
	if strings.TrimSpace(cfg.Correcoes) == "" {
		return nil
	}
	info, err := os.Stat(cfg.Correcoes)
	if err != nil || info.IsDir() {
		return fmt.Errorf("%w: arquivo de correções ausente %q", ErrEntradaInvalida, cfg.Correcoes)
	}
	if cfg.RodadasAprimoramento < 0 {
		cfg.RodadasAprimoramento = 0
		cfg.PromptsAfunilamento = ""
		cfg.semAfunilamento = true
	}
	return nil
}
