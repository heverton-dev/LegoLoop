package prevoo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/artefato"
	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/jail"
)

// ErrPreVooEnxuto sinaliza falha na validação determinística estrutural antes do LLM.
var ErrPreVooEnxuto = errors.New("pré-voo: validação estrutural reprovada")

// PedidoEnxuto reúne os pré-requisitos estruturais avaliados antes de acionar um LLM.
type PedidoEnxuto struct {
	Raiz            string
	Caminhos        []string
	ArtefatosData   []string
	TermosProibidos []string
	Texto           string
}

// ValidarEnxuto valida jaula, datas de artefatos e guardrails antes da chamada ao LLM.
func ValidarEnxuto(p PedidoEnxuto) error {
	if err := validarJaulaEnxuta(p.Raiz, p.Caminhos); err != nil {
		return err
	}
	if err := validarDatasEnxutas(p.ArtefatosData); err != nil {
		return err
	}
	return validarGuardrailsEnxutos(p.Texto, p.TermosProibidos)
}

func validarJaulaEnxuta(raiz string, caminhos []string) error {
	if strings.TrimSpace(raiz) == "" {
		raiz = "."
	}
	for _, cam := range caminhos {
		if _, err := jail.DentroDaRaiz(raiz, cam); err != nil {
			return fmt.Errorf("%w: caminho fora da jaula %q: %v", ErrPreVooEnxuto, cam, err)
		}
	}
	return nil
}

func validarDatasEnxutas(artefatos []string) error {
	for _, art := range artefatos {
		base := filepath.Base(strings.TrimSpace(art))
		if !artefato.Datado(base) {
			return fmt.Errorf("%w: artefato sem prefixo de data %q", ErrPreVooEnxuto, art)
		}
		if _, err := time.Parse("2006-01-02", base[:10]); err != nil {
			return fmt.Errorf("%w: data inválida em %q", ErrPreVooEnxuto, art)
		}
	}
	return nil
}

func validarGuardrailsEnxutos(texto string, termosProibidos []string) error {
	upper := strings.ToUpper(texto)
	for _, marcador := range []string{"TODO:", "LACUNA:", "FIXME:"} {
		if strings.Contains(upper, marcador) {
			return fmt.Errorf("%w: marcador proibido %s", ErrPreVooEnxuto, marcador)
		}
	}
	lower := strings.ToLower(texto)
	for _, termo := range termosProibidos {
		t := strings.ToLower(strings.TrimSpace(termo))
		if t != "" && strings.Contains(lower, t) {
			return fmt.Errorf("%w: termo proibido %q", ErrPreVooEnxuto, termo)
		}
	}
	return nil
}

// Config reúne as dependências injetadas para execução do pré-voo hermético.
type Config struct {
	Requisitos       []dag.Requisito
	Entradas         []dag.EntradaProcesso
	SO               string
	Detector         Detector
	Instalador       Instalador
	Relogio          Relogio
	Perguntador      Perguntador
	ValidadorEntrada func(artefato string) error
	Out              io.Writer
	ErrOut           io.Writer
}

// Executar roda a checagem completa de entradas e requisitos com Stop-Gate.
func Executar(ctx context.Context, cfg Config) (Resultado, error) {
	inicio := agora(cfg.Relogio)
	var res Resultado
	if err := validarEntradas(cfg); err != nil {
		return res, err
	}
	if err := processarRequisitos(ctx, cfg, &res); err != nil {
		return res, err
	}
	res.Duracao = agora(cfg.Relogio).Sub(inicio)
	return res, nil
}

func agora(r Relogio) time.Time {
	if r != nil {
		return r()
	}
	return time.Now()
}

func validarEntradas(cfg Config) error {
	for _, ent := range cfg.Entradas {
		if cfg.Detector != nil && !cfg.Detector.ExisteArquivo(ent.Artefato) {
			return emitirErroEntrada(cfg.Out, ent)
		}
		if cfg.ValidadorEntrada != nil {
			if err := cfg.ValidadorEntrada(ent.Artefato); err != nil {
				return emitirErroEntrada(cfg.Out, ent)
			}
		}
	}
	return nil
}

func emitirErroEntrada(out io.Writer, ent dag.EntradaProcesso) error {
	if out != nil {
		fmt.Fprintf(out, "artefato ausente: %s (produzido por %s via %s)\n",
			ent.Artefato, ent.ProduzidoPor, ent.Comando)
	}
	return fmt.Errorf("%w: %s (produzido por %s via %s)",
		ErrEntradaAusente, ent.Artefato, ent.ProduzidoPor, ent.Comando)
}

