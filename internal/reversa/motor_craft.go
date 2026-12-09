package reversa

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// ExecutorCraft abstrai a chamada determinística ao craft-anything-cli.exe (zero LLM).
type ExecutorCraft interface {
	Disponivel() bool
	Executar(ctx context.Context, args ...string) ([]byte, error)
}

// CraftCLIRunner executa o binário local craft-anything-cli.exe com --deep --json.
type CraftCLIRunner struct {
	Binario string
}

// LocalizarCraftCLI descobre o binário craft-anything-cli.exe instalado na máquina.
func LocalizarCraftCLI() string {
	if env := strings.TrimSpace(os.Getenv("CRAFT_ANYTHING_CLI")); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env
		}
	}
	if p, err := exec.LookPath("craft-anything-cli.exe"); err == nil {
		return p
	}
	if p, err := exec.LookPath("craft-anything-cli"); err == nil {
		return p
	}
	padrao := filepath.Join("C:\\Program Files", "Craft Anything", "craft-anything-cli.exe")
	if _, err := os.Stat(padrao); err == nil {
		return padrao
	}
	return ""
}

// NovoCraftCLIRunner instancia o executor apontando para o binário descoberto.
func NovoCraftCLIRunner() *CraftCLIRunner {
	return &CraftCLIRunner{Binario: LocalizarCraftCLI()}
}

func (c *CraftCLIRunner) Disponivel() bool {
	return c != nil && strings.TrimSpace(c.Binario) != ""
}

func (c *CraftCLIRunner) Executar(ctx context.Context, args ...string) ([]byte, error) {
	if !c.Disponivel() {
		return nil, fmt.Errorf("craft-anything-cli não localizado")
	}
	completos := append([]string{"--deep", "--json"}, args...)
	cmd := exec.CommandContext(ctx, c.Binario, completos...)
	return cmd.CombinedOutput()
}

// ResultadoExtracao resume os artefatos gravados pela extração determinística.
type ResultadoExtracao struct {
	Classificacao     Classificacao `json:"classificacao"`
	CraftUtilizado    bool          `json:"craft_utilizado"`
	CaminhoInventario string        `json:"caminho_inventario"`
	CaminhoEnvelope   string        `json:"caminho_envelope"`
	CaminhoParidade   string        `json:"caminho_paridade"`
	CaminhoTriage     string        `json:"caminho_triage,omitempty"`
	ArquivosLidos     int           `json:"arquivos_lidos"`
}

// ExecutarExtracaoDeterministica roda o Gate 1, inventaria 100% dos arquivos locais e aciona o Craft CLI.
func ExecutarExtracaoDeterministica(ctx context.Context, execCraft ExecutorCraft, dirSaida string, pedido PedidoReversa) (ResultadoExtracao, error) {
	if err := ValidarPedido(pedido); err != nil {
		return ResultadoExtracao{}, err
	}
	if err := os.MkdirAll(dirSaida, 0o755); err != nil {
		return ResultadoExtracao{}, err
	}
	clas := ClassificarAlvo(pedido.TipoOrigem, pedido.Referencia, lerAmostraAlvo(pedido.Referencia), pedido.PermitirRuntime)
	inv, err := coletarInventarioLocal(pedido.Referencia)
	if err != nil {
		return ResultadoExtracao{}, err
	}
	triagePath, craftUsado := executarTriageCraft(ctx, execCraft, pedido.Referencia, dirSaida)
	env := montarEnvelopeInicial(pedido, clas, inv)
	invPath, envPath, pmPath, err := gravarArtefatosExtracao(dirSaida, inv, env)
	if err != nil {
		return ResultadoExtracao{}, err
	}
	return ResultadoExtracao{
		Classificacao: clas, CraftUtilizado: craftUsado,
		CaminhoInventario: invPath, CaminhoEnvelope: envPath, CaminhoParidade: pmPath,
		CaminhoTriage: triagePath, ArquivosLidos: len(inv),
	}, nil
}

