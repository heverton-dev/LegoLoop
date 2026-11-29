package roteiro

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/prevoo"
)

type ItemPreVoo struct {
	Nome    string `json:"nome"`
	Nivel   string `json:"nivel"` // "OK" | "FALTA" | "AVISO"
	Detalhe string `json:"detalhe,omitempty"`
}

type RelatorioPreVoo struct {
	Bloqueado bool         `json:"bloqueado"`
	Itens     []ItemPreVoo `json:"itens"`
}

type DepsPreVoo struct {
	ChecarLegoloop func(context.Context) error
	ChecarCofreRea func() bool
	ChecarOpcional func(nome string) bool
}

// TotalAvisos retorna a quantidade de itens apenas informativos (AVISO).
func (r RelatorioPreVoo) TotalAvisos() int {
	n := 0
	for _, it := range r.Itens {
		if it.Nivel == "AVISO" {
			n++
		}
	}
	return n
}

// ExecutarPreVoo verifica os bloqueantes determinísticos do Processo 1 e registra itens como AVISO.
func ExecutarPreVoo(ctx context.Context, p Projeto, cat CatalogoFontes, projDir, acervoDir string, deps DepsPreVoo) RelatorioPreVoo {
	deps = preencherDepsPadrao(deps)
	var rel RelatorioPreVoo
	adicionarItem(&rel, checarBinarioLegoloop(ctx, deps.ChecarLegoloop))
	adicionarItem(&rel, checarCatalogoPreVoo(cat))
	adicionarItem(&rel, checarPermissoesPastas(projDir, acervoDir))
	if strings.TrimSpace(p.VideoReferencia) != "" {
		adicionarItem(&rel, checarCofreVideoRea(deps.ChecarCofreRea))
	}
	for _, opt := range []string{"chrome_flow_9222", "ffmpeg", "chromium", "edge-tts", "gitleaks"} {
		adicionarItem(&rel, checarOpcionalAviso(opt, deps.ChecarOpcional))
	}
	return rel
}

func preencherDepsPadrao(d DepsPreVoo) DepsPreVoo {
	if d.ChecarLegoloop == nil {
		d.ChecarLegoloop = func(ctx context.Context) error {
			return exec.CommandContext(ctx, "legoloop", "version").Run()
		}
	}
	if d.ChecarCofreRea == nil {
		d.ChecarCofreRea = func() bool {
			_, err := os.Stat(filepath.Join("processos", "legoloop-video-rea"))
			return err == nil
		}
	}
	if d.ChecarOpcional == nil {
		d.ChecarOpcional = func(nome string) bool {
			_, err := exec.LookPath(nome)
			return err == nil
		}
	}
	return d
}

func adicionarItem(rel *RelatorioPreVoo, it ItemPreVoo) {
	rel.Itens = append(rel.Itens, it)
	if it.Nivel == "FALTA" {
		rel.Bloqueado = true
	}
}

func checarBinarioLegoloop(ctx context.Context, fn func(context.Context) error) ItemPreVoo {
	if err := fn(ctx); err != nil {
		return ItemPreVoo{Nome: "legoloop_version", Nivel: "FALTA", Detalhe: err.Error()}
	}
	return ItemPreVoo{Nome: "legoloop_version", Nivel: "OK"}
}

func checarCatalogoPreVoo(cat CatalogoFontes) ItemPreVoo {
	if err := cat.Validar(); err != nil {
		return ItemPreVoo{Nome: "catalogo_fontes", Nivel: "FALTA", Detalhe: err.Error()}
	}
	return ItemPreVoo{Nome: "catalogo_fontes", Nivel: "OK"}
}

func checarPermissoesPastas(projDir, acervoDir string) ItemPreVoo {
	for _, dir := range []string{projDir, acervoDir} {
		if err := testarEscritaLeitura(dir); err != nil {
			return ItemPreVoo{Nome: "permissoes_pastas", Nivel: "FALTA", Detalhe: fmt.Sprintf("%s: %v", dir, err)}
		}
	}
	return ItemPreVoo{Nome: "permissoes_pastas", Nivel: "OK"}
}

func testarEscritaLeitura(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("diretorio vazio")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".prevoo_*")
	if err != nil {
		return err
	}
	nome := tmp.Name()
	if err := tmp.Close(); err != nil {
		return err
	}
	_, readErr := os.ReadFile(nome)
	remErr := os.Remove(nome)
	if readErr != nil {
		return readErr
	}
	return remErr
}

func checarCofreVideoRea(fn func() bool) ItemPreVoo {
	if !fn() {
		return ItemPreVoo{Nome: "cofre_video_rea", Nivel: "FALTA", Detalhe: "legoloop-video-rea ausente no Cofre"}
	}
	return ItemPreVoo{Nome: "cofre_video_rea", Nivel: "OK"}
}

func checarOpcionalAviso(nome string, fn func(string) bool) ItemPreVoo {
	res := prevoo.ChecarOpcional(nome, fn, "opcional no Processo 1")
	return ItemPreVoo{Nome: res.Nome, Nivel: res.Nivel, Detalhe: res.Detalhe}
}
