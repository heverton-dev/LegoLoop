package v5

import (
	"fmt"
	"sort"
	"strings"
)

const secaoProtocolo = "_harness_conformation_protocol"

// regraMarcadores reprova a seção de protocolo e os marcadores não resolvidos,
// a menos que a opção PermitirMarcadores esteja ligada.
func regraMarcadores(c *ctx, raiz obj) {
	if c.op.PermitirMarcadores {
		return
	}
	if _, ok := raiz[secaoProtocolo]; ok {
		c.falha(ErrV5Marcador, secaoProtocolo, "a seção %s deve ser removido", secaoProtocolo)
	}
	colherMarcadores(c, "", raiz)
}

// colherMarcadores percorre a árvore em ordem de chave e reporta cada texto com marcador.
func colherMarcadores(c *ctx, caminho string, v any) {
	switch x := v.(type) {
	case map[string]any:
		chaves := make([]string, 0, len(x))
		for k := range x {
			chaves = append(chaves, k)
		}
		sort.Strings(chaves)
		for _, k := range chaves {
			colherMarcadores(c, juntar(caminho, k), x[k])
		}
	case []any:
		for i, item := range x {
			colherMarcadores(c, fmt.Sprintf("%s[%d]", caminho, i), item)
		}
	case string:
		if temMarcador(x) {
			c.falha(ErrV5Marcador, caminho, "marcador não resolvido: %s", x)
		}
	}
}

// temMarcador replica \{\{[^}]+\}\}: duas chaves, ao menos um caractere sem chave, duas chaves.
func temMarcador(s string) bool {
	for resto := s; ; {
		ini := strings.Index(resto, "{{")
		if ini < 0 {
			return false
		}
		corpo := resto[ini+2:]
		fim := strings.IndexByte(corpo, '}')
		if fim < 0 {
			return false
		}
		if fim > 0 && strings.HasPrefix(corpo[fim:], "}}") {
			return true
		}
		// Toda abertura antes desse "}" falha do mesmo jeito; retoma a partir dele.
		resto = corpo[fim:]
	}
}
