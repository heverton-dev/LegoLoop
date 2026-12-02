package chatperfil

import (
	"strings"
	"testing"
)

// Achado do teste real com ChatGPT Web: ids como #_r_10_ mudam a cada carga e não servem de seletor.
func TestColetaIgnoraIDDinamicoNoSeletor(t *testing.T) {
	js := JSColetarElementos()
	for _, quer := range []string{"idEstavel", "_r_", "radix-", "headlessui-"} {
		if !strings.Contains(js, quer) {
			t.Fatalf("o script deve tratar id dinamico (%s)", quer)
		}
	}
	if strings.Contains(js, "if (el.id) return") {
		t.Fatal("o id só vale quando for estável")
	}
}

// Teste real com ChatGPT Web: a resposta vem marcada por data-chatgpt-assistant-response.
func TestColetaReconheceARespostaDoAssistente(t *testing.T) {
	js := JSColetarElementos()
	if !strings.Contains(js, "data-chatgpt-assistant-response") {
		t.Fatal("o coletor deve reconhecer data-chatgpt-assistant-response como resposta")
	}
	if !strings.Contains(js, "'assistant'") {
		t.Fatal("o autor desse elemento deve sair como assistant")
	}
}

// Teste real: o botao Enviar so aparece com texto. O coletor digita uma sonda, coleta e limpa a caixa.
func TestColetaRevelaOBotaoEnviarComSondaELimpa(t *testing.T) {
	js := JSColetarElementos()
	for _, quer := range []string{"insertText", "sonda", "delete", "async"} {
		if !strings.Contains(js, quer) {
			t.Fatalf("o coletor deve conter %q", quer)
		}
	}
	if strings.Index(js, "insertText") > strings.Index(js, "querySelectorAll(alvos)") || strings.LastIndex(js, "delete") < strings.Index(js, "querySelectorAll(alvos)") {
		t.Fatal("a sonda entra antes da coleta e a limpeza vem depois")
	}
}

// Teste real: depois da navegação a caixa demora a nascer. O envio espera por ela antes de devolver SEM_CAIXA.
func TestEnvioEsperaACaixaNascer(t *testing.T) {
	js := JSEnviarPrompt(perfilValido(), "oi")
	if !strings.Contains(js, "esperarCaixa") || !strings.Contains(js, "SEM_CAIXA") {
		t.Fatal("o envio deve esperar a caixa e só depois devolver SEM_CAIXA")
	}
}
