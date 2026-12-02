package studioaudit

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// limiteAchados limita as ocorrências citadas no detalhe de um check.
const limiteAchados = 10

// limiteArquivo é o maior arquivo que a varredura de segredos lê.
const limiteArquivo = 2 << 20

type padraoSegredo struct {
	tipo string
	re   *regexp.Regexp
}

// padroesDeSegredo lista os padrões de chave privada, token e senha literal. O valor nunca sai do arquivo.
func padroesDeSegredo() []padraoSegredo {
	return []padraoSegredo{
		{"chave-privada", regexp.MustCompile(`-----BEGIN (?:[A-Z]+ )*PRIVATE KEY-----`)},
		{"token", regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{36}|AKIA[0-9A-Z]{16}|xox[baprs]-[A-Za-z0-9-]{10,}|sk-[A-Za-z0-9]{20,}`)},
		{"senha-literal", regexp.MustCompile(`(?i)["']?(?:password|passwd|senha|secret|token)["']?\s*[:=]\s*["'][^"'\s$]{8,}["']`)},
	}
}

// ignoraPasta diz se a varredura não entra na pasta.
func ignoraPasta(nome string) bool {
	return nome == ".git" || nome == "node_modules" || nome == "vendor"
}

// segredosNoTexto devolve "onde:linha (tipo)" de cada linha que casa um padrão. Texto binário não conta.
func segredosNoTexto(onde string, raw []byte) []string {
	if len(raw) > limiteArquivo || bytes.IndexByte(raw, 0) >= 0 {
		return nil
	}
	var out []string
	for i, linha := range strings.Split(string(raw), "\n") {
		for _, p := range padroesDeSegredo() {
			if p.re.MatchString(linha) {
				out = append(out, fmt.Sprintf("%s:%d (%s)", onde, i+1, p.tipo))
				break
			}
		}
	}
	return out
}

// checarSegredos varre o projeto e o zip atrás de chave privada, token e senha literal (AC-E06.5).
// O detalhe traz arquivo e linha, nunca o valor.
func checarSegredos(dest, zipPath string) Check {
	const id = "segredos"
	achados, err := percorrerTexto(dest, zipPath, segredosNoTexto)
	switch {
	case err != nil:
		return reprovado(id, err.Error())
	case len(achados) > 0:
		return reprovado(id, resumir(achados))
	}
	return Check{ID: id, Status: StatusAprovado}
}

func resumir(achados []string) string {
	n := len(achados)
	if n > limiteAchados {
		achados = achados[:limiteAchados]
	}
	return fmt.Sprintf("%d ocorrências: %s", n, strings.Join(achados, ", "))
}

// percorrerTexto aplica f a cada arquivo de texto do projeto e do zip. O .env.example fica de fora.
func percorrerTexto(dest, zipPath string, f func(onde string, raw []byte) []string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && ignoraPasta(d.Name()) {
			return fs.SkipDir
		}
		if d.IsDir() || d.Name() == ".env.example" {
			return nil
		}
		raw, errLer := os.ReadFile(p)
		if errLer != nil {
			return errLer
		}
		rel, _ := filepath.Rel(dest, p)
		out = append(out, f(filepath.ToSlash(rel), raw)...)
		return nil
	})
	if err != nil || zipPath == "" {
		return out, err
	}
	doZip, err := percorrerZip(zipPath, f)
	return append(out, doZip...), err
}

// percorrerZip aplica f a cada entrada de arquivo do zip, com o nome "<zip>!<entrada>".
func percorrerZip(zipPath string, f func(onde string, raw []byte) []string) ([]string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("zip ilegível: %v", err)
	}
	var out []string
	var errZip error
	for _, e := range zr.File {
		if e.FileInfo().IsDir() || filepath.Base(e.Name) == ".env.example" {
			continue
		}
		r, err := e.Open()
		if err != nil {
			errZip = err
			break
		}
		raw, err := io.ReadAll(io.LimitReader(r, limiteArquivo+1))
		if errClose := r.Close(); err == nil {
			err = errClose
		}
		if err != nil {
			errZip = err
			break
		}
		out = append(out, f(filepath.Base(zipPath)+"!"+e.Name, raw)...)
	}
	if err := zr.Close(); errZip == nil {
		errZip = err
	}
	return out, errZip
}

// nomeProibido reconhece .env, .env.*, *.pem, *.key e *_data.json. O .env.example é permitido.
func nomeProibido(caminho string) bool {
	base := filepath.Base(filepath.FromSlash(caminho))
	switch {
	case base == ".env", strings.HasPrefix(base, ".env.") && base != ".env.example":
		return true
	}
	return strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") || strings.HasSuffix(base, "_data.json")
}

// checarArquivosProibidos reprova .env, .pem, .key e *_data.json no projeto e no zip.
func checarArquivosProibidos(dest, zipPath string) Check {
	const id = "arquivos-proibidos"
	var achados []string
	err := filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && ignoraPasta(d.Name()) {
			return fs.SkipDir
		}
		if !d.IsDir() && nomeProibido(p) {
			rel, _ := filepath.Rel(dest, p)
			achados = append(achados, filepath.ToSlash(rel))
		}
		return nil
	})
	if err == nil && zipPath != "" {
		var doZip []string
		doZip, err = percorrerZip(zipPath, func(onde string, _ []byte) []string {
			if nomeProibido(onde[strings.Index(onde, "!")+1:]) {
				return []string{onde}
			}
			return nil
		})
		achados = append(achados, doZip...)
	}
	switch {
	case err != nil:
		return reprovado(id, err.Error())
	case len(achados) > 0:
		return reprovado(id, resumir(achados))
	}
	return Check{ID: id, Status: StatusAprovado}
}
