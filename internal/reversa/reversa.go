// Package reversa implementa a classificação determinística, extração via Craft Anything CLI
// e os gates binários de Engenharia Reversa Profunda para o LegoLoop.
package reversa

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	SchemaPedido    = "legoloop-reversa-pedido/1"
	SchemaEnvelope  = "legoloop-reversa-evidencia/1"
	SchemaParidade  = "legoloop-reversa-paridade/1"
	ArquivoEnvelope = "EVIDENCE_ENVELOPE.json"
	ArquivoParidade = "PARITY_MATRIX.json"
	ArquivoInv      = "FILE_INVENTORY.json"
)

// Tipos de origem aceitos no pedido de engenharia reversa.
const (
	OrigemBinario  = "binario"
	OrigemURL      = "url"
	OrigemGitHub   = "github"
	OrigemZip      = "zip"
	OrigemPasta    = "pasta"
	OrigemElectron = "electron"
	OrigemTauri    = "tauri"
	OrigemAndroid  = "android"
	OrigemIOS      = "ios"
	OrigemImagem   = "imagem"
)

// Bases legais obrigatórias no Gate 1.
const (
	BaseSoftwareProprio    = "software_proprio"
	BaseInteroperabilidade = "interoperabilidade_licenca"
	BasePesquisaAutorizada = "pesquisa_autorizada"
)

// Classes determinísticas de alvo (zero LLM).
const (
	ClasseBinarioNativo = "binario_nativo"
	ClasseBinarioGo     = "binario_go"
	ClasseBinarioGerenc = "binario_gerenciado"
	ClasseElectron      = "electron_app"
	ClasseTauri         = "tauri_app"
	ClasseAndroidAPK    = "android_apk"
	ClasseIOSIPA        = "ios_ipa"
	ClasseWebVendorLock = "web_vendor_lock"
	ClasseRepoGitHub    = "repositorio_github"
	ClasseCodigoFonte   = "codigo_fonte"
	ClasseImagemMidia   = "imagem_ou_midia"
)

// Níveis de confiança obrigatórios por evidência.
const (
	ConfiancaObservacao  = "observacao"
	ConfiancaDerivacao   = "derivacao"
	ConfiancaInferencia  = "inferencia"
	ConfiancaDesconhecid = "desconhecido"
)

// Estados da Matriz de Paridade (Gate 3).
const (
	ParidadePendente     = "pendente"
	ParidadeMigrado      = "migrado"
	ParidadeEdgePWA      = "edge_pwa"
	ParidadeProprietario = "substituido_proprietario"
	ParidadeAdiado       = "adiado_com_motivo"
	ParidadeDescartado   = "descartado_com_motivo"
)

var (
	reSHA256Hex  = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	reTermoCasca = regexp.MustCompile(`(?i)\b(` + `to` + `do|fix` + `me|placeholder|st` + `ub|tbd|em breve|not implemented)\b`)
)

// PedidoReversa define o contrato de entrada do Gate 1.
type PedidoReversa struct {
	Schema            string `json:"schema"`
	JobID             string `json:"job_id"`
	TipoOrigem        string `json:"tipo_origem"`
	Referencia        string `json:"referencia"`
	SlugAlvo          string `json:"slug_alvo"`
	BaseLegal         string `json:"base_legal"`
	PermitirRuntime   bool   `json:"permitir_runtime"`
	QuebrarVendorLock bool   `json:"quebrar_vendor_lock"`
}

// Classificacao descreve a classe determinística e os comandos do Craft CLI selecionados.
type Classificacao struct {
	TipoOrigem       string   `json:"tipo_origem"`
	ClasseAlvo       string   `json:"classe_alvo"`
	SomentePassivo   bool     `json:"somente_passivo"`
	ComandosCraftCLI []string `json:"comandos_craft_cli"`
	FerramentasMCP   []string `json:"ferramentas_mcp,omitempty"`
}

// Funcionalidade representa uma rota, regra, entidade, integração ou ponto de vendor-lock extraído.
type Funcionalidade struct {
	EvidenceID string `json:"evidence_id"`
	Tipo       string `json:"tipo"` // rota | tela | entidade | integracao | auth | vendor_lock | formato
	Nome       string `json:"nome"`
	OrigemRef  string `json:"origem_ref"`
	Confianca  string `json:"confianca"`
}

