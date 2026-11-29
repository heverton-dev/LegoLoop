// Package artefato fixa o padrão de nome dos artefatos do ciclo (INTENT, SPEC, PLAN, ROUTE, DAG):
// todo arquivo gravado por um motor segue YYYY-MM-DD_<TIPO>_<TEMA>.<ext>. Nome sem data nunca sai de um motor.
package artefato

import (
	"regexp"
	"strings"
	"time"
)

const (
	formatoData = "2006-01-02"
	maxTema     = 30
	temaPadrao  = "GERADA"
)

var (
	datadoRe     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}_`)
	dataDocRe    = regexp.MustCompile(`(?m)^date:\s*(\d{4}-\d{2}-\d{2})\s*$`)
	tituloDocRe  = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	naoAlfanumRe = regexp.MustCompile(`[^A-Z0-9]+`)
)

// Datado diz se o nome do arquivo começa com a data AAAA-MM-DD e um sublinhado.
func Datado(base string) bool { return datadoRe.MatchString(base) }

// Derivar devolve o nome datado do artefato de tipo para, a partir do nome do artefato de tipo de.
// Entrada datada troca só o tipo e a extensão. Entrada sem data ganha data (a do cabeçalho "date:" do texto, ou now)
// e um tema tirado do título do texto. O resultado sempre começa com a data.
func Derivar(base, de, para, ext string, now time.Time, texto string) string {
	if Datado(base) && strings.Contains(base, "_"+de) {
		nome := strings.Replace(base, "_"+de, "_"+para, 1)
		return strings.TrimSuffix(nome, extensao(nome)) + ext
	}
	return dataDe(texto, now) + "_" + para + "_" + temaDe(texto) + ext
}

func extensao(nome string) string {
	if i := strings.LastIndex(nome, "."); i > 0 {
		return nome[i:]
	}
	return ""
}

func dataDe(texto string, now time.Time) string {
	if m := dataDocRe.FindStringSubmatch(texto); m != nil {
		return m[1]
	}
	return now.Format(formatoData)
}

// temaDe tira o tema do primeiro título do texto (depois dos dois pontos, se houver) em MAIÚSCULAS ASCII.
func temaDe(texto string) string {
	m := tituloDocRe.FindStringSubmatch(texto)
	if m == nil {
		return temaPadrao
	}
	titulo := m[1]
	if i := strings.Index(titulo, ":"); i >= 0 {
		titulo = titulo[i+1:]
	}
	return Tema(titulo)
}

// Tema normaliza um texto livre em tema de nome de arquivo: MAIÚSCULAS ASCII, separadas por sublinhado,
// com no máximo 30 caracteres. Texto sem letra nem número vira GERADA.
func Tema(s string) string {
	tema := strings.Trim(naoAlfanumRe.ReplaceAllString(strings.ToUpper(s), "_"), "_")
	if len(tema) > maxTema {
		tema = strings.Trim(tema[:maxTema], "_")
	}
	if tema == "" {
		return temaPadrao
	}
	return tema
}

// Nome monta o nome datado YYYY-MM-DD_TIPO_TEMA.ext de um artefato.
func Nome(data time.Time, tipo, tema, ext string) string {
	return data.Format(formatoData) + "_" + tipo + "_" + Tema(tema) + ext
}
