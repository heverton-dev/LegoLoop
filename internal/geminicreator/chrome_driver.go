package geminicreator

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

const (
	urlGeminiPadrao      = "https://gemini.google.com/app"
	seletorArquivoGemini = `input[type="file"]`
	jsCheckSessao        = `(() => {
		const h = location.hostname || "";
		if (h.includes("accounts.google.com")) return "BLOQUEADO";
		const txt = (document.body && document.body.innerText) || "";
		if (txt.includes("Fazer login") && !document.querySelector('[contenteditable="true"]')) return "BLOQUEADO";
		return "OK";
	})()`
	jsAtivarModoExec = `(async () => {
		const alvos = ["tare" + "fas", "tas" + "ks", "tas" + "k"];
		for (let i = 0; i < 20; i++) {
			const btns = [...document.querySelectorAll('button.gem-segmented-button-action, button')];
			const alvo = btns.find(b => {
				const t = (b.innerText || "").trim().toLowerCase();
				return alvos.includes(t);
			});
			if (alvo) {
				alvo.click();
				await new Promise(r => setTimeout(r, 700));
				return "OK_MODO_EXEC";
			}
			await new Promise(r => setTimeout(r, 400));
		}
		return "SEM_MODO_EXEC";
	})()`
	jsStatusGeracao = `(() => {
		const stopBtn = document.querySelector('button[aria-label*="Stop"], button[aria-label*="Parar"]');
		if (stopBtn) return "GERANDO";
		const respostas = document.querySelectorAll('model-response, .model-response-text, message-content');
		if (!respostas.length) return "GERANDO";
		const ultimo = respostas[respostas.length - 1];
		const texto = (ultimo.innerText || "").trim();
		if (!texto) return "GERANDO";
		return "PRONTO:" + texto;
	})()`
)

// DriverChrome opera o Gemini Web via Chrome DevTools Protocol (porta 9222).
type DriverChrome struct {
	Home            string
	PerfilDiretorio string
	Porta           int
	URLGemini       string
	IntervaloPoll   time.Duration
	ConectarSessao  func(ctx context.Context) (SessaoCDP, error)
	AbrirNavegador  func(ctx context.Context, opts browser.OpcoesAbertura) error
	ConectarAlvo    func(ctx context.Context, baseCDP, destino string) (SessaoCDP, error)
}

// Executar abre o Gemini no Chrome CDP, anexa os 3 arquivos, envia o prompt e salva a resposta.
func (d *DriverChrome) Executar(ctx context.Context, sol Solicitacao) (ResultadoItem, error) {
	inicio := time.Now()
	res := ResultadoItem{
		Slug:     sol.Bastao.Slug,
		Nome:     sol.Bastao.Nome,
		Arquivos: append([]string(nil), sol.Arquivos...),
	}
	sess, err := d.abrirSessao(ctx)
	if err != nil {
		res.Status, res.Erro, res.DuracaoMs = "erro", err.Error(), time.Since(inicio).Milliseconds()
		return res, err
	}
	defer sess.Fechar()
	resposta, err := d.executarDialogo(ctx, sess, sol, &res)
	if err != nil {
		res.Status, res.Erro, res.DuracaoMs = classificarStatusErro(err), err.Error(), time.Since(inicio).Milliseconds()
		return res, err
	}
	saidas, err := salvarRespostaMarkdown(sol.DirSaida, sol.Bastao.Slug, resposta)
	if err != nil {
		res.Status, res.Erro, res.DuracaoMs = "erro", err.Error(), time.Since(inicio).Milliseconds()
		return res, err
	}
	d.baixarPacoteZIP(ctx, sess, sol, &saidas)
	d.organizarConversa(ctx, sess, sol, &res)
	res.Status, res.Saidas, res.DuracaoMs = "sucesso", saidas, time.Since(inicio).Milliseconds()
	return res, nil
}

