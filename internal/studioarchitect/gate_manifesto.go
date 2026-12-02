package studioarchitect

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
)

// limiteProibidos limita os arquivos proibidos citados no detalhe.
const limiteProibidos = 20

// manifestoRaiz lista as chaves permitidas na raiz do studio-app.json (AC-MANIFEST-001).
// Os valores aninhados ficam como JSON bruto: o rigor vale só para a raiz.
type manifestoRaiz struct {
	Schema     string          `json:"schema"`
	Slug       string          `json:"slug"`
	Name       string          `json:"name"`
	Version    string          `json:"version"`
	Category   string          `json:"category"`
	Tags       json.RawMessage `json:"tags"`
	API        json.RawMessage `json:"api"`
	Scopes     json.RawMessage `json:"scopes"`
	Operations json.RawMessage `json:"operations"`
	Schemas    json.RawMessage `json:"schemas"`
	MCP        json.RawMessage `json:"mcp"`
	Codemode   json.RawMessage `json:"codemode"`
}

// checarManifesto confere o studio-app.json: raiz estrita e taxonomia (AC-TAXONOMY-001).
func checarManifesto(dest, slug string) Check {
	const id = "manifesto"
	raw, err := lerDentro(dest, "studio-app.json")
	if err != nil {
		return checkErro(id, err.Error())
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var m manifestoRaiz
	if err := dec.Decode(&m); err != nil {
		return checkErro(id, "studio-app.json: "+err.Error())
	}
	if erros := violacoesTaxonomia(m, slug); len(erros) > 0 {
		return checkErro(id, strings.Join(erros, "; "))
	}
	return checkOK(id)
}

func violacoesTaxonomia(m manifestoRaiz, slug string) []string {
	var v []string
	if m.Schema != "studio-app/1" {
		v = append(v, fmt.Sprintf("schema %q (esperado studio-app/1)", m.Schema))
	}
	if m.Slug != "studio-"+slug {
		v = append(v, fmt.Sprintf("slug %q (esperado studio-%s)", m.Slug, slug))
	}
	if m.Name != "Studio "+titulo(slug) {
		v = append(v, fmt.Sprintf("name %q (esperado Studio %s)", m.Name, titulo(slug)))
	}
	if m.Category == "" || strings.ContainsAny(m.Category, " \t") {
		v = append(v, fmt.Sprintf("category %q deve ter uma palavra", m.Category))
	}
	return v
}

// checarStack confere o docker-stack.yml (AC-STACK-001) por análise de texto.
func checarStack(dest, slug string) Check {
	const id = "stack"
	raw, err := lerDentro(dest, "docker-stack.yml")
	if err != nil {
		return checkErro(id, err.Error())
	}
	if v := violacoesStack(string(raw), "studio-"+slug); len(v) > 0 {
		return checkErro(id, strings.Join(v, "; "))
	}
	return checkOK(id)
}

// exigencia liga um trecho obrigatório da stack à mensagem de falta.
type exigencia struct{ trecho, msg string }

func exigenciasStack(servico string) []exigencia {
	return []exigencia{
		{".tls=true", "falta tls=true"},
		{"traefik.docker.network=network_conexao", "falta traefik.docker.network=network_conexao"},
		{"external: true", "falta networks.network_conexao.external: true"},
		{"PORT=8080", "falta PORT=8080"},
		{"loadbalancer.server.port=8080", "falta loadbalancer.server.port=8080"},
		{"image: " + servico + ":latest", "falta image: " + servico + ":latest"},
		{"\n  " + servico + ":", "falta o serviço " + servico},
	}
}

func violacoesStack(yml, servico string) []string {
	v := violacoesHost(yml)
	for _, e := range exigenciasStack(servico) {
		if !strings.Contains(yml, e.trecho) {
			v = append(v, e.msg)
		}
	}
	for _, n := range linhasTraefikForaDeDeploy(strings.Split(yml, "\n")) {
		v = append(v, fmt.Sprintf("label traefik fora de deploy.labels (linha %d)", n))
	}
	return v
}

// violacoesHost exige exatamente um Host(...) literal, sem variável.
func violacoesHost(yml string) []string {
	var v []string
	ms := regexp.MustCompile("Host\\(`([^`]*)`\\)").FindAllStringSubmatch(yml, -1)
	if len(ms) != 1 {
		v = append(v, fmt.Sprintf("esperado 1 Host(...) literal, achou %d", len(ms)))
	}
	for _, m := range ms {
		if strings.Contains(m[1], "${") {
			v = append(v, "Host(...) com variável")
		}
	}
	return v
}

// linhasTraefikForaDeDeploy devolve as linhas com label traefik fora de deploy.labels.
// O Swarm ignora label no nível do serviço. A lista pode ficar no nível da chave labels.
func linhasTraefikForaDeDeploy(linhas []string) []int {
	var fora []int
	deployInd, labelsInd := -1, -1
	for i, l := range linhas {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		ind := len(l) - len(strings.TrimLeft(l, " "))
		if labelsInd >= 0 && ind <= labelsInd && !(ind == labelsInd && strings.HasPrefix(t, "- ")) {
			labelsInd = -1
		}
		if deployInd >= 0 && ind <= deployInd {
			deployInd, labelsInd = -1, -1
		}
		switch {
		case t == "deploy:":
			deployInd = ind
		case t == "labels:" && deployInd >= 0 && ind > deployInd:
			labelsInd = ind
		case strings.Contains(l, "traefik.") && labelsInd < 0:
			fora = append(fora, i+1)
		}
	}
	return fora
}

// checarDockerfile exige o último USER 65532:65532 e EXPOSE 8080 (AC-SUPPLY-001).
func checarDockerfile(dest string) Check {
	const id = "dockerfile"
	raw, err := lerDentro(dest, "Dockerfile")
	if err != nil {
		return checkErro(id, err.Error())
	}
	ultimoUser, expose := "", false
	for _, l := range strings.Split(string(raw), "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "USER ") {
			ultimoUser = strings.TrimSpace(strings.TrimPrefix(t, "USER "))
		}
		expose = expose || t == "EXPOSE 8080"
	}
	var v []string
	if ultimoUser != "65532:65532" {
		v = append(v, "o último USER deve ser 65532:65532")
	}
	if !expose {
		v = append(v, "falta EXPOSE 8080")
	}
	if len(v) > 0 {
		return checkErro(id, strings.Join(v, "; "))
	}
	return checkOK(id)
}

// proibido reconhece arquivo que nunca entra no pacote (AC-GH-001).
func proibido(nome string) bool {
	switch nome {
	case ".env", "master.env", "_kf_harness.html":
		return true
	}
	for _, suf := range []string{".key", ".pem", ".pfx", "_data.json"} {
		if strings.HasSuffix(nome, suf) {
			return true
		}
	}
	return false
}

// checarProibidos varre dest, sem entrar em .git, atrás de arquivo proibido.
func checarProibidos(dest string) Check {
	const id = "arquivos-proibidos"
	var achados []string
	err := filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if !d.IsDir() && proibido(d.Name()) {
			rel, _ := filepath.Rel(dest, p)
			achados = append(achados, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return checkErro(id, err.Error())
	}
	if len(achados) > 0 {
		return checkErro(id, strings.Join(limitar(achados, limiteProibidos), ", "))
	}
	return checkOK(id)
}
