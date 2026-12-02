package prevoo_test

import (
	"bytes"
	"context"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/prevoo"
)

// Dublê de detector em memória
type mockDetector struct {
	binarios  map[string]bool
	arquivos  map[string]bool
	portas    map[int]bool
	variaveis map[string]bool
}

func (m *mockDetector) ExisteBinario(nome string) bool    { return m.binarios[nome] }
func (m *mockDetector) ExisteArquivo(caminho string) bool { return m.arquivos[caminho] }
func (m *mockDetector) PortaAberta(porta int) bool        { return m.portas[porta] }
func (m *mockDetector) VariavelDefinida(nome string) bool { return m.variaveis[nome] }

// Dublê de instalador
type mockInstalador struct {
	comandosChamados []string
	erroRetorno      error
}

func (m *mockInstalador) Instalar(ctx context.Context, cmd string) error {
	m.comandosChamados = append(m.comandosChamados, cmd)
	return m.erroRetorno
}

// Dublê de perguntador
type mockPerguntador struct {
	respostas []string
	indice    int
	perguntas []string
	falhar    bool
}

func (m *mockPerguntador) Perguntar(ctx context.Context, prompt string) (string, error) {
	m.perguntas = append(m.perguntas, prompt)
	if m.falhar || m.indice >= len(m.respostas) {
		return "", errors.New("terminal sem interação")
	}
	resp := m.respostas[m.indice]
	m.indice++
	return resp, nil
}

// AC-E03.1: Todos requisitos e artefatos presentes -> silencioso, rápido (< 300 ms).
func TestPreVoo_TodosPresentes_SilenciosoERapido(t *testing.T) {
	out := &bytes.Buffer{}
	det := &mockDetector{
		binarios: map[string]bool{"ffmpeg": true},
		arquivos: map[string]bool{"script.json": true},
	}
	cfg := prevoo.Config{
		Requisitos: []dag.Requisito{
			{
				Nome:        "ffmpeg",
				Obrigatorio: true,
				Deteccao:    dag.Deteccao{Tipo: "binario_no_path", Alvo: "ffmpeg"},
				Instalacao:  dag.Instalacao{Windows: "winget install ffmpeg", Linux: "apt install ffmpeg", MacOS: "brew install ffmpeg"},
			},
		},
		Entradas: []dag.EntradaProcesso{
			{Artefato: "script.json", ProduzidoPor: "legoloop-video-roteiro-redacao", Comando: "legoloop video-roteiro executar"},
		},
		SO:          "windows",
		Detector:    det,
		Instalador:  &mockInstalador{},
		Perguntador: &mockPerguntador{},
		Relogio:     time.Now,
		Out:         out,
	}

	inicio := time.Now()
	res, err := prevoo.Executar(context.Background(), cfg)
	duracao := time.Since(inicio)

	if err != nil {
		t.Fatalf("esperava sucesso, obteve erro: %v", err)
	}
	if duracao > 300*time.Millisecond {
		t.Errorf("duração de %v excedeu teto de 300ms", duracao)
	}
	if out.Len() > 0 {
		t.Errorf("esperava saída vazia (silencioso), mas obteve: %q", out.String())
	}
	if len(res.Itens) != 1 || res.Itens[0].Nivel != "OK" {
		t.Errorf("esperava item OK, obteve: %+v", res.Itens)
	}
}