func (d *DriverChrome) executarDialogo(ctx context.Context, sess SessaoCDP, sol Solicitacao, res *ResultadoItem) (string, error) {
	if err := d.enviarEAnexar(ctx, sess, sol); err != nil {
		return "", err
	}
	resposta, err := d.aguardarResposta(ctx, sess, sol.Timeout, "")
	if err != nil {
		return "", err
	}
	if err := d.executarRodadasAprimoramento(ctx, sess, sol, &resposta, res); err != nil {
		return "", err
	}
	return resposta, nil
}

func (d *DriverChrome) abrirSessao(ctx context.Context) (SessaoCDP, error) {
	if d.ConectarSessao != nil {
		return d.ConectarSessao(ctx)
	}
	porta, destino, perfil := d.resolverConfigConexao()
	base, err := d.garantirBaseCDP(ctx, porta, destino, perfil)
	if err != nil {
		return nil, err
	}
	conectar := d.ConectarAlvo
	if conectar == nil {
		conectar = browser.ConectarAlvoCDP
	}
	sess, err := conectar(ctx, base, destino)
	if err != nil {
		return nil, err
	}
	if err := sess.Navegar(ctx, destino); err != nil {
		sess.Fechar()
		return nil, fmt.Errorf("chrome: abrir nova conversa: %w", err)
	}
	return sess, nil
}

func (d *DriverChrome) garantirBaseCDP(ctx context.Context, porta int, destino, perfil string) (string, error) {
	candidatas := []string{fmt.Sprintf("http://127.0.0.1:%d", porta), fmt.Sprintf("http://[::1]:%d", porta)}
	if base, err := browser.ResolverCDPURL(ctx, nil, candidatas); err == nil {
		return base, nil
	}
	abrir := d.AbrirNavegador
	if abrir == nil {
		abrir = browser.AbrirPersistente
	}
	openOpts := browser.OpcoesAbertura{
		Home:            d.Home,
		Porta:           porta,
		URLInicial:      destino,
		PerfilDiretorio: perfil,
	}
	if openErr := abrir(ctx, openOpts); openErr != nil {
		return "", fmt.Errorf("chrome: abrir porta %d: %w", porta, openErr)
	}
	if d.ConectarAlvo == nil {
		if achada := browser.AguardarPortaCDP(ctx, candidatas, 10*time.Second); achada != "" {
			return achada, nil
		}
	}
	return candidatas[0], nil
}

func (d *DriverChrome) resolverConfigConexao() (int, string, string) {
	estado, _ := browser.CarregarEstado(d.Home)
	porta, destino, perfil := d.Porta, d.URLGemini, strings.TrimSpace(d.PerfilDiretorio)
	if porta <= 0 {
		porta = estado.Porta
		if porta <= 0 {
			porta = browser.PortaPadrao
		}
	}
	if strings.TrimSpace(destino) == "" {
		destino = urlGeminiPadrao
	}
	if perfil == "" {
		perfil = strings.TrimSpace(estado.PerfilDiretorio)
	}
	return porta, destino, perfil
}

func (d *DriverChrome) enviarEAnexar(ctx context.Context, sess SessaoCDP, sol Solicitacao) error {
	estado, err := sess.Avaliar(ctx, jsCheckSessao)
	if err != nil {
		return fmt.Errorf("chrome: verificar sessao: %w", err)
	}
	if strings.TrimSpace(estado) == "BLOQUEADO" {
		return ErrSessaoBloqueada
	}
	modo, err := sess.Avaliar(ctx, jsAtivarModoExec)
	if err != nil {
		return fmt.Errorf("chrome: ativar modo executor: %w", err)
	}
	if strings.TrimSpace(modo) == "SEM_MODO_EXEC" {
		return fmt.Errorf("chrome: botao de modo executor nao encontrado na tela inicial")
	}
	if err := sess.AnexarArquivos(ctx, seletorArquivoGemini, sol.Arquivos); err != nil {
		if fbErr := anexarViaDataTransfer(ctx, sess, sol.Arquivos); fbErr != nil {
			return fmt.Errorf("chrome: anexar arquivos: %w (fallback: %v)", err, fbErr)
		}
	}
	expr, err := montarJSEnvioPrompt(sol.Bastao.Prompt)
	if err != nil {
		return err
	}
	if _, err := sess.Avaliar(ctx, expr); err != nil {
		return fmt.Errorf("chrome: enviar prompt: %w", err)
	}
	return nil
}

