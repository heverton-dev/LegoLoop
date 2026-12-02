package studioarchitect

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

// arquivoPorte é o nome do artefato do nó n01.
const arquivoPorte = "porte.json"

// motorDoPorte devolve o tier e o motor de persistência do porte.
func motorDoPorte(p Porte) (int, string, error) {
	switch p {
	case PorteMicro:
		return 1, "json_atomico", nil
	case PorteMedio:
		return 2, "sqlite_wal", nil
	case PorteMacro:
		return 3, "postgres_pgx", nil
	}
	return 0, "", fmt.Errorf("%w: %q", ErrPorteInvalido, p)
}

// slugValido aceita só uma palavra minúscula de a a z (AC-TAXONOMY-001).
func slugValido(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}

// modulosPorNo devolve a carga lazy: cada nó carrega só as referências dele.
// O porte ativa TIER-DB (Tier 2 e 3). A flag edge ativa EDGE-OFFLINE (AC-CTX-001).
func modulosPorNo(tier int, legado, edge bool) map[string][]string {
	n02 := []string{"CORE-GO", "CORE-OPS"}
	n04 := []string{"CORE-GO", "CORE-UI"}
	if tier >= 2 {
		n02 = append(n02, "TIER-DB")
		n04 = append(n04, "TIER-DB")
	}
	if legado {
		n02 = append(n02, "REFACTOR")
	}
	if edge {
		n04 = append(n04, "EDGE-OFFLINE")
	}
	return map[string][]string{"n02": n02, "n04": n04, "n05": {"QUALITY"}}
}

// calcular valida a entrada e monta a classificação sem tocar o disco.
func calcular(cfg Config) (Classificacao, error) {
	if !slugValido(cfg.Slug) {
		return Classificacao{}, fmt.Errorf("%w: %q", ErrSlugInvalido, cfg.Slug)
	}
	tier, motor, err := motorDoPorte(cfg.Porte)
	if err != nil {
		return Classificacao{}, err
	}
	return Classificacao{
		Slug:    cfg.Slug,
		Porte:   cfg.Porte,
		Tier:    tier,
		Motor:   motor,
		Legado:  cfg.Legado,
		Edge:    cfg.Edge,
		Modulos: modulosPorNo(tier, cfg.Legado, cfg.Edge),
	}, nil
}

// refDoArquivo lê o arquivo de entrada e devolve o caminho e o SHA-256. Caminho vazio não gera referência.
func refDoArquivo(caminho string) (*Ref, error) {
	if caminho == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(caminho)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInsumoAusente, caminho)
	}
	soma := sha256.Sum256(raw)
	return &Ref{Caminho: filepath.ToSlash(caminho), SHA256: hex.EncodeToString(soma[:])}, nil
}

// Classificar executa o nó n01: valida o porte e o slug, grava porte.json em
// cfg.Dest de forma atômica e devolve a classificação.
func Classificar(cfg Config) (Classificacao, error) {
	c, err := calcular(cfg)
	if err != nil {
		return Classificacao{}, err
	}
	if c.SpecApp, err = refDoArquivo(cfg.SpecApp); err != nil {
		return Classificacao{}, err
	}
	if c.Bastao, err = refDoArquivo(cfg.Bastao); err != nil {
		return Classificacao{}, err
	}
	if c.SpecMestre, err = refDoArquivo(cfg.SpecMestre); err != nil {
		return Classificacao{}, err
	}
	if err := gravarJSON(cfg.Dest, arquivoPorte, c); err != nil {
		return Classificacao{}, err
	}
	return c, nil
}

// gravarJSON grava v em dest/nome como JSON indentado, com a regra de gravarBytes.
func gravarJSON(dest, nome string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return gravarBytes(dest, nome, append(raw, '\n'))
}

// gravarBytes grava raw em dest/nome com temp e rename, dentro da jaula de escrita.
// Dest deve existir. As subpastas de nome são criadas.
func gravarBytes(dest, nome string, raw []byte) error {
	if st, err := os.Stat(dest); err != nil {
		return err
	} else if !st.IsDir() {
		return fmt.Errorf("%w: %s", ErrDestInvalido, dest)
	}
	alvo, err := jail.DentroDaRaiz(dest, nome)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(alvo), 0o755); err != nil {
		return err
	}
	tmp := alvo + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, alvo); err != nil {
		return errors.Join(err, os.Remove(tmp))
	}
	return nil
}

// ValidarEntradasHarness é o gate do n02 no modo harness: porte.json precisa trazer spec_app, bastao e
// spec_mestre, e cada arquivo precisa existir com o SHA-256 registrado. Qualquer falha dá ErrInsumoAusente.
func ValidarEntradasHarness(dest string) error {
	raw, err := lerDentro(dest, arquivoPorte)
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrInsumoAusente, arquivoPorte, err)
	}
	var c Classificacao
	if err := json.Unmarshal(raw, &c); err != nil {
		return fmt.Errorf("%w: %s inválido: %v", ErrInsumoAusente, arquivoPorte, err)
	}
	for _, e := range []struct {
		nome string
		ref  *Ref
	}{{"spec_app", c.SpecApp}, {"bastao", c.Bastao}, {"spec_mestre", c.SpecMestre}} {
		if e.ref == nil {
			return fmt.Errorf("%w: %s ausente em %s", ErrInsumoAusente, e.nome, arquivoPorte)
		}
		atual, err := refDoArquivo(e.ref.Caminho)
		if err != nil {
			return err
		}
		if atual.SHA256 != e.ref.SHA256 {
			return fmt.Errorf("%w: sha256 de %s não confere com %s", ErrInsumoAusente, e.nome, arquivoPorte)
		}
	}
	return nil
}
