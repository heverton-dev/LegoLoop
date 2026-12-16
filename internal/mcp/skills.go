package mcp

import (
	"bufio"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/heverton-dev/LegoLoop/internal/vetores"
)

// SkillItem representa uma skill ou Processo indexado pelo motor.
type SkillItem struct {
	ID            string   `json:"id"`
	Nome          string   `json:"nome"`
	Tier          string   `json:"tier"`
	Natureza      string   `json:"natureza"`
	Categoria     string   `json:"categoria"`
	Resumo        string   `json:"resumo"`
	CorpoPath     string   `json:"corpo_path"`
	DAGPath       string   `json:"dag_path,omitempty"`
	Etapas        []string `json:"etapas,omitempty"`
	PalavrasChave []string `json:"palavras_chave,omitempty"`
	Comandos      []string `json:"comandos,omitempty"`
	Subprocessos  []string `json:"subprocessos,omitempty"`
	Artefatos     []string `json:"artefatos,omitempty"`
}

// SkillMatch retorno enriquecido com score de busca BM25.
type SkillMatch struct {
	ID           string   `json:"skill_id"`
	Nome         string   `json:"name"`
	Score        float64  `json:"score"`
	Natureza     string   `json:"natureza"`
	Tier         string   `json:"tier"`
	Categoria    string   `json:"categoria"`
	Resumo       string   `json:"resumo"`
	DAGPath      string   `json:"dag_path,omitempty"`
	Etapas       []string `json:"etapas,omitempty"`
	Comandos     []string `json:"comandos,omitempty"`
	Subprocessos []string `json:"subprocessos,omitempty"`
}

// SkillEngine gerencia o índice FTS5 + BM25 + vetores semânticos L2 de skills e Processos com recarga automática.
type SkillEngine struct {
	mu           sync.RWMutex
	skills       map[string]SkillItem
	vetoresIdx   map[string][]float32
	skillDirs    []string
	processoDirs []string
	assinatura   string
	fts          *ftsIndex
	vStore       *vetores.Store
}

// NewSkillEngine instancia um novo motor de skills e Processos.
func NewSkillEngine() *SkillEngine {
	return &SkillEngine{
		skills:     make(map[string]SkillItem),
		vetoresIdx: make(map[string][]float32),
	}
}

// ConectarVetores acopla um Store SQLite WAL para ponderar resultados pela telemetria histórica real.
func (e *SkillEngine) ConectarVetores(st *vetores.Store) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.vStore = st
}

// Close libera o índice SQLite em memória.
func (e *SkillEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.fts == nil {
		return nil
	}
	err := e.fts.fechar()
	e.fts = nil
	return err
}

// IndexDirectory varre recursivamente e indexa skills, ignorando pastas com ponto.
func (e *SkillEngine) IndexDirectory(root string) error {
	if _, err := os.Stat(root); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.skillDirs = adicionarDirUnico(e.skillDirs, root)
	return e.reconstruirIndiceLocked()
}

// IndexProcessosDirectory indexa Processos (DAG e triagem) e mescla com skills de mesmo slug.
func (e *SkillEngine) IndexProcessosDirectory(root string) error {
	if _, err := os.Stat(root); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.processoDirs = adicionarDirUnico(e.processoDirs, root)
	return e.reconstruirIndiceLocked()
}

// List retorna todas as skills e Processos indexados, recarregando se houve alteração em disco.
func (e *SkillEngine) List() []SkillItem {
	e.recarregarSeAlterado()
	e.mu.RLock()
	defer e.mu.RUnlock()
	res := make([]SkillItem, 0, len(e.skills))
	for _, item := range e.skills {
		res = append(res, item)
	}
	return res
}

// Get devolve um item pelo identificador, recarregando automaticamente se o disco mudou.
func (e *SkillEngine) Get(id string) (SkillItem, bool) {
	e.recarregarSeAlterado()
	e.mu.RLock()
	defer e.mu.RUnlock()
	item, ok := e.skills[id]
	return item, ok
}

// Search busca skills e Processos relevantes combinando SQLite FTS5 + BM25, cosseno vetorial L2 e telemetria.
func (e *SkillEngine) Search(query string, topK int) []SkillMatch {
	return e.SearchModo(query, topK, "hibrido")
}