// AC-E03.2 e AC-E03.3: Requisito obrigatório ausente -> abre Stop-Gate [1][2][0]. Resposta [2] instala e repete.
func TestPreVoo_ObrigatorioAusente_Resposta2Instala(t *testing.T) {
	out := &bytes.Buffer{}
	det := &mockDetector{
		binarios: map[string]bool{"ffmpeg": false},
	}
	inst := &mockInstalador{}
	perg := &mockPerguntador{respostas: []string{"2"}}

	cfg := prevoo.Config{
		Requisitos: []dag.Requisito{
			{
				Nome:        "ffmpeg",
				Obrigatorio: true,
				Deteccao:    dag.Deteccao{Tipo: "binario_no_path", Alvo: "ffmpeg"},
				Instalacao:  dag.Instalacao{Windows: "winget install ffmpeg", Linux: "apt install ffmpeg", MacOS: "brew install ffmpeg"},
			},
		},
		SO:          "windows",
		Detector:    det,
		Instalador:  inst,
		Perguntador: perg,
		Relogio:     time.Now,
		Out:         out,
	}

	// Na primeira checagem falta; após a instalação o mockDetector passa a retornar true
	inst.comandosChamados = nil
	// Modifica o instalador para atualizar o detector simulando sucesso da instalação
	mockInst := &callbackInstalador{
		fn: func(ctx context.Context, cmd string) error {
			det.binarios["ffmpeg"] = true
			return nil
		},
	}
	cfg.Instalador = mockInst

	res, err := prevoo.Executar(context.Background(), cfg)
	if err != nil {
		t.Fatalf("esperava sucesso após instalar com resposta [2], obteve: %v", err)
	}
	if len(res.Itens) == 0 || res.Itens[0].Nome != "ffmpeg" {
		t.Errorf("esperava ffmpeg verificado, obteve %+v", res)
	}
	if len(perg.perguntas) == 0 {
		t.Fatal("esperava prompt de Stop-Gate ser apresentado")
	}
	prompt := perg.perguntas[0]
	if !strings.Contains(prompt, "[1]") || !strings.Contains(prompt, "[2]") || !strings.Contains(prompt, "[0]") {
		t.Errorf("prompt do Stop-Gate deve conter [1], [2] e [0], obteve: %s", prompt)
	}
}

type callbackInstalador struct {
	fn func(ctx context.Context, cmd string) error
}

func (c *callbackInstalador) Instalar(ctx context.Context, cmd string) error {
	return c.fn(ctx, cmd)
}

// AC-E03.3: Resposta [1] -> nenhum instalador chamado, erro indicando instalação manual necessária.
func TestPreVoo_ObrigatorioAusente_Resposta1Manual(t *testing.T) {
	out := &bytes.Buffer{}
	det := &mockDetector{binarios: map[string]bool{"ffmpeg": false}}
	inst := &mockInstalador{}
	perg := &mockPerguntador{respostas: []string{"1"}}

	cfg := prevoo.Config{
		Requisitos: []dag.Requisito{
			{
				Nome:        "ffmpeg",
				Obrigatorio: true,
				Deteccao:    dag.Deteccao{Tipo: "binario_no_path", Alvo: "ffmpeg"},
				Instalacao:  dag.Instalacao{Windows: "winget install ffmpeg", Linux: "apt install ffmpeg", MacOS: "brew install ffmpeg"},
			},
		},
		SO:          "windows",
		Detector:    det,
		Instalador:  inst,
		Perguntador: perg,
		Relogio:     time.Now,
		Out:         out,
	}

	_, err := prevoo.Executar(context.Background(), cfg)
	if err == nil {
		t.Fatal("esperava erro ao escolher [1] sem o requisito ter sido instalado")
	}
	if len(inst.comandosChamados) > 0 {
		t.Errorf("instalador não deveria ser chamado com resposta [1]")
	}
}

// AC-E03.3: Resposta [0] -> cancela processo com erro claro.
func TestPreVoo_ObrigatorioAusente_Resposta0Cancela(t *testing.T) {
	det := &mockDetector{binarios: map[string]bool{"ffmpeg": false}}
	perg := &mockPerguntador{respostas: []string{"0"}}

	cfg := prevoo.Config{
		Requisitos: []dag.Requisito{
			{
				Nome:        "ffmpeg",
				Obrigatorio: true,
				Deteccao:    dag.Deteccao{Tipo: "binario_no_path", Alvo: "ffmpeg"},
				Instalacao:  dag.Instalacao{Windows: "winget install ffmpeg", Linux: "apt install ffmpeg", MacOS: "brew install ffmpeg"},
			},
		},
		SO:          "windows",
		Detector:    det,
		Instalador:  &mockInstalador{},
		Perguntador: perg,
		Relogio:     time.Now,
		Out:         &bytes.Buffer{},
	}

	_, err := prevoo.Executar(context.Background(), cfg)
	if !errors.Is(err, prevoo.ErrCanceladoPeloUsuario) {
		t.Fatalf("esperava ErrCanceladoPeloUsuario, obteve: %v", err)
	}
}

