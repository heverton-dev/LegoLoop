package browser

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const SchemaEstadoNavegador = "browser_state.v1"

var ErrPerfilNaoEncontrado = errors.New("browser: perfil nao encontrado")

// PerfilConta descreve uma conta cadastrada no arquivo Local State do navegador.
type PerfilConta struct {
	Diretorio string `json:"diretorio"`
	Nome      string `json:"nome"`
	Email     string `json:"email"`
	Ativo     bool   `json:"ativo"`
}

// EstadoNavegador persiste a conta ativa e a porta CDP em ~/.legoloop/browser_state.json.
type EstadoNavegador struct {
	SchemaVersion   string `json:"schema_version"`
	PerfilDiretorio string `json:"perfil_diretorio"`
	PerfilNome      string `json:"perfil_nome"`
	Porta           int    `json:"porta"`
	AtualizadoEm    string `json:"atualizado_em"`
}

// CaminhoEstado retorna o caminho do arquivo de estado do navegador para a home informada.
func CaminhoEstado(home string) string {
	return filepath.Join(resolverHome(home), ".legoloop", "browser_state.json")
}

func resolverHome(home string) string {
	if strings.TrimSpace(home) != "" {
		return home
	}
	if h, err := os.UserHomeDir(); err == nil {
		return h
	}
	return ""
}