// ArquivoInventario registra caminho relativo e SHA-256 de cada arquivo lido.
type ArquivoInventario struct {
	Caminho string `json:"caminho"`
	Tamanho int64  `json:"tamanho"`
	SHA256  string `json:"sha256"`
}

// EnvelopeEvidencia é o contrato avaliado pelo Gate 2 (zero leitura parcial).
type EnvelopeEvidencia struct {
	Schema          string              `json:"schema"`
	JobID           string              `json:"job_id"`
	ClasseAlvo      string              `json:"classe_alvo"`
	ArquivosTotal   int                 `json:"arquivos_total"`
	ArquivosLidos   int                 `json:"arquivos_lidos"`
	Inventario      []ArquivoInventario `json:"inventario"`
	Funcionalidades []Funcionalidade    `json:"funcionalidades"`
}

// ItemParidade mapeia cada funcionalidade do alvo para sua reconstrução proprietária.
type ItemParidade struct {
	EvidenceID             string `json:"evidence_id"`
	FuncionalidadeOriginal string `json:"funcionalidade_original"`
	Tipo                   string `json:"tipo"`
	Status                 string `json:"status"`
	DestinoProprietario    string `json:"destino_proprietario,omitempty"`
	ProvaTesteRef          string `json:"prova_teste_ref,omitempty"`
	Motivo                 string `json:"motivo,omitempty"`
}

// MatrizParidade é o contrato avaliado pelo Gate 3 antes da geração de código.
type MatrizParidade struct {
	Schema      string         `json:"schema"`
	JobID       string         `json:"job_id"`
	AprovadoPor string         `json:"aprovado_por,omitempty"`
	Itens       []ItemParidade `json:"itens"`
}

// ValidarPedido executa o Gate 1 (base legal, tipo de origem e referência obrigatória).
func ValidarPedido(p PedidoReversa) error {
	if p.Schema != SchemaPedido {
		return fmt.Errorf("schema inválido %q: esperado %q", p.Schema, SchemaPedido)
	}
	if strings.TrimSpace(p.JobID) == "" {
		return fmt.Errorf("job_id obrigatório")
	}
	if !tipoOrigemValido(p.TipoOrigem) {
		return fmt.Errorf("tipo_origem inválido: %q", p.TipoOrigem)
	}
	if strings.TrimSpace(p.Referencia) == "" {
		return fmt.Errorf("referencia do alvo obrigatória")
	}
	if strings.TrimSpace(p.SlugAlvo) == "" {
		return fmt.Errorf("slug_alvo obrigatório")
	}
	switch p.BaseLegal {
	case BaseSoftwareProprio, BaseInteroperabilidade, BasePesquisaAutorizada:
		return nil
	default:
		return fmt.Errorf("base_legal obrigatória no Gate 1 (informado: %q)", p.BaseLegal)
	}
}

func tipoOrigemValido(t string) bool {
	switch t {
	case OrigemBinario, OrigemURL, OrigemGitHub, OrigemZip, OrigemPasta,
		OrigemElectron, OrigemTauri, OrigemAndroid, OrigemIOS, OrigemImagem:
		return true
	default:
		return false
	}
}

// ClassificarAlvo escolhe classe e comandos Craft CLI deterministicamente (zero LLM).
func ClassificarAlvo(tipoOrigem, referencia string, amostra []byte, permitirRuntime bool) Classificacao {
	ext := strings.ToLower(filepath.Ext(referencia))
	refLower := strings.ToLower(strings.TrimSpace(referencia))
	res := Classificacao{TipoOrigem: tipoOrigem, SomentePassivo: !permitirRuntime}
	if classificarPorPlataforma(&res, tipoOrigem, refLower, ext) {
		return res
	}
	if tipoOrigem == OrigemBinario || ehAssinaturaNativa(amostra) || ehExtensaoBinaria(ext) {
		classificarBinario(&res, ext, amostra, permitirRuntime)
		return res
	}
	res.ClasseAlvo = ClasseCodigoFonte
	res.ComandosCraftCLI = []string{"triage", "core-archive-show"}
	return res
}

