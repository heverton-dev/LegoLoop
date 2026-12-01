package geminicreator

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reItemOnda      = regexp.MustCompile(`(?m)^\s*[\*\-]\s*\[([ xX])\]\s*\*\*#?(\d+)\s+([^(]+?)\s*\(` + "`" + `([a-z0-9-]+)` + "`" + `\)\*\*`)
	reProximoApp    = regexp.MustCompile(`(?m)Pr[oó]xima Aplica[cç][aã]o[^:\n]*:\*\*\s*#?\d+\s+([^(]+?)\s*\(` + "`" + `([a-z0-9-]+)` + "`" + `\)`)
	reProximoBastao = regexp.MustCompile(`(?i)Pr[oó]ximo bast[aã]o de handoff\s*\(` + "`" + `([^` + "`" + `]+\.md)` + "`" + `\)`)
	reSecao02       = regexp.MustCompile(`(?m)^##\s+0\.2\b.*$`)
	reSlugPrompt    = regexp.MustCompile(`(?m)^-\s*Slug:\s*([a-z0-9-]+)`)
	reNomePrompt    = regexp.MustCompile(`(?m)^-\s*Nome vis[ií]vel:\s*(.+)$`)
	reTituloSpec    = regexp.MustCompile(`(?m)^#\s+[^—\-\n]+[—\-]\s*([^(]+?)\s*\(` + "`" + `([a-z0-9-]+)` + "`" + `\)`)
	reNumeroArquivo = regexp.MustCompile(`(?:spec|handoff)_(\d{1,3})_`)
)

// ValidarAlvo confere se o alvo escolhido e chrome ou gemini-app.
func ValidarAlvo(alvo Alvo) error {
	if alvo != AlvoChrome && alvo != AlvoGeminiApp {
		return fmt.Errorf("%w: %q", ErrAlvoInvalido, alvo)
	}
	return nil
}

// ValidarArquivos exige 2 arquivos (app inicial: spec + mestre) ou 3 arquivos (bastao + spec + mestre).
func ValidarArquivos(arquivos []string) error {
	if len(arquivos) < 2 || len(arquivos) > 3 {
		return fmt.Errorf("%w: esperado 2 ou 3 arquivos, recebido %d", ErrEntradaInvalida, len(arquivos))
	}
	for _, arq := range arquivos {
		info, err := os.Stat(strings.TrimSpace(arq))
		if err != nil || info.IsDir() {
			return fmt.Errorf("%w: arquivo ausente %q", ErrEntradaInvalida, arq)
		}
	}
	return nil
}

// MontarBastaoInicial cria o contexto da primeira aplicacao (2 arquivos: spec + mestre, sem handoff previo).
func MontarBastaoInicial(specArq, mestreArq, promptCustom string) (Bastao, error) {
	dados, err := os.ReadFile(specArq)
	if err != nil {
		return Bastao{}, fmt.Errorf("%w: ler spec %q: %v", ErrEntradaInvalida, specArq, err)
	}
	texto := strings.ReplaceAll(string(dados), "\r\n", "\n")
	nome, slug := "", ""
	if m := reTituloSpec.FindStringSubmatch(texto); m != nil {
		nome, slug = strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
	}
	if slug == "" {
		base := strings.TrimSuffix(filepath.Base(specArq), filepath.Ext(specArq))
		slug = strings.ToLower(strings.ReplaceAll(base, "_", "-"))
	}
	if nome == "" {
		nome = slug
	}
	prompt := strings.TrimSpace(promptCustom)
	if prompt == "" {
		prompt = fmt.Sprintf("Criar a aplicacao %s (%s) seguindo rigorosamente a especificacao individual (%s) e a especificacao mestre (%s), gerando preview HTML, pacote zip e o bastao de handoff para a proxima aplicacao.",
			nome, slug, filepath.Base(specArq), filepath.Base(mestreArq))
	}
	return Bastao{Slug: slug, Nome: nome, Prompt: prompt}, nil
}

