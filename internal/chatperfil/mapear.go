package chatperfil

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/browser"
)

// Perguntador pede ao operador que escolha entre candidatos de seletor igualmente pontuados.
// Devolve o seletor escolhido. Erro ou valor fora dos candidatos conta como sem escolha.
type Perguntador interface {
	Escolher(ctx context.Context, campo string, candidatos []string) (string, error)
}

// AmbiguidadeError traz o campo e os candidatos empatados. Casa com ErrSeletorAmbiguo.
type AmbiguidadeError struct {
	Campo      string
	Candidatos []string
}

func (e *AmbiguidadeError) Error() string {
	return fmt.Sprintf("%v: %s tem %d candidatos: %s", ErrSeletorAmbiguo, e.Campo, len(e.Candidatos), strings.Join(e.Candidatos, " | "))
}

// Unwrap liga o erro a ErrSeletorAmbiguo.
func (e *AmbiguidadeError) Unwrap() error { return ErrSeletorAmbiguo }

// OpcoesMapa reune a entrada de Mapear.
type OpcoesMapa struct {
	ID, Nome, URL string
	EsperaRespSeg int // 0 usa 300
	Agora         func() time.Time
	Perguntador   Perguntador // nulo deixa a ambiguidade virar erro
}

// elemento é o fato coletado de um nó da página pelo script JSColetarElementos.
type elemento struct {
	Seletor  string `json:"seletor"`
	Tag      string `json:"tag"`
	Role     string `json:"role"`
	Tipo     string `json:"tipo"`
	Aria     string `json:"aria"`
	Texto    string `json:"texto"`
	Testid   string `json:"testid"`
	ID       string `json:"id"`
	Dica     string `json:"dica"`
	Autor    string `json:"autor"`
	Editavel bool   `json:"editavel"`
	Visivel  bool   `json:"visivel"`
	Baixar   bool   `json:"baixar"`
}

func (e elemento) busca() string {
	return strings.ToLower(strings.Join([]string{e.Aria, e.Texto, e.Testid, e.ID, e.Dica}, " "))
}