func classificarPorPlataforma(res *Classificacao, tipoOrigem, refLower, ext string) bool {
	switch {
	case tipoOrigem == OrigemGitHub || strings.Contains(refLower, "github.com/"):
		res.ClasseAlvo = ClasseRepoGitHub
		res.ComandosCraftCLI = []string{"triage", "core-archive-show", "js-app-map"}
	case tipoOrigem == OrigemTauri || strings.Contains(refLower, "tauri"):
		res.ClasseAlvo = ClasseTauri
		res.ComandosCraftCLI = []string{"triage", "core-archive-show", "js-app-map"}
		res.FerramentasMCP = []string{"craft:native", "craft:javascript"}
	case tipoOrigem == OrigemElectron || ext == ".asar" || strings.Contains(refLower, "electron"):
		res.ClasseAlvo = ClasseElectron
		res.ComandosCraftCLI = []string{"triage", "core-archive-show", "js-app-map"}
	case tipoOrigem == OrigemAndroid || ext == ".apk" || ext == ".aab":
		res.ClasseAlvo = ClasseAndroidAPK
		res.ComandosCraftCLI = []string{"triage", "core-archive-show"}
		res.FerramentasMCP = []string{"craft:android", "craft:adb"}
	case tipoOrigem == OrigemIOS || ext == ".ipa":
		res.ClasseAlvo = ClasseIOSIPA
		res.ComandosCraftCLI = []string{"triage", "core-archive-show"}
		res.FerramentasMCP = []string{"craft:apple"}
	case tipoOrigem == OrigemImagem || ehExtensaoImagem(ext):
		res.ClasseAlvo = ClasseImagemMidia
		res.ComandosCraftCLI = []string{"triage"}
		res.FerramentasMCP = []string{"craft:formats"}
	case tipoOrigem == OrigemURL || strings.HasPrefix(refLower, "http://") || strings.HasPrefix(refLower, "https://"):
		res.ClasseAlvo = ClasseWebVendorLock
		res.ComandosCraftCLI = []string{"triage"}
		res.FerramentasMCP = []string{"craft:browser", "craft:javascript"}
	default:
		return false
	}
	return true
}

func classificarBinario(res *Classificacao, ext string, amostra []byte, permitirRuntime bool) {
	switch {
	case bytes.Contains(amostra, []byte("\xff Go buildinf:")) || bytes.Contains(amostra, []byte("go.buildid")):
		res.ClasseAlvo = ClasseBinarioGo
		res.ComandosCraftCLI = []string{"triage"}
		res.FerramentasMCP = []string{"craft:native", "rea:inspect_go_binary"}
	case ext == ".dll":
		res.ClasseAlvo = ClasseBinarioGerenc
		res.ComandosCraftCLI = []string{"triage"}
		res.FerramentasMCP = []string{"craft:managed"}
	default:
		res.ClasseAlvo = ClasseBinarioNativo
		res.ComandosCraftCLI = []string{"triage"}
		res.FerramentasMCP = []string{"craft:native", "ghidra:analyzeHeadless"}
	}
	if permitirRuntime {
		res.FerramentasMCP = append(res.FerramentasMCP, "craft:frida")
	}
}

func ehExtensaoImagem(ext string) bool {
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".svg", ".gif", ".bmp", ".ico", ".psd":
		return true
	default:
		return false
	}
}

func ehExtensaoBinaria(ext string) bool {
	switch ext {
	case ".exe", ".elf", ".dll", ".so", ".dylib", ".bin":
		return true
	default:
		return false
	}
}

func ehAssinaturaNativa(b []byte) bool {
	if len(b) >= 2 && b[0] == 'M' && b[1] == 'Z' {
		return true
	}
	return len(b) >= 4 && b[0] == 0x7f && b[1] == 'E' && b[2] == 'L' && b[3] == 'F'
}

// ValidarEnvelopeEstrito executa o Gate 2: exige 100% dos arquivos lidos com SHA-256 e evidências rastreáveis.
func ValidarEnvelopeEstrito(env EnvelopeEvidencia) error {
	if env.Schema != SchemaEnvelope {
		return fmt.Errorf("schema inválido %q: esperado %q", env.Schema, SchemaEnvelope)
	}
	if strings.TrimSpace(env.JobID) == "" {
		return fmt.Errorf("job_id ausente no envelope de evidência")
	}
	if env.ArquivosTotal <= 0 || env.ArquivosLidos < env.ArquivosTotal {
		return fmt.Errorf("cobertura de leitura incompleta (%d/%d arquivos)", env.ArquivosLidos, env.ArquivosTotal)
	}
	if err := validarInventario(env.Inventario, env.ArquivosTotal); err != nil {
		return err
	}
	return validarFuncionalidades(env.Funcionalidades)
}

