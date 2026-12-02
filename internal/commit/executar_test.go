package commit_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/commit"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// repoComRemoto cria um repositório com remoto local e entra nele.
func repoComRemoto(t *testing.T) (repo, remoto string) {
	t.Helper()
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@t.t")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@t.t")
	remoto, repo = t.TempDir(), t.TempDir()
	git(t, remoto, "init", "--bare", "-b", "main")
	git(t, repo, "init", "-b", "main")
	git(t, repo, "remote", "add", "origin", remoto)
	gravar(t, filepath.Join(repo, "a.txt"), "a")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-m", "base")
	git(t, repo, "push", "-u", "origin", "main")
	t.Chdir(repo)
	return repo, remoto
}

func instalacaoFalsa(raiz string, chamadas *int) *commit.Instalacao {
	return &commit.Instalacao{
		Raiz: raiz,
		Construir: func(_ context.Context, _, saida string) error {
			*chamadas++
			return os.WriteFile(saida, []byte("binario-falso"), 0o755)
		},
		Procurar: func(string) (string, error) { return "", os.ErrNotExist },
	}
}

func TestExecutarCommitaEnviaEReconstroi(t *testing.T) {
	repo, remoto := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "cmd", "legoloop", "main.go"), "package main")
	gravar(t, filepath.Join(repo, "b.txt"), "b")
	n := 0
	var out bytes.Buffer
	err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{Mensagem: "feat: teste", Instalacao: instalacaoFalsa(repo, &n)})
	if err != nil || n != 1 {
		t.Fatalf("err=%v construções=%d out=%s", err, n, out.String())
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "main"); msg != "feat: teste" {
		t.Fatalf("o push deve levar o commit ao remoto: %q", msg)
	}
}

func TestExecutarReconstroiMesmoSemAlteracoes(t *testing.T) {
	repo, _ := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "cmd", "legoloop", "main.go"), "package main")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-m", "cmd")
	n := 0
	var out bytes.Buffer
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{Instalacao: instalacaoFalsa(repo, &n)}); err != nil || n != 1 || !strings.Contains(out.String(), "Nenhuma altera") {
		t.Fatalf("err=%v construções=%d out=%s", err, n, out.String())
	}
}

func TestExecutarNoPushNoInstalarEDryRun(t *testing.T) {
	repo, remoto := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "cmd", "legoloop", "main.go"), "package main")
	gravar(t, filepath.Join(repo, "b.txt"), "b")
	n := 0
	var out bytes.Buffer
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{DryRun: true, Instalacao: instalacaoFalsa(repo, &n)}); err != nil || n != 0 || !strings.Contains(out.String(), "dry-run") {
		t.Fatalf("dry-run não muda nada: err=%v n=%d out=%s", err, n, out.String())
	}
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{NoPush: true, NoInstalar: true, Instalacao: instalacaoFalsa(repo, &n)}); err != nil || n != 0 {
		t.Fatalf("no-instalar: err=%v n=%d", err, n)
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "main"); msg != "base" {
		t.Fatalf("no-push não envia: %q", msg)
	}
	if msg := git(t, repo, "log", "-1", "--format=%s"); !strings.HasPrefix(msg, "chore:") {
		t.Fatalf("mensagem automática: %q", msg)
	}
}

func TestExecutarPushFalhoAindaReconstroiEDevolveOErro(t *testing.T) {
	repo, _ := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "cmd", "legoloop", "main.go"), "package main")
	git(t, repo, "remote", "set-url", "origin", filepath.Join(repo, "nao-existe"))
	gravar(t, filepath.Join(repo, "c.txt"), "c")
	n := 0
	err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{Mensagem: "x", Instalacao: instalacaoFalsa(repo, &n)})
	if err == nil || !strings.Contains(err.Error(), "push") || n != 1 {
		t.Fatalf("o push falho não impede o rebuild: err=%v n=%d", err, n)
	}
}

func TestExecutarForaDeRepositorioGitFalha(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{}); err == nil {
		t.Fatal("fora do git deve falhar")
	}
}

func TestExecutarMensagemDeUmArquivo(t *testing.T) {
	repo, _ := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "unico.txt"), "u")
	if err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{NoPush: true, NoInstalar: true}); err != nil {
		t.Fatal(err)
	}
	if msg := git(t, repo, "log", "-1", "--format=%s"); msg != "chore: atualizar unico.txt" {
		t.Fatalf("mensagem: %q", msg)
	}
}

