package studioarchitect

import (
	"path/filepath"
	"strings"
	"testing"
)

func fundado(t *testing.T, slug string) string {
	t.Helper()
	dest := destAprovado(t)
	if _, err := Fundar(Config{Slug: slug, Dest: dest}); err != nil {
		t.Fatal(err)
	}
	return dest
}

func TestChecarManifestoDaFundacaoAprova(t *testing.T) {
	if c := checarManifesto(fundado(t, "agenda"), "agenda"); c.ID != "manifesto" || c.Status != statusAprovado {
		t.Fatalf("manifesto da fundação deve aprovar: %+v", c)
	}
}

func TestChecarManifestoReprova(t *testing.T) {
	base := lerArqRaiz(t, fundado(t, "agenda"), "studio-app.json")
	casos := map[string]string{
		"campo extra":     strings.Replace(base, `"schema": "studio-app/1",`, `"schema": "studio-app/1", "description": "x",`, 1),
		"schema errado":   strings.Replace(base, "studio-app/1", "studio-app/2", 1),
		"slug errado":     strings.Replace(base, `"slug": "studio-agenda"`, `"slug": "studio-outro"`, 1),
		"nome errado":     strings.Replace(base, "Studio Agenda", "Agenda", 1),
		"categoria com 2": strings.Replace(base, "Produtividade", "Gestão Pessoal", 1),
		"json inválido":   "{ nao e json",
	}
	for nome, conteudo := range casos {
		dest := t.TempDir()
		escreverArq(t, dest, "studio-app.json", conteudo)
		if c := checarManifesto(dest, "agenda"); c.Status != statusReprovado {
			t.Fatalf("%s deve reprovar: %+v", nome, c)
		}
	}
}

func TestChecarManifestoCitaOCampoExtra(t *testing.T) {
	dest := t.TempDir()
	escreverArq(t, dest, "studio-app.json", `{"schema":"studio-app/1","color":"x"}`)
	if c := checarManifesto(dest, "agenda"); !strings.Contains(c.Detalhe, "color") {
		t.Fatalf("o detalhe deve citar o campo extra: %+v", c)
	}
}

func TestChecarManifestoAusente(t *testing.T) {
	if c := checarManifesto(t.TempDir(), "agenda"); c.Status != statusReprovado {
		t.Fatalf("sem manifesto deve reprovar: %+v", c)
	}
}

func lerArqRaiz(t *testing.T, dest, rel string) string {
	t.Helper()
	return lerArq(t, dest, rel)
}

const labelsOK = `        - "traefik.enable=true"
        - "traefik.http.routers.studio-agenda.rule=Host(` + "`agenda.exemplo.org`" + `)"
        - "traefik.http.routers.studio-agenda.tls=true"
        - "traefik.http.services.studio-agenda.loadbalancer.server.port=8080"
        - "traefik.docker.network=network_conexao"
`

func stackTeste(labels string) string {
	return "services:\n  studio-agenda:\n    image: studio-agenda:latest\n    environment:\n      - PORT=8080\n    networks:\n      - network_conexao\n    deploy:\n      labels:\n" + labels + "networks:\n  network_conexao:\n    external: true\n"
}

func checarStackTexto(t *testing.T, yml string) Check {
	t.Helper()
	dest := t.TempDir()
	escreverArq(t, dest, "docker-stack.yml", yml)
	return checarStack(dest, "agenda")
}

func TestChecarStackDaFundacaoAprova(t *testing.T) {
	if c := checarStack(fundado(t, "agenda"), "agenda"); c.ID != "stack" || c.Status != statusAprovado {
		t.Fatalf("stack da fundação deve aprovar: %+v", c)
	}
}

func TestChecarStackMinimaAprova(t *testing.T) {
	if c := checarStackTexto(t, stackTeste(labelsOK)); c.Status != statusAprovado {
		t.Fatalf("stack mínima deve aprovar: %+v", c)
	}
}

func TestChecarStackAceitaListaAoNivelDaChave(t *testing.T) {
	labels := strings.ReplaceAll(labelsOK, "        - ", "      - ")
	if c := checarStackTexto(t, stackTeste(labels)); c.Status != statusAprovado {
		t.Fatalf("lista no nível da chave é YAML válido: %+v", c)
	}
}

