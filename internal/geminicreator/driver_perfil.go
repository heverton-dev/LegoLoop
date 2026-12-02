package geminicreator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
)

// ErrSeletorAusente indica que um seletor do perfil não existe mais na tela. O chat mudou:
// o perfil precisa de novo mapeamento (chat-perfil mapear).
var ErrSeletorAusente = errors.New("geminicreator: seletor do perfil ausente na tela")

// DepsDriver reune a conexão com o Chrome. Os campos de função existem para os testes.
type DepsDriver struct {
	Home            string
	PerfilDiretorio string
	Porta           int
	IntervaloPoll   time.Duration
	ConectarSessao  func(ctx context.Context) (SessaoCDP, error)
	AbrirNavegador  func(ctx context.Context, opts browser.OpcoesAbertura) error
	ConectarAlvo    func(ctx context.Context, baseCDP, destino string) (SessaoCDP, error)
}

// DriverPerfil opera qualquer chat web descrito por um chatperfil.Perfil.
type DriverPerfil struct {
	perfil    chatperfil.Perfil
	chrome    *DriverChrome // só para abrir a sessão CDP na url do perfil
	intervalo time.Duration
}

// NovoDriverPerfil cria o driver do perfil. Executar valida o perfil antes de tocar o navegador.
func NovoDriverPerfil(p chatperfil.Perfil, deps DepsDriver) Driver {
	intervalo := deps.IntervaloPoll
	if intervalo <= 0 {
		intervalo = 2 * time.Second
	}
	return &DriverPerfil{
		perfil:    p,
		intervalo: intervalo,
		chrome:    chromeDoPerfil(deps, p.URL, intervalo),
	}
}

// Executar confere a sessão, roda o preparo, envia os arquivos e o prompt, executa as rodadas
// pelo motor de ExecutarRodadas, grava a resposta e organiza a conversa.
func (d *DriverPerfil) Executar(ctx context.Context, sol Solicitacao) (ResultadoItem, error) {
	inicio := time.Now()
	res := ResultadoItem{Slug: sol.Bastao.Slug, Nome: sol.Bastao.Nome, Arquivos: append([]string(nil), sol.Arquivos...)}
	if !d.perfil.Recursos.ModeloVisivel {
		res.Modelo = "oculto"
	}
	if err := chatperfil.Validar(d.perfil); err != nil {
		return falharItem(&res, inicio, err)
	}
	sess, err := d.chrome.abrirSessao(ctx)
	if err != nil {
		return falharItem(&res, inicio, err)
	}
	defer sess.Fechar()
	resposta, err := d.dialogar(ctx, sess, sol, &res)
	if err != nil {
		return falharItem(&res, inicio, err)
	}
	saidas, err := d.gravarSaidas(ctx, sess, sol, resposta)
	if err != nil {
		return falharItem(&res, inicio, err)
	}
	d.organizar(ctx, sess, sol, &res)
	res.Status, res.Saidas, res.DuracaoMs = "sucesso", saidas, time.Since(inicio).Milliseconds()
	return res, nil
}

func falharItem(res *ResultadoItem, inicio time.Time, err error) (ResultadoItem, error) {
	res.Status, res.Erro, res.DuracaoMs = classificarStatusErro(err), err.Error(), time.Since(inicio).Milliseconds()
	return *res, err
}

func (d *DriverPerfil) dialogar(ctx context.Context, sess SessaoCDP, sol Solicitacao, res *ResultadoItem) (string, error) {
	if err := d.verificarSessao(ctx, sess); err != nil {
		return "", err
	}
	if err := d.executarPreparo(ctx, sess); err != nil {
		return "", err
	}
	dlg := dialogoPerfil{d: d, sess: sess}
	if err := d.enviarMaterial(ctx, sess, sol); err != nil {
		return "", err
	}
	resposta, err := dlg.Aguardar(ctx, sol.Timeout, "")
	if err != nil {
		return "", err
	}
	if err := ExecutarRodadas(ctx, dlg, sol, &resposta, res); err != nil {
		return "", err
	}
	return resposta, nil
}