// SearchModo executa busca no modo escolhido: "hibrido" (padrao), "bm25" ou "vetorial".
func (e *SkillEngine) SearchModo(query string, topK int, modo string) []SkillMatch {
	e.recarregarSeAlterado()
	e.mu.RLock()
	defer e.mu.RUnlock()

	modoNorm := strings.ToLower(strings.TrimSpace(modo))
	if modoNorm == "" {
		modoNorm = "hibrido"
	}

	if modoNorm == "bm25" {
		if e.fts != nil {
			return e.fts.buscar(query, e.skills, topK)
		}
		return e.buscarFallbackLocked(query, topK)
	}

	var lexMatches []SkillMatch
	if e.fts != nil {
		lexMatches = e.fts.buscar(query, e.skills, len(e.skills)+10)
	} else {
		lexMatches = e.buscarFallbackLocked(query, len(e.skills)+10)
	}

	qVec := vetores.GerarVetorSemantico(query, vetores.DimensaoPadrao)
	if modoNorm == "vetorial" {
		var matches []SkillMatch
		for id, item := range e.skills {
			cos := math.Max(0, vetores.Cosseno(qVec, e.vetorLocked(id, item)))
			if cos < 0.16 {
				continue
			}
			score := cos + e.priorTelemetriaLocked(id)
			matches = append(matches, construirSkillMatch(item, score))
		}
		return topMatches(matches, topK)
	}

	// Modo híbrido: preserva 100% da precisão lexical (BM25) quando há matches lexicais e
	// ativa recuperação puramente vetorial apenas quando o cosseno supera o limiar anti-ruído.
	if len(lexMatches) == 0 {
		if querySoRuidoMetadados(query) {
			return nil
		}
		var matches []SkillMatch
		for id, item := range e.skills {
			cos := math.Max(0, vetores.Cosseno(qVec, e.vetorLocked(id, item)))
			if cos < 0.24 {
				continue
			}
			score := cos + e.priorTelemetriaLocked(id)
			matches = append(matches, construirSkillMatch(item, score))
		}
		return topMatches(matches, topK)
	}

	lexMap := make(map[string]float64, len(lexMatches))
	maxLex := 0.0
	for _, m := range lexMatches {
		lexMap[m.ID] = m.Score
		if m.Score > maxLex {
			maxLex = m.Score
		}
	}

	qNorm := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(query, "_", "-")))
	qHyphen := strings.Join(strings.Fields(qNorm), "-")

	merged := make([]SkillMatch, 0, len(lexMatches)+4)
	seen := make(map[string]bool, len(lexMatches)+4)
	for id, lexScore := range lexMap {
		item, ok := e.skills[id]
		if !ok {
			continue
		}
		seen[id] = true
		cos := math.Max(0, vetores.Cosseno(qVec, e.vetorLocked(id, item)))
		lexNorm := lexScore
		if maxLex > 0 {
			lexNorm = lexScore / maxLex
		}
		score := 0.72*lexNorm + 0.23*cos + e.priorTelemetriaLocked(id)
		if strings.EqualFold(id, qHyphen) || strings.EqualFold(item.Nome, qHyphen) {
			score += 0.50
		}
		merged = append(merged, construirSkillMatch(item, math.Round(score*10000)/10000))
	}

	// Incorpora candidatos semânticos fortes que não bateram lexicalmente.
	for id, item := range e.skills {
		if seen[id] {
			continue
		}
		cos := math.Max(0, vetores.Cosseno(qVec, e.vetorLocked(id, item)))
		if cos >= 0.30 {
			score := 0.23*cos + e.priorTelemetriaLocked(id)
			merged = append(merged, construirSkillMatch(item, math.Round(score*10000)/10000))
		}
	}
	return topMatches(merged, topK)
}

func (e *SkillEngine) vetorLocked(id string, item SkillItem) []float32 {
	if v, ok := e.vetoresIdx[id]; ok {
		return v
	}
	return vetores.GerarVetorSemantico(textoParaVetorSkill(item), vetores.DimensaoPadrao)
}

func (e *SkillEngine) priorTelemetriaLocked(id string) float64 {
	if e.vStore == nil {
		return 0
	}
	taxa, err := e.vStore.TaxasReais("skill:" + id)
	if err != nil || taxa.Total == 0 {
		taxa, err = e.vStore.TaxasReais(id)
		if err != nil || taxa.Total == 0 {
			return 0
		}
	}
	return 0.08 * (0.6*taxa.QCMedio + 0.4*taxa.PassRate)
}

func textoParaVetorSkill(item SkillItem) string {
	return strings.TrimSpace(item.ID + " " + strings.ReplaceAll(item.ID, "-", " ") + " " + item.Nome + " " + item.Resumo + " " + strings.Join(item.PalavrasChave, " "))
}

func querySoRuidoMetadados(query string) bool {
	toks := vetores.Tokenizar(query)
	if len(toks) == 0 {
		return true
	}
	for _, t := range toks {
		switch t {
		case "processo", "canonico", "general", "skill":
			continue
		default:
			return false
		}
	}
	return true
}

