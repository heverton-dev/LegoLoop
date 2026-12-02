// Package studiocatalogo mantém o catálogo local pacotes/CATALOGO_SUITE.json. O registro só acontece
// depois do smoke test aprovado, com as três auditorias e o deploy provados por recibo. O catálogo
// de produção do Launcher nunca é tocado: este pacote escreve só no arquivo local informado.
package studiocatalogo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioaudit"
)

// SchemaCatalogo é a versão do CATALOGO_SUITE.json.
const SchemaCatalogo = "studio_catalogo.v1"

var (
	// ErrEntrada indica entrada inválida ou arquivo obrigatório ausente.
	ErrEntrada = errors.New("studiocatalogo: entrada invalida")
	// ErrSmokeNaoAprovado indica SMOKE_RECEIPT.json ausente, ilegível, de outro app ou não aprovado.
	ErrSmokeNaoAprovado = errors.New("studiocatalogo: smoke test nao aprovado")
	// ErrDeployNaoConcluido indica DEPLOY_RECEIPT.json ausente, ilegível, de outro app ou sem sucesso.
	ErrDeployNaoConcluido = errors.New("studiocatalogo: deploy nao concluido")
	// ErrCatalogoInvalido indica catálogo existente fora do contrato; o arquivo não é sobrescrito.
	ErrCatalogoInvalido = errors.New("studiocatalogo: catalogo invalido")
)

// Recibos guarda o caminho dos 5 recibos do app.
type Recibos struct {
	UIUX     string `json:"uiux"`
	Ciber    string `json:"ciber"`
	Estresse string `json:"estresse"`
	Smoke    string `json:"smoke"`
	Deploy   string `json:"deploy"`
}

// Item é uma entrada do catálogo.
type Item struct {
	Slug         string  `json:"slug"`
	Nome         string  `json:"nome"`
	Categoria    string  `json:"categoria,omitempty"`
	Versao       string  `json:"versao,omitempty"`
	Cor          string  `json:"cor,omitempty"`
	Subdominio   string  `json:"subdominio,omitempty"`
	SHA256Zip    string  `json:"sha256_zip,omitempty"`
	Manual       string  `json:"manual,omitempty"`
	ComoInstalar string  `json:"como_instalar,omitempty"`
	Recibos      Recibos `json:"recibos"`
	RegistradoEm string  `json:"registrado_em,omitempty"`
}

// Catalogo é o conteúdo de CATALOGO_SUITE.json.
type Catalogo struct {
	SchemaVersion string `json:"schema_version"`
	Itens         []Item `json:"itens"`
	AtualizadoEm  string `json:"atualizado_em,omitempty"`
}

// Config agrupa os parâmetros do registro. DirRecibos vazio usa Dest.
type Config struct {
	Slug, Dest, DirRecibos, Catalogo, Manual string
	Agora                                    func() time.Time
}

// Registrar acrescenta ou atualiza o item do slug. Devolve o item e se ele já existia.
func Registrar(cfg Config) (Item, bool, error) {
	if !regexp.MustCompile(`^[a-z]+$`).MatchString(cfg.Slug) || strings.TrimSpace(cfg.Dest) == "" || strings.TrimSpace(cfg.Catalogo) == "" {
		return Item{}, false, fmt.Errorf("%w: informe slug (a a z), dest e catálogo", ErrEntrada)
	}
	item, err := montarItem(cfg)
	if err != nil {
		return Item{}, false, err
	}
	cat, err := lerCatalogo(cfg.Catalogo)
	if err != nil {
		return Item{}, false, err
	}
	atualizado := false
	for i := range cat.Itens {
		if cat.Itens[i].Slug == item.Slug {
			cat.Itens[i], atualizado = item, true
		}
	}
	if !atualizado {
		cat.Itens = append(cat.Itens, item)
	}
	sort.Slice(cat.Itens, func(i, j int) bool { return cat.Itens[i].Slug < cat.Itens[j].Slug })
	cat.AtualizadoEm = item.RegistradoEm
	return item, atualizado, gravarCatalogo(cfg.Catalogo, cat)
}

func montarItem(cfg Config) (Item, error) {
	zip := filepath.Join(cfg.Dest, "studio-"+cfg.Slug+".zip")
	sha, err := studioaudit.SHA256Arquivo(zip)
	if err != nil {
		return Item{}, fmt.Errorf("%w: pacote %s: %v", ErrEntrada, zip, err)
	}
	dir := cfg.DirRecibos
	if strings.TrimSpace(dir) == "" {
		dir = cfg.Dest
	}
	if err := studioaudit.ExigirRecibos(dir, cfg.Slug, sha); err != nil {
		return Item{}, err
	}
	sub, err := conferirSmoke(dir, cfg.Slug)
	if err != nil {
		return Item{}, err
	}
	if err := conferirDeploy(dir, cfg.Slug); err != nil {
		return Item{}, err
	}
	item := Item{Slug: cfg.Slug, Subdominio: sub, SHA256Zip: sha, Recibos: recibosDe(dir)}
	if err := completarDoPacote(cfg, &item); err != nil {
		return Item{}, err
	}
	item.RegistradoEm = agoraDe(cfg.Agora).Format(time.RFC3339)
	return item, nil
}

func agoraDe(f func() time.Time) time.Time {
	if f == nil {
		return time.Now().UTC()
	}
	return f().UTC()
}