// LocalizarHandoffGerado encontra o arquivo *handoff*.md recem-criado na pasta de saida.
func LocalizarHandoffGerado(dirSaida, anterior string) string {
	entradas, err := os.ReadDir(dirSaida)
	if err != nil {
		return ""
	}
	antBase := strings.ToLower(filepath.Base(anterior))
	for _, e := range entradas {
		if e.IsDir() {
			continue
		}
		low := strings.ToLower(e.Name())
		if strings.HasSuffix(low, ".md") && strings.Contains(low, "handoff") && low != antBase {
			return filepath.Join(dirSaida, e.Name())
		}
	}
	return ""
}

// ParseBastao le o arquivo de handoff e extrai prompt, slug, nome e fila da onda.
func ParseBastao(caminho string) (Bastao, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Bastao{}, fmt.Errorf("%w: ler bastao %q: %v", ErrEntradaInvalida, caminho, err)
	}
	texto := strings.ReplaceAll(string(dados), "\r\n", "\n")
	prompt, err := extrairPromptSecao02(texto)
	if err != nil {
		return Bastao{}, err
	}
	b := Bastao{
		Caminho:       caminho,
		Prompt:        prompt,
		Itens:         extrairItensOnda(texto),
		ProximoBastao: extrairProximoBastao(texto),
	}
	preencherIdentidade(&b, texto)
	return b, nil
}

func extrairPromptSecao02(texto string) (string, error) {
	loc := reSecao02.FindStringIndex(texto)
	if loc == nil {
		return "", fmt.Errorf("%w: secao 0.2 nao encontrada", ErrEntradaInvalida)
	}
	trecho := texto[loc[1]:]
	ini := strings.Index(trecho, "```")
	if ini < 0 {
		return "", fmt.Errorf("%w: trecho de prompt ausente na secao 0.2", ErrEntradaInvalida)
	}
	aposIni := trecho[ini+3:]
	if nl := strings.IndexByte(aposIni, '\n'); nl >= 0 {
		aposIni = aposIni[nl+1:]
	}
	fim := strings.Index(aposIni, "```")
	if fim < 0 {
		return "", fmt.Errorf("%w: trecho de prompt nao fechado", ErrEntradaInvalida)
	}
	prompt := strings.TrimSpace(aposIni[:fim])
	if prompt == "" {
		return "", fmt.Errorf("%w: prompt vazio na secao 0.2", ErrEntradaInvalida)
	}
	return prompt, nil
}

func extrairItensOnda(texto string) []ItemOnda {
	matches := reItemOnda.FindAllStringSubmatch(texto, -1)
	itens := make([]ItemOnda, 0, len(matches))
	for _, m := range matches {
		itens = append(itens, ItemOnda{
			Numero:    strings.TrimSpace(m[2]),
			Nome:      strings.TrimSpace(m[3]),
			Slug:      strings.TrimSpace(m[4]),
			Concluido: strings.EqualFold(m[1], "x"),
		})
	}
	return itens
}

func extrairProximoBastao(texto string) string {
	if m := reProximoBastao.FindStringSubmatch(texto); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func preencherIdentidade(b *Bastao, texto string) {
	if m := reSlugPrompt.FindStringSubmatch(b.Prompt); m != nil {
		b.Slug = strings.TrimSpace(m[1])
	}
	if m := reNomePrompt.FindStringSubmatch(b.Prompt); m != nil {
		nome := strings.TrimSpace(m[1])
		if idx := strings.IndexByte(nome, '('); idx > 0 {
			nome = strings.TrimSpace(nome[:idx])
		}
		b.Nome = nome
	}
	if b.Slug == "" || b.Nome == "" {
		if m := reProximoApp.FindStringSubmatch(texto); m != nil {
			if b.Nome == "" {
				b.Nome = strings.TrimSpace(m[1])
			}
			if b.Slug == "" {
				b.Slug = strings.TrimSpace(m[2])
			}
		}
	}
	if b.Slug == "" {
		base := strings.TrimSuffix(filepath.Base(b.Caminho), filepath.Ext(b.Caminho))
		b.Slug = strings.ToLower(strings.ReplaceAll(base, "_", "-"))
	}
}

// ResolverSpecPorSlug localiza spec_*_<slug>.md na pasta de specs para encadeamento em lote.
func ResolverSpecPorSlug(dirSpecs, slug string) (string, error) {
	if strings.TrimSpace(dirSpecs) == "" || strings.TrimSpace(slug) == "" {
		return "", fmt.Errorf("%w: dirSpecs ou slug vazio", ErrEntradaInvalida)
	}
	entradas, err := os.ReadDir(dirSpecs)
	if err != nil {
		return "", fmt.Errorf("%w: ler dir specs %q: %v", ErrEntradaInvalida, dirSpecs, err)
	}
	alvoUnderscore := strings.ReplaceAll(strings.ToLower(slug), "-", "_")
	alvoHifen := strings.ToLower(slug)
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		low := strings.ToLower(e.Name())
		if strings.HasPrefix(low, "spec_") && (strings.Contains(low, alvoUnderscore) || strings.Contains(low, alvoHifen)) {
			return filepath.Join(dirSpecs, e.Name()), nil
		}
	}
	return "", fmt.Errorf("%w: spec nao encontrada para %q em %q", ErrEntradaInvalida, slug, dirSpecs)
}

