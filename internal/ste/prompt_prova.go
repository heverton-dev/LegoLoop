package ste

import (
	"fmt"
	"strings"
)

func pecaRegrasConcisaoPuro(pausa Pausa) string {
	var b strings.Builder
	b.WriteString("## 5. DIRETIVAS DE CONCISÃO & PAUSA\n")
	b.WriteString("- PROIBIDO introduções, preâmbulos, saudações ou explicações prolixas.\n")
	b.WriteString("- Quando o usuário responder confirmações (ex.: '1', 'seguir', 'sim'), vá DIRETO à execução e reporte o resultado.\n")
	b.WriteString("- Respostas estritamente limitadas a 1 a 3 linhas por bloco.\n")
	b.WriteString("- PROIBIDO re-resumir artefatos ou diffs após a entrega.\n")
	fmt.Fprintf(&b, "- **Diretiva de Pausa:** %s\n\n", diretivaPausaPuro(pausa))
	return b.String()
}

func diretivaPausaPuro(pausa Pausa) string {
	switch pausa {
	case PausaNunca:
		return "Exiba a ação e prossiga sem aguardar aprovação."
	case PausaSempre:
		return "Pare e aguarde a aprovação do usuário antes de toda ação com efeito."
	default:
		return "Pare e aguarde a aprovação do usuário apenas em ações destrutivas (deleção, sobrescrita, git reset/clean, drop de dados)."
	}
}

func pausaProva(pausa Pausa) string {
	switch pausa {
	case PausaNunca:
		return "Pausa: desativada. Exiba a ação e prossiga."
	case PausaSempre:
		return "Pausa: antes de toda ação com efeito, peça [1] seguir | [2] personalizar | [0] cancelar."
	default:
		return "Pausa: antes de ação destrutiva ou irreversível, peça [1] seguir | [2] personalizar | [0] cancelar."
	}
}

// promptProva gera o modo compacto: prosa curta em grupos, prova inline, Recomendação final.
func promptProva(pausa Pausa) string {
	return "# STE-PT modo prova\n" +
		"Pensamento: telegráfico, <= 5 linhas, sem log inteiro.\n" +
		"Escrita: PT-BR, voz ativa, 1 ideia/frase (<= 20 palavras), sem hedging, um termo/entidade, com artigos.\n" +
		"Formato: uma frase por linha, sem linha em branco entre frases; proibido parágrafo, título, tabela, separador ou lista numerada.\n" +
		"Prova: todo fato leva (arquivo:linha ou comando); sem prova, verifique antes. Proibido \"Não verificado\", pendência ou próxima etapa; Citar documento não é prova.\n" +
		"Última linha: \"Recomendação:\" com 1 ação, separada por uma linha em branco.\n" +
		pausaProva(pausa) + "\n" +
		"Tetos: 15 linhas e 130 palavras. Só gere detalhe em arquivo se o usuário pedir \"detalhe\". Resposta \"1\", \"sim\" ou \"seguir\": execute.\n" +
		"Exemplo:\n" +
		"A correção concluiu (internal/cli/homologar.go:349).\n" +
		"O arquivo aponta para o host canônico.\n" +
		"\n" +
		"Recomendação: autorizar a execução do próximo par.\n"
}
