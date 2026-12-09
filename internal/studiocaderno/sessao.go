package studiocaderno

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type rotaSessao struct {
	Caminho string `json:"caminho"`
	Desktop string `json:"desktop"`
	Mobile  string `json:"mobile"`
	Publica bool   `json:"publica"`
}

// tentarCapturaComSessao usa Playwright + auditoria/caderno-sessao.mjs quando disponíveis
// para autenticar e semear dados no app efêmero antes de fotografar rotas protegidas.
func tentarCapturaComSessao(ctx context.Context, dest, base, tmp string, rotas []Rota) bool {
	scriptApp, err := filepath.Abs(filepath.Join(dest, "auditoria", "caderno-sessao.mjs"))
	if err != nil {
		return false
	}
	if _, err := os.Stat(scriptApp); err != nil {
		return false
	}
	pw, err := localizarPlaywright()
	if err != nil {
		return false
	}
	node, err := exec.LookPath("node")
	if err != nil {
		return false
	}
	exe, err := NavegadorReal()
	if err != nil {
		return false
	}
	itens := montarItensSessao(tmp, rotas)
	return executarRunnerSessao(ctx, node, exe, pw, scriptApp, base, tmp, itens) == nil
}

func localizarPlaywright() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		cand := filepath.Join(dir, "tools", "webqa", "node_modules", "playwright", "index.mjs")
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand, nil
		}
		pai := filepath.Dir(dir)
		if pai == dir {
			return "", os.ErrNotExist
		}
		dir = pai
	}
}

func ehRotaPublicaSessao(caminho string) bool {
	low := strings.ToLower(caminho)
	return low == "/" || strings.Contains(low, "login") || strings.Contains(low, "register") ||
		strings.Contains(low, "cadastro") || strings.Contains(low, "signup")
}

func montarItensSessao(tmp string, rotas []Rota) []rotaSessao {
	out := make([]rotaSessao, 0, len(rotas))
	for i, r := range rotas {
		id := fmt.Sprintf("f%d", i+1)
		out = append(out, rotaSessao{
			Caminho: r.Caminho,
			Desktop: filepath.Join(tmp, id+"-desktop.png"),
			Mobile:  filepath.Join(tmp, id+"-mobile.png"),
			Publica: ehRotaPublicaSessao(r.Caminho),
		})
	}
	return out
}

func executarRunnerSessao(ctx context.Context, node, exe, pw, scriptApp, base, tmp string, itens []rotaSessao) error {
	cfgPath := filepath.Join(tmp, "sessao-config.json")
	rawCfg, err := json.Marshal(struct {
		Exe       string       `json:"exe"`
		PW        string       `json:"pw"`
		ScriptApp string       `json:"scriptApp"`
		Base      string       `json:"base"`
		Itens     []rotaSessao `json:"itens"`
		LargD     int          `json:"largD"`
		AltD      int          `json:"altD"`
		LargM     int          `json:"largM"`
		AltM      int          `json:"altM"`
	}{exe, pw, scriptApp, base, itens, LarguraDesktop, AlturaDesktop, LarguraMobile, AlturaMobile})
	if err != nil {
		return err
	}
	if err := os.WriteFile(cfgPath, rawCfg, 0o600); err != nil {
		return err
	}
	runnerPath := filepath.Join(tmp, "runner-sessao.mjs")
	if err := os.WriteFile(runnerPath, []byte(codigoRunnerSessao), 0o600); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, node, runnerPath, cfgPath)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "studio-caderno sessao: %v\n%s\n", err, out.String())
		return err
	}
	return nil
}

const codigoRunnerSessao = `import fs from "node:fs";
import { pathToFileURL } from "node:url";

const cfg = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
const { chromium } = await import(pathToFileURL(cfg.pw).href);
const appMod = await import(pathToFileURL(cfg.scriptApp).href);

const browser = await chromium.launch({ executablePath: cfg.exe, headless: true });
try {
  const ctx = await browser.newContext({ viewport: { width: cfg.largD, height: cfg.altD } });
  const page = await ctx.newPage();

  const capturar = async (item) => {
    await page.setViewportSize({ width: cfg.largD, height: cfg.altD });
    await page.goto(cfg.base + item.caminho, { waitUntil: "networkidle" });
    await page.waitForTimeout(350);
    await page.screenshot({ path: item.desktop, fullPage: false });
    await page.setViewportSize({ width: cfg.largM, height: cfg.altM });
    await page.waitForTimeout(150);
    await page.screenshot({ path: item.mobile, fullPage: false });
  };

  for (const item of cfg.itens.filter((x) => x.publica)) {
    await capturar(item);
  }
  if (typeof appMod.autenticar === "function") {
    await appMod.autenticar(page, cfg.base);
  }
  for (const item of cfg.itens.filter((x) => !x.publica)) {
    await capturar(item);
  }
} finally {
  await browser.close();
}
`