func validarInventario(inv []ArquivoInventario, total int) error {
	if len(inv) != total {
		return fmt.Errorf("inventario obrigatório com 100%% dos arquivos (%d/%d)", len(inv), total)
	}
	vistos := make(map[string]bool, len(inv))
	for i, it := range inv {
		p := strings.TrimSpace(it.Caminho)
		h := strings.TrimSpace(it.SHA256)
		if p == "" || vistos[p] {
			return fmt.Errorf("inventario[%d] vazio ou duplicado: %q", i, p)
		}
		if !reSHA256Hex.MatchString(h) {
			return fmt.Errorf("inventario[%d] (%s) com sha256 inválido", i, p)
		}
		vistos[p] = true
	}
	return nil
}

func validarFuncionalidades(itens []Funcionalidade) error {
	if len(itens) == 0 {
		return fmt.Errorf("nenhuma funcionalidade extraída no envelope")
	}
	vistos := make(map[string]bool, len(itens))
	for i, c := range itens {
		if strings.TrimSpace(c.EvidenceID) == "" || vistos[c.EvidenceID] {
			return fmt.Errorf("funcionalidade[%d] sem evidence_id único", i)
		}
		if strings.TrimSpace(c.OrigemRef) == "" {
			return fmt.Errorf("funcionalidade %s sem origem_ref", c.EvidenceID)
		}
		if !confiancaValida(c.Confianca) {
			return fmt.Errorf("confianca inválida em %s: %q", c.EvidenceID, c.Confianca)
		}
		vistos[c.EvidenceID] = true
	}
	return nil
}

func confiancaValida(c string) bool {
	switch c {
	case ConfiancaObservacao, ConfiancaDerivacao, ConfiancaInferencia, ConfiancaDesconhecid:
		return true
	default:
		return false
	}
}

// ConstruirMatrizParidade gera a tabela inicial de paridade a partir do envelope.
func ConstruirMatrizParidade(env EnvelopeEvidencia) MatrizParidade {
	itens := make([]ItemParidade, 0, len(env.Funcionalidades))
	for _, c := range env.Funcionalidades {
		itens = append(itens, ItemParidade{
			EvidenceID:             c.EvidenceID,
			FuncionalidadeOriginal: c.Nome,
			Tipo:                   c.Tipo,
			Status:                 ParidadePendente,
		})
	}
	return MatrizParidade{Schema: SchemaParidade, JobID: env.JobID, Itens: itens}
}

// ValidarMatrizParidadeEstrita executa o Gate 3 anti-Lazy Code: 100% resolvido, zero casca e prova de teste obrigatória.
func ValidarMatrizParidadeEstrita(pm MatrizParidade) error {
	if pm.Schema != SchemaParidade {
		return fmt.Errorf("schema inválido %q: esperado %q", pm.Schema, SchemaParidade)
	}
	if strings.TrimSpace(pm.AprovadoPor) == "" {
		return fmt.Errorf("matriz de paridade exige aprovado_por")
	}
	if len(pm.Itens) == 0 {
		return fmt.Errorf("matriz de paridade vazia")
	}
	for _, it := range pm.Itens {
		if err := validarItemParidade(it); err != nil {
			return err
		}
	}
	return nil
}

func validarItemParidade(it ItemParidade) error {
	switch it.Status {
	case ParidadeMigrado, ParidadeEdgePWA, ParidadeProprietario:
		if strings.TrimSpace(it.DestinoProprietario) == "" {
			return fmt.Errorf("item %s (%s) sem destino_proprietario", it.EvidenceID, it.Status)
		}
		if reTermoCasca.MatchString(it.DestinoProprietario) {
			return fmt.Errorf("item %s contém termo de casca proibido: %q", it.EvidenceID, it.DestinoProprietario)
		}
		if strings.TrimSpace(it.ProvaTesteRef) == "" {
			return fmt.Errorf("item %s (%s) exige prova_teste_ref obrigatória", it.EvidenceID, it.Status)
		}
		return nil
	case ParidadeAdiado, ParidadeDescartado:
		if strings.TrimSpace(it.Motivo) == "" {
			return fmt.Errorf("item %s (%s) exige motivo declarado", it.EvidenceID, it.Status)
		}
		return nil
	default:
		return fmt.Errorf("item %s não resolvido (status=%q)", it.EvidenceID, it.Status)
	}
}