// Achado: o dry-run rodava git add -A e deixava o índice alterado.
func TestExecutarDryRunNaoAlteraOIndice(t *testing.T) {
	repo, _ := repoComRemoto(t)
	gravar(t, filepath.Join(repo, "novo.txt"), "n")
	var out bytes.Buffer
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{DryRun: true, NoInstalar: true}); err != nil {
		t.Fatal(err)
	}
	if staged := git(t, repo, "diff", "--cached", "--name-only"); staged != "" {
		t.Fatalf("o dry-run não pode colocar nada em stage: %q", staged)
	}
	if !strings.Contains(out.String(), "1 arquivos") {
		t.Fatalf("o dry-run deve contar o arquivo novo: %q", out.String())
	}
}

func moduloMinimo(t *testing.T, repo, codigo string) {
	t.Helper()
	gravar(t, filepath.Join(repo, "go.mod"), "module exemplo\n\ngo 1.22\n")
	gravar(t, filepath.Join(repo, "cmd", "legoloop", "main.go"), codigo)
}

// Caminho real: go build de verdade e troca do binário achado num PATH temporário.
func TestExecutarComInstalacaoRealTrocaOBinarioDoPathTemporario(t *testing.T) {
	repo, _ := repoComRemoto(t)
	moduloMinimo(t, repo, "package main\n\nfunc main() {}\n")
	pasta := t.TempDir()
	destino := filepath.Join(pasta, "legoloop.exe")
	gravar(t, destino, "velho")
	t.Setenv("PATH", pasta+string(os.PathListSeparator)+os.Getenv("PATH"))
	var out bytes.Buffer
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{Mensagem: "feat: real"}); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if ler(t, destino+".old") != "velho" || ler(t, destino) == "velho" {
		t.Fatal("o binário do PATH deve ser o novo, com o antigo em .old")
	}
}

func TestExecutarComBuildRealQuebradoDevolveOErro(t *testing.T) {
	repo, _ := repoComRemoto(t)
	moduloMinimo(t, repo, "package main\n\nfunc main() { naoExiste() }\n")
	err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{NoPush: true})
	if err == nil || !strings.Contains(err.Error(), "rebuild falhou") {
		t.Fatalf("err=%v", err)
	}
}

func TestInstalarSemBinarioAnteriorNoDestinoCriaOAtual(t *testing.T) {
	inst, _, destino, _ := cenario(t)
	novo := filepath.Join(filepath.Dir(destino), "outro.exe")
	inst.Procurar = func(string) (string, error) { return novo, nil }
	if err := inst.Executar(context.Background(), &bytes.Buffer{}); err != nil || ler(t, novo) != "novo" {
		t.Fatalf("err=%v", err)
	}
	if _, err := os.Stat(novo + ".old"); err == nil {
		t.Fatal("sem antigo, sem .old")
	}
}

func TestInstalarFalhasDeCopiaEDeLimpeza(t *testing.T) {
	inst, _, _, _ := cenario(t)
	inst.Construir = func(context.Context, string, string) error { return nil } // não grava o binário novo
	if err := inst.Executar(context.Background(), &bytes.Buffer{}); err == nil {
		t.Fatal("sem binário novo a cópia deve falhar")
	}
}

// Achado: o .old anterior pode ser um executável em uso (o Windows não deixa apagar). O antigo vai
// para um nome único e a instalação segue.
func TestInstalarComOldTravadoUsaNomeUnico(t *testing.T) {
	inst, _, destino, _ := cenario(t)
	if err := os.Remove(destino + ".old"); err != nil {
		t.Fatal(err)
	}
	gravar(t, filepath.Join(destino+".old", "dentro.txt"), "x") // .old vira pasta cheia: remover falha
	var out bytes.Buffer
	if err := inst.Executar(context.Background(), &out); err != nil || ler(t, destino) != "novo" {
		t.Fatalf("deve instalar mesmo assim: %v", err)
	}
	achados, err := filepath.Glob(destino + ".old.*")
	if err != nil || len(achados) != 1 || ler(t, achados[0]) != "velho" {
		t.Fatalf("o antigo vai para nome único: %v %v", achados, err)
	}
	if !strings.Contains(out.String(), filepath.Base(achados[0])) {
		t.Fatalf("deve dizer onde ficou o antigo: %q", out.String())
	}
}