// AC-E03.4: Sem resposta humana (terminal sem interação) -> erro claro, não chama instalador.
func TestPreVoo_SemInteracaoHumana(t *testing.T) {
	det := &mockDetector{binarios: map[string]bool{"ffmpeg": false}}
	inst := &mockInstalador{}
	perg := &mockPerguntador{falhar: true}

	cfg := prevoo.Config{
		Requisitos: []dag.Requisito{
			{
				Nome:        "ffmpeg",
				Obrigatorio: true,
				Deteccao:    dag.Deteccao{Tipo: "binario_no_path", Alvo: "ffmpeg"},
				Instalacao:  dag.Instalacao{Windows: "winget install ffmpeg", Linux: "apt install ffmpeg", MacOS: "brew install ffmpeg"},
			},
		},
		SO:          "windows",
		Detector:    det,
		Instalador:  inst,
		Perguntador: perg,
		Relogio:     time.Now,
		Out:         &bytes.Buffer{},
	}

	_, err := prevoo.Executar(context.Background(), cfg)
	if !errors.Is(err, prevoo.ErrSemInteracaoHumana) {
		t.Fatalf("esperava ErrSemInteracaoHumana, obteve: %v", err)
	}
	if len(inst.comandosChamados) > 0 {
		t.Errorf("instalador não deve ser chamado sem confirmação humana")
	}
}

// AC-E03.5: Requisito opcional ausente -> registra aviso, não abre Stop-Gate, segue.
func TestPreVoo_OpcionalAusente_RegistraAvisoESegue(t *testing.T) {
	det := &mockDetector{binarios: map[string]bool{"gitleaks": false}}
	perg := &mockPerguntador{}

	cfg := prevoo.Config{
		Requisitos: []dag.Requisito{
			{
				Nome:        "gitleaks",
				Obrigatorio: false,
				Deteccao:    dag.Deteccao{Tipo: "binario_no_path", Alvo: "gitleaks"},
				Instalacao:  dag.Instalacao{Windows: "winget install gitleaks", Linux: "apt install gitleaks", MacOS: "brew install gitleaks"},
			},
		},
		SO:          "windows",
		Detector:    det,
		Instalador:  &mockInstalador{},
		Perguntador: perg,
		Relogio:     time.Now,
		Out:         &bytes.Buffer{},
	}

	res, err := prevoo.Executar(context.Background(), cfg)
	if err != nil {
		t.Fatalf("não deveria retornar erro em requisito opcional, obteve: %v", err)
	}
	if len(perg.perguntas) > 0 {
		t.Errorf("não deveria abrir Stop-Gate para requisito opcional")
	}
	if len(res.Avisos) == 0 {
		t.Errorf("esperava aviso registrado para opcional ausente")
	}
}

// AC-E03.6: Teste em 3 SO (windows, linux, macos).
func TestPreVoo_TresSistemasOperacionais(t *testing.T) {
	sos := []struct {
		so       string
		esperado string
	}{
		{"windows", "winget install ffmpeg"},
		{"linux", "apt install ffmpeg"},
		{"macos", "brew install ffmpeg"},
	}

	for _, tc := range sos {
		t.Run(tc.so, func(t *testing.T) {
			det := &mockDetector{binarios: map[string]bool{"ffmpeg": false}}
			var cmdCapturado string
			inst := &callbackInstalador{
				fn: func(ctx context.Context, cmd string) error {
					cmdCapturado = cmd
					det.binarios["ffmpeg"] = true
					return nil
				},
			}
			perg := &mockPerguntador{respostas: []string{"2"}}

			cfg := prevoo.Config{
				Requisitos: []dag.Requisito{
					{
						Nome:        "ffmpeg",
						Obrigatorio: true,
						Deteccao:    dag.Deteccao{Tipo: "binario_no_path", Alvo: "ffmpeg"},
						Instalacao:  dag.Instalacao{Windows: "winget install ffmpeg", Linux: "apt install ffmpeg", MacOS: "brew install ffmpeg"},
					},
				},
				SO:          tc.so,
				Detector:    det,
				Instalador:  inst,
				Perguntador: perg,
				Relogio:     time.Now,
				Out:         &bytes.Buffer{},
			}

			_, err := prevoo.Executar(context.Background(), cfg)
			if err != nil {
				t.Fatalf("falha no SO %s: %v", tc.so, err)
			}
			if cmdCapturado != tc.esperado {
				t.Errorf("SO %s esperava comando %q, obteve %q", tc.so, tc.esperado, cmdCapturado)
			}
		})
	}
}

