package studioarchitect

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/jail"
)

const (
	arquivoEspecMD   = "especificacao.md"
	arquivoEspecJSON = "especificacao.json"
)

// secaoObrigatoria descreve uma das 4 seções que o nó n02 entrega.
type secaoObrigatoria struct {
	nome  string // nome mostrado na mensagem de erro
	chave string // trecho do título, em minúscula e sem acento
}

// secoesObrigatorias lista as 4 seções exigidas pelo SKILL.md de origem.
func secoesObrigatorias() []secaoObrigatoria {
	return []secaoObrigatoria{
		{"árvore VSA", "arvore vsa"},
		{"entidades, erros e interfaces", "entidades"},
		{"persistência e migrações", "persistencia"},
		{"rotas e studio-app.json", "rotas"},
	}
}

// secao é um título Markdown com as linhas que ele possui.
type secao struct {
	titulo string // normalizado por dobrar
	nivel  int
	linhas []string
}

// dobrar põe o texto em minúscula e remove os acentos do português.
func dobrar(s string) string {
	r := strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
		"é", "e", "è", "e", "ê", "e", "ë", "e",
		"í", "i", "ì", "i", "î", "i", "ï", "i",
		"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
		"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c",
	)
	return r.Replace(strings.ToLower(s))
}

// nivelTitulo devolve o nível do título Markdown ou 0 se a linha não é título.
func nivelTitulo(linha string) int {
	n := 0
	for n < len(linha) && linha[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || len(linha) <= n || linha[n] != ' ' {
		return 0
	}
	return n
}

// lerSecoes divide o Markdown em seções planas, na ordem do arquivo.
func lerSecoes(md string) []secao {
	var out []secao
	for _, l := range strings.Split(md, "\n") {
		l = strings.TrimRight(l, "\r")
		if n := nivelTitulo(l); n > 0 {
			out = append(out, secao{titulo: dobrar(l[n+1:]), nivel: n})
			continue
		}
		if len(out) > 0 {
			out[len(out)-1].linhas = append(out[len(out)-1].linhas, l)
		}
	}
	return out
}

// corpoDe junta as linhas da seção i e as das subseções dela.
func corpoDe(ss []secao, i int) []string {
	corpo := append([]string(nil), ss[i].linhas...)
	for j := i + 1; j < len(ss) && ss[j].nivel > ss[i].nivel; j++ {
		corpo = append(corpo, ss[j].linhas...)
	}
	return corpo
}

// temTexto informa se alguma linha tem conteúdo além de espaço.
func temTexto(linhas []string) bool {
	for _, l := range linhas {
		if strings.TrimSpace(l) != "" {
			return true
		}
	}
	return false
}

// acharSecao localiza a primeira seção de nível 2 ou mais cujo título contém a chave.
func acharSecao(ss []secao, chave string) (int, bool) {
	for i, s := range ss {
		if s.nivel >= 2 && strings.Contains(s.titulo, chave) {
			return i, true
		}
	}
	return -1, false
}

// secoesFaltando devolve o nome das seções ausentes ou sem texto.
func secoesFaltando(ss []secao) []string {
	var faltam []string
	for _, o := range secoesObrigatorias() {
		i, ok := acharSecao(ss, o.chave)
		if !ok || !temTexto(corpoDe(ss, i)) {
			faltam = append(faltam, o.nome)
		}
	}
	return faltam
}

// lerDentro lê dest/nome dentro da jaula de escrita.
func lerDentro(dest, nome string) ([]byte, error) {
	alvo, err := jail.DentroDaRaiz(dest, nome)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(alvo)
}

// ValidarEspecificacao é o gate do nó n02: confere as 4 seções de
// dest/especificacao.md e, em refatoração legada, a Matriz de Rastreabilidade.
func ValidarEspecificacao(dest string, legado bool) error {
	raw, err := lerDentro(dest, arquivoEspecMD)
	if err != nil {
		return err
	}
	ss := lerSecoes(string(raw))
	if faltam := secoesFaltando(ss); len(faltam) > 0 {
		return fmt.Errorf("%w: %s", ErrEspecIncompleta, strings.Join(faltam, "; "))
	}
	if legado {
		return validarMatriz(ss)
	}
	return nil
}

// aprovacao é o conteúdo mínimo de especificacao.json.
type aprovacao struct {
	Aprovado    bool   `json:"aprovado"`
	Data        string `json:"data"`
	AprovadoPor string `json:"aprovado_por,omitempty"`
}

// VerificarAprovacao confere a aprovação humana em dest/especificacao.json.
// O nó n03 só roda quando esta função devolve nil.
func VerificarAprovacao(dest string) error {
	raw, err := lerDentro(dest, arquivoEspecJSON)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrEspecSemAprovo, err)
	}
	var a aprovacao
	if err := json.Unmarshal(raw, &a); err != nil {
		return fmt.Errorf("%w: JSON inválido: %v", ErrEspecSemAprovo, err)
	}
	if !a.Aprovado {
		return fmt.Errorf("%w: campo aprovado ausente ou falso", ErrEspecSemAprovo)
	}
	if _, err := time.Parse(time.RFC3339, a.Data); err != nil {
		return fmt.Errorf("%w: data deve seguir RFC 3339", ErrEspecSemAprovo)
	}
	return nil
}