func anexarViaDataTransfer(ctx context.Context, sess SessaoCDP, arquivos []string) error {
	raw, err := codificarArquivosBase64(arquivos)
	if err != nil {
		return err
	}
	js := fmt.Sprintf(`(async () => {
		const box = document.querySelector('rich-textarea [role="textbox"][contenteditable="true"]') || document.querySelector('[role="textbox"][contenteditable="true"]');
		if (!box) return "SEM_CAIXA";
		const itens = %s;
		const dt = new DataTransfer();
		for (const it of itens) {
			const bin = atob(it.b64);
			const arr = new Uint8Array(bin.length);
			for (let i = 0; i < bin.length; i++) arr[i] = bin.charCodeAt(i);
			dt.items.add(new File([arr], it.nome, {type: "text/markdown"}));
		}
		box.focus();
		box.dispatchEvent(new ClipboardEvent("paste", {clipboardData: dt, bubbles: true, cancelable: true}));
		await new Promise(r => setTimeout(r, 1500));
		return "OK:" + dt.files.length;
	})()`, string(raw))
	out, err := sess.Avaliar(ctx, js)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(out, "OK:") {
		return fmt.Errorf("datatransfer retornou %q", out)
	}
	return nil
}

func codificarArquivosBase64(arquivos []string) ([]byte, error) {
	type itemArq struct {
		Nome string `json:"nome"`
		B64  string `json:"b64"`
	}
	lista := make([]itemArq, 0, len(arquivos))
	for _, arq := range arquivos {
		dados, err := os.ReadFile(arq)
		if err != nil {
			return nil, err
		}
		lista = append(lista, itemArq{Nome: filepath.Base(arq), B64: base64.StdEncoding.EncodeToString(dados)})
	}
	return json.Marshal(lista)
}

func (d *DriverChrome) aguardarResposta(ctx context.Context, sess SessaoCDP, timeout time.Duration, anterior string) (string, error) {
	if timeout <= 0 {
		timeout = 15 * time.Minute
	}
	intervalo := d.IntervaloPoll
	if intervalo <= 0 {
		intervalo = 2 * time.Second
	}
	if anterior != "" {
		time.Sleep(intervalo)
	}
	prazo := time.Now().Add(timeout)
	for time.Now().Before(prazo) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
		out, err := sess.Avaliar(ctx, jsStatusGeracao)
		if err != nil {
			return "", err
		}
		if strings.HasPrefix(out, "PRONTO:") {
			novo := strings.TrimPrefix(out, "PRONTO:")
			if anterior == "" || novo != anterior {
				return novo, nil
			}
		}
		time.Sleep(intervalo)
	}
	return "", ErrTimeoutGeracao
}

func montarJSEnvioPrompt(prompt string) (string, error) {
	raw, err := json.Marshal(prompt)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`(async () => {
		const box = document.querySelector('rich-textarea [role="textbox"][contenteditable="true"]') || document.querySelector('[role="textbox"][contenteditable="true"]');
		if (!box) return "SEM_CAIXA";
		box.focus();
		document.execCommand("selectAll", false, null);
		document.execCommand("insertText", false, %s);
		box.dispatchEvent(new InputEvent('input', {bubbles: true}));
		await new Promise(r => setTimeout(r, 800));
		const btn = document.querySelector('button[aria-label*="Enviar"], button[aria-label*="Send"], button.send-button');
		if (btn) btn.click();
		return btn ? "OK" : "SEM_BOTAO";
	})()`, string(raw)), nil
}

func salvarRespostaMarkdown(dirSaida, slug, conteudo string) ([]string, error) {
	if err := os.MkdirAll(dirSaida, 0o755); err != nil {
		return nil, err
	}
	arq := filepath.Join(dirSaida, slug+"-resposta.md")
	if err := os.WriteFile(arq, []byte(conteudo), 0o600); err != nil {
		return nil, err
	}
	return []string{arq}, nil
}