// dormir espera o intervalo ou o cancelamento do contexto.
func dormir(ctx context.Context, intervalo time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(intervalo):
		return nil
	}
}

// verificarSessao bloqueia no host de login e espera o seletor logado aparecer por até 5 leituras.
func (d *DriverPerfil) verificarSessao(ctx context.Context, sess SessaoCDP) error {
	for i := 0; i < 5; i++ {
		out, err := sess.Avaliar(ctx, chatperfil.JSEstadoSessao(d.perfil))
		if err != nil {
			return fmt.Errorf("perfil: verificar sessao: %w", err)
		}
		switch strings.TrimSpace(out) {
		case "BLOQUEADO":
			return ErrSessaoBloqueada
		case "LOGADO":
			return nil
		}
		if err := dormir(ctx, d.intervalo); err != nil {
			return err
		}
	}
	return ErrSessaoBloqueada
}

// executarPreparo roda cada ação do perfil, com até tentativas_max tentativas para achar o botão.
func (d *DriverPerfil) executarPreparo(ctx context.Context, sess SessaoCDP) error {
	for _, a := range d.perfil.Preparo {
		achou := false
		for i := 0; i < a.TentativasMax && !achou; i++ {
			out, err := sess.Avaliar(ctx, chatperfil.JSPreparo(a))
			if err != nil {
				return fmt.Errorf("perfil: preparo: %w", err)
			}
			if achou = strings.HasPrefix(strings.TrimSpace(out), "OK"); !achou {
				if err := dormir(ctx, d.intervalo); err != nil {
					return err
				}
			}
		}
		if !achou {
			return fmt.Errorf("perfil: preparo %q: botão não encontrado em %d tentativas", strings.Join(a.ClicarTexto, " | "), a.TentativasMax)
		}
	}
	return nil
}

// enviarMaterial anexa os arquivos (ou cola o texto em mensagens, sem anexo) e envia o prompt do bastão.
func (d *DriverPerfil) enviarMaterial(ctx context.Context, sess SessaoCDP, sol Solicitacao) error {
	if d.perfil.Recursos.AnexarArquivo {
		if err := d.anexar(ctx, sess, sol.Arquivos); err != nil {
			return err
		}
	} else {
		msgs, err := montarMensagensArquivos(sol.Arquivos, d.perfil.LimiteChars)
		if err != nil {
			return err
		}
		for _, m := range msgs {
			if err := d.enviarTexto(ctx, sess, m); err != nil {
				return err
			}
		}
	}
	return d.enviarTexto(ctx, sess, sol.Bastao.Prompt)
}

// anexar usa o seletor de anexo e, se falhar, cola os arquivos na caixa de texto.
func (d *DriverPerfil) anexar(ctx context.Context, sess SessaoCDP, arquivos []string) error {
	err := sess.AnexarArquivos(ctx, d.perfil.Seletores.Anexo, arquivos)
	if err == nil {
		return nil
	}
	itens, errCod := codificarArquivosBase64(arquivos)
	if errCod != nil {
		return fmt.Errorf("perfil: anexar arquivos: %w (colagem: %v)", err, errCod)
	}
	out, errCol := sess.Avaliar(ctx, chatperfil.JSColarArquivos(d.perfil, itens))
	if errCol != nil || !strings.HasPrefix(strings.TrimSpace(out), "OK:") {
		return fmt.Errorf("perfil: anexar arquivos: %w (colagem: %v %s)", err, errCol, out)
	}
	return nil
}

// enviarTexto escreve o texto na caixa e clica em enviar. Seletor ausente nomeia o seletor e nada é enviado.
func (d *DriverPerfil) enviarTexto(ctx context.Context, sess SessaoCDP, texto string) error {
	out, err := sess.Avaliar(ctx, chatperfil.JSEnviarPrompt(d.perfil, texto))
	if err != nil {
		return fmt.Errorf("perfil: enviar: %w", err)
	}
	switch strings.TrimSpace(out) {
	case "SEM_CAIXA":
		return fmt.Errorf("%w: caixa_texto %s", ErrSeletorAusente, d.perfil.Seletores.CaixaTexto)
	case "SEM_BOTAO":
		return fmt.Errorf("%w: enviar %s", ErrSeletorAusente, d.perfil.Seletores.Enviar)
	}
	return nil
}

