package studiocaderno

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

// Gerar colhe as evidências do app, tira os prints reais, monta o caderno e só o grava depois de validar o contrato.
// Caderno inválido nunca vai para o disco. Print que falha vira pendência; nenhum print é erro.
func Gerar(ctx context.Context, cfg Config, deps Deps) (Resultado, error) {
	if deps.Servir == nil || deps.Capturar == nil {
		return Resultado{}, errors.New("studiocaderno: Servir e Capturar são obrigatórios")
	}
	if !reSlug().MatchString(cfg.Slug) {
		return Resultado{}, fmt.Errorf("slug inválido %q: use letras minúsculas, números e hífen", cfg.Slug)
	}
	d, err := colher(ctx, cfg, deps)
	if err != nil {
		return Resultado{}, err
	}
	raw, err := Renderizar(d)
	if err != nil {
		return Resultado{}, err
	}
	if falhas := Validar(raw); len(falhas) > 0 {
		return Resultado{}, fmt.Errorf("%w: %s", ErrCaderno, strings.Join(falhas, "; "))
	}
	return gravar(cfg.Dest, raw, d, deps)
}

// ValidarArquivo confere o caderno que já está em dest. Falha de leitura é erro; falha de contrato volta na lista.
func ValidarArquivo(dest string) ([]string, error) {
	alvo, err := jail.DentroDaRaiz(dest, ArquivoCaderno)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(alvo)
	if err != nil {
		return nil, err
	}
	return Validar(raw), nil
}

func colher(ctx context.Context, cfg Config, deps Deps) (Dados, error) {
	d, err := identidade(cfg, deps.agora())
	if err != nil {
		return Dados{}, err
	}
	if d.Gate, err = LerGate(cfg.Dest); err != nil {
		return Dados{}, err
	}
	if d.ZipNome, d.ZipSHA256, err = SHA256DoPacote(cfg.Dest, cfg.Slug); err != nil {
		return Dados{}, err
	}
	rotas, err := DescobrirRotas(cfg.Dest)
	if err != nil {
		return Dados{}, err
	}
	contraste, err := MedirContraste(cfg.Dest)
	if err != nil {
		return Dados{}, err
	}
	folhas, falhas, err := fotografar(ctx, cfg.Dest, deps, rotas, contraste)
	if err != nil {
		return Dados{}, err
	}
	d.Folhas = folhas
	d.Pendencias = pendenciasTecnicas(d, contraste, falhas)
	return d, nil
}

// pendenciasTecnicas transforma o que foi medido e não passou em itens do prompt.
func pendenciasTecnicas(d Dados, c Contraste, falhasDePrint []Pendencia) []Pendencia {
	g := d.Gate
	var out []Pendencia
	switch g.Status {
	case statusAprovado:
	case "reprovado":
		out = append(out, Pendencia{Texto: "studio-gate reprovado nos checks: " + strings.Join(g.Falhas, ", ")})
	default:
		out = append(out, Pendencia{Texto: "studio-gate sem evidência: rode legoloop studio-architect gate e gere o caderno de novo"})
	}
	if g.GoTest != statusAprovado {
		out = append(out, Pendencia{Texto: "go test sem aprovação (status: " + g.GoTest + ")"})
	}
	switch {
	case c.Nivel == nivelSemMedicao:
		out = append(out, Pendencia{Texto: "contraste sem medição: defina os tokens --kf-* em web/tokens/tokens.css"})
	case c.Nivel != nivelAAA:
		out = append(out, Pendencia{Texto: fmt.Sprintf("contraste dos tokens abaixo de AAA (nível %s, razão %s:1, mínimo 7:1)", c.Nivel, ptbr(c.Razao, 2))})
	}
	if d.ZipSHA256 == "" {
		out = append(out, Pendencia{Texto: "pacote " + d.ZipNome + " ausente: o caderno não identifica o que vai para produção"})
	}
	return append(out, falhasDePrint...)
}