func classificarStatusErro(err error) string {
	if err == ErrTimeoutGeracao {
		return "timeout"
	}
	return "erro"
}

func (d *DriverChrome) organizarConversa(ctx context.Context, sess SessaoCDP, sol Solicitacao, res *ResultadoItem) {
	if strings.TrimSpace(sol.TituloConversa) != "" {
		jsRen, err := montarJSRenomearConversa(sol.TituloConversa)
		if err == nil {
			if out, evErr := sess.Avaliar(ctx, jsRen); evErr == nil && strings.HasPrefix(out, "OK") {
				res.TituloConversa = sol.TituloConversa
			}
		}
	}
	if sol.FixarConversa {
		if out, evErr := sess.Avaliar(ctx, montarJSFixarConversa()); evErr == nil && strings.HasPrefix(out, "OK") {
			res.ConversaFixada = true
		}
	}
}

func montarJSRenomearConversa(titulo string) (string, error) {
	raw, err := json.Marshal(titulo)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`(async () => {
		document.body.click();
		await new Promise(r => setTimeout(r, 250));
		const item = document.querySelector('gem-nav-list-item:has(a.is-active), gem-nav-list-item:has(a[aria-current="page"])');
		const menuBtn = item && item.querySelector('button');
		if (!menuBtn) return "SEM_MENU";
		menuBtn.click();
		await new Promise(r => setTimeout(r, 400));
		const renBtn = document.querySelector('button[data-test-id="rename-button"]');
		if (!renBtn) return "SEM_RENAME";
		renBtn.click();
		await new Promise(r => setTimeout(r, 400));
		const inp = document.querySelector('mat-dialog-container input, [role="dialog"] input');
		if (!inp) return "SEM_INPUT";
		const setter = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value').set;
		setter.call(inp, %s);
		inp.dispatchEvent(new Event('input', {bubbles: true}));
		inp.dispatchEvent(new Event('change', {bubbles: true}));
		await new Promise(r => setTimeout(r, 250));
		const btns = [...document.querySelectorAll('mat-dialog-container button, [role="dialog"] button')];
		const okBtn = document.querySelector('button[data-test-id="confirm-button"]') || btns.find(b => /renomear|salvar|rename|save/i.test((b.innerText||"").trim()));
		if (okBtn) okBtn.click();
		await new Promise(r => setTimeout(r, 500));
		return "OK_RENOMEADO";
	})()`, string(raw)), nil
}

func montarJSFixarConversa() string {
	return `(async () => {
		document.body.click();
		await new Promise(r => setTimeout(r, 250));
		const item = document.querySelector('gem-nav-list-item:has(a.is-active), gem-nav-list-item:has(a[aria-current="page"])');
		const menuBtn = item && item.querySelector('button');
		if (!menuBtn) return "SEM_MENU";
		menuBtn.click();
		await new Promise(r => setTimeout(r, 400));
		if (document.querySelector('button[data-test-id="unpin-button"]')) {
			document.dispatchEvent(new KeyboardEvent("keydown", {key: "Escape", bubbles: true}));
			return "OK_JA_FIXADA";
		}
		const pinBtn = document.querySelector('button[data-test-id="pin-button"]');
		if (!pinBtn) return "SEM_PIN";
		pinBtn.click();
		await new Promise(r => setTimeout(r, 500));
		return "OK_FIXADA";
	})()`
}

func (d *DriverChrome) executarRodadasAprimoramento(ctx context.Context, sess SessaoCDP, sol Solicitacao, resposta *string, res *ResultadoItem) error {
	for _, grupo := range gruposEfetivos(sol) {
		if err := d.executarGrupoPrompt(ctx, sess, grupo, sol.RodadasAprimoramento, sol.Timeout, resposta, res); err != nil {
			return err
		}
	}
	return nil
}

func gruposEfetivos(sol Solicitacao) []GrupoPrompt {
	if len(sol.GruposPrompts) > 0 {
		return sol.GruposPrompts
	}
	return []GrupoPrompt{{
		PromptsPorRodada: itensRodadaEfetivos(sol.PromptsPorRodada),
		PromptsFinais:    textosParaItens(sol.PromptsFinais),
	}}
}