// FormatarTituloConversa monta o padrao "STUDIO <NOME-APP> - APP <N> - <NICHO>".
func FormatarTituloConversa(nome, slug, refArq, nicho string) string {
	app := strings.TrimSpace(nome)
	if app == "" {
		app = strings.ReplaceAll(strings.TrimSpace(slug), "-", " ")
	}
	upper := strings.ToUpper(app)
	upper = strings.TrimSpace(strings.TrimPrefix(upper, "STUDIO "))
	if upper == "" {
		upper = "APP"
	}
	num := extrairNumeroApp(refArq)
	base := fmt.Sprintf("STUDIO %s - APP %s", upper, num)
	nichoLimpo := strings.TrimSpace(nicho)
	if nichoLimpo == "" {
		return base
	}
	return base + " - " + nichoLimpo
}

func extrairNumeroApp(refArq string) string {
	m := reNumeroArquivo.FindStringSubmatch(strings.ToLower(filepath.Base(refArq)))
	if m != nil {
		if len(m[1]) == 1 {
			return "0" + m[1]
		}
		return m[1]
	}
	return "01"
}

// PrepararEstruturaProjeto cria pacotes, roadmaps, specs e referencias no diretorio tematico.
func PrepararEstruturaProjeto(raiz, origemRefs string) (EstruturaProjeto, error) {
	if strings.TrimSpace(raiz) == "" {
		return EstruturaProjeto{}, fmt.Errorf("%w: raiz do projeto vazia", ErrEntradaInvalida)
	}
	est := EstruturaProjeto{
		Raiz:        raiz,
		Pacotes:     filepath.Join(raiz, "pacotes"),
		ParaDeploy:  filepath.Join(raiz, "pacotes", "para-deploy"),
		EmProducao:  filepath.Join(raiz, "pacotes", "em-producao"),
		Roadmaps:    filepath.Join(raiz, "roadmaps"),
		Specs:       filepath.Join(raiz, "specs"),
		Referencias: filepath.Join(raiz, "referencias"),
	}
	for _, dir := range []string{est.Pacotes, est.ParaDeploy, est.EmProducao, est.Roadmaps, est.Specs, est.Referencias} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return EstruturaProjeto{}, fmt.Errorf("geminicreator: criar subpasta %q: %w", dir, err)
		}
	}
	if err := copiarReferenciasPadrao(origemRefs, est.Referencias); err != nil {
		return EstruturaProjeto{}, err
	}
	return est, nil
}

func copiarReferenciasPadrao(origem, destino string) error {
	if strings.TrimSpace(origem) == "" {
		return nil
	}
	entradas, err := os.ReadDir(origem)
	if err != nil {
		return fmt.Errorf("%w: ler referencias %q: %v", ErrEntradaInvalida, origem, err)
	}
	for _, e := range entradas {
		if e.IsDir() {
			continue
		}
		dst := filepath.Join(destino, e.Name())
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		dados, err := os.ReadFile(filepath.Join(origem, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(dst, dados, 0o600); err != nil {
			return err
		}
	}
	return nil
}