// montarMensagensArquivos devolve uma ou mais mensagens por arquivo, cada uma com "Arquivo: nome" no início
// e no máximo limite caracteres. Limite zero não corta o arquivo.
func montarMensagensArquivos(arquivos []string, limite int) ([]string, error) {
	var msgs []string
	for _, arq := range arquivos {
		raw, err := os.ReadFile(arq)
		if err != nil {
			return nil, fmt.Errorf("perfil: ler %s: %w", arq, err)
		}
		cab := "Arquivo: " + filepath.Base(arq) + "\n"
		corpo := []rune(string(raw))
		tam := len(corpo)
		if limite > 0 {
			tam = limite - len([]rune(cab))
			if tam < 1 {
				return nil, fmt.Errorf("%w: limite_caracteres %d não comporta o nome %s", ErrEntradaInvalida, limite, filepath.Base(arq))
			}
		}
		for ini := 0; ini < len(corpo) || ini == 0; ini += max(tam, 1) {
			fim := min(ini+tam, len(corpo))
			msgs = append(msgs, cab+string(corpo[ini:fim]))
			if fim >= len(corpo) {
				break
			}
		}
	}
	return msgs, nil
}

// gravarSaidas salva a resposta e, conforme o perfil, baixa o zip ou grava cada trecho de código.
func (d *DriverPerfil) gravarSaidas(ctx context.Context, sess SessaoCDP, sol Solicitacao, resposta string) ([]string, error) {
	saidas, err := salvarRespostaMarkdown(sol.DirSaida, sol.Bastao.Slug, resposta)
	if err != nil {
		return nil, err
	}
	if d.perfil.Recursos.BaixarZip {
		d.baixarZip(ctx, sess, sol, &saidas)
		return saidas, nil
	}
	trechos, err := salvarTrechosCodigo(sol.DirSaida, sol.Bastao.Slug, resposta)
	return append(saidas, trechos...), err
}

func (d *DriverPerfil) baixarZip(ctx context.Context, sess SessaoCDP, sol Solicitacao, saidas *[]string) {
	dir := strings.TrimSpace(sol.DirPacotes)
	if dir == "" {
		dir = strings.TrimSpace(sol.DirSaida)
	}
	if dir == "" || os.MkdirAll(dir, 0o755) != nil {
		return
	}
	if cfg, ok := sess.(interface {
		DefinirPastaDownload(context.Context, string) error
	}); ok && cfg.DefinirPastaDownload(ctx, dir) != nil {
		return
	}
	if out, err := sess.Avaliar(ctx, chatperfil.JSBaixarZip(d.perfil)); err == nil && strings.HasPrefix(out, "OK") {
		*saidas = append(*saidas, filepath.Join(dir, sol.Bastao.Slug+".zip"))
	}
}

// salvarTrechosCodigo grava cada trecho cercado por três crases em <slug>-trecho-NN.<ext>.
func salvarTrechosCodigo(dir, slug, resposta string) ([]string, error) {
	re := regexp.MustCompile("(?s)```([A-Za-z0-9_+-]*)[^\\n]*\\n(.*?)```")
	var caminhos []string
	for i, m := range re.FindAllStringSubmatch(resposta, -1) {
		arq := filepath.Join(dir, fmt.Sprintf("%s-trecho-%02d.%s", slug, i+1, extDaLinguagem(m[1])))
		if err := os.WriteFile(arq, []byte(m[2]), 0o600); err != nil {
			return caminhos, err
		}
		caminhos = append(caminhos, arq)
	}
	return caminhos, nil
}