func (e *SkillEngine) buscarFallbackLocked(query string, topK int) []SkillMatch {
	terms := tokenize(query)
	var matches []SkillMatch
	for _, s := range e.skills {
		score := calculateScore(terms, s)
		if score > 0 {
			matches = append(matches, construirSkillMatch(s, score))
		}
	}
	return topMatches(matches, topK)
}

func (e *SkillEngine) recarregarSeAlterado() {
	e.mu.RLock()
	if len(e.skillDirs) == 0 && len(e.processoDirs) == 0 {
		e.mu.RUnlock()
		return
	}
	sDirs := append([]string(nil), e.skillDirs...)
	pDirs := append([]string(nil), e.processoDirs...)
	atual := e.assinatura
	e.mu.RUnlock()

	nova := calcularAssinaturaFontes(sDirs, pDirs)
	if nova == atual {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if calcularAssinaturaFontes(e.skillDirs, e.processoDirs) != e.assinatura {
		if err := e.reconstruirIndiceLocked(); err != nil {
			return
		}
	}
}

func (e *SkillEngine) reconstruirIndiceLocked() error {
	novo := make(map[string]SkillItem)
	for _, root := range e.skillDirs {
		if err := varrerSkillsDir(root, novo); err != nil {
			return err
		}
	}
	for _, root := range e.processoDirs {
		if err := indexarDiretorioProcessos(root, novo); err != nil {
			return err
		}
	}
	fts, err := construirFTSIndex(novo)
	if err != nil {
		return err
	}
	antigo := e.fts
	vetIdx := make(map[string][]float32, len(novo))
	for id, item := range novo {
		vetIdx[id] = vetores.GerarVetorSemantico(textoParaVetorSkill(item), vetores.DimensaoPadrao)
	}
	e.skills = novo
	e.vetoresIdx = vetIdx
	e.fts = fts
	e.assinatura = calcularAssinaturaFontes(e.skillDirs, e.processoDirs)
	if antigo != nil {
		return antigo.fechar()
	}
	return nil
}

func varrerSkillsDir(root string, destino map[string]SkillItem) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(d.Name(), "SKILL.md") {
			item, parseErr := parseSkillFile(path)
			if parseErr == nil && item.ID != "" {
				destino[item.ID] = item
			}
		}
		return nil
	})
}

func adicionarDirUnico(lista []string, dir string) []string {
	limpo := filepath.Clean(dir)
	for _, atual := range lista {
		if filepath.Clean(atual) == limpo {
			return lista
		}
	}
	return append(lista, limpo)
}

func parseSkillFile(path string) (SkillItem, error) {
	f, err := os.Open(path)
	if err != nil {
		return SkillItem{}, err
	}
	defer f.Close()

	item := SkillItem{
		ID:        filepath.Base(filepath.Dir(path)),
		Nome:      filepath.Base(filepath.Dir(path)),
		Tier:      "Prata",
		Natureza:  "Processo Canônico",
		Categoria: "general",
		CorpoPath: path,
	}
	leitor := &leitorFrontmatter{item: &item}
	scanner := bufio.NewScanner(f)
	dentro := false
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "---" {
			if dentro {
				break
			}
			dentro = true
			continue
		}
		if dentro {
			leitor.linha(scanner.Text())
		}
	}
	leitor.fechar()
	return item, scanner.Err()
}

// leitorFrontmatter lê o frontmatter linha a linha e junta valores em texto YAML multilinha (|, >).
type leitorFrontmatter struct {
	item   *SkillItem
	chave  string
	linhas []string
}

func (l *leitorFrontmatter) fechar() {
	if l.chave != "" {
		aplicarMeta(l.chave, strings.Join(l.linhas, " "), l.item)
	}
	l.chave, l.linhas = "", nil
}

func (l *leitorFrontmatter) linha(bruta string) {
	limpa := strings.TrimSpace(bruta)
	indentada := bruta == "" || bruta[0] == ' ' || bruta[0] == '	'
	if l.chave != "" && indentada {
		if limpa != "" {
			l.linhas = append(l.linhas, limpa)
		}
		return
	}
	l.fechar()
	l.chave = extractMetaLine(limpa, l.item)
}

// extractMetaLine lê uma linha "chave: valor" do frontmatter. Se o valor abre um texto YAML multilinha
// (|, >, |-, >-), devolve a chave para o chamador juntar as linhas indentadas seguintes.
func extractMetaLine(line string, item *SkillItem) string {
	parts := strings.SplitN(line, ":", 2)
	if len(parts) < 2 {
		return ""
	}
	key := strings.ToLower(strings.TrimSpace(parts[0]))
	val := strings.TrimSpace(parts[1])
	switch val {
	case "|", ">", "|-", ">-", "|+", ">+":
		return key
	}
	aplicarMeta(key, val, item)
	return ""
}

