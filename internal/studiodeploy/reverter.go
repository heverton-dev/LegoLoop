package studiodeploy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ConfigReverter agrupa os parâmetros do rollback automático. Zip é só o nome do arquivo.
type ConfigReverter struct {
	Slug, Servico, Zip, EmProducao, ParaDeploy, DirSaida string
	DryRun                                               bool
	Agora                                                func() time.Time
}

// Reverter executa docker service rollback e devolve o zip de em-producao para para-deploy.
// Com DryRun, só lista as ações. Se o rollback falhar, o zip não se move.
func Reverter(_ context.Context, cfg ConfigReverter, deps DepsSmoke) (ReciboSmoke, error) {
	origem, destino, err := validarReverter(cfg)
	if err != nil {
		return ReciboSmoke{}, err
	}
	comando := "docker service rollback " + cfg.Servico
	rec := ReciboSmoke{SchemaVersion: SchemaSmoke, Slug: cfg.Slug, Servico: cfg.Servico, CriadoEm: agoraDe(cfg.Agora).Format(time.RFC3339)}
	if cfg.DryRun {
		rec.Status = StatusSmokeDryRun
		rec.Acoes = []string{"ssh " + deps.Destino + ": " + comando, "mover " + origem + " para " + destino}
		return rec, nil
	}
	if out, err := deps.SSH.Executar(deps.Destino, comando); err != nil {
		return rec, fmt.Errorf("%w: %v: %s", ErrReverterFalhou, err, strings.TrimSpace(out))
	}
	if err := os.MkdirAll(cfg.ParaDeploy, 0o755); err != nil {
		return rec, fmt.Errorf("%w: %v", ErrReverterFalhou, err)
	}
	if err := os.Rename(origem, destino); err != nil {
		return rec, fmt.Errorf("%w: mover o zip: %v", ErrReverterFalhou, err)
	}
	rec.Status = StatusSmokeRevertido
	return rec, gravarReciboSmoke(cfg.DirSaida, rec)
}

func validarReverter(cfg ConfigReverter) (string, string, error) {
	if err := validarSlugEServico(cfg.Slug, cfg.Servico); err != nil {
		return "", "", err
	}
	entrada := func(f string, a ...any) error { return fmt.Errorf("%w: %s", ErrSmokeEntrada, fmt.Sprintf(f, a...)) }
	if cfg.Zip == "" || cfg.Zip != filepath.Base(cfg.Zip) || cfg.Zip == "." || cfg.Zip == ".." {
		return "", "", entrada("o zip deve ser só o nome do arquivo, recebi %q", cfg.Zip)
	}
	if strings.TrimSpace(cfg.EmProducao) == "" || strings.TrimSpace(cfg.ParaDeploy) == "" {
		return "", "", entrada("informe as pastas em-producao e para-deploy")
	}
	origem, destino := filepath.Join(cfg.EmProducao, cfg.Zip), filepath.Join(cfg.ParaDeploy, cfg.Zip)
	if info, err := os.Stat(origem); err != nil || info.IsDir() {
		return "", "", entrada("zip ausente em em-producao: %s", origem)
	}
	if _, err := os.Stat(destino); !errors.Is(err, os.ErrNotExist) {
		return "", "", entrada("já existe %s: não sobrescrevo", destino)
	}
	return origem, destino, nil
}
