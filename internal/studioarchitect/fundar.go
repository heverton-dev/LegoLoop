package studioarchitect

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed templates
var templatesFS embed.FS

const arquivoFundacao = "fundacao.json"

// escritor grava raw em dest/nome. Os testes trocam o escritor para simular falha.
type escritor func(dest, nome string, raw []byte) error

// alvoFundacao liga um template embutido ao destino dentro de dest.
type alvoFundacao struct {
	origem  string // vazio gera arquivo sem conteúdo
	destino string
}

// alvosFundacao lista os 6 templates e a pasta internal/platform/ da fundação.
// Com comMapa, inclui MAPA_MODULOS.md (Tiers 2 e 3 e refatorações).
func alvosFundacao(comMapa bool) []alvoFundacao {
	alvos := []alvoFundacao{
		{"templates/AGENTS.md.tmpl", "AGENTS.md"},
		{"templates/arch_test.go.tmpl", "arch_test.go"},
		{"templates/gate_test.go.tmpl", "gate_test.go"},
		{"templates/docker-stack.yml.tmpl", "docker-stack.yml"},
		{"templates/studio-app.json.tmpl", "studio-app.json"},
		{"templates/tokens.css.tmpl", "web/tokens/tokens.css"},
	}
	if comMapa {
		alvos = append(alvos, alvoFundacao{"templates/MAPA_MODULOS.md.tmpl", "MAPA_MODULOS.md"})
	}
	return append(alvos, alvoFundacao{"", "internal/platform/.gitkeep"})
}

// precisaMapa decide se a fundação cria MAPA_MODULOS.md. O porte vem de cfg.Porte; sem ele,
// de porte.json (n01). Sem porte nenhum, vale o Tier 1.
func precisaMapa(cfg Config) (bool, error) {
	tier, legado := 0, cfg.Legado
	if cfg.Porte != "" {
		t, _, err := motorDoPorte(cfg.Porte)
		if err != nil {
			return false, err
		}
		tier = t
	} else if raw, err := lerDentro(cfg.Dest, arquivoPorte); err == nil {
		var c Classificacao
		if json.Unmarshal(raw, &c) == nil {
			tier, legado = c.Tier, legado || c.Legado
		}
	}
	return tier >= 2 || legado, nil
}

// dominioValido aceita vazio ou um domínio em minúsculas com ponto.
func dominioValido(d string) bool {
	if d == "" {
		return true
	}
	if !strings.Contains(d, ".") || strings.Contains(d, "..") {
		return false
	}
	if strings.HasPrefix(d, ".") || strings.HasPrefix(d, "-") || strings.HasSuffix(d, ".") || strings.HasSuffix(d, "-") {
		return false
	}
	for _, r := range d {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-') {
			return false
		}
	}
	return true
}

// titulo põe a primeira letra do slug em maiúscula (agenda vira Agenda).
func titulo(slug string) string {
	if slug == "" {
		return ""
	}
	return strings.ToUpper(slug[:1]) + slug[1:]
}

// parametrizar aplica o slug (e o domínio, se houver) aos marcadores do template.
func parametrizar(raw []byte, slug, dominio string) []byte {
	r := strings.NewReplacer(
		"studio-exemplo", "studio-"+slug,
		"Studio Exemplo", "Studio "+titulo(slug),
		"studio_exemplo_data", "studio_"+slug+"_data",
		"studioExemplo", "studio"+titulo(slug),
		"exemplo.vpsconexao.org", slug+".vpsconexao.org",
	)
	saida := r.Replace(string(raw))
	if dominio != "" {
		saida = strings.ReplaceAll(saida, "vpsconexao.org", dominio)
	}
	return []byte(saida)
}

// existe informa se o caminho interno rel já existe em dest.
func existe(dest, rel string) bool {
	_, err := os.Lstat(filepath.Join(dest, filepath.FromSlash(rel)))
	return err == nil
}