// ListarPerfis le <perfilDir>/Local State e retorna os perfis ordenados por nome visivel.
func ListarPerfis(perfilDir string) ([]PerfilConta, error) {
	dados, err := os.ReadFile(filepath.Join(perfilDir, "Local State"))
	if err != nil {
		if os.IsNotExist(err) {
			return []PerfilConta{}, nil
		}
		return nil, fmt.Errorf("browser: ler Local State: %w", err)
	}
	var bruto struct {
		Profile struct {
			InfoCache map[string]struct {
				Name     string `json:"name"`
				UserName string `json:"user_name"`
			} `json:"info_cache"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(dados, &bruto); err != nil {
		return nil, fmt.Errorf("browser: decodificar Local State: %w", err)
	}
	perfis := make([]PerfilConta, 0, len(bruto.Profile.InfoCache))
	for dir, info := range bruto.Profile.InfoCache {
		nome := strings.TrimSpace(info.Name)
		if nome == "" {
			nome = dir
		}
		perfis = append(perfis, PerfilConta{
			Diretorio: dir,
			Nome:      nome,
			Email:     strings.TrimSpace(info.UserName),
		})
	}
	ordenarPerfis(perfis)
	return perfis, nil
}

func ordenarPerfis(perfis []PerfilConta) {
	sort.Slice(perfis, func(i, j int) bool {
		ni, nj := strings.ToLower(perfis[i].Nome), strings.ToLower(perfis[j].Nome)
		if ni != nj {
			return ni < nj
		}
		return perfis[i].Diretorio < perfis[j].Diretorio
	})
}

// CarregarEstado le ~/.legoloop/browser_state.json ou retorna o estado padrao se ausente.
func CarregarEstado(home string) (EstadoNavegador, error) {
	padrao := EstadoNavegador{SchemaVersion: SchemaEstadoNavegador, Porta: PortaPadrao}
	dados, err := os.ReadFile(CaminhoEstado(home))
	if err != nil {
		if os.IsNotExist(err) {
			return padrao, nil
		}
		return EstadoNavegador{}, fmt.Errorf("browser: ler estado: %w", err)
	}
	var estado EstadoNavegador
	if err := json.Unmarshal(bytes.TrimPrefix(dados, []byte("\xef\xbb\xbf")), &estado); err != nil {
		return EstadoNavegador{}, fmt.Errorf("browser: decodificar estado: %w", err)
	}
	if estado.SchemaVersion == "" {
		estado.SchemaVersion = SchemaEstadoNavegador
	}
	if estado.Porta <= 0 {
		estado.Porta = PortaPadrao
	}
	return estado, nil
}

// SalvarEstado grava ~/.legoloop/browser_state.json de forma atomica.
func SalvarEstado(home string, estado EstadoNavegador) error {
	if strings.TrimSpace(estado.SchemaVersion) == "" {
		estado.SchemaVersion = SchemaEstadoNavegador
	}
	if estado.Porta <= 0 {
		estado.Porta = PortaPadrao
	}
	if strings.TrimSpace(estado.AtualizadoEm) == "" {
		estado.AtualizadoEm = time.Now().UTC().Format(time.RFC3339)
	}
	return gravarJSONAtomico(CaminhoEstado(home), estado)
}

// SelecionarPerfil casa a consulta (nome, email ou diretorio) e persiste a conta ativa.
func SelecionarPerfil(home, perfilDir, consulta string) (PerfilConta, EstadoNavegador, error) {
	perfis, err := ListarPerfis(perfilDir)
	if err != nil {
		return PerfilConta{}, EstadoNavegador{}, err
	}
	alvo, ok := buscarPerfil(perfis, consulta)
	if !ok {
		return PerfilConta{}, EstadoNavegador{}, fmt.Errorf("%w: %q", ErrPerfilNaoEncontrado, consulta)
	}
	porta := PortaPadrao
	if atual, errEstado := CarregarEstado(home); errEstado == nil && atual.Porta > 0 {
		porta = atual.Porta
	}
	alvo.Ativo = true
	estado := EstadoNavegador{
		SchemaVersion:   SchemaEstadoNavegador,
		PerfilDiretorio: alvo.Diretorio,
		PerfilNome:      alvo.Nome,
		Porta:           porta,
		AtualizadoEm:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := SalvarEstado(home, estado); err != nil {
		return PerfilConta{}, EstadoNavegador{}, err
	}
	return alvo, estado, nil
}

func buscarPerfil(perfis []PerfilConta, consulta string) (PerfilConta, bool) {
	q := strings.ToLower(strings.TrimSpace(consulta))
	if q == "" {
		return PerfilConta{}, false
	}
	for _, p := range perfis {
		if strings.ToLower(p.Diretorio) == q || strings.ToLower(p.Email) == q || strings.ToLower(p.Nome) == q {
			return p, true
		}
	}
	return PerfilConta{}, false
}

// MarcarAtivo sinaliza qual perfil corresponde ao estado salvo.
func MarcarAtivo(perfis []PerfilConta, estado EstadoNavegador) []PerfilConta {
	out := make([]PerfilConta, len(perfis))
	for i, p := range perfis {
		p.Ativo = estado.PerfilDiretorio != "" && p.Diretorio == estado.PerfilDiretorio
		out[i] = p
	}
	return out
}

func gravarJSONAtomico(caminho string, valor any) error {
	dir := filepath.Dir(caminho)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("browser: criar diretorio: %w", err)
	}
	dados, err := json.MarshalIndent(valor, "", "  ")
	if err != nil {
		return fmt.Errorf("browser: serializar JSON: %w", err)
	}
	dados = append(dados, '\n')
	tmp, err := os.CreateTemp(dir, ".tmp-browser-*.json")
	if err != nil {
		return fmt.Errorf("browser: criar arquivo temporario: %w", err)
	}
	nomeTmp := tmp.Name()
	if _, err := tmp.Write(dados); err != nil {
		return limparArquivoTmp(tmp, nomeTmp, fmt.Errorf("browser: gravar arquivo temporario: %w", err))
	}
	if err := tmp.Close(); err != nil {
		return limparArquivoTmp(nil, nomeTmp, fmt.Errorf("browser: fechar arquivo temporario: %w", err))
	}
	if err := os.Rename(nomeTmp, caminho); err != nil {
		return limparArquivoTmp(nil, nomeTmp, fmt.Errorf("browser: renomear arquivo atomico: %w", err))
	}
	return nil
}

func limparArquivoTmp(f *os.File, nome string, causa error) error {
	if f != nil {
		if err := f.Close(); err != nil {
			causa = fmt.Errorf("%w (fechar tmp: %v)", causa, err)
		}
	}
	if err := os.Remove(nome); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("%w (remover tmp: %v)", causa, err)
	}
	return causa
}