func TestExecutarDryRunSemMudancasEPreCommitQueRecusa(t *testing.T) {
	repo, _ := repoComRemoto(t)
	var out bytes.Buffer
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{DryRun: true, NoInstalar: true}); err != nil || !strings.Contains(out.String(), "Nenhuma altera") {
		t.Fatalf("err=%v out=%s", err, out.String())
	}
	gravar(t, filepath.Join(repo, ".git", "hooks", "pre-commit"), "#!/bin/sh\nexit 1\n")
	gravar(t, filepath.Join(repo, "x.txt"), "x")
	if err := commit.Executar(context.Background(), &out, &bytes.Buffer{}, commit.Opcoes{Mensagem: "x", NoInstalar: true}); err == nil || !strings.Contains(err.Error(), "git commit") {
		t.Fatalf("hook recusa o commit: %v", err)
	}
}

func TestExecutarComIndiceTravadoFalhaAoAdicionar(t *testing.T) {
	repo, _ := repoComRemoto(t)
	gravar(t, filepath.Join(repo, ".git", "index.lock"), "")
	gravar(t, filepath.Join(repo, "y.txt"), "y")
	err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{Mensagem: "y", NoInstalar: true})
	if err == nil || !strings.Contains(err.Error(), "stage") {
		t.Fatalf("err=%v", err)
	}
}

func TestExecutarEmBranchSemUpstreamEnviaMesmoAssim(t *testing.T) {
	repo, remoto := repoComRemoto(t)
	git(t, repo, "checkout", "-b", "nova")
	gravar(t, filepath.Join(repo, "z.txt"), "z")
	if err := commit.Executar(context.Background(), &bytes.Buffer{}, &bytes.Buffer{}, commit.Opcoes{Mensagem: "z", NoInstalar: true}); err != nil {
		t.Fatal(err)
	}
	if msg := git(t, remoto, "log", "-1", "--format=%s", "nova"); msg != "z" {
		t.Fatalf("branch nova no remoto: %q", msg)
	}
}

func TestNomeBinarioPorSistema(t *testing.T) {
	if commit.NomeBinarioDe("windows") != "legoloop.exe" || commit.NomeBinarioDe("linux") != "legoloop" {
		t.Fatal("nome do binário por sistema")
	}
}

// Achado: o bin/legoloop.exe pode estar em uso por outro processo e o go build não sobrescreve. O build vai
// para um arquivo temporário e o bin/ é trocado por renomeação, com o antigo guardado em .old.
func TestInstalarConstroiEmTemporarioETrocaOBinDoRepo(t *testing.T) {
	inst, raiz, _, _ := cenario(t)
	bin := filepath.Join(raiz, "bin", "legoloop.exe")
	gravar(t, bin, "bin-velho")
	var recebido string
	construir := inst.Construir
	inst.Construir = func(ctx context.Context, r, saida string) error {
		recebido = saida
		return construir(ctx, r, saida)
	}
	if err := inst.Executar(context.Background(), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if recebido == bin || !strings.HasSuffix(recebido, ".build") {
		t.Fatalf("o build não pode escrever direto no bin/: %q", recebido)
	}
	if ler(t, bin) != "novo" || ler(t, bin+".old") != "bin-velho" {
		t.Fatalf("bin=%q old=%q", ler(t, bin), ler(t, bin+".old"))
	}
	if _, err := os.Stat(recebido); err == nil {
		t.Fatal("o arquivo temporário do build não fica")
	}
}

func TestInstalarCriaABinSeNaoExiste(t *testing.T) {
	inst, raiz, _, _ := cenario(t)
	if err := inst.Executar(context.Background(), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if ler(t, filepath.Join(raiz, "bin", "legoloop.exe")) != "novo" {
		t.Fatal("bin/ novo deve receber o binário")
	}
}

func TestInstalarComBinImpossivelDevolveErroDeRebuild(t *testing.T) {
	inst, raiz, destino, _ := cenario(t)
	gravar(t, filepath.Join(raiz, "bin"), "arquivo no lugar da pasta")
	err := inst.Executar(context.Background(), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "rebuild falhou") || ler(t, destino) != "velho" {
		t.Fatalf("err=%v", err)
	}
}

func TestInstalarComTrocaDoBinImpossivelNaoDeixaTemporario(t *testing.T) {
	inst, raiz, _, _ := cenario(t)
	bin := filepath.Join(raiz, "bin", "legoloop.exe")
	gravar(t, filepath.Join(bin, "dentro.txt"), "x") // o bin vira pasta cheia: a cópia para .novo funciona, o rename falha
	err := inst.Executar(context.Background(), &bytes.Buffer{})
	if err == nil {
		t.Skip("este sistema permite renomear pasta cheia")
	}
	if _, errStat := os.Stat(bin + ".build"); errStat == nil {
		t.Fatal("o temporário do build não fica")
	}
}
