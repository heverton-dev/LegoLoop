package suggest

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

type PecaInventariada struct {
	ID          string
	Nome        string
	Descricao   string
	Tags        []string
	Entrada     string
	Saida       string
	Reputacao   float64
	TemGate     bool
	ExigeImagem bool
}

type ProcessoExistente struct {
	Nome  string
	Pecas []string
}

type DepsComposicao struct {
	Pecas      []PecaInventariada
	Existentes []ProcessoExistente
}

// SugerirComposicoes descobre, pontua e canoniza composições sinérgicas a partir do inventário.
func SugerirComposicoes(req PedidoComposicao, deps DepsComposicao) (ResultadoComposicao, error) {
	if err := req.Validate(); err != nil {
		return ResultadoComposicao{}, err
	}
	limite := req.Limite
	if limite <= 0 {
		limite = 5
	}
	unicas := canonizarPecas(deps.Pecas)
	pecas := filtrarPecasPorModo(req, unicas)
	existentes := mapearExistentes(deps.Existentes)
	cands := gerarCandidatos(req, pecas, existentes)
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].Nota != cands[j].Nota {
			return cands[i].Nota > cands[j].Nota
		}
		return cands[i].NomeSugerido < cands[j].NomeSugerido
	})
	if len(cands) > limite {
		cands = cands[:limite]
	}
	for i := range cands {
		cands[i].Indice = i + 1
	}
	return ResultadoComposicao{Modo: req.Modo, Tema: req.Tema, Sugestoes: cands}, nil
}

func canonizarPecas(todas []PecaInventariada) []PecaInventariada {
	melhores := make(map[string]PecaInventariada, len(todas))
	ordem := make([]string, 0, len(todas))
	for _, p := range todas {
		chave := chavePeca(p)
		atual, ok := melhores[chave]
		if !ok {
			melhores[chave] = p
			ordem = append(ordem, chave)
			continue
		}
		if melhorCopia(p, atual) {
			melhores[chave] = p
		}
	}
	out := make([]PecaInventariada, 0, len(ordem))
	for _, ch := range ordem {
		out = append(out, melhores[ch])
	}
	return out
}

func melhorCopia(novo, atual PecaInventariada) bool {
	if novo.Reputacao != atual.Reputacao {
		return novo.Reputacao > atual.Reputacao
	}
	novoCanon := strings.Contains(strings.ToLower(novo.ID), "canonical")
	atualCanon := strings.Contains(strings.ToLower(atual.ID), "canonical")
	return novoCanon && !atualCanon
}

func chavePeca(p PecaInventariada) string {
	base := strings.TrimSpace(p.Nome)
	if base == "" {
		base = filepath.Base(strings.TrimSuffix(p.ID, "/SKILL.md"))
	}
	return strings.TrimPrefix(SanitizarNomeComposicao(base), "legoloop-")
}

func filtrarPecasPorModo(req PedidoComposicao, todas []PecaInventariada) []PecaInventariada {
	if req.Modo == ModoGeral {
		return limitarPecas(todas, 40)
	}
	tokens := tokenizarTexto(req.Tema)
	type scored struct {
		p     PecaInventariada
		score float64
	}
	var aderentes []scored
	for _, p := range todas {
		if sc := aderenciaPeca(p, tokens); sc > 0 {
			aderentes = append(aderentes, scored{p: p, score: sc})
		}
	}
	if len(aderentes) < 2 {
		return limitarPecas(todas, 40)
	}
	sort.SliceStable(aderentes, func(i, j int) bool {
		if aderentes[i].score != aderentes[j].score {
			return aderentes[i].score > aderentes[j].score
		}
		return aderentes[i].p.Reputacao > aderentes[j].p.Reputacao
	})
	out := make([]PecaInventariada, 0, len(aderentes))
	for _, item := range aderentes {
		out = append(out, item.p)
	}
	return limitarPecas(out, 30)
}

func limitarPecas(ps []PecaInventariada, max int) []PecaInventariada {
	if len(ps) <= max {
		return ps
	}
	return ps[:max]
}

func aderenciaPeca(p PecaInventariada, tokens []string) float64 {
	if len(tokens) == 0 {
		return 0.5
	}
	nomeAlvo := removerAcentos(strings.ToLower(p.Nome + " " + chavePeca(p)))
	metaAlvo := removerAcentos(strings.ToLower(strings.Join(append([]string{p.Descricao, p.Entrada, p.Saida}, p.Tags...), " ")))
	pontos := 0.0
	for _, tk := range tokens {
		if strings.Contains(nomeAlvo, tk) {
			pontos += 1.0
		} else if strings.Contains(metaAlvo, tk) {
			pontos += 0.6
		}
	}
	return pontos / float64(len(tokens))
}

func tokenizarTexto(s string) []string {
	limpo := removerAcentos(strings.ToLower(s))
	partes := strings.FieldsFunc(limpo, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	})
	var out []string
	for _, p := range partes {
		if len(p) >= 2 {
			out = append(out, p)
		}
	}
	return out
}

