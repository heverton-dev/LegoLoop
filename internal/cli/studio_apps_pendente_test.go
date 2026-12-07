package cli

import (
	"strings"
	"testing"
)

// Achado do teste do operador: o agente viu exit 3 e não repassou a pergunta. O stderr agora diz o que fazer.
func TestStudioAppsIniciarPendenteOrientaOAgenteNoStderr(t *testing.T) {
	casos := map[string]string{"origem": "--origem", "modo": "--modo", "chat": "--chat", "conta": "--conta"}
	args := map[string][]string{
		"origem": {"--json"},
		"modo":   {"--json", "--origem", "descoberta"},
		"chat":   {"--json", "--origem", "descoberta", "--modo", "automacao"},
		"conta":  {"--json", "--origem", "descoberta", "--modo", "automacao", "--chat", "chatgpt"},
	}
	for id, flag := range casos {
		code, _, errOut, _ := rodarIniciar(t, homeComCardapio(t), "", args[id]...)
		if code != 3 || !strings.Contains(errOut, "pergunte ao operador") || !strings.Contains(errOut, flag) {
			t.Fatalf("%s: code=%d stderr=%q", id, code, errOut)
		}
	}
}
