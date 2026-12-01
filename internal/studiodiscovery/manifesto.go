package studiodiscovery

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GerarManifestoOnda gera wave_manifest.v1 com slugs/cores unicos e sub-lotes <= 5 + handoff.
func GerarManifestoOnda(ranqueados []CandidatoRanqueado, opts OpcoesManifesto) (WaveManifest, error) {
	if len(ranqueados) == 0 {
		return WaveManifest{}, fmt.Errorf("%w: lista de ranqueados vazia", ErrEntradaInvalida)
	}
	cat, err := validarPalavraUnica(opts.Categoria, "categoria")
	if err != nil {
		return WaveManifest{}, err
	}
	tamSublote, universo, err := resolverParametrosManifesto(opts)
	if err != nil {
		return WaveManifest{}, err
	}
	apps, primeiraPalavra, err := montarAppsOnda(ranqueados, cat, opts.PaletaBloqueada)
	if err != nil {
		return WaveManifest{}, err
	}
	catSlug := strings.ToLower(removerAcentosASCII(cat))
	handoff := fmt.Sprintf("roadmap_suite_studio_%s_handoff_01_%s.md", catSlug, primeiraPalavra)
	manifest := WaveManifest{
		SchemaVersion: SchemaWaveManifest, VerticalAlvo: strings.TrimSpace(opts.VerticalAlvo),
		AppAncora: strings.TrimSpace(opts.AppAncora), Categoria: cat,
		UniversoDescoberta: universo, SelecaoFinal: len(apps), TamanhoSublote: tamSublote,
		Apps: apps, ArquivoHandoff: handoff, Sublotes: fatiarSublotes(apps, tamSublote, handoff),
	}
	if dir := strings.TrimSpace(opts.DirSaida); dir != "" {
		if err := gravarJSONAtomico(filepath.Join(dir, NomeArquivoWaveManifest), manifest); err != nil {
			return WaveManifest{}, err
		}
	}
	return manifest, nil
}

// CarregarManifestoOnda le e decodifica um arquivo wave_manifest.json do disco.
func CarregarManifestoOnda(caminho string) (WaveManifest, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return WaveManifest{}, fmt.Errorf("studiodiscovery: ler manifesto %s: %w", filepath.ToSlash(caminho), err)
	}
	var m WaveManifest
	if err := json.Unmarshal(dados, &m); err != nil {
		return WaveManifest{}, fmt.Errorf("%w: decodificar manifesto: %v", ErrEntradaInvalida, err)
	}
	return m, nil
}

func resolverParametrosManifesto(opts OpcoesManifesto) (int, int, error) {
	tam := opts.TamanhoSublote
	if tam == 0 {
		tam = TamanhoSublotePadrao
	}
	if tam < 1 || tam > TamanhoSublotePadrao {
		return 0, 0, fmt.Errorf("%w: tamanho_sublote %d fora de [1,%d]", ErrEntradaInvalida, tam, TamanhoSublotePadrao)
	}
	univ := opts.UniversoDescoberta
	if univ <= 0 {
		univ = UniversoDescobertaPadrao
	}
	return tam, univ, nil
}

func montarAppsOnda(ranqueados []CandidatoRanqueado, cat string, bloqInicial []string) ([]AppOnda, string, error) {
	paleta := append([]string(nil), bloqInicial...)
	slugs := make(map[string]bool, len(ranqueados))
	apps := make([]AppOnda, 0, len(ranqueados))
	var primeiraPalavra string
	for i, r := range ranqueados {
		id, err := NormalizarIdentidade(r.Nome, cat)
		if err != nil {
			return nil, "", err
		}
		if slugs[id.Slug] {
			return nil, "", fmt.Errorf("%w: slug duplicado %s", ErrEntradaInvalida, id.Slug)
		}
		slugs[id.Slug] = true
		par, err := resolverParApp(r, paleta)
		if err != nil {
			return nil, "", err
		}
		paleta = append(paleta, par.CorHex, par.BrandTextHex)
		if i == 0 {
			primeiraPalavra = id.Palavra
		}
		ordem := i + 1
		apps = append(apps, AppOnda{
			Ordem: ordem, Nome: id.Nome, Slug: id.Slug, Cookie: id.Cookie, Pacote: id.Pacote,
			ArquivoSpec: fmt.Sprintf("spec_%02d_studio_%s.md", ordem, id.Palavra),
			CorHex:      par.CorHex, BrandTextHex: par.BrandTextHex,
			ContrasteDarkMin: par.ContrasteDarkMin, ContrasteLightMin: par.ContrasteLightMin,
			Score: r.Score,
		})
	}
	return apps, primeiraPalavra, nil
}

func resolverParApp(r CandidatoRanqueado, paleta []string) (ParCores, error) {
	if strings.TrimSpace(r.CorHex) != "" || strings.TrimSpace(r.BrandTextHex) != "" {
		return ValidarParCores(r.CorHex, r.BrandTextHex, paleta)
	}
	return AlocarParCores(paleta)
}

func fatiarSublotes(apps []AppOnda, tamSublote int, handoff string) [][]string {
	sublotes := make([][]string, 0, (len(apps)+tamSublote-1)/tamSublote+1)
	for i := 0; i < len(apps); i += tamSublote {
		fim := min(i+tamSublote, len(apps))
		lote := make([]string, 0, fim-i)
		for _, a := range apps[i:fim] {
			lote = append(lote, a.ArquivoSpec)
		}
		sublotes = append(sublotes, lote)
	}
	sublotes = append(sublotes, []string{handoff})
	return sublotes
}

func gravarJSONAtomico(destino string, valor any) error {
	dir := filepath.Dir(destino)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("studiodiscovery: criar diretorio %s: %w", filepath.ToSlash(dir), err)
	}
	dados, err := json.MarshalIndent(valor, "", "  ")
	if err != nil {
		return fmt.Errorf("studiodiscovery: serializar json: %w", err)
	}
	dados = append(dados, '\n')
	tmp := destino + ".tmp"
	if err := os.WriteFile(tmp, dados, 0o644); err != nil {
		return fmt.Errorf("studiodiscovery: gravar temporario %s: %w", filepath.ToSlash(tmp), err)
	}
	if err := os.Rename(tmp, destino); err != nil {
		return fmt.Errorf("studiodiscovery: renomear para %s: %w", filepath.ToSlash(destino), err)
	}
	return nil
}
