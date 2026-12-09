package mcp

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"

	_ "modernc.org/sqlite"
)

const esquemaFTS5 = `CREATE VIRTUAL TABLE busca_fts USING fts5(
	id UNINDEXED,
	titulo,
	resumo,
	palavras_chave,
	etapas,
	comandos,
	tokenize = 'unicode61 remove_diacritics 2'
)`

const consultaBM25 = `SELECT id, bm25(busca_fts, 0.0, 10.0, 2.0, 4.0, 2.5, 3.0) AS rank
	FROM busca_fts
	WHERE busca_fts MATCH ?
	ORDER BY rank ASC, id ASC`

type ftsIndex struct {
	db *sql.DB
}

func construirFTSIndex(itens map[string]SkillItem) (*ftsIndex, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(esquemaFTS5); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := popularFTS(db, itens); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &ftsIndex{db: db}, nil
}

func popularFTS(db *sql.DB, itens map[string]SkillItem) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO busca_fts(id, titulo, resumo, palavras_chave, etapas, comandos) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return errors.Join(err, tx.Rollback())
	}
	defer stmt.Close()

	for _, item := range itens {
		titulo := strings.TrimSpace(item.ID + " " + item.Nome)
		etapas := strings.Join(append(append([]string{}, item.Etapas...), item.Subprocessos...), " ")
		if len(item.Artefatos) > 0 {
			etapas = strings.TrimSpace(etapas + " " + strings.Join(item.Artefatos, " "))
		}
		chaves := strings.Join(item.PalavrasChave, " ")
		comandos := strings.Join(item.Comandos, " ")
		if _, err := stmt.Exec(item.ID, titulo, item.Resumo, chaves, etapas, comandos); err != nil {
			return errors.Join(err, tx.Rollback())
		}
	}
	return tx.Commit()
}

func (f *ftsIndex) fechar() error {
	if f == nil || f.db == nil {
		return nil
	}
	return f.db.Close()
}

func (f *ftsIndex) buscar(query string, itens map[string]SkillItem, topK int) []SkillMatch {
	if f == nil || f.db == nil {
		return nil
	}
	termos := tokenizeFTS(query)
	expr := montarExpressaoFTS(termos)
	if expr == "" {
		return nil
	}
	rows, err := f.db.Query(consultaBM25, expr)
	if err != nil {
		return nil
	}
	defer rows.Close()

	matches := coletarResultadosFTS(rows, query, termos, itens)
	return topMatches(matches, topK)
}

func coletarResultadosFTS(rows *sql.Rows, query string, termos []string, itens map[string]SkillItem) []SkillMatch {
	var matches []SkillMatch
	for rows.Next() {
		var id string
		var rank float64
		if err := rows.Scan(&id, &rank); err != nil {
			continue
		}
		item, ok := itens[id]
		if !ok {
			continue
		}
		score := pontuacaoFinalBM25(rank, query, termos, item)
		matches = append(matches, construirSkillMatch(item, score))
	}
	return matches
}

func pontuacaoFinalBM25(rank float64, query string, termos []string, item SkillItem) float64 {
	score := -rank
	if score <= 0 {
		score = 0.001
	}
	idNorm := strings.ToLower(strings.TrimSpace(item.ID))
	qNorm := strings.ToLower(strings.TrimSpace(query))
	if idNorm == qNorm || strings.Join(termos, "-") == idNorm {
		score += 50.0
	}
	if contemTextoExato(item.PalavrasChave, qNorm) || contemTextoExato(item.Comandos, qNorm) {
		score += 40.0
	}
	pedacosID := partesDoTexto(idNorm)
	for _, t := range termos {
		if contem(pedacosID, t) {
			score += 15.0
		}
	}
	return score
}

func contemTextoExato(lista []string, alvo string) bool {
	if alvo == "" {
		return false
	}
	for _, item := range lista {
		if strings.ToLower(strings.TrimSpace(item)) == alvo {
			return true
		}
	}
	return false
}

func construirSkillMatch(s SkillItem, score float64) SkillMatch {
	return SkillMatch{
		ID:           s.ID,
		Nome:         s.Nome,
		Score:        score,
		Natureza:     s.Natureza,
		Tier:         s.Tier,
		Categoria:    s.Categoria,
		Resumo:       s.Resumo,
		DAGPath:      s.DAGPath,
		Etapas:       s.Etapas,
		Comandos:     s.Comandos,
		Subprocessos: s.Subprocessos,
	}
}

func tokenizeFTS(text string) []string {
	pedacos := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r))
	})
	var res []string
	vistos := make(map[string]bool, len(pedacos))
	for _, w := range pedacos {
		if len([]rune(w)) <= 1 || palavrasVazias[w] || vistos[w] {
			continue
		}
		vistos[w] = true
		res = append(res, w)
	}
	return res
}

func montarExpressaoFTS(termos []string) string {
	if len(termos) == 0 {
		return ""
	}
	partes := make([]string, 0, len(termos))
	for _, t := range termos {
		seguro := strings.ReplaceAll(t, `"`, "")
		if seguro == "" {
			continue
		}
		runes := []rune(seguro)
		if len(runes) >= tamanhoRaiz {
			raiz := string(runes[:tamanhoRaiz])
			partes = append(partes, fmt.Sprintf(`("%s"* OR "%s"*)`, seguro, raiz))
			continue
		}
		partes = append(partes, fmt.Sprintf(`"%s"*`, seguro))
	}
	return strings.Join(partes, " OR ")
}

func ordenarChavesMapa(m map[string]SkillItem) []string {
	chaves := make([]string, 0, len(m))
	for k := range m {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	return chaves
}