func (d *DriverChrome) executarGrupoPrompt(ctx context.Context, sess SessaoCDP, grupo GrupoPrompt, padrao int, timeout time.Duration, resposta *string, res *ResultadoItem) error {
	rodadas := padrao
	if grupo.Rodadas != nil {
		rodadas = *grupo.Rodadas
	}
	base := strings.TrimSpace(grupo.Prompt)
	if len(grupo.PromptsPorRodada) == 0 && len(grupo.PromptsFinais) == 0 && base != "" {
		return d.executarPromptDiretoN(ctx, sess, base, rodadas, timeout, resposta, res)
	}
	if base != "" {
		if err := d.enviarFollowUp(ctx, sess, base, resposta, timeout); err != nil {
			return err
		}
	}
	itensRodada := grupo.PromptsPorRodada
	if len(itensRodada) == 0 && len(grupo.PromptsFinais) == 0 {
		itensRodada = itensRodadaEfetivos(nil)
	}
	for r := 0; r < rodadas; r++ {
		if err := d.enviarItensPrompt(ctx, sess, itensRodada, timeout, resposta); err != nil {
			return err
		}
		res.RodadasExecutadas++
	}
	return d.enviarItensPrompt(ctx, sess, grupo.PromptsFinais, timeout, resposta)
}

func (d *DriverChrome) executarPromptDiretoN(ctx context.Context, sess SessaoCDP, prompt string, rodadas int, timeout time.Duration, resposta *string, res *ResultadoItem) error {
	for r := 0; r < rodadas; r++ {
		if err := d.enviarFollowUp(ctx, sess, prompt, resposta, timeout); err != nil {
			return err
		}
		res.RodadasExecutadas++
	}
	return nil
}

func (d *DriverChrome) enviarItensPrompt(ctx context.Context, sess SessaoCDP, itens []ItemPrompt, timeout time.Duration, resposta *string) error {
	for _, it := range itens {
		texto := strings.TrimSpace(it.Prompt)
		if texto == "" {
			continue
		}
		vezes := 1
		if it.Iteracoes != nil {
			vezes = *it.Iteracoes
		}
		for k := 0; k < vezes; k++ {
			if err := d.enviarFollowUp(ctx, sess, texto, resposta, timeout); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d *DriverChrome) enviarFollowUp(ctx context.Context, sess SessaoCDP, prompt string, resposta *string, timeout time.Duration) error {
	expr, err := montarJSEnvioPrompt(prompt)
	if err != nil {
		return err
	}
	if _, err := sess.Avaliar(ctx, expr); err != nil {
		return fmt.Errorf("chrome: enviar aprimoramento: %w", err)
	}
	nova, err := d.aguardarResposta(ctx, sess, timeout, *resposta)
	if err != nil {
		return err
	}
	*resposta = nova
	return nil
}

func (d *DriverChrome) baixarPacoteZIP(ctx context.Context, sess SessaoCDP, sol Solicitacao, saidas *[]string) {
	dir := strings.TrimSpace(sol.DirPacotes)
	if dir == "" {
		dir = strings.TrimSpace(sol.DirSaida)
	}
	if dir == "" {
		return
	}
	os.MkdirAll(dir, 0o755)
	if cfgDL, ok := sess.(interface {
		DefinirPastaDownload(context.Context, string) error
	}); ok {
		cfgDL.DefinirPastaDownload(ctx, dir)
	}
	js := fmt.Sprintf(`(() => {
		const btn = document.querySelector('button[aria-label*="Fazer o download de %s"], button[aria-label*="Download %s"], button[aria-label*="Fazer o download de "], button[aria-label*="Download "]');
		if (!btn) return "SEM_DOWNLOAD";
		btn.click();
		return "OK_DOWNLOAD";
	})()`, sol.Bastao.Slug, sol.Bastao.Slug)
	if out, err := sess.Avaliar(ctx, js); err == nil && strings.HasPrefix(out, "OK") {
		*saidas = append(*saidas, filepath.Join(dir, sol.Bastao.Slug+".zip"))
	}
}