func recibosDe(dir string) Recibos {
	p := func(nome string) string { return filepath.ToSlash(filepath.Join(dir, nome)) }
	return Recibos{
		UIUX: p(studioaudit.NomeArquivo(studioaudit.TipoUIUX)), Ciber: p(studioaudit.NomeArquivo(studioaudit.TipoCiber)),
		Estresse: p(studioaudit.NomeArquivo(studioaudit.TipoEstresse)), Smoke: p("SMOKE_RECEIPT.json"), Deploy: p("DEPLOY_RECEIPT.json"),
	}
}

func lerJSON(caminho string, alvo any) error {
	raw, err := os.ReadFile(caminho)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, alvo)
}

// conferirSmoke exige o smoke aprovado do mesmo app e devolve o subdomínio da URL pública.
func conferirSmoke(dir, slug string) (string, error) {
	var r struct {
		Slug   string `json:"slug"`
		URL    string `json:"url"`
		Status string `json:"status"`
	}
	if err := lerJSON(filepath.Join(dir, "SMOKE_RECEIPT.json"), &r); err != nil {
		return "", fmt.Errorf("%w: %v", ErrSmokeNaoAprovado, err)
	}
	u, err := url.Parse(r.URL)
	if r.Status != "aprovado" || r.Slug != slug || err != nil || u.Hostname() == "" {
		return "", fmt.Errorf("%w: status %q, slug %q, url %q", ErrSmokeNaoAprovado, r.Status, r.Slug, r.URL)
	}
	return strings.SplitN(u.Hostname(), ".", 2)[0], nil
}

func conferirDeploy(dir, slug string) error {
	var r struct {
		AppSlug string `json:"app_slug"`
		Status  string `json:"status"`
	}
	if err := lerJSON(filepath.Join(dir, "DEPLOY_RECEIPT.json"), &r); err != nil {
		return fmt.Errorf("%w: %v", ErrDeployNaoConcluido, err)
	}
	if r.Status != "sucesso" || (r.AppSlug != slug && r.AppSlug != "studio-"+slug) {
		return fmt.Errorf("%w: status %q, app %q", ErrDeployNaoConcluido, r.Status, r.AppSlug)
	}
	return nil
}

// completarDoPacote lê nome, versão e categoria do manifesto, a cor da marca e os caminhos dos guias.
func completarDoPacote(cfg Config, item *Item) error {
	var m struct{ Name, Version, Category string }
	if err := lerJSON(filepath.Join(cfg.Dest, "studio-app.json"), &m); err != nil {
		return fmt.Errorf("%w: studio-app.json: %v", ErrEntrada, err)
	}
	if m.Name == "" || m.Version == "" || m.Category == "" {
		return fmt.Errorf("%w: studio-app.json sem name, version ou category", ErrEntrada)
	}
	item.Nome, item.Versao, item.Categoria = m.Name, m.Version, m.Category
	tokens, err := os.ReadFile(filepath.Join(cfg.Dest, "web", "tokens", "tokens.css"))
	marca := regexp.MustCompile(`--kf-app-brand:\s*(#[0-9a-fA-F]{6})`).FindSubmatch(tokens)
	if err != nil || marca == nil {
		return fmt.Errorf("%w: web/tokens/tokens.css sem --kf-app-brand", ErrEntrada)
	}
	item.Cor = strings.ToUpper(string(bytes.TrimSpace(marca[1])))
	return guiasDoApp(cfg, item)
}

func guiasDoApp(cfg Config, item *Item) error {
	instalar := filepath.Join(cfg.Dest, "COMO_INSTALAR.md")
	if info, err := os.Stat(instalar); err != nil || info.IsDir() {
		return fmt.Errorf("%w: COMO_INSTALAR.md ausente em %s", ErrEntrada, cfg.Dest)
	}
	candidatos := []string{filepath.Join(cfg.Dest, "MANUAL.md"), filepath.Join(cfg.Dest, "docs", "MANUAL.md")}
	if strings.TrimSpace(cfg.Manual) != "" {
		candidatos = []string{cfg.Manual}
	}
	for _, c := range candidatos {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			item.ComoInstalar, item.Manual = filepath.ToSlash(instalar), filepath.ToSlash(c)
			return nil
		}
	}
	return fmt.Errorf("%w: manual ausente (use --manual ARQ ou grave MANUAL.md em %s)", ErrEntrada, cfg.Dest)
}

func lerCatalogo(caminho string) (Catalogo, error) {
	raw, err := os.ReadFile(caminho)
	if errors.Is(err, os.ErrNotExist) {
		return Catalogo{SchemaVersion: SchemaCatalogo, Itens: []Item{}}, nil
	}
	if err != nil {
		return Catalogo{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var c Catalogo
	if err := dec.Decode(&c); err != nil {
		return Catalogo{}, fmt.Errorf("%w: %v", ErrCatalogoInvalido, err)
	}
	if c.SchemaVersion != SchemaCatalogo {
		return Catalogo{}, fmt.Errorf("%w: schema_version %q, esperado %s", ErrCatalogoInvalido, c.SchemaVersion, SchemaCatalogo)
	}
	return c, nil
}

// gravarCatalogo grava de forma atômica: arquivo temporário e renomeação.
func gravarCatalogo(caminho string, c Catalogo) error {
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := caminho + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, caminho)
}
