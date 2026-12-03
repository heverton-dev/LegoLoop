package studiocaderno

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	timeoutCaptura   = 45 * time.Second
	tentativasSonda  = 100
	intervaloSonda   = 100 * time.Millisecond
	limiteMsgNavegar = 300
)

// LocalizarChrome acha o navegador: CHROME_PATH, as pastas padrão e o PATH (Chrome, Chromium e Edge).
// As três costuras deixam o teste trocar ambiente, disco e PATH.
func LocalizarChrome(getenv func(string) string, existe func(string) bool, procurar func(string) (string, error)) (string, error) {
	var candidatos []string
	if v := getenv("CHROME_PATH"); v != "" {
		candidatos = append(candidatos, v)
	}
	for _, base := range []string{getenv("ProgramFiles"), getenv("ProgramFiles(x86)"), getenv("LocalAppData")} {
		if base != "" {
			candidatos = append(candidatos, filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	candidatos = append(candidatos, "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
	for _, base := range []string{getenv("ProgramFiles(x86)"), getenv("ProgramFiles")} {
		if base != "" {
			candidatos = append(candidatos, filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"))
		}
	}
	for _, c := range candidatos {
		if existe(c) {
			return c, nil
		}
	}
	for _, nome := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome", "msedge"} {
		if p, err := procurar(nome); err == nil {
			return p, nil
		}
	}
	return "", ErrSemNavegador
}

// NavegadorReal localiza o navegador desta máquina.
func NavegadorReal() (string, error) {
	existe := func(p string) bool {
		st, err := os.Stat(p)
		return err == nil && !st.IsDir()
	}
	return LocalizarChrome(os.Getenv, existe, exec.LookPath)
}

func argsChrome(perfil string, largura, altura int, destino, url string) []string {
	return []string{
		"--headless=new", "--disable-gpu", "--no-first-run", "--no-default-browser-check", "--hide-scrollbars",
		"--disable-extensions", "--disable-background-networking", "--force-device-scale-factor=1",
		"--user-data-dir=" + perfil,
		fmt.Sprintf("--window-size=%d,%d", largura, altura),
		"--virtual-time-budget=5000",
		"--screenshot=" + destino,
		url,
	}
}

// ChromeHeadless devolve o Capturador que roda o navegador sem janela com perfil descartável.
// Nunca usa a porta 9222 nem a sessão do usuário. O prazo vem do contexto.
func ChromeHeadless(exe string) Capturador {
	return func(ctx context.Context, url string, largura, altura int, destino string) (retErr error) {
		perfil, err := os.MkdirTemp("", "caderno-chrome-")
		if err != nil {
			return err
		}
		defer func() {
			if rmErr := os.RemoveAll(perfil); rmErr != nil && retErr == nil {
				retErr = rmErr
			}
		}()
		ctx, cancel := context.WithTimeout(ctx, timeoutCaptura)
		defer cancel()
		cmd := exec.CommandContext(ctx, exe, argsChrome(perfil, largura, altura, destino, url)...)
		var saida bytes.Buffer
		cmd.Stdout, cmd.Stderr = &saida, &saida
		runErr := cmd.Run()
		if ctx.Err() != nil {
			return fmt.Errorf("captura de %s passou do prazo: %w", url, ctx.Err())
		}
		if pngErr := pngValido(destino); pngErr != nil {
			return fmt.Errorf("captura de %s falhou (execução: %v; arquivo: %v): %s", url, runErr, pngErr, aparar(saida.String()))
		}
		return nil
	}
}

func aparar(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > limiteMsgNavegar {
		return s[:limiteMsgNavegar] + "..."
	}
	return s
}

// pngValido confere a assinatura e o fim IEND: arquivo cortado pelo prazo não entra no caderno.
func pngValido(caminho string) error {
	raw, err := os.ReadFile(caminho)
	if err != nil {
		return err
	}
	inicio := []byte("\x89PNG\r\n\x1a\n")
	fim := []byte("IEND\xaeB`\x82")
	if len(raw) < len(inicio)+len(fim) || !bytes.HasPrefix(raw, inicio) || !bytes.HasSuffix(raw, fim) {
		return fmt.Errorf("PNG inválido em %s", filepath.Base(caminho))
	}
	return nil
}

// aguardarApp espera o app responder em url. Qualquer resposta HTTP basta: a rota raiz pode redirecionar.
func aguardarApp(ctx context.Context, url string, tentativas int, intervalo time.Duration) error {
	cli := &http.Client{
		Timeout:       3 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	var ultimo error
	for i := 0; i < tentativas; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/", nil)
		if err != nil {
			return err
		}
		resp, err := cli.Do(req)
		if err == nil {
			return resp.Body.Close()
		}
		ultimo = err
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(intervalo):
		}
	}
	return fmt.Errorf("o app não respondeu em %s: %w", url, ultimo)
}

// pngComoURI lê o PNG e o devolve como data URI para o caderno ficar em um arquivo só.
func pngComoURI(caminho string) (string, error) {
	if err := pngValido(caminho); err != nil {
		return "", err
	}
	raw, err := os.ReadFile(caminho)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw), nil
}