func aplicarMeta(key, val string, item *SkillItem) {
	switch key {
	case "name":
		item.Nome = val
		item.ID = val
	case "description":
		item.Resumo = val
	case "tier":
		item.Tier = val
	case "natureza":
		item.Natureza = val
	case "categoria":
		item.Categoria = val
	}
}

// palavrasVazias não carregam sentido na busca e casavam dentro de outras palavras ("com" em composer).
var palavrasVazias = map[string]bool{
	"com": true, "de": true, "da": true, "do": true, "das": true, "dos": true, "para": true, "por": true,
	"um": true, "uma": true, "uns": true, "umas": true, "em": true, "no": true, "na": true, "nos": true, "nas": true,
	"ao": true, "aos": true, "que": true, "ou": true, "se": true, "como": true, "the": true, "and": true,
	"for": true, "with": true, "of": true, "to": true, "in": true, "on": true, "an": true,
}

func tokenize(text string) []string {
	words := strings.Fields(strings.ToLower(text))
	var res []string
	for _, w := range words {
		w = strings.Trim(w, ",.-_!?;:()[]")
		if len(w) > 1 && !palavrasVazias[w] {
			res = append(res, w)
		}
	}
	return res
}

const (
	pesoNomeExato  = 3.0 // termo igual a um pedaço do nome (aidd-bigbrain -> aidd, bigbrain)
	pesoNomeParte  = 2.5 // termo contido no nome
	pesoNomeRaiz   = 1.5 // mesma raiz (6 letras) de um pedaço do nome: homologar ~ homologue
	pesoResumo     = 1.0
	pesoResumoRaiz = 0.5
	tamanhoRaiz    = 6
	bonusNomeExato = 0.5
)

// calculateScore pontua pelo nome e pela descrição. Categoria e natureza ficam fora:
// os padrões "general" e "Processo Canônico" casavam com quase toda busca.
func calculateScore(terms []string, item SkillItem) float64 {
	if len(terms) == 0 {
		return 0
	}
	nome := strings.ToLower(item.ID + " " + item.Nome)
	pedacosNome := partesDoTexto(nome)
	resumo := strings.ToLower(item.Resumo)
	pedacosResumo := partesDoTexto(resumo)
	var soma float64
	for _, t := range terms {
		soma += pesoDoTermo(t, nome, pedacosNome, resumo, pedacosResumo)
	}
	score := soma / (pesoNomeExato * float64(len(terms)))
	if score > 0 && strings.Join(terms, "-") == strings.ToLower(item.ID) {
		score += bonusNomeExato
	}
	return score
}

// pesoDoTermo devolve o maior peso com que o termo casa no nome ou na descrição.
func pesoDoTermo(t, nome string, pedacosNome []string, resumo string, pedacosResumo []string) float64 {
	switch {
	case contem(pedacosNome, t):
		return pesoNomeExato
	case len(t) >= 4 && strings.Contains(nome, t):
		return pesoNomeParte
	case temRaiz(pedacosNome, t):
		return pesoNomeRaiz
	case contem(pedacosResumo, t) || (len(t) >= 4 && strings.Contains(resumo, t)):
		return pesoResumo
	case temRaiz(pedacosResumo, t):
		return pesoResumoRaiz
	}
	return 0
}

func partesDoTexto(texto string) []string {
	return strings.FieldsFunc(texto, func(r rune) bool {
		return !(r == '+' || r == '#' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || r >= 0x80)
	})
}

func contem(partes []string, t string) bool {
	for _, p := range partes {
		if p == t {
			return true
		}
	}
	return false
}

// temRaiz diz se o termo e algum pedaço do texto começam com as mesmas tamanhoRaiz letras.
func temRaiz(partes []string, t string) bool {
	if len(t) < tamanhoRaiz {
		return false
	}
	raiz := t[:tamanhoRaiz]
	for _, p := range partes {
		if len(p) >= tamanhoRaiz && p[:tamanhoRaiz] == raiz {
			return true
		}
	}
	return false
}

// topMatches ordena por score decrescente (empate por id) e devolve os topK primeiros.
func topMatches(matches []SkillMatch, topK int) []SkillMatch {
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score > matches[j].Score
		}
		return matches[i].ID < matches[j].ID
	})
	if topK > 0 && len(matches) > topK {
		return matches[:topK]
	}
	return matches
}
