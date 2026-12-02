package studioarchitect

import (
	"errors"
	"strings"
	"testing"
)

// matrizDoProtocolo usa o cabeçalho de 5 colunas do protocolo REA de origem.
const matrizDoProtocolo = `
## Matriz de Rastreabilidade
| Rota / Tela Legada | Regra de Negócio & Dados | Fatia Go Destino (` + "`internal/<dominio>`" + `) | Status (` + "`Migrado` / `Edge PWA` / `Adiado` / `Descartado`" + `) | Justificativa |
| :--- | :--- | :--- | :--- | :--- |
| POST /api/orders | Calcula frete | internal/pedidos | Migrado | Paridade 100% |
| Tela de scanner | Leitura de código | web/ | Edge PWA | |
| Relatório PDF | Exporta mensal | - | Adiado | Depende do núcleo de impressão |
| Tema antigo | Cores fixas | - | Descartado | Sem uso |
`

func TestValidarMatrizAceitaOCabecalhoDoProtocolo(t *testing.T) {
	if err := ValidarEspecificacao(gravarEspec(t, especOK+matrizDoProtocolo), true); err != nil {
		t.Fatalf("matriz no formato do protocolo rejeitada: %v", err)
	}
}

func TestValidarMatrizDoProtocoloReprova(t *testing.T) {
	casos := map[string]string{
		"adiado sem justificativa":     strings.Replace(matrizDoProtocolo, "| Adiado | Depende do núcleo de impressão |", "| Adiado | |", 1),
		"descartado sem justificativa": strings.Replace(matrizDoProtocolo, "| Descartado | Sem uso |", "| Descartado | |", 1),
		"status desconhecido":          strings.Replace(matrizDoProtocolo, "| Edge PWA |", "| Quase |", 1),
		"destino vazio":                strings.Replace(matrizDoProtocolo, "| internal/pedidos |", "| |", 1),
	}
	for nome, matriz := range casos {
		if err := ValidarEspecificacao(gravarEspec(t, especOK+matriz), true); !errors.Is(err, ErrMatrizInvalida) {
			t.Fatalf("%s: esperava ErrMatrizInvalida, obteve %v", nome, err)
		}
	}
}

func TestValidarMatrizExigeAsColunasPeloCabecalho(t *testing.T) {
	semColuna := map[string]string{
		"sem status":        "| Origem | Destino | Motivo |\n| --- | --- | --- |\n| Login | internal/auth | x |\n",
		"sem justificativa": "| Origem | Destino | Status |\n| --- | --- | --- |\n| Login | internal/auth | migrado |\n",
		"sem destino":       "| Origem | Status | Motivo |\n| --- | --- | --- |\n| Login | migrado | x |\n",
	}
	for nome, tabela := range semColuna {
		md := especOK + "\n## Matriz de Rastreabilidade\n" + tabela
		err := ValidarEspecificacao(gravarEspec(t, md), true)
		if !errors.Is(err, ErrMatrizInvalida) || !strings.Contains(err.Error(), "coluna") {
			t.Fatalf("%s: esperava ErrMatrizInvalida citando a coluna, obteve %v", nome, err)
		}
	}
}

func TestValidarMatrizAceitaStatusComRealce(t *testing.T) {
	md := especOK + "\n## Matriz de Rastreabilidade\n| Origem | Destino | Status | Motivo |\n| --- | --- | --- | --- |\n| Login | internal/auth | **`Migrado`** | |\n"
	if err := ValidarEspecificacao(gravarEspec(t, md), true); err != nil {
		t.Fatalf("status com realce deve valer: %v", err)
	}
}

func TestValidarMatrizColunasEmQualquerOrdem(t *testing.T) {
	md := especOK + "\n## Matriz de Rastreabilidade\n| Origem | Motivo | Status | Destino |\n| --- | --- | --- | --- |\n| Login | | Migrado | internal/auth |\n| Relatório | sem uso | Descartado | - |\n"
	if err := ValidarEspecificacao(gravarEspec(t, md), true); err != nil {
		t.Fatalf("ordem das colunas vem do cabeçalho: %v", err)
	}
}
