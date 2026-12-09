package reversa

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type executorCraftFalso struct {
	argsRecebidos []string
	saida         []byte
}

func (f *executorCraftFalso) Disponivel() bool { return true }

func (f *executorCraftFalso) Executar(_ context.Context, args ...string) ([]byte, error) {
	f.argsRecebidos = append([]string(nil), args...)
	return f.saida, nil
}

func TestClassificarAlvoDeterministicoTodasOrigens(t *testing.T) {
	casos := []struct {
		nome     string
		tipo     string
		ref      string
		amostra  []byte
		runtime  bool
		esperado string
	}{
		{"github", OrigemGitHub, "https://github.com/org/app", nil, false, ClasseRepoGitHub},
		{"tauri", OrigemTauri, "C:/apps/tauri.conf.json", nil, false, ClasseTauri},
		{"electron", OrigemElectron, "C:/apps/app.asar", nil, false, ClasseElectron},
		{"android", OrigemAndroid, "C:/apps/meu.apk", nil, false, ClasseAndroidAPK},
		{"ios", OrigemIOS, "C:/apps/meu.ipa", nil, false, ClasseIOSIPA},
		{"imagem", OrigemImagem, "C:/imgs/tela.png", nil, false, ClasseImagemMidia},
		{"web_vendor_lock", OrigemURL, "https://meuapp.lovable.app", nil, false, ClasseWebVendorLock},
		{"bin_go", OrigemBinario, "app.exe", []byte("MZ\x00\xff Go buildinf:"), false, ClasseBinarioGo},
		{"bin_dotnet", OrigemBinario, "lib.dll", []byte("MZ\x00\x00"), false, ClasseBinarioGerenc},
		{"bin_nativo", OrigemBinario, "legacy.exe", []byte("MZ\x00\x00"), true, ClasseBinarioNativo},
		{"pasta", OrigemPasta, "C:/codigo/legado", nil, false, ClasseCodigoFonte},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			got := ClassificarAlvo(tc.tipo, tc.ref, tc.amostra, tc.runtime)
			if got.ClasseAlvo != tc.esperado {
				t.Fatalf("classe = %q, quer %q", got.ClasseAlvo, tc.esperado)
			}
			if len(got.ComandosCraftCLI) == 0 {
				t.Fatalf("esperava comandos craft cli para %s", tc.nome)
			}
		})
	}
}

func TestGatesAntiLazyReversaEAntiLazyCode(t *testing.T) {
	hashValido := strings.Repeat("a", 64)
	envOK := EnvelopeEvidencia{
		Schema:        SchemaEnvelope,
		JobID:         "job-1",
		ClasseAlvo:    ClasseElectron,
		ArquivosTotal: 1,
		ArquivosLidos: 1,
		Inventario:    []ArquivoInventario{{Caminho: "app.asar", Tamanho: 10, SHA256: hashValido}},
		Funcionalidades: []Funcionalidade{{
			EvidenceID: "ev-001",
			Tipo:       "rota",
			Nome:       "Login local",
			OrigemRef:  "app.asar:main.js",
			Confianca:  ConfiancaObservacao,
		}},
	}
	if err := ValidarEnvelopeEstrito(envOK); err != nil {
		t.Fatalf("envelope valido falhou: %v", err)
	}

	envParcial := envOK
	envParcial.ArquivosTotal = 2
	if err := ValidarEnvelopeEstrito(envParcial); err == nil {
		t.Fatal("leitura parcial deveria falhar no Gate 2")
	}

	pm := ConstruirMatrizParidade(envOK)
	pm.AprovadoPor = "auditor"
	if err := ValidarMatrizParidadeEstrita(pm); err == nil {
		t.Fatal("item pendente deveria falhar no Gate 3")
	}

	pm.Itens[0].Status = ParidadeProprietario
	pm.Itens[0].DestinoProprietario = "implementacao placeholder futura"
	pm.Itens[0].ProvaTesteRef = "TestLogin"
	if err := ValidarMatrizParidadeEstrita(pm); err == nil {
		t.Fatal("termo de casca deveria falhar no Gate 3")
	}

	pm.Itens[0].DestinoProprietario = "internal/auth/login.go"
	pm.Itens[0].ProvaTesteRef = ""
	if err := ValidarMatrizParidadeEstrita(pm); err == nil {
		t.Fatal("ausencia de prova_teste_ref deveria falhar no Gate 3")
	}

	pm.Itens[0].ProvaTesteRef = "internal/auth/login_test.go:TestLogin"
	if err := ValidarMatrizParidadeEstrita(pm); err != nil {
		t.Fatalf("matriz valida falhou: %v", err)
	}
}

func TestExecutarExtracaoDeterministicaComCraftFalso(t *testing.T) {
	alvoDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(alvoDir, "index.js"), []byte("console.log('ok')"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(alvoDir, "package.json"), []byte(`{"name":"legado"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	saida := t.TempDir()
	falso := &executorCraftFalso{saida: []byte(`{"status":"ok","tools":323}`)}

	res, err := ExecutarExtracaoDeterministica(context.Background(), falso, saida, PedidoReversa{
		Schema:            SchemaPedido,
		JobID:             "rev-01",
		TipoOrigem:        OrigemPasta,
		Referencia:        alvoDir,
		SlugAlvo:          "studio-legado",
		BaseLegal:         BaseSoftwareProprio,
		QuebrarVendorLock: true,
	})
	if err != nil {
		t.Fatalf("extracao falhou: %v", err)
	}
	if !res.CraftUtilizado || res.ArquivosLidos != 2 {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	if len(falso.argsRecebidos) < 2 || falso.argsRecebidos[0] != "triage" {
		t.Fatalf("esperava triage no craft cli, obteve %+v", falso.argsRecebidos)
	}
	for _, p := range []string{res.CaminhoInventario, res.CaminhoEnvelope, res.CaminhoParidade, res.CaminhoTriage} {
		if _, stErr := os.Stat(p); stErr != nil {
			t.Fatalf("artefato esperado ausente %s: %v", p, stErr)
		}
	}
}
