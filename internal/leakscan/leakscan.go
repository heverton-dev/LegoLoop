// Package leakscan lista os arquivos de texto (transcripts .jsonl, logs) que guardam segredos em texto puro.
// A saída nunca traz o valor: só o tipo, a contagem e um prefixo de hash para distinguir segredos repetidos.
package leakscan

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const tetoArquivo = 512 << 20 // 512 MB

type padrao struct {
	Tipo string
	Re   *regexp.Regexp
}

func padroes() []padrao {
	return []padrao{
		{"chave-privada", regexp.MustCompile(`-----BEGIN (?:[A-Z]+ )*PRIVATE KEY-----`)},
		{"token-github", regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{36}`)},
		{"chave-aws", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
		{"token-slack", regexp.MustCompile(`xox[baprs]-[A-Za-z0-9-]{10,}`)},
		{"chave-sk", regexp.MustCompile(`sk-[A-Za-z0-9_-]{16,}`)},
		{"chave-google", regexp.MustCompile(`AIza[0-9A-Za-z_-]{35}|AQ\.[A-Za-z0-9_-]{30,}`)},
		{"variavel-secreta", regexp.MustCompile(`(?i)\b[A-Z0-9_]*(?:SECRET|TOKEN|API_KEY|APIKEY|PASSWORD)[A-Z0-9_]*[ \t]*=[ \t]*["']?[A-Za-z0-9/+_.-]{16,}`)},
	}
}

// Achado agrupa as ocorrências de um tipo em um arquivo.
type Achado struct {
	Tipo        string   `json:"tipo"`
	Ocorrencias int      `json:"ocorrencias"`
	Distintos   int      `json:"distintos"`
	Hashes      []string `json:"hashes"`
}

// Arquivo é um arquivo com pelo menos um achado.
type Arquivo struct {
	Caminho string   `json:"caminho"`
	Bytes   int64    `json:"bytes"`
	Achados []Achado `json:"achados"`
}

func extensaoAlvo(nome string) bool {
	switch strings.ToLower(filepath.Ext(nome)) {
	case ".jsonl", ".json", ".log", ".txt", ".md":
		return true
	}
	return false
}

// Escanear varre as pastas e devolve só os arquivos com achados, do mais crítico ao menos.
func Escanear(pastas []string) ([]Arquivo, error) {
	var res []Arquivo
	ps := padroes()
	for _, raiz := range pastas {
		err := filepath.WalkDir(raiz, func(caminho string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !extensaoAlvo(d.Name()) {
				return nil
			}
			info, err := d.Info()
			if err != nil || info.Size() > tetoArquivo {
				return nil
			}
			raw, err := os.ReadFile(caminho)
			if err != nil {
				return nil
			}
			if a := escanearTexto(raw, ps); len(a) > 0 {
				res = append(res, Arquivo{Caminho: caminho, Bytes: info.Size(), Achados: a})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(res, func(i, j int) bool { return total(res[i]) > total(res[j]) })
	return res, nil
}

func total(a Arquivo) int {
	n := 0
	for _, x := range a.Achados {
		n += x.Ocorrencias
	}
	return n
}

func escanearTexto(raw []byte, ps []padrao) []Achado {
	var out []Achado
	for _, p := range ps {
		m := p.Re.FindAll(raw, -1)
		if len(m) == 0 {
			continue
		}
		vistos := map[string]bool{}
		for _, v := range m {
			h := sha256.Sum256(v)
			vistos[hex.EncodeToString(h[:])[:8]] = true
		}
		hashes := make([]string, 0, len(vistos))
		for h := range vistos {
			hashes = append(hashes, h)
		}
		sort.Strings(hashes)
		if len(hashes) > 5 {
			hashes = hashes[:5]
		}
		out = append(out, Achado{Tipo: p.Tipo, Ocorrencias: len(m), Distintos: len(vistos), Hashes: hashes})
	}
	return out
}
