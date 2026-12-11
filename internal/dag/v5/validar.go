package v5

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// Opcoes ajusta a validação.
type Opcoes struct {
	PermitirMarcadores bool // espelha --allow-placeholders do validador Python
}

// Resumo traz as contagens do documento, sempre lidas sem pânico.
type Resumo struct {
	DagID, Versao, Tier             string
	Nos, Clusters, Contratos, Ondas int
	Aciclico                        bool
}

// Resultado é a decisão do validador.
type Resultado struct {
	Aprovado bool
	Erros    []Erro
	Resumo   Resumo
}

// ctx acumula os erros em ordem determinística.
type ctx struct {
	op    Opcoes
	erros []Erro
}

func (c *ctx) falha(codigo error, caminho, formato string, args ...any) {
	c.erros = append(c.erros, Erro{Codigo: codigo, Caminho: caminho, Mensagem: fmt.Sprintf(formato, args...)})
}

// regra é uma verificação sobre a raiz do documento.
type regra func(c *ctx, raiz obj)

// regras lista as verificações na ordem de execução.
func regras() []regra {
	return []regra{regraMarcadores, regraSecoes, regraClusters, regraNosEstrutura, regraCampos, regraChamadas, regraContexto, regraGovernanca, regraTier, regraOrcamento, regraLinters, regraTransitivo, regraRotas, regraOndas, regraReferencias}
}

// Validar nunca entra em pânico, qualquer que seja a entrada.
func Validar(dados []byte, op Opcoes) Resultado {
	raiz, e := lerRaiz(dados)
	if e != nil {
		return Resultado{Erros: []Erro{*e}}
	}
	c := &ctx{op: op}
	for _, r := range regras() {
		r(c, raiz)
	}
	return Resultado{Aprovado: len(c.erros) == 0, Erros: c.erros, Resumo: resumir(raiz)}
}

// lerRaiz decodifica um único objeto JSON.
func lerRaiz(dados []byte) (obj, *Erro) {
	dec := json.NewDecoder(bytes.NewReader(dados))
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, &Erro{Codigo: ErrV5JSON, Caminho: "$", Mensagem: err.Error()}
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, &Erro{Codigo: ErrV5JSON, Caminho: "$", Mensagem: "conteúdo extra após o objeto"}
	}
	raiz, ok := v.(map[string]any)
	if !ok {
		return nil, &Erro{Codigo: ErrV5JSON, Caminho: "$", Mensagem: "a raiz deve ser um objeto"}
	}
	return raiz, nil
}

// resumir lê as contagens sem assumir tipos.
func resumir(raiz obj) Resumo {
	r := Resumo{DagID: textoOuVazio(raiz, "dag_id"), Versao: textoOuVazio(raiz, "version")}
	pca, _ := objeto(raiz, "process_conformation_analysis")
	r.Tier = textoOuVazio(pca, "complexity_tier")
	nos, _ := lista(raiz, "nodes")
	r.Nos = len(nos)
	cl, _ := objeto(raiz, "clusters")
	r.Clusters = len(cl)
	reg, _ := objeto(raiz, "ir_contract_registry")
	ct, _ := objeto(reg, "contracts")
	r.Contratos = len(ct)
	return r
}