func mapearExistentes(lista []ProcessoExistente) map[string]struct{} {
	m := make(map[string]struct{}, len(lista))
	for _, proc := range lista {
		m[assinaturaPecas(proc.Pecas)] = struct{}{}
	}
	return m
}

func assinaturaPecas(ids []string) string {
	cp := make([]string, len(ids))
	for i, id := range ids {
		cp[i] = strings.TrimPrefix(SanitizarNomeComposicao(id), "legoloop-")
	}
	sort.Strings(cp)
	return strings.Join(cp, "|")
}

func gerarCandidatos(req PedidoComposicao, pecas []PecaInventariada, existentes map[string]struct{}) []SugestaoComposicao {
	tokens := tokenizarTexto(req.Tema)
	var out []SugestaoComposicao
	vistos := make(map[string]struct{})
	for i := 0; i < len(pecas); i++ {
		for j := 0; j < len(pecas); j++ {
			if i == j || chavePeca(pecas[i]) == chavePeca(pecas[j]) || !pecasCompativeis(pecas[i], pecas[j]) {
				continue
			}
			chaves := []string{chavePeca(pecas[i]), chavePeca(pecas[j])}
			sig := assinaturaPecas(chaves)
			if _, dup := existentes[sig]; dup {
				continue
			}
			if _, ja := vistos[sig]; ja {
				continue
			}
			vistos[sig] = struct{}{}
			out = append(out, montarSugestao(req, []PecaInventariada{pecas[i], pecas[j]}, tokens))
		}
	}
	return out
}

func pecasCompativeis(a, b PecaInventariada) bool {
	if a.Saida != "" && b.Entrada != "" && strings.EqualFold(a.Saida, b.Entrada) {
		return true
	}
	for _, ta := range a.Tags {
		for _, tb := range b.Tags {
			if strings.EqualFold(ta, tb) {
				return true
			}
		}
	}
	return false
}

func montarSugestao(req PedidoComposicao, grupo []PecaInventariada, tokens []string) SugestaoComposicao {
	ids := make([]string, len(grupo))
	nomes := make([]string, len(grupo))
	repSoma, temaSoma := 0.0, 0.0
	temGates, exigeImg := true, false
	for i, p := range grupo {
		ids[i] = p.ID
		nomes[i] = nomeExibicao(p)
		repSoma += p.Reputacao
		temaSoma += aderenciaPeca(p, tokens)
		temGates = temGates && p.TemGate
		exigeImg = exigeImg || p.ExigeImagem
	}
	n := float64(len(grupo))
	aderencia := 0.7
	if req.Modo == ModoTema {
		aderencia = temaSoma / n
	}
	if len(grupo) >= 2 && grupo[0].Saida != "" && strings.EqualFold(grupo[0].Saida, grupo[1].Entrada) {
		aderencia += 0.15
		if aderencia > 1.0 {
			aderencia = 1.0
		}
	}
	nota := CalcularNotaComposicao(EntradaNota{
		MediaReputacao: repSoma / n,
		AderenciaTema:  aderencia,
		TemGates:       temGates,
		QtdPecas:       len(grupo),
	})
	comboNome, lat := EstimarComboComposicao(len(grupo), exigeImg)
	ultima := grupo[len(grupo)-1]
	resultado := strings.TrimSpace(ultima.Saida)
	if resultado == "" {
		resultado = "artefato composto validado"
	}
	resumo := fmt.Sprintf("Composição que encadeia %s para transformar %s em %s de forma automatizada.",
		strings.Join(nomes, " e "), primeiraEntrada(grupo[0]), resultado)
	return SugestaoComposicao{
		NomeSugerido:    gerarNomeCurto(grupo),
		Pecas:           ids,
		ResumoParagrafo: strings.ReplaceAll(resumo, "\n", " "),
		ResultadoFinal:  resultado,
		Nota:            nota,
		ComboEstimado:   comboNome,
		LatenciaEstS:    lat,
	}
}

func nomeExibicao(p PecaInventariada) string {
	if strings.TrimSpace(p.Nome) != "" {
		return p.Nome
	}
	return p.ID
}

func gerarNomeCurto(grupo []PecaInventariada) string {
	var partes []string
	vistos := make(map[string]struct{})
	for _, p := range grupo {
		for _, tk := range strings.Split(chavePeca(p), "-") {
			if tk == "" {
				continue
			}
			if _, ok := vistos[tk]; !ok {
				vistos[tk] = struct{}{}
				partes = append(partes, tk)
			}
		}
	}
	return SanitizarNomeComposicao(strings.Join(partes, "-"))
}

func primeiraEntrada(p PecaInventariada) string {
	if strings.TrimSpace(p.Entrada) != "" {
		return p.Entrada
	}
	return "entrada do usuário"
}
