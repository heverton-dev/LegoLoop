package cli

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

func TestArgsDoArchitectAprovaEmLoteSoQuandoOOperadorPediu(t *testing.T) {
	app := studioapps.AppHarness{Slug: "agenda", Dir: t.TempDir(), SpecApp: "s.md", Bastao: "b.md", Mestre: "m.md"}
	sem, com := argsDoArchitect(app, "micro", opcoesHarness{}), argsDoArchitect(app, "micro", opcoesHarness{aprovarSpecs: true})
	if slices.Contains(sem, "APROVADO_POR=operador") || slices.Contains(sem, "--yes") {
		t.Fatal("sem o aceite do operador, o n03 não recebe o aprovo")
	}
	if !slices.Contains(com, "APROVADO_POR=operador") {
		t.Fatalf("com o aceite do lote, o architect recebe APROVADO_POR: %v", com)
	}
	if slices.Contains(com, "--yes") {
		t.Fatal("--yes não entra: o architect não tem Stop-Gate")
	}
}

func TestHarnessComRespostaNCancelaSemRodarOArchitect(t *testing.T) {
	_, args := ondaNoDisco(t)
	leitor, escritor, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer leitor.Close()
	if _, err := escritor.WriteString("n\n"); err != nil {
		t.Fatal(err)
	}
	if err := escritor.Close(); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := cmdStudioApps(context.Background(), args, Deps{Stdin: leitor, Stdout: &out, Stderr: &errBuf})
	if code != 0 || !strings.Contains(out.String(), "cancelado") {
		t.Fatalf("n cancela: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}
}

func TestAprovacaoDoLoteComFlagNaoPergunta(t *testing.T) {
	var out, errBuf bytes.Buffer
	aprovar, code := aprovacaoDoLote(Deps{Stdout: &out, Stderr: &errBuf}, true, false)
	if !aprovar || code != 0 || out.Len() != 0 {
		t.Fatalf("flag: aprovar=%v code=%d out=%q", aprovar, code, out.String())
	}
}

func TestAprovacaoDoLotePerguntaUmaVezNoTerminal(t *testing.T) {
	for resposta, quer := range map[string]bool{"s\n": true, "\n": true, "n\n": false} {
		var out bytes.Buffer
		aprovar, code := aprovacaoDoLote(Deps{Stdin: strings.NewReader(resposta), Stdout: &out, Stderr: &bytes.Buffer{}}, false, true)
		if aprovar != quer || code != 0 || !strings.Contains(out.String(), "todos os apps") {
			t.Fatalf("resposta %q: aprovar=%v code=%d out=%q", resposta, aprovar, code, out.String())
		}
	}
}

func TestAprovacaoDoLoteSemTerminalSaiComExit3EOrientaOComando(t *testing.T) {
	var errBuf bytes.Buffer
	_, code := aprovacaoDoLote(Deps{Stdout: &bytes.Buffer{}, Stderr: &errBuf}, false, false)
	msg := errBuf.String()
	if code != 3 || !strings.Contains(msg, "no seu terminal") || !strings.Contains(msg, "--aprovar-specs") {
		t.Fatalf("sem terminal: code=%d err=%s", code, msg)
	}
}

func TestHarnessRealSemTerminalSaiComExit3(t *testing.T) {
	_, args := ondaNoDisco(t)
	var errBuf bytes.Buffer
	code := cmdStudioApps(context.Background(), args, Deps{Stdin: strings.NewReader(""), Stdout: &bytes.Buffer{}, Stderr: &errBuf})
	if code != 3 || !strings.Contains(errBuf.String(), "studio-apps harness") {
		t.Fatalf("harness sem terminal: code=%d err=%s", code, errBuf.String())
	}
}

func TestPromptDoStopGateDizOndeDigitar(t *testing.T) {
	var out bytes.Buffer
	tp := &terminalPrompter{reader: bufio.NewReader(strings.NewReader("s\n")), out: &out}
	if ok, err := tp.Prompt("especificacao.md pronto. Aprovar?"); err != nil || !ok {
		t.Fatalf("prompt: %v %v", ok, err)
	}
	if !strings.Contains(out.String(), "digite S e Enter neste terminal") {
		t.Fatalf("o aviso deve dizer onde digitar: %q", out.String())
	}
}

func TestStdinPodePerguntarAceitaPipeDoGitBashERecusaNuloEArquivo(t *testing.T) {
	leitor, escritor, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer leitor.Close()
	defer escritor.Close()
	if !stdinPodePerguntar(leitor) {
		t.Fatal("pipe (mintty do Git Bash) deve poder perguntar")
	}
	nulo, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer nulo.Close()
	comum, err := os.Open(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	defer comum.Close()
	if !stdinPodePerguntar(nulo) {
		t.Fatal("dispositivo de caractere (console) pergunta; o NUL cai no exit 3 pelo EOF")
	}
	if stdinPodePerguntar(comum) || stdinPodePerguntar(strings.NewReader("")) || stdinPodePerguntar(nil) {
		t.Fatal("nulo, arquivo comum, leitor em memoria e nil nao perguntam")
	}
}

func TestAprovacaoDoLoteComEntradaFechadaSaiComExit3(t *testing.T) {
	var errBuf bytes.Buffer
	_, code := aprovacaoDoLote(Deps{Stdin: strings.NewReader(""), Stdout: &bytes.Buffer{}, Stderr: &errBuf}, false, true)
	if code != 3 || !strings.Contains(errBuf.String(), "no seu terminal") {
		t.Fatalf("EOF sem resposta: code=%d err=%s", code, errBuf.String())
	}
}

func TestPromptDoStopGateOrientaOAgenteSemTeclado(t *testing.T) {
	var out bytes.Buffer
	tp := &terminalPrompter{reader: bufio.NewReader(strings.NewReader("s\n")), out: &out}
	if _, err := tp.Prompt("especificacao.md pronto. Aprovar?"); err != nil {
		t.Fatal(err)
	}
	for _, quer := range []string{"Agente sem teclado", "no chat", "--yes"} {
		if !strings.Contains(out.String(), quer) {
			t.Fatalf("o aviso ao agente deve citar %q: %q", quer, out.String())
		}
	}
}

func TestPromptDoStopGateNaoAprovaQuandoAEntradaFechaSemResposta(t *testing.T) {
	var out bytes.Buffer
	tp := &terminalPrompter{reader: bufio.NewReader(strings.NewReader("")), out: &out}
	ok, err := tp.Prompt("especificacao.md pronto. Aprovar?")
	if ok || err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Fatalf("EOF sem resposta nunca aprova: ok=%v err=%v", ok, err)
	}
}

func TestPerguntaDoLoteOrientaOAgenteSemTeclado(t *testing.T) {
	var out bytes.Buffer
	_, _ = aprovacaoDoLote(Deps{Stdin: strings.NewReader("s\n"), Stdout: &out, Stderr: &bytes.Buffer{}}, false, true)
	for _, quer := range []string{"Agente sem teclado", "no chat", "--aprovar-specs"} {
		if !strings.Contains(out.String(), quer) {
			t.Fatalf("a pergunta deve citar %q: %q", quer, out.String())
		}
	}
}