func contemAlgum(s string, palavras ...string) bool {
	for _, p := range palavras {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

func ehBotao(e elemento) bool {
	return e.Tag == "button" || e.Role == "button" || (e.Tag == "input" && (e.Tipo == "submit" || e.Tipo == "button"))
}

func pontuarCaixa(e elemento) int {
	if !e.Visivel || !(e.Editavel || e.Tag == "textarea" || e.Role == "textbox") {
		return 0
	}
	p := 5
	if e.Role == "textbox" {
		p += 2
	}
	if contemAlgum(e.busca(), "prompt", "message", "mensagem", "ask", "pergunt", "chat") {
		p += 3
	}
	return p
}

func pontuarEnviar(e elemento) int {
	b := e.busca()
	if !e.Visivel || !ehBotao(e) || !contemAlgum(b, "send", "enviar", "submit") || contemAlgum(b, "voice", "voz", "dictat", "stop", "parar") {
		return 0
	}
	if e.Tipo == "submit" {
		return 12
	}
	return 10
}

func pontuarAnexo(e elemento) int {
	if e.Tipo == "file" {
		return 10
	}
	return 0
}

func pontuarResposta(e elemento) int {
	if contemAlgum(strings.ToLower(e.Autor), "assistant", "model", "bot") {
		return 10
	}
	return 0
}

func pontuarLogado(e elemento) int {
	if !e.Visivel || !contemAlgum(e.busca(), "profile", "avatar", "account", "perfil", "conta", "user", "usuario") {
		return 0
	}
	if contemAlgum(strings.ToLower(e.Testid), "profile") {
		return 10
	}
	return 6
}

func pontuarParar(e elemento) int {
	if e.Visivel && ehBotao(e) && contemAlgum(e.busca(), "stop", "parar", "interromper") {
		return 10
	}
	return 0
}

func pontuarDownload(e elemento) int {
	if e.Baixar {
		return 10
	}
	return 0
}

// candidatosEmpatados devolve os seletores sem repetição com a maior pontuação positiva, em ordem alfabética.
func candidatosEmpatados(els []elemento, pont func(elemento) int) []string {
	melhor := map[string]int{}
	topo := 0
	for _, e := range els {
		if p := pont(e); p > 0 && e.Seletor != "" && p > melhor[e.Seletor] {
			melhor[e.Seletor] = p
			if p > topo {
				topo = p
			}
		}
	}
	var out []string
	for sel, p := range melhor {
		if p == topo {
			out = append(out, sel)
		}
	}
	sort.Strings(out)
	return out
}

// escolherSeletor devolve o seletor do campo. Vazio significa que não há candidato.
func escolherSeletor(ctx context.Context, campo string, cands []string, perg Perguntador) (string, error) {
	switch len(cands) {
	case 0:
		return "", nil
	case 1:
		return cands[0], nil
	}
	amb := &AmbiguidadeError{Campo: campo, Candidatos: cands}
	if perg == nil {
		return "", amb
	}
	escolha, err := perg.Escolher(ctx, campo, cands)
	if err != nil {
		return "", amb
	}
	for _, c := range cands {
		if c == escolha {
			return escolha, nil
		}
	}
	return "", amb
}

// Mapear abre a url do chat na sessão, coleta os elementos e escolhe os seletores por heurística
// determinística (zero LLM). Empate vira pergunta ao operador; sem escolha, devolve ErrSeletorAmbiguo
// e nenhum perfil. O perfil devolvido pode ter seletores obrigatórios ausentes: veja Faltantes.
func Mapear(ctx context.Context, sess browser.SessaoCDP, op OpcoesMapa) (Perfil, error) {
	if err := validarURL(op.URL); err != nil {
		return Perfil{}, err
	}
	if err := sess.Navegar(ctx, op.URL); err != nil && !errors.Is(err, os.ErrDeadlineExceeded) {
		return Perfil{}, fmt.Errorf("chatperfil: navegar: %w", err)
	}
	saida, err := sess.Avaliar(ctx, JSColetarElementos())
	if err != nil {
		return Perfil{}, fmt.Errorf("chatperfil: coletar elementos: %w", err)
	}
	var els []elemento
	if err := json.Unmarshal([]byte(saida), &els); err != nil {
		return Perfil{}, fmt.Errorf("chatperfil: saída da coleta não é JSON: %w", err)
	}
	return montarPerfil(ctx, op, els)
}

func montarPerfil(ctx context.Context, op OpcoesMapa, els []elemento) (Perfil, error) {
	espera, agora := op.EsperaRespSeg, op.Agora
	if espera == 0 {
		espera = 300
	}
	if agora == nil {
		agora = time.Now
	}
	p := Perfil{SchemaVersion: SchemaPerfil, ID: op.ID, Nome: op.Nome, URL: op.URL, EsperaRespSeg: espera, MapeadoEm: agora().UTC().Format(time.RFC3339)}
	campos := []struct {
		nome    string
		pont    func(elemento) int
		destino *string
	}{
		{"caixa_texto", pontuarCaixa, &p.Seletores.CaixaTexto}, {"enviar", pontuarEnviar, &p.Seletores.Enviar},
		{"resposta", pontuarResposta, &p.Seletores.Resposta}, {"logado", pontuarLogado, &p.Seletores.Logado},
		{"anexo", pontuarAnexo, &p.Seletores.Anexo}, {"parar", pontuarParar, &p.Seletores.Parar},
		{"download", pontuarDownload, &p.Seletores.Download},
	}
	for _, c := range campos {
		sel, err := escolherSeletor(ctx, c.nome, candidatosEmpatados(els, c.pont), op.Perguntador)
		if err != nil {
			return Perfil{}, err
		}
		*c.destino = sel
	}
	p.Recursos.AnexarArquivo = p.Seletores.Anexo != ""
	p.Recursos.BaixarZip = p.Seletores.Download != ""
	return p, nil
}

// Faltantes lista os seletores obrigatórios que o mapa não achou. O operador completa ou desiste.
func Faltantes(p Perfil) []string {
	var out []string
	for _, c := range []struct{ nome, valor string }{
		{"caixa_texto", p.Seletores.CaixaTexto}, {"enviar", p.Seletores.Enviar},
		{"resposta", p.Seletores.Resposta}, {"logado", p.Seletores.Logado},
	} {
		if strings.TrimSpace(c.valor) == "" {
			out = append(out, c.nome)
		}
	}
	return out
}