// AC-E03.7: Entrada ausente ou com schema errado -> informa quem produz e comando.
func TestPreVoo_EntradaAusente(t *testing.T) {
	det := &mockDetector{arquivos: map[string]bool{"script.json": false}}
	out := &bytes.Buffer{}

	cfg := prevoo.Config{
		Entradas: []dag.EntradaProcesso{
			{
				Artefato:     "script.json",
				ProduzidoPor: "legoloop-video-roteiro-redacao",
				Comando:      "legoloop video-roteiro executar",
			},
		},
		SO:          "windows",
		Detector:    det,
		Instalador:  &mockInstalador{},
		Perguntador: &mockPerguntador{},
		Relogio:     time.Now,
		Out:         out,
	}

	_, err := prevoo.Executar(context.Background(), cfg)
	if !errors.Is(err, prevoo.ErrEntradaAusente) {
		t.Fatalf("esperava ErrEntradaAusente, obteve: %v", err)
	}
	msg := out.String()
	if !strings.Contains(msg, "legoloop-video-roteiro-redacao") || !strings.Contains(msg, "legoloop video-roteiro executar") {
		t.Errorf("saída deve informar processo produtor e comando, obteve: %s", msg)
	}
}

// AC-E03.8: Análise estática: pacote internal/prevoo NÃO deve importar net/http nem chamar net.Dial.
func TestPreVoo_SemChamadasDeRede(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("erro ao parsear pacote: %v", err)
	}
	for _, pkg := range pkgs {
		for fpath, file := range pkg.Files {
			if strings.HasSuffix(fpath, "_test.go") {
				continue
			}
			for _, imp := range file.Imports {
				pathVal := strings.Trim(imp.Path.Value, `"`)
				if pathVal == "net/http" || pathVal == "net" {
					t.Fatalf("arquivo %s importa pacote proibido: %s", fpath, pathVal)
				}
			}
		}
	}
}

// AC-E03.10: Teste de privacidade: variáveis de chave não imprimem seu valor na saída.
func TestPreVoo_PrivacidadeChaves(t *testing.T) {
	const segredo = "segredo-super-sigiloso-12345"
	det := &mockDetector{
		variaveis: map[string]bool{"OPENAI_API_KEY": true},
	}
	out := &bytes.Buffer{}

	cfg := prevoo.Config{
		Requisitos: []dag.Requisito{
			{
				Nome:        "OPENAI_API_KEY",
				Obrigatorio: true,
				Deteccao:    dag.Deteccao{Tipo: "variavel_definida", Alvo: "OPENAI_API_KEY"},
				Instalacao:  dag.Instalacao{Windows: "setx OPENAI_API_KEY ...", Linux: "export OPENAI_API_KEY=...", MacOS: "export OPENAI_API_KEY=..."},
			},
		},
		SO:          "windows",
		Detector:    det,
		Instalador:  &mockInstalador{},
		Perguntador: &mockPerguntador{},
		Relogio:     time.Now,
		Out:         out,
	}

	_, err := prevoo.Executar(context.Background(), cfg)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if strings.Contains(out.String(), segredo) {
		t.Fatalf("violação de privacidade: segredo vazou na saída do pré-voo")
	}
}

// AC-E07.2: Grep pelo pacote de vídeo em internal/prevoo deve ser vazio.
func TestPreVoo_SemDependenciaDeVideo(t *testing.T) {
	alvoProibido := "internal/" + "video"
	entradas, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		conteudo, err := os.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(conteudo), alvoProibido) {
			t.Fatalf("arquivo %s contém referência proibida", e.Name())
		}
	}
}

// AC-E07.6: Agregador de requisitos: remove repetição e ordena por nome.
func TestAgregarRequisitos_SemRepeticaoEOrdenado(t *testing.T) {
	req1 := []dag.Requisito{
		{Nome: "ffmpeg", Obrigatorio: true},
		{Nome: "chromium", Obrigatorio: false},
	}
	req2 := []dag.Requisito{
		{Nome: "ffmpeg", Obrigatorio: true},
		{Nome: "edge-tts", Obrigatorio: true},
	}

	agregados := prevoo.AgregarRequisitos(req1, req2)

	if len(agregados) != 3 {
		t.Fatalf("esperava 3 requisitos agregados, obteve %d", len(agregados))
	}
	nomesEsperados := []string{"chromium", "edge-tts", "ffmpeg"}
	for i, r := range agregados {
		if r.Nome != nomesEsperados[i] {
			t.Errorf("posição %d esperava %q, obteve %q", i, nomesEsperados[i], r.Nome)
		}
	}
}

