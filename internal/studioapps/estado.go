package studioapps

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Status de uma etapa no estado da onda.
const (
	EtapaConcluida = "concluida"
	EtapaPendente  = "pendente"
	EtapaParcial   = "parcial"
)

// EtapaEstado é uma etapa geral da onda (modo, descoberta, fabricação) ou de um app (app:<slug>).
type EtapaEstado struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Detalhe string `json:"detalhe,omitempty"`
}

// Estado junta a memória da onda com o que existe em disco e aponta o próximo comando.
type Estado struct {
	Onda     string        `json:"onda"`
	Origem   string        `json:"origem,omitempty"`
	Processo string        `json:"processo,omitempty"`
	Modo     string        `json:"modo,omitempty"`
	Memoria  *Memoria      `json:"memoria,omitempty"`
	Etapas   []EtapaEstado `json:"etapas"`
	Proximo  string        `json:"proximo"`
}

// passosDoApp são os recibos de um app, na ordem do macroprocesso.
func passosDoApp() []struct{ id, arquivo string } {
	return []struct{ id, arquivo string }{
		{"uiux", "AUDITORIA_UIUX.json"}, {"ciber", "AUDITORIA_CIBER.json"}, {"estresse", "AUDITORIA_ESTRESSE.json"},
		{"caderno", "CADERNO_RECEIPT.json"}, {"aprovacao", "CADERNO_APROVACAO.json"}, {"deploy", "DEPLOY_RECEIPT.json"}, {"smoke", "SMOKE_RECEIPT.json"}, {"catalogo", ""},
	}
}

// EstadoDaOnda lê só o disco: a memória (se houver) e os artefatos de cada etapa. Nunca grava.
func EstadoDaOnda(dirOnda, onda string) (Estado, error) {
	e := Estado{Onda: onda}
	mem, err := LerMemoria(dirOnda)
	switch {
	case err == nil:
		e.Memoria = &mem
	case !errors.Is(err, ErrMemoriaAusente):
		return e, err
	}
	e.Modo, e.Origem, e.Processo = resumoModoDaOnda(dirOnda)
	e.Etapas = append(etapasGerais(dirOnda, e.Modo), etapasDosApps(dirOnda)...)
	e.Proximo = proximoComando(onda, e)
	return e, nil
}

func resumoModoDaOnda(dirOnda string) (modo, origem, proc string) {
	raw, err := os.ReadFile(filepath.Join(dirOnda, "n00_confirmar_modo", ArquivoModo))
	if err != nil {
		return "", "", ""
	}
	var m struct {
		Modo     string `json:"modo"`
		Origem   string `json:"origem"`
		Processo string `json:"processo"`
	}
	if json.Unmarshal(raw, &m) != nil {
		return "", "", ""
	}
	return m.Modo, m.Origem, m.Processo
}

func existeArquivo(partes ...string) bool {
	info, err := os.Stat(filepath.Join(partes...))
	return err == nil && !info.IsDir()
}

func etapaPorArquivo(id string, partes ...string) EtapaEstado {
	if existeArquivo(partes...) {
		return EtapaEstado{ID: id, Status: EtapaConcluida}
	}
	return EtapaEstado{ID: id, Status: EtapaPendente}
}

func etapasGerais(dirOnda, modo string) []EtapaEstado {
	etapas := []EtapaEstado{etapaPorArquivo("modo", dirOnda, "n00_confirmar_modo", ArquivoModo)}
	if modo == string(ModoAutomacao) {
		etapas = append(etapas, etapaPorArquivo("sessao-navegador", dirOnda, "n01_browser_automation", "BROWSER_SESSION.json"))
	}
	etapas = append(etapas, etapaPorArquivo("discovery", dirOnda, "n01_studio_discovery", "DISCOVERY_RECEIPT.json"))
	if modo == string(ModoHarness) {
		return append(etapas, etapaDoHarness(dirOnda))
	}
	return append(etapas, etapaPorArquivo("fabricacao", dirOnda, "n03_studio_creator", "CREATOR_RECEIPT.json"))
}

// etapaDoHarness lê o HARNESS_RECEIPT.json: a fabricação só está concluída com todos os apps aprovados.
// Recibo ausente, ilegível ou sem nenhum aprovado deixa a etapa pendente; com alguns aprovados, parcial.
func etapaDoHarness(dirOnda string) EtapaEstado {
	et := EtapaEstado{ID: "fabricacao", Status: EtapaPendente}
	raw, err := os.ReadFile(filepath.Join(dirOnda, "n02_studio_architect", ArquivoHarnessReceipt))
	if err != nil {
		return et
	}
	var rec ReciboHarness
	if json.Unmarshal(raw, &rec) != nil || len(rec.Itens) == 0 {
		return et
	}
	aprovados, outros := 0, []string{}
	for _, it := range rec.Itens {
		if it.Status == "aprovado" {
			aprovados++
		} else {
			outros = append(outros, strings.TrimPrefix(it.Slug, "studio-")+" ("+it.Status+")")
		}
	}
	switch {
	case aprovados == len(rec.Itens):
		et.Status = EtapaConcluida
	case aprovados > 0:
		et.Status = EtapaParcial
	}
	if aprovados != len(rec.Itens) {
		et.Detalhe = fmt.Sprintf("%d de %d apps aprovados; faltam: %s", aprovados, len(rec.Itens), strings.Join(outros, ", "))
	}
	return et
}