func TestChecarStackReprova(t *testing.T) {
	base := stackTeste(labelsOK)
	casos := map[string]string{
		"label fora de deploy":   strings.Replace(base, "    deploy:\n", "    labels:\n      - \"traefik.enable=true\"\n    deploy:\n", 1),
		"dois Host":              strings.Replace(base, "        - \"traefik.enable=true\"\n", "        - \"traefik.enable=true\"\n        - \"traefik.http.routers.x.rule=Host(`b.exemplo.org`)\"\n", 1),
		"Host com variável":      strings.Replace(base, "agenda.exemplo.org", "${HOST}", 1),
		"sem Host":               strings.Replace(base, "Host(", "Path(", 1),
		"sem tls=true":           strings.Replace(base, ".tls=true", ".tls=false", 1),
		"sem rede externa":       strings.Replace(base, "    external: true\n", "", 1),
		"sem label de rede":      strings.Replace(base, "traefik.docker.network=network_conexao", "traefik.docker.network=outra", 1),
		"sem PORT=8080":          strings.Replace(base, "PORT=8080", "PORT=9090", 1),
		"porta do balanceador":   strings.Replace(base, "server.port=8080", "server.port=9090", 1),
		"serviço com outro nome": strings.Replace(base, "  studio-agenda:\n    image", "  outro:\n    image", 1),
		"imagem com outra tag":   strings.Replace(base, "studio-agenda:latest", "studio-agenda:v5", 1),
	}
	for nome, yml := range casos {
		if c := checarStackTexto(t, yml); c.Status != statusReprovado {
			t.Fatalf("%s deve reprovar: %+v", nome, c)
		}
	}
}

func TestChecarStackIgnoraComentarioELinhaVazia(t *testing.T) {
	yml := strings.Replace(stackTeste(labelsOK), "    deploy:\n", "\n    # comentario traefik.fake\n    deploy:\n", 1)
	if c := checarStackTexto(t, yml); c.Status != statusAprovado {
		t.Fatalf("comentário e linha vazia não contam: %+v", c)
	}
}

func TestChecarStackAusente(t *testing.T) {
	if c := checarStack(t.TempDir(), "agenda"); c.Status != statusReprovado {
		t.Fatalf("sem stack deve reprovar: %+v", c)
	}
}

func TestChecarDockerfile(t *testing.T) {
	casos := map[string]bool{
		"FROM scratch\nEXPOSE 8080\nUSER 65532:65532\n": true,
		"FROM scratch\nEXPOSE 8080\n":                   false,
		"FROM scratch\nUSER 65532:65532\n":              false,
		"FROM scratch\nEXPOSE 8080\nUSER root\n":        false,
	}
	for conteudo, ok := range casos {
		dest := t.TempDir()
		escreverArq(t, dest, "Dockerfile", conteudo)
		c := checarDockerfile(dest)
		if c.ID != "dockerfile" || (c.Status == statusAprovado) != ok {
			t.Fatalf("%q: esperava aprovado=%v, obteve %+v", conteudo, ok, c)
		}
	}
	if c := checarDockerfile(t.TempDir()); c.Status != statusReprovado {
		t.Fatalf("sem Dockerfile deve reprovar: %+v", c)
	}
}

func TestChecarProibidos(t *testing.T) {
	dest := t.TempDir()
	for _, rel := range []string{".env", "master.env", "certs/site.pem", "certs/a.key", "certs/b.pfx", "data/app_data.json", "_kf_harness.html"} {
		escreverArq(t, dest, rel, "x")
	}
	c := checarProibidos(dest)
	if c.ID != "arquivos-proibidos" || c.Status != statusReprovado {
		t.Fatalf("deve reprovar: %+v", c)
	}
	for _, nome := range []string{".env", "master.env", "site.pem", "a.key", "b.pfx", "app_data.json", "_kf_harness.html"} {
		if !strings.Contains(c.Detalhe, nome) {
			t.Fatalf("detalhe sem %s: %q", nome, c.Detalhe)
		}
	}
}

func TestChecarProibidosAceitaEnvExampleEIgnoraGit(t *testing.T) {
	dest := t.TempDir()
	escreverArq(t, dest, ".env.example", "PORT=8080\n")
	escreverArq(t, dest, "web/index.html", "<p>ok</p>")
	escreverArq(t, dest, ".git/modulo/.env", "x")
	if c := checarProibidos(dest); c.Status != statusAprovado {
		t.Fatalf(".env.example e .git são aceitos: %+v", c)
	}
}

func TestChecarProibidosFalhaAoVarrerDestInexistente(t *testing.T) {
	c := checarProibidos(filepath.Join(t.TempDir(), "nao-existe"))
	if c.Status != statusReprovado {
		t.Fatalf("dest inexistente deve reprovar: %+v", c)
	}
}