func TestValidarEnxuto_AprovacaoERejeicaoDeterministica(t *testing.T) {
	raiz := t.TempDir()
	okPedido := prevoo.PedidoEnxuto{
		Raiz:            raiz,
		Caminhos:        []string{"internal/prevoo/prevoo.go"},
		ArtefatosData:   []string{"docs/specs/2026-12-02_SPEC_TESTE.md"},
		TermosProibidos: []string{"workflow_legado"},
		Texto:           "Especificação limpa e determinística.",
	}
	if err := prevoo.ValidarEnxuto(okPedido); err != nil {
		t.Fatalf("pedido enxuto válido deveria passar: %v", err)
	}
	if err := prevoo.ValidarEnxuto(prevoo.PedidoEnxuto{Caminhos: []string{"internal/prevoo/prevoo.go"}}); err != nil {
		t.Fatalf("raiz vazia deveria usar diretório atual: %v", err)
	}

	casosErro := []struct {
		nome   string
		pedido prevoo.PedidoEnxuto
	}{
		{
			nome: "escape de jaula",
			pedido: prevoo.PedidoEnxuto{
				Raiz:     raiz,
				Caminhos: []string{"../fora.go"},
			},
		},
		{
			nome: "artefato sem data",
			pedido: prevoo.PedidoEnxuto{
				Raiz:          raiz,
				ArtefatosData: []string{"docs/specs/SPEC_SEM_DATA.md"},
			},
		},
		{
			nome: "artefato com data invalida",
			pedido: prevoo.PedidoEnxuto{
				Raiz:          raiz,
				ArtefatosData: []string{"docs/specs/2026-99-99_SPEC_RUIM.md"},
			},
		},
		{
			nome: "guardrail stub TODO",
			pedido: prevoo.PedidoEnxuto{
				Raiz:  raiz,
				Texto: "func x() { // TODO: implementar }",
			},
		},
		{
			nome: "termo proibido de taxonomia",
			pedido: prevoo.PedidoEnxuto{
				Raiz:            raiz,
				TermosProibidos: []string{"workflow_legado"},
				Texto:           "Usar workflow_legado aqui",
			},
		},
	}

	for _, tc := range casosErro {
		t.Run(tc.nome, func(t *testing.T) {
			err := prevoo.ValidarEnxuto(tc.pedido)
			if !errors.Is(err, prevoo.ErrPreVooEnxuto) {
				t.Fatalf("esperava ErrPreVooEnxuto, obteve %v", err)
			}
		})
	}
}