// recusarExistentes devolve ErrDestExistente se algum arquivo da fundação já existe.
func recusarExistentes(dest string, comMapa bool) error {
	var achados []string
	nomes := []string{arquivoFundacao}
	for _, a := range alvosFundacao(comMapa) {
		nomes = append(nomes, a.destino)
	}
	for _, n := range nomes {
		if existe(dest, n) {
			achados = append(achados, n)
		}
	}
	if len(achados) > 0 {
		return fmt.Errorf("%w: %s", ErrDestExistente, strings.Join(achados, ", "))
	}
	return nil
}

// conteudoDoAlvo lê o template embutido e aplica a parametrização.
func conteudoDoAlvo(a alvoFundacao, cfg Config) ([]byte, error) {
	if a.origem == "" {
		return nil, nil
	}
	raw, err := templatesFS.ReadFile(a.origem)
	if err != nil {
		return nil, err
	}
	return parametrizar(raw, cfg.Slug, cfg.Dominio), nil
}

// escreverAlvos grava os alvos e devolve a fundação e os caminhos gravados.
func escreverAlvos(cfg Config, comMapa bool, escrever escritor) (Fundacao, []string, error) {
	f := Fundacao{Slug: cfg.Slug}
	var feitos []string
	for _, a := range alvosFundacao(comMapa) {
		raw, err := conteudoDoAlvo(a, cfg)
		if err != nil {
			return f, feitos, err
		}
		if err := escrever(cfg.Dest, a.destino, raw); err != nil {
			return f, feitos, err
		}
		feitos = append(feitos, a.destino)
		soma := sha256.Sum256(raw)
		f.Arquivos = append(f.Arquivos, ArquivoFundado{Caminho: a.destino, SHA256: hex.EncodeToString(soma[:])})
	}
	return f, feitos, nil
}

// limparCriados remove os arquivos que esta execução criou e junta os erros de remoção.
func limparCriados(dest string, rels []string) error {
	var erros []error
	for _, rel := range rels {
		erros = append(erros, os.Remove(filepath.Join(dest, filepath.FromSlash(rel))))
	}
	return errors.Join(erros...)
}

// validarFundacao confere slug, domínio e aprovação antes de escrever.
func validarFundacao(cfg Config) error {
	if !slugValido(cfg.Slug) {
		return fmt.Errorf("%w: %q", ErrSlugInvalido, cfg.Slug)
	}
	if !dominioValido(cfg.Dominio) {
		return fmt.Errorf("%w: %q", ErrDominioInvalido, cfg.Dominio)
	}
	return VerificarAprovacao(cfg.Dest)
}

// Fundar executa o nó n03: cria os 6 templates parametrizados (7 nos Tiers 2 e 3, com
// MAPA_MODULOS.md) e internal/platform/ em cfg.Dest e grava fundacao.json com o hash de cada arquivo. Sem Force, recusa
// sobrescrever e desfaz os arquivos criados se a execução falhar.
func Fundar(cfg Config) (Fundacao, error) {
	return fundarCom(cfg, gravarBytes)
}

func fundarCom(cfg Config, escrever escritor) (Fundacao, error) {
	if err := validarFundacao(cfg); err != nil {
		return Fundacao{}, err
	}
	comMapa, err := precisaMapa(cfg)
	if err != nil {
		return Fundacao{}, err
	}
	if !cfg.Force {
		if err := recusarExistentes(cfg.Dest, comMapa); err != nil {
			return Fundacao{}, err
		}
	}
	f, feitos, err := escreverAlvos(cfg, comMapa, escrever)
	if err == nil {
		err = gravarJSON(cfg.Dest, arquivoFundacao, f)
	}
	if err != nil {
		if !cfg.Force {
			err = errors.Join(err, limparCriados(cfg.Dest, feitos))
		}
		return Fundacao{}, err
	}
	return f, nil
}
