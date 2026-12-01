package studiodeploy

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reTituloHTML = regexp.MustCompile(`(?is)<title>(.*?)</title>`)
	reCorBrand   = regexp.MustCompile(`--kf-app-brand:\s*(#[0-9a-fA-F]{6})`)
)

// InspecionarEValidarZip valida seguranca anti-zip-slip e exige Dockerfile e stack YAML (qualquer linguagem).
func InspecionarEValidarZip(caminhoZip string) (MetadadosPacote, error) {
	raw, err := os.ReadFile(caminhoZip)
	if err != nil {
		return MetadadosPacote{}, fmt.Errorf("%w: ler zip %q: %v", ErrPacoteInvalido, caminhoZip, err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return MetadadosPacote{}, fmt.Errorf("%w: zip corrompido", ErrPacoteInvalido)
	}
	meta := MetadadosPacote{
		Slug:     slugDeNomeZip(caminhoZip),
		Cor:      "#22D3EE",
		Arquivos: make(map[string][]byte),
	}
	for _, f := range zr.File {
		if err := processarEntradaZip(f, &meta); err != nil {
			return MetadadosPacote{}, err
		}
	}
	if meta.DockerfilePath == "" || meta.StackPath == "" {
		return MetadadosPacote{}, fmt.Errorf("%w: Dockerfile (%q) e docker-stack.yml (%q) obrigatorios",
			ErrPacoteInvalido, meta.DockerfilePath, meta.StackPath)
	}
	if meta.Nome == "" {
		meta.Nome = nomeBonitoDeSlug(meta.Slug)
	}
	return meta, nil
}

func processarEntradaZip(f *zip.File, meta *MetadadosPacote) error {
	rel := strings.ReplaceAll(filepath.ToSlash(f.Name), "\\", "/")
	if rel == "" || strings.HasPrefix(rel, "/") || strings.Contains(rel, "..") {
		return fmt.Errorf("%w: caminho invalido %q", ErrPacoteInvalido, rel)
	}
	if f.FileInfo().IsDir() || strings.HasPrefix(rel, "__MACOSX/") {
		return nil
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	dados, err := io.ReadAll(io.LimitReader(rc, 4<<20))
	_ = rc.Close()
	if err != nil {
		return err
	}
	meta.Arquivos[rel] = dados
	extrairMetadadosEntrada(rel, string(dados), meta)
	return nil
}

func extrairMetadadosEntrada(rel, txt string, meta *MetadadosPacote) {
	base := strings.ToLower(filepath.Base(rel))
	switch {
	case base == "dockerfile":
		meta.DockerfilePath = rel
	case base == "docker-stack.yml" || base == "docker-stack.yaml" || base == "stack.yml":
		meta.StackPath = rel
	case base == ".env.example":
		meta.EnvExample = txt
	case strings.HasSuffix(base, "index.html"):
		if m := reTituloHTML.FindStringSubmatch(txt); len(m) == 2 {
			partes := strings.Split(strings.TrimSpace(m[1]), "•")
			meta.Nome = strings.TrimSpace(partes[0])
			if len(partes) > 1 {
				meta.Tagline = strings.TrimSpace(partes[1])
			}
		}
		if m := reCorBrand.FindStringSubmatch(txt); len(m) == 2 {
			meta.Cor = strings.ToUpper(m[1])
		}
	}
}

func slugDeNomeZip(caminho string) string {
	b := strings.ToLower(strings.TrimSuffix(filepath.Base(caminho), filepath.Ext(caminho)))
	b = strings.TrimSuffix(b, "-go-pack")
	b = strings.TrimSuffix(b, "-pack")
	return b
}

func nomeBonitoDeSlug(slug string) string {
	partes := strings.Split(slug, "-")
	for i, p := range partes {
		if len(p) > 0 {
			partes[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(partes, " ")
}