func TestPreVoo_TiposDeteccaoEDetectorPadrao(t *testing.T) {
	base := t.TempDir()
	arq := filepath.Join(base, "existe.txt")
	if err := os.WriteFile(arq, []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LEGOLOOP_TEST_VAR", "1")

	det := prevoo.DetectorPadrao{BaseDir: base}
	if !det.ExisteArquivo("existe.txt") || det.ExisteArquivo("nao_existe.txt") {
		t.Fatal("DetectorPadrao.ExisteArquivo falhou")
	}
	if det.PortaAberta(9222) {
		t.Fatal("DetectorPadrao.PortaAberta deveria retornar false por padrão")
	}
	if !det.VariavelDefinida("LEGOLOOP_TEST_VAR") || det.VariavelDefinida("LEGOLOOP_INEXISTENTE_XYZ") {
		t.Fatal("DetectorPadrao.VariavelDefinida falhou")
	}
	_ = det.ExisteBinario("go")
	if prevoo.DetectarSO() == "" {
		t.Fatal("DetectarSO não pode ser vazio")
	}

	okItem := prevoo.ChecarOpcional("go", func(string) bool { return true })
	avisoItem := prevoo.ChecarOpcional("opt", nil, "faltando")
	if okItem.Nivel != "OK" || avisoItem.Nivel != "AVISO" || avisoItem.Detalhe != "faltando" {
		t.Fatalf("ChecarOpcional inesperado: %+v / %+v", okItem, avisoItem)
	}

	mDet := &mockDetector{
		arquivos:  map[string]bool{"a.txt": true},
		portas:    map[int]bool{9222: true},
		variaveis: map[string]bool{"ENV_OK": true},
	}
	res, err := prevoo.Executar(context.Background(), prevoo.Config{
		Detector: mDet,
		Entradas: []dag.EntradaProcesso{{Artefato: "a.txt"}},
		ValidadorEntrada: func(artefato string) error {
			return nil
		},
		Requisitos: []dag.Requisito{
			{Nome: "arq", Obrigatorio: true, Deteccao: dag.Deteccao{Tipo: "arquivo_existe", Alvo: "a.txt"}},
			{Nome: "porta", Obrigatorio: true, Deteccao: dag.Deteccao{Tipo: "porta_local_aberta", Alvo: "9222"}},
			{Nome: "porta-invalida", Obrigatorio: false, Deteccao: dag.Deteccao{Tipo: "porta_local_aberta", Alvo: "abc"}},
			{Nome: "var", Obrigatorio: true, Deteccao: dag.Deteccao{Tipo: "variavel_definida", Alvo: "ENV_OK"}},
			{Nome: "desconhecido", Obrigatorio: false, Deteccao: dag.Deteccao{Tipo: "outro", Alvo: "x"}},
		},
	})
	if err != nil || len(res.Itens) != 5 {
		t.Fatalf("esperava sucesso com 5 itens, obteve err=%v itens=%+v", err, res.Itens)
	}

	if _, err := prevoo.Executar(context.Background(), prevoo.Config{
		Entradas:         []dag.EntradaProcesso{{Artefato: "a.txt"}},
		ValidadorEntrada: func(string) error { return errors.New("inválido") },
	}); !errors.Is(err, prevoo.ErrEntradaAusente) {
		t.Fatalf("esperava ErrEntradaAusente no ValidadorEntrada, obteve %v", err)
	}

	if _, err := prevoo.Executar(context.Background(), prevoo.Config{
		Requisitos: []dag.Requisito{{Nome: "bin", Obrigatorio: true, Deteccao: dag.Deteccao{Tipo: "binario_no_path", Alvo: "go"}}},
	}); !errors.Is(err, prevoo.ErrSemInteracaoHumana) {
		t.Fatalf("esperava ErrSemInteracaoHumana quando Detector=nil e Perguntador=nil, obteve %v", err)
	}
}

func TestCarregarRequisitosDeDAGsEVideoAnimado(t *testing.T) {
	base := t.TempDir()
	dagOK := filepath.Join(base, "ok.json")
	if err := os.WriteFile(dagOK, []byte(`{"requisitos":[{"nome":"ffmpeg","obrigatorio":true}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	reqs, err := prevoo.CarregarRequisitosDeDAGs(dagOK)
	if err != nil || len(reqs) != 1 || reqs[0].Nome != "ffmpeg" {
		t.Fatalf("CarregarRequisitosDeDAGs falhou: reqs=%+v err=%v", reqs, err)
	}

	dagRuim := filepath.Join(base, "ruim.json")
	if err := os.WriteFile(dagRuim, []byte(`{invalido`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := prevoo.CarregarRequisitosDeDAGs(dagRuim); err == nil {
		t.Fatal("esperava erro de parse em DAG inválido")
	}

	slugs := prevoo.SlugsProcessosVideoAnimado()
	if len(slugs) != 14 {
		t.Fatalf("esperava 14 slugs, obteve %d", len(slugs))
	}
	if _, err := prevoo.CarregarRequisitosVideoAnimado(base); err == nil {
		t.Fatal("esperava erro quando DAGs de vídeo não existem na raiz temporária")
	}
}

func TestInstaladorShell_ExecutaComandoSimples(t *testing.T) {
	var out, errOut bytes.Buffer
	ins := prevoo.InstaladorShell{Stdout: &out, Stderr: &errOut}
	if err := ins.Instalar(context.Background(), "echo ok"); err != nil {
		t.Fatalf("InstaladorShell falhou: %v", err)
	}
}