func gravarArtefatosExtracao(dirSaida string, inv []ArquivoInventario, env EnvelopeEvidencia) (string, string, string, error) {
	invPath := filepath.Join(dirSaida, ArquivoInv)
	envPath := filepath.Join(dirSaida, ArquivoEnvelope)
	pmPath := filepath.Join(dirSaida, ArquivoParidade)
	if err := gravarJSON(invPath, inv); err != nil {
		return "", "", "", err
	}
	if err := gravarJSON(envPath, env); err != nil {
		return "", "", "", err
	}
	if err := gravarJSON(pmPath, ConstruirMatrizParidade(env)); err != nil {
		return "", "", "", err
	}
	return invPath, envPath, pmPath, nil
}

func lerAmostraAlvo(ref string) []byte {
	info, err := os.Stat(ref)
	if err != nil || info.IsDir() {
		return nil
	}
	f, err := os.Open(ref)
	if err != nil {
		return nil
	}
	defer f.Close()
	buf := make([]byte, 4096)
	n, _ := f.Read(buf)
	return buf[:n]
}

func coletarInventarioLocal(ref string) ([]ArquivoInventario, error) {
	info, err := os.Stat(ref)
	if err != nil {
		soma := sha256.Sum256([]byte(ref))
		return []ArquivoInventario{{Caminho: ref, Tamanho: 0, SHA256: hex.EncodeToString(soma[:])}}, nil
	}
	if !info.IsDir() {
		h, err := hashArquivo(ref)
		if err != nil {
			return nil, err
		}
		return []ArquivoInventario{{Caminho: filepath.Base(ref), Tamanho: info.Size(), SHA256: h}}, nil
	}
	return varrerDiretorioInventario(ref)
}

func varrerDiretorioInventario(ref string) ([]ArquivoInventario, error) {
	var inv []ArquivoInventario
	err := filepath.WalkDir(ref, func(path string, d fs.DirEntry, wErr error) error {
		if wErr != nil {
			return wErr
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		ent, eErr := entradaInventario(ref, path, d)
		if eErr != nil {
			return eErr
		}
		inv = append(inv, ent)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(inv, func(i, j int) bool { return inv[i].Caminho < inv[j].Caminho })
	return inv, nil
}

func entradaInventario(ref, path string, d fs.DirEntry) (ArquivoInventario, error) {
	rel, err := filepath.Rel(ref, path)
	if err != nil {
		return ArquivoInventario{}, err
	}
	h, err := hashArquivo(path)
	if err != nil {
		return ArquivoInventario{}, err
	}
	fi, err := d.Info()
	if err != nil {
		return ArquivoInventario{}, err
	}
	return ArquivoInventario{Caminho: filepath.ToSlash(rel), Tamanho: fi.Size(), SHA256: h}, nil
}

func hashArquivo(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := sha256.Sum256(raw)
	return hex.EncodeToString(s[:]), nil
}

func executarTriageCraft(ctx context.Context, execCraft ExecutorCraft, ref, dirSaida string) (string, bool) {
	if execCraft == nil || !execCraft.Disponivel() {
		return "", false
	}
	out, err := execCraft.Executar(ctx, "triage", ref)
	if err != nil || len(out) == 0 {
		return "", false
	}
	p := filepath.Join(dirSaida, "CRAFT_TRIAGE.json")
	if wErr := os.WriteFile(p, out, 0o644); wErr != nil {
		return "", false
	}
	return p, true
}

func montarEnvelopeInicial(p PedidoReversa, clas Classificacao, inv []ArquivoInventario) EnvelopeEvidencia {
	itens := []Funcionalidade{{
		EvidenceID: "ev-001-alvo",
		Tipo:       "formato",
		Nome:       fmt.Sprintf("Alvo %s classificado como %s", p.SlugAlvo, clas.ClasseAlvo),
		OrigemRef:  p.Referencia,
		Confianca:  ConfiancaObservacao,
	}}
	if p.QuebrarVendorLock {
		itens = append(itens, Funcionalidade{
			EvidenceID: "ev-002-vendor-lock",
			Tipo:       "vendor_lock",
			Nome:       "Remoção integral de dependências proprietárias e vendor-lock",
			OrigemRef:  p.Referencia,
			Confianca:  ConfiancaDerivacao,
		})
	}
	return EnvelopeEvidencia{
		Schema:          SchemaEnvelope,
		JobID:           p.JobID,
		ClasseAlvo:      clas.ClasseAlvo,
		ArquivosTotal:   len(inv),
		ArquivosLidos:   len(inv),
		Inventario:      inv,
		Funcionalidades: itens,
	}
}

func gravarJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}