func extDaLinguagem(lang string) string {
	switch strings.ToLower(lang) {
	case "go", "golang":
		return "go"
	case "js", "javascript":
		return "js"
	case "ts", "typescript":
		return "ts"
	case "python", "py":
		return "py"
	case "html", "css", "json", "yaml", "sql", "md":
		return strings.ToLower(lang)
	case "yml":
		return "yml"
	case "bash", "sh", "shell":
		return "sh"
	}
	return "txt"
}

// organizar renomeia e fixa a conversa se o perfil tem organização. Falha aqui não derruba o item.
func (d *DriverPerfil) organizar(ctx context.Context, sess SessaoCDP, sol Solicitacao, res *ResultadoItem) {
	o := d.perfil.Organizacao
	if o == nil {
		return
	}
	if titulo := strings.TrimSpace(sol.TituloConversa); titulo != "" && d.perfil.Recursos.RenomearConversa {
		if out, err := sess.Avaliar(ctx, chatperfil.JSRenomear(d.perfil, titulo)); err == nil && strings.HasPrefix(out, "OK") {
			res.TituloConversa = titulo
		}
	}
	if sol.FixarConversa && o.Fixar != "" {
		if out, err := sess.Avaliar(ctx, chatperfil.JSFixar(d.perfil)); err == nil && strings.HasPrefix(out, "OK") {
			res.ConversaFixada = true
		}
	}
}

// dialogoPerfil liga o motor de rodadas ao chat do perfil.
type dialogoPerfil struct {
	d    *DriverPerfil
	sess SessaoCDP
}

func (c dialogoPerfil) Enviar(ctx context.Context, prompt string) error {
	return c.d.enviarTexto(ctx, c.sess, prompt)
}

// Aguardar devolve a resposta quando ela para de mudar, não está gerando e difere de anterior.
func (c dialogoPerfil) Aguardar(ctx context.Context, timeout time.Duration, anterior string) (string, error) {
	if timeout <= 0 {
		timeout = time.Duration(c.d.perfil.EsperaRespSeg) * time.Second
	}
	if anterior != "" {
		if err := dormir(ctx, c.d.intervalo); err != nil {
			return "", err
		}
	}
	limite, visto := time.Now().Add(timeout), ""
	for time.Now().Before(limite) {
		texto, gerando, err := c.lerEstado(ctx)
		if err != nil {
			return "", err
		}
		if !gerando && texto != "" && texto == visto && texto != anterior {
			return texto, nil
		}
		visto = texto
		if err := dormir(ctx, c.d.intervalo); err != nil {
			return "", err
		}
	}
	return "", ErrTimeoutGeracao
}

func (c dialogoPerfil) lerEstado(ctx context.Context) (string, bool, error) {
	out, err := c.sess.Avaliar(ctx, chatperfil.JSEstadoResposta(c.d.perfil))
	if err != nil {
		return "", false, fmt.Errorf("perfil: ler resposta: %w", err)
	}
	var est struct {
		Texto   string `json:"texto"`
		Gerando bool   `json:"gerando"`
	}
	if err := json.Unmarshal([]byte(out), &est); err != nil {
		return "", false, fmt.Errorf("perfil: estado da resposta ilegível: %w", err)
	}
	return strings.TrimSpace(est.Texto), est.Gerando, nil
}

// AbrirSessao conecta ao Chrome (abrindo-o se preciso) na conta de deps.PerfilDiretorio e abre url numa
// nova conversa. O chat-perfil usa a função para mapear, testar e verificar o login.
func AbrirSessao(ctx context.Context, deps DepsDriver, url string) (SessaoCDP, error) {
	return chromeDoPerfil(deps, url, 0).abrirSessao(ctx)
}

func chromeDoPerfil(deps DepsDriver, url string, intervalo time.Duration) *DriverChrome {
	return &DriverChrome{
		Home: deps.Home, PerfilDiretorio: deps.PerfilDiretorio, Porta: deps.Porta, URLGemini: url,
		IntervaloPoll: intervalo, ConectarSessao: deps.ConectarSessao, AbrirNavegador: deps.AbrirNavegador, ConectarAlvo: deps.ConectarAlvo,
	}
}
