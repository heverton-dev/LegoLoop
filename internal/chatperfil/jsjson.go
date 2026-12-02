package chatperfil

import (
	"fmt"
	"strings"
)

// argumentosJSON junta os valores como lista de argumentos JSON separados por vírgula.
func argumentosJSON(valores ...string) string {
	partes := make([]string, len(valores))
	for i, v := range valores {
		partes[i] = jsonTexto(v)
	}
	return strings.Join(partes, ", ")
}

// jsonLista serializa uma lista de textos como array JSON ([] para lista vazia ou nula).
func jsonLista(valores []string) string {
	partes := make([]string, len(valores))
	for i, v := range valores {
		partes[i] = jsonTexto(v)
	}
	return "[" + strings.Join(partes, ",") + "]"
}

// jsonTexto serializa um texto como literal JSON, igual ao encoding/json: escapa aspas, barra,
// controles, <, > e &, e os separadores U+2028 e U+2029. Nunca falha, então não devolve erro.
func jsonTexto(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r < 0x20 || r == '<' || r == '>' || r == '&' || r == 0x2028 || r == 0x2029:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