// fotografar sobe o app uma vez e tira os dois prints de cada rota.
func fotografar(ctx context.Context, dest string, deps Deps, rotas []Rota, c Contraste) (folhas []Folha, falhas []Pendencia, retErr error) {
	tmp, err := os.MkdirTemp("", "caderno-prints-")
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if rmErr := os.RemoveAll(tmp); rmErr != nil && retErr == nil {
			retErr = rmErr
		}
	}()
	base, parar, err := deps.Servir(ctx, dest, "")
	if err != nil {
		return nil, nil, fmt.Errorf("o app não subiu para os prints: %w", err)
	}
	defer parar()
	if err := aguardarApp(ctx, base, tentativasSonda, intervaloSonda); err != nil {
		return nil, nil, err
	}
	loteOK := tentarCapturaComSessao(ctx, dest, base, tmp, rotas)
	for i, r := range rotas {
		f, pend, err := fotografarRota(ctx, deps, dest, base, tmp, i, r, c, loteOK)
		if err != nil {
			return nil, nil, err
		}
		folhas, falhas = append(folhas, f), append(falhas, pend...)
	}
	if contarPrints(Dados{Folhas: folhas}) == 0 {
		return nil, nil, ErrSemPrints
	}
	return folhas, falhas, nil
}

func fotografarRota(ctx context.Context, deps Deps, dest, base, tmp string, i int, r Rota, c Contraste, loteOK bool) (Folha, []Pendencia, error) {
	peso, err := PesoKB(dest, r)
	if err != nil {
		return Folha{}, nil, err
	}
	f := Folha{ID: fmt.Sprintf("f%d", i+1), Rota: r, PesoKB: peso, Contraste: c}
	var errD, errM error
	f.Desktop, errD = foto(ctx, deps, base+r.Caminho, LarguraDesktop, AlturaDesktop, filepath.Join(tmp, f.ID+"-desktop.png"), loteOK)
	f.Mobile, errM = foto(ctx, deps, base+r.Caminho, LarguraMobile, AlturaMobile, filepath.Join(tmp, f.ID+"-mobile.png"), loteOK)
	var pend []Pendencia
	for _, e := range []struct {
		vp  string
		err error
	}{{"desktop", errD}, {"mobile", errM}} {
		if e.err != nil {
			pend = append(pend, Pendencia{Rota: r.Caminho, Texto: fmt.Sprintf("print %s não capturado: %v", e.vp, e.err)})
		}
	}
	return f, pend, nil
}

func foto(ctx context.Context, deps Deps, url string, largura, altura int, destino string, loteOK bool) (string, error) {
	if loteOK {
		if _, err := os.Stat(destino); err == nil {
			return pngComoURI(destino)
		}
	}
	if err := deps.Capturar(ctx, url, largura, altura, destino); err != nil {
		return "", err
	}
	return pngComoURI(destino)
}

func gravar(dest string, raw []byte, d Dados, deps Deps) (Resultado, error) {
	alvo, err := jail.DentroDaRaiz(dest, ArquivoCaderno)
	if err != nil {
		return Resultado{}, err
	}
	if err := os.MkdirAll(filepath.Dir(alvo), 0o755); err != nil {
		return Resultado{}, err
	}
	if err := os.WriteFile(alvo, raw, 0o644); err != nil {
		return Resultado{}, err
	}
	soma := sha256.Sum256(raw)
	status := StatusComPendencias
	if len(d.Pendencias) == 0 {
		status = StatusSemIteracao
	}
	return Resultado{Arquivo: ArquivoCaderno, SHA256: hex.EncodeToString(soma[:]), Rodada: d.Rodada, ZipNome: d.ZipNome, ZipSHA256: d.ZipSHA256, ChecksDispensados: d.Gate.Dispensados, Folhas: len(d.Folhas),
		Prints: contarPrints(d), Pendencias: len(d.Pendencias), Status: status, Gerado: deps.agora().UTC().Format(time.RFC3339)}, nil
}