func processarRequisitos(ctx context.Context, cfg Config, res *Resultado) error {
	for i := 0; i < len(cfg.Requisitos); i++ {
		req := cfg.Requisitos[i]
		if checarRequisito(cfg.Detector, req) {
			res.Itens = append(res.Itens, ItemResultado{Nome: req.Nome, Nivel: "OK"})
			continue
		}
		if !req.Obrigatorio {
			res.Avisos = append(res.Avisos, fmt.Sprintf("requisito opcional ausente: %s", req.Nome))
			res.Itens = append(res.Itens, ItemResultado{Nome: req.Nome, Nivel: "AVISO"})
			continue
		}
		if err := tratarFaltaObrigatoria(ctx, cfg, req); err != nil {
			return err
		}
		i--
	}
	return nil
}

func tratarFaltaObrigatoria(ctx context.Context, cfg Config, req dag.Requisito) error {
	if cfg.Perguntador == nil {
		return ErrSemInteracaoHumana
	}
	prompt := fmt.Sprintf("Requisito obrigatório ausente: %s.\n"+
		"Opções: [1] eu instalo | [2] autorizo o pré-voo a instalar | [0] cancelar", req.Nome)
	resp, err := cfg.Perguntador.Perguntar(ctx, prompt)
	if err != nil {
		return ErrSemInteracaoHumana
	}
	return despacharResposta(ctx, cfg, req, strings.TrimSpace(resp))
}

func despacharResposta(ctx context.Context, cfg Config, req dag.Requisito, resp string) error {
	switch resp {
	case "2":
		cmd := obterComandoInstalacao(req.Instalacao, cfg.SO)
		if cfg.Instalador == nil {
			return ErrSemInteracaoHumana
		}
		return cfg.Instalador.Instalar(ctx, cmd)
	case "1":
		return fmt.Errorf("%w: instale %s manualmente", ErrRequisitoFaltando, req.Nome)
	case "0":
		return ErrCanceladoPeloUsuario
	default:
		return fmt.Errorf("%w: opção desconhecida %q", ErrCanceladoPeloUsuario, resp)
	}
}

func checarRequisito(det Detector, req dag.Requisito) bool {
	if det == nil {
		return false
	}
	switch req.Deteccao.Tipo {
	case "binario_no_path":
		return det.ExisteBinario(req.Deteccao.Alvo)
	case "arquivo_existe":
		return det.ExisteArquivo(req.Deteccao.Alvo)
	case "porta_local_aberta":
		porta, err := strconv.Atoi(req.Deteccao.Alvo)
		if err != nil {
			return false
		}
		return det.PortaAberta(porta)
	case "variavel_definida":
		return det.VariavelDefinida(req.Deteccao.Alvo)
	default:
		return false
	}
}

func obterComandoInstalacao(i dag.Instalacao, so string) string {
	switch strings.ToLower(so) {
	case "linux":
		return i.Linux
	case "macos", "darwin":
		return i.MacOS
	default:
		return i.Windows
	}
}

// ChecarOpcional avalia um item opcional usando a função de detecção informada.
func ChecarOpcional(nome string, fn func(string) bool, detalheAviso ...string) ItemResultado {
	if fn != nil && fn(nome) {
		return ItemResultado{Nome: nome, Nivel: "OK"}
	}
	det := "opcional ausente"
	if len(detalheAviso) > 0 && detalheAviso[0] != "" {
		det = detalheAviso[0]
	}
	return ItemResultado{Nome: nome, Nivel: "AVISO", Detalhe: det}
}

// DetectorPadrao implementa Detector para arquivos, binários e variáveis de ambiente.
type DetectorPadrao struct {
	BaseDir string
}

// ExisteBinario verifica se o comando existe no PATH.
func (d DetectorPadrao) ExisteBinario(nome string) bool {
	_, err := exec.LookPath(nome)
	return err == nil
}

// ExisteArquivo verifica se o arquivo existe no disco.
func (d DetectorPadrao) ExisteArquivo(caminho string) bool {
	if !filepath.IsAbs(caminho) && d.BaseDir != "" {
		caminho = filepath.Join(d.BaseDir, caminho)
	}
	_, err := os.Stat(caminho)
	return err == nil
}

// PortaAberta não é avaliada por padrão no pré-voo hermético.
func (d DetectorPadrao) PortaAberta(porta int) bool {
	return false
}

// VariavelDefinida verifica se a variável de ambiente está definida.
func (d DetectorPadrao) VariavelDefinida(nome string) bool {
	return os.Getenv(nome) != ""
}

// DetectarSO retorna o identificador canônico do sistema operacional ("windows", "linux", "macos").
func DetectarSO() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	default:
		return runtime.GOOS
	}
}

// InstaladorShell executa o comando de instalação no shell padrão do SO.
type InstaladorShell struct {
	Stdout io.Writer
	Stderr io.Writer
}

// Instalar executa o comando fornecido no interpretador do sistema.
func (ins InstaladorShell) Instalar(ctx context.Context, cmd string) error {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.CommandContext(ctx, "cmd", "/c", cmd)
	} else {
		c = exec.CommandContext(ctx, "sh", "-c", cmd)
	}
	c.Stdout = ins.Stdout
	c.Stderr = ins.Stderr
	return c.Run()
}