// slugsDaOnda une os apps do architect (n02/studio-<slug>) com as pastas de recibos.
func slugsDaOnda(dirOnda string) []string {
	visto := map[string]bool{}
	for _, pasta := range []string{filepath.Join(dirOnda, "n02_studio_architect"), filepath.Join(dirOnda, "recibos")} {
		entradas, err := os.ReadDir(pasta)
		if err != nil {
			continue
		}
		for _, en := range entradas {
			if nome := strings.TrimPrefix(en.Name(), "studio-"); en.IsDir() && nome != "" && slugValido(nome) {
				visto[nome] = true
			}
		}
	}
	slugs := make([]string, 0, len(visto))
	for s := range visto {
		slugs = append(slugs, s)
	}
	sort.Strings(slugs)
	return slugs
}

func slugValido(s string) bool {
	for _, c := range s {
		if c < 'a' || c > 'z' {
			return false
		}
	}
	return true
}

func noCatalogo(dirOnda, slug string) bool {
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(dirOnda), "CATALOGO_SUITE.json"))
	if err != nil {
		return false
	}
	var c struct {
		Itens []struct {
			Slug string `json:"slug"`
		} `json:"itens"`
	}
	if json.Unmarshal(raw, &c) != nil {
		return false
	}
	for _, it := range c.Itens {
		if it.Slug == slug {
			return true
		}
	}
	return false
}

func etapasDosApps(dirOnda string) []EtapaEstado {
	var out []EtapaEstado
	for _, slug := range slugsDaOnda(dirOnda) {
		var faltam []string
		for _, p := range passosDoApp() {
			pronto := noCatalogo(dirOnda, slug)
			if p.arquivo != "" {
				pronto = existeArquivo(dirOnda, "recibos", slug, p.arquivo)
			}
			if !pronto {
				faltam = append(faltam, p.id)
			}
		}
		et := EtapaEstado{ID: "app:" + slug, Status: EtapaParcial}
		switch {
		case len(faltam) == 0:
			et.Status = EtapaConcluida
		case len(faltam) == len(passosDoApp()):
			et.Status = EtapaPendente
		}
		if len(faltam) > 0 {
			et.Detalhe = "faltam: " + strings.Join(faltam, ", ")
		}
		out = append(out, et)
	}
	return out
}

// proximoComando devolve o comando da primeira etapa que não está concluída.
func proximoComando(onda string, e Estado) string {
	for _, et := range e.Etapas {
		if et.Status == EtapaConcluida {
			continue
		}
		if slug, ok := strings.CutPrefix(et.ID, "app:"); ok {
			return comandoDoApp(onda, slug, et.Detalhe)
		}
		return comandoDaEtapa(onda, et.ID, e.Modo, e.Origem)
	}
	return fmt.Sprintf("tudo concluído; se o operador disser que encerrou: legoloop studio-apps encerrar --onda %s --confirmar", onda)
}

func comandoDaEtapa(onda, id, modo, origem string) string {
	switch id {
	case "modo":
		return "legoloop studio-apps iniciar --onda " + onda
	case "sessao-navegador":
		return "legoloop browser-automation verificar --onda " + onda
	case "discovery":
		if origem == string(OrigemProcesso) {
			return "legoloop studio-apps preparar-onda --onda " + onda
		}
		return "legoloop studio-discovery executar --onda " + onda + " --categoria CAT"
	}
	if modo == string(ModoHarness) {
		return "legoloop studio-apps harness --onda " + onda + " --bastao ARQ (retoma: app aprovado com zip intacto não volta ao architect)"
	}
	return "legoloop studio-creator --onda " + onda + " --perfil ID --conta NOME --spec ARQ --mestre ARQ"
}

func comandoDoApp(onda, slug, faltam string) string {
	primeiro := strings.Split(strings.TrimPrefix(faltam, "faltam: "), ", ")[0]
	base := "legoloop "
	switch primeiro {
	case "uiux", "ciber", "estresse":
		return base + "studio-audit " + primeiro + " --onda " + onda + " --slug " + slug
	case "deploy":
		return base + "studio-deploy --onda " + onda + " --zip studio-" + slug + ".zip"
	case "smoke":
		return base + "studio-deploy smoke --onda " + onda + " --slug " + slug + " --url https://HOST/"
	case "caderno":
		return base + "studio-caderno gerar --onda " + onda + " --slug " + slug
	case "aprovacao":
		return base + "studio-caderno aprovar --onda " + onda + " --slug " + slug + " --por OPERADOR (só com o sim do operador no chat; o agente nunca aprova por ele)"
	}
	return base + "studio-catalogo registrar --onda " + onda + " --slug " + slug
}
