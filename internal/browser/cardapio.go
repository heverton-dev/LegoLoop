package browser

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

// SchemaCardapio é a versão do arquivo ~/.legoloop/studio_cardapio.json.
const SchemaCardapio = "studio_cardapio.v1"

var (
	// ErrCardapioInvalido indica arquivo corrompido, campo desconhecido ou dado fora do contrato.
	ErrCardapioInvalido = errors.New("browser: cardapio invalido")
	// ErrParNaoEncontrado indica par conta e chat ausente do cardápio.
	ErrParNaoEncontrado = errors.New("browser: par conta e chat nao encontrado no cardapio")
)

// Par une uma conta do navegador de automação a um chat. Nunca guarda senha, cookie ou token.
type Par struct {
	ID          string `json:"id"` // "<conta_diretorio>@<chat_id>"
	ContaDir    string `json:"conta_diretorio"`
	ContaNome   string `json:"conta_nome"`
	ChatID      string `json:"chat_id"`
	Plano       string `json:"plano,omitempty"` // declarado pelo operador
	LoginEm     string `json:"login_confirmado_em,omitempty"`
	UltimoUsoEm string `json:"ultimo_uso_em,omitempty"`
}

// Cardapio guarda os pares conta e chat.
type Cardapio struct {
	SchemaVersion string `json:"schema_version"`
	Pares         []Par  `json:"pares"`
}

// CaminhoCardapio devolve ~/.legoloop/studio_cardapio.json da home informada.
func CaminhoCardapio(home string) string {
	return filepath.Join(resolverHome(home), ".legoloop", "studio_cardapio.json")
}

// CarregarCardapio lê o cardápio. Arquivo ausente dá cardápio vazio. Arquivo inválido dá
// ErrCardapioInvalido com o caminho e nunca é apagado nem sobrescrito.
func CarregarCardapio(home string) (Cardapio, error) {
	cam := CaminhoCardapio(home)
	raw, err := os.ReadFile(cam)
	if errors.Is(err, os.ErrNotExist) {
		return Cardapio{SchemaVersion: SchemaCardapio}, nil
	}
	if err != nil {
		return Cardapio{}, fmt.Errorf("browser: ler cardapio: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var c Cardapio
	if err := dec.Decode(&c); err != nil {
		return Cardapio{}, fmt.Errorf("%w: %s: %v", ErrCardapioInvalido, cam, err)
	}
	if err := c.validar(); err != nil {
		return Cardapio{}, fmt.Errorf("%w: %s: %v", ErrCardapioInvalido, cam, err)
	}
	return c, nil
}

func (c Cardapio) validar() error {
	if c.SchemaVersion != SchemaCardapio {
		return fmt.Errorf("schema_version deve ser %s", SchemaCardapio)
	}
	for i, p := range c.Pares {
		if p.ID == "" || p.ContaDir == "" || p.ChatID == "" {
			return fmt.Errorf("pares[%d] sem id, conta_diretorio ou chat_id", i)
		}
	}
	return nil
}

// Salvar grava o cardápio de forma atômica (temporário, Sync e Rename).
func (c *Cardapio) Salvar(home string) error {
	c.SchemaVersion = SchemaCardapio
	if c.Pares == nil {
		c.Pares = []Par{}
	}
	return gravarJSONAtomico(CaminhoCardapio(home), c)
}

// Registrar acha a conta na pasta de automação (Local State) e inclui ou atualiza o par com o chat.
// Conta ausente dá ErrPerfilNaoEncontrado. Par existente mantém login e uso e troca o plano.
func (c *Cardapio) Registrar(perfilDir, conta, chatID, plano string, agora time.Time) (Par, error) {
	if !regexp.MustCompile(`^[a-z0-9-]{2,32}$`).MatchString(chatID) {
		return Par{}, fmt.Errorf("%w: chat %q fora de a-z, 0-9 e hifen", ErrCardapioInvalido, chatID)
	}
	perfis, err := ListarPerfis(perfilDir)
	if err != nil {
		return Par{}, err
	}
	alvo, ok := buscarPerfil(perfis, conta)
	if !ok {
		return Par{}, fmt.Errorf("%w: %q", ErrPerfilNaoEncontrado, conta)
	}
	id := alvo.Diretorio + "@" + chatID
	if i := c.indice(id); i >= 0 {
		c.Pares[i].Plano, c.Pares[i].ContaNome = plano, alvo.Nome
		return c.Pares[i], nil
	}
	par := Par{ID: id, ContaDir: alvo.Diretorio, ContaNome: alvo.Nome, ChatID: chatID, Plano: plano}
	c.Pares = append(c.Pares, par)
	return par, nil
}

func (c Cardapio) indice(id string) int {
	for i, p := range c.Pares {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// ConfirmarLogin marca o login do par como provado em agora (UTC).
func (c *Cardapio) ConfirmarLogin(id string, agora time.Time) error {
	i := c.indice(id)
	if i < 0 {
		return fmt.Errorf("%w: %s", ErrParNaoEncontrado, id)
	}
	c.Pares[i].LoginEm = agora.UTC().Format(time.RFC3339)
	return nil
}

// RegistrarUso marca o último uso do par em agora (UTC).
func (c *Cardapio) RegistrarUso(id string, agora time.Time) error {
	i := c.indice(id)
	if i < 0 {
		return fmt.Errorf("%w: %s", ErrParNaoEncontrado, id)
	}
	c.Pares[i].UltimoUsoEm = agora.UTC().Format(time.RFC3339)
	return nil
}

// Remover tira o par do cardápio.
func (c *Cardapio) Remover(id string) error {
	i := c.indice(id)
	if i < 0 {
		return fmt.Errorf("%w: %s", ErrParNaoEncontrado, id)
	}
	c.Pares = append(c.Pares[:i], c.Pares[i+1:]...)
	return nil
}

// Ordenados devolve os pares do uso mais recente para o mais antigo; sem uso vai ao fim, por id.
func (c Cardapio) Ordenados() []Par {
	out := append([]Par{}, c.Pares...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].UltimoUsoEm != out[j].UltimoUsoEm {
			return out[i].UltimoUsoEm > out[j].UltimoUsoEm
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// ParesComLogin devolve os pares do chat com login confirmado, na ordem de Ordenados.
func (c Cardapio) ParesComLogin(chatID string) []Par {
	var out []Par
	for _, p := range c.Ordenados() {
		if p.ChatID == chatID && p.LoginEm != "" {
			out = append(out, p)
		}
	}
	return out
}

// Chats lista os ids de chat do cardápio, sem repetição e em ordem alfabética.
func (c Cardapio) Chats() []string {
	visto := map[string]bool{}
	var out []string
	for _, p := range c.Pares {
		if !visto[p.ChatID] {
			visto[p.ChatID] = true
			out = append(out, p.ChatID)
		}
	}
	sort.Strings(out)
	return out
}

// RemoverChat tira do cardápio todos os pares do chat e devolve quantos saíram.
func (c *Cardapio) RemoverChat(chatID string) int {
	mantidos := c.Pares[:0:0]
	for _, p := range c.Pares {
		if p.ChatID != chatID {
			mantidos = append(mantidos, p)
		}
	}
	removidos := len(c.Pares) - len(mantidos)
	c.Pares = mantidos
	return removidos
}
