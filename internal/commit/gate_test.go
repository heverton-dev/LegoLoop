package commit_test

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/commit"
)

func gateFixo(res commit.ResultadoGate, ausente bool, err error, chamadas *int) commit.FuncaoGate {
	return func(context.Context, string) (commit.ResultadoGate, bool, error) {
		*chamadas++
		return res, ausente, err
	}
}

func reprovado() commit.ResultadoGate {
	var r commit.ResultadoGate
	r.Status = "FAIL"
	r.Summary.Blockers = 2
	r.Blockers = []map[string]any{{"type": "secret_leak", "file": "a.js"}, {"type": "forbidden_artifact", "file": ".env"}}
	return r
}

func aprovado() commit.ResultadoGate {
	var r commit.ResultadoGate
	r.Status = "PASS"
	return r
}

// Gate reprovado: o commit fica, o push não sai e o rebuild ainda roda.
func TestGateReprovadoBarraOPushMasMantemCommitERebuild(t *testing.T) {
	repo, remoto := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "cmd", "legoloop", "main.go"), "package main")
	n, g := 0, 0
	var out bytes.Buffer
	err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{
		Mensagem: "feat: com segredo", Instalacao: instalacaoFalsa(repo, &n), Gate: gateFixo(reprovado(), false, nil, &g),
	})
	if err == nil || !strings.Contains(err.Error(), "gate") || g != 1 || n != 1 {
		t.Fatalf("err=%v gate=%d rebuild=%d", err, g, n)
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "main"); msg != "base" {
		t.Fatalf("o push não pode sair com o gate reprovado: %q", msg)
	}
	if msg := git(t, repo, "log", "-1", "--format=%s"); msg != "feat: com segredo" {
		t.Fatalf("o commit local deve existir: %q", msg)
	}
	if !strings.Contains(out.String(), "secret_leak") {
		t.Fatalf("a saída deve listar os bloqueios: %q", out.String())
	}
}

func TestGateAprovadoLiberaOPush(t *testing.T) {
	repo, remoto := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "b.txt"), "b")
	g := 0
	err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{
		Mensagem: "feat: limpo", NoInstalar: true, Gate: gateFixo(aprovado(), false, nil, &g),
	})
	if err != nil || g != 1 {
		t.Fatalf("err=%v gate=%d", err, g)
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "main"); msg != "feat: limpo" {
		t.Fatalf("o push deve sair: %q", msg)
	}
}

// Falha do próprio gate (python ausente, saída ilegível) barra o push: nada de abrir por falha.
func TestGateComErroBarraOPush(t *testing.T) {
	repo, remoto := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "b.txt"), "b")
	g := 0
	err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{
		Mensagem: "x", NoInstalar: true, Gate: gateFixo(commit.ResultadoGate{}, false, errors.New("python não encontrado"), &g),
	})
	if err == nil || !strings.Contains(err.Error(), "python") {
		t.Fatalf("err=%v", err)
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "main"); msg != "base" {
		t.Fatalf("o push não pode sair: %q", msg)
	}
}

func TestNoGatePulaAAuditoria(t *testing.T) {
	repo, remoto := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "b.txt"), "b")
	g := 0
	err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{
		Mensagem: "feat: sem gate", NoInstalar: true, NoGate: true, Gate: gateFixo(reprovado(), false, nil, &g),
	})
	if err != nil || g != 0 {
		t.Fatalf("err=%v gate=%d", err, g)
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "main"); msg != "feat: sem gate" {
		t.Fatalf("o push deve sair: %q", msg)
	}
}

func TestNoPushNaoRodaOGate(t *testing.T) {
	repo, _ := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "b.txt"), "b")
	g := 0
	if err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{
		Mensagem: "x", NoInstalar: true, NoPush: true, Gate: gateFixo(reprovado(), false, nil, &g),
	}); err != nil || g != 0 {
		t.Fatalf("err=%v gate=%d", err, g)
	}
}

// Repositório sem o script do gate: o push segue e a saída avisa.
func TestGateRealAusenteAvisaESegue(t *testing.T) {
	repo, remoto := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "b.txt"), "b")
	var out bytes.Buffer
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{Mensagem: "feat: sem script", NoInstalar: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ausente") {
		t.Fatalf("deve avisar: %q", out.String())
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "main"); msg != "feat: sem script" {
		t.Fatalf("push: %q", msg)
	}
}

// Caminho real: Python de verdade roda um script que imita o contrato do gate (JSON + exit_code).
func TestGateRealComPythonReprovaEAprova(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		if _, err2 := exec.LookPath("python3"); err2 != nil {
			t.Skip("sem python no PATH")
		}
	}
	repo, remoto := repoComRemoto(t)
	script := filepath.Join(repo, filepath.FromSlash(commit.ScriptGate))
	gravar(t, script, "import json\nprint(json.dumps({'status':'FAIL','summary':{'blockers_count':1,'warnings_count':0},'blockers':[{'type':'secret_leak','file':'x.js'}]}))\nraise SystemExit(1)\n")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-m", "gate falso")
	gravar(t, filepath.Join(repo, "b.txt"), "b")
	var out bytes.Buffer
	err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{Mensagem: "feat: barrado", NoInstalar: true})
	if err == nil || !strings.Contains(err.Error(), "reprovou") {
		t.Fatalf("err=%v out=%s", err, out.String())
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "main"); msg != "base" {
		t.Fatalf("o push não pode sair: %q", msg)
	}
	gravar(t, script, "import json\nprint(json.dumps({'status':'PASS','manifest_sha256':'abcdef1234567890','summary':{'blockers_count':0,'warnings_count':3}}))\n")
	gravar(t, filepath.Join(repo, "c.txt"), "c")
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{Mensagem: "feat: liberado", NoInstalar: true}); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "main"); msg != "feat: liberado" {
		t.Fatalf("o push deve sair: %q", msg)
	}
}
