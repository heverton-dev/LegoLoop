package fabricar

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/interview"
	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/ste"
	"github.com/heverton-dev/LegoLoop/internal/triagem"
)

func init() {
	ste.Default.Register("fabricar.lacuna_sem_peca", "A etapa %s não tem peça apta na matriz. Nada foi gravado. Dê um perfil a uma peça com legoloop matriz perfil definir, ou mude o objetivo.")
	ste.Default.Register("fabricar.v5_pequeno", "O processo tem %d etapas e o DAG v5 exige 3. Nenhum DAG v5 foi gravado.")
	ste.Default.Register("fabricar.lacunas_sem_peca", "As etapas %s não têm peça apta na matriz. Nada foi gravado. Dê um perfil a uma peça com legoloop matriz perfil definir, ou mude o objetivo.")
}

// ErrLacuna: uma etapa pedida ficou sem peça apta. A lacuna é decisão do usuário: o motor não inventa peça.
var ErrLacuna = processo.ErrLacuna

// namedFile é um documento já renderizado, com o nome que terá em docs/.
type namedFile struct {
	Name string
	Data []byte
}

// projetar é a Camada 4. O Processo nasce das necessidades e da Fusão (ProcessoDe), e SPEC, PLAN, ROUTE,
// DAG, documento do Studio e skill são projeções dele, conferidas entre si por processo.Projetar. Etapa sem peça para aqui:
// o erro é ErrLacuna e o Processo volta junto, para o dry-run montar o relatório da lacuna.
func projetar(name, objetivo, dialeto string, c *consulta, now time.Time) (processo.Processo, *processo.Projecoes, error) {
	contratos, err := contratosDe(c.m)
	if err != nil {
		return processo.Processo{}, nil, err
	}
	p, err := ProcessoDeComContratos(name, objetivo, c.needs, c.m, now, contratos)
	if err != nil {
		return processo.Processo{}, nil, err
	}
	if l := lacunasDe(p); len(l) > 0 {
		resolverCascataLacunas(&p, c)
	}
	aplicarNivel(&p, c)
	pr, err := projetarDialeto(p, now, dialeto)
	if err != nil {
		return processo.Processo{}, nil, err
	}
	return p, pr, nil
}

// projetarDialeto projeta o Processo no dialeto pedido. No v5 a projeção ganha o DAG v5.3; processo com menos de
// 3 etapas não tem DAG v5, então fica só com a projeção legada e um aviso.
func projetarDialeto(p processo.Processo, now time.Time, dialeto string) (*processo.Projecoes, error) {
	if dialeto != DialetoV5 {
		return processo.Projetar(p, now)
	}
	pr, err := processo.ProjetarV5(p, now)
	if !errors.Is(err, processo.ErrV5Pequeno) {
		return pr, err
	}
	pr, err = processo.Projetar(p, now)
	if err == nil {
		pr.Avisos = append(pr.Avisos, ste.Msg("fabricar.v5_pequeno", len(p.Etapas)))
	}
	return pr, err
}

// projetarPara escolhe o Processo: o de uma etapa na peça única, o das necessidades nos demais.
func projetarPara(req Request, name, objetivo string, c *consulta, now time.Time) (processo.Processo, *processo.Projecoes, error) {
	if req.Peca == "" {
		return projetar(name, objetivo, req.Dialeto, c, now)
	}
	p, err := ProcessoPeca(name, objetivo, req.Peca, now)
	if err != nil {
		return processo.Processo{}, nil, err
	}
	aplicarNivel(&p, c)
	pr, err := projetarDialeto(p, now, req.Dialeto)
	return p, pr, err
}

// msgLacuna é a orientação STE-PT para as etapas sem peça: a mesma no erro e no aviso do cartão.
func msgLacuna(etapas []string) string {
	chave := "fabricar.lacuna_sem_peca"
	if len(etapas) > 1 {
		chave = "fabricar.lacunas_sem_peca"
	}
	return ste.Msg(chave, strings.Join(etapas, ", "))
}

// relatorioDaLacuna é o dry-run com lacuna: nada seria gravado, mas o Report e o cartão saem com a lacuna
// destacada, para o usuário ver a etapa e o que fazer. O chamador devolve o resultado junto com ErrLacuna.
func relatorioDaLacuna(d Deps, name string, clar Clarification, c consulta, p processo.Processo, now time.Time) *Result {
	plano := Plano{Lacunas: lacunasDe(p), Nivel: c.nivel}
	for _, h := range d.Harnesses {
		plano.Detectados = append(plano.Detectados, h.Nome)
	}
	warns := append(append(clar.Warnings(), c.avisos...), c.m.Warnings...)
	return &Result{CanonicalName: name, Slug: strings.TrimPrefix(name, namePrefix), CreatedAt: now,
		CuratedPieces: c.m.Used, Warnings: warns, Report: buildReport(d, clar, c, p, nil, plano), NivelPedido: c.nivel}
}

// lacunasDe devolve o nome das etapas sem peça e sem processo composto.
func lacunasDe(p processo.Processo) []string {
	var out []string
	for _, e := range p.Etapas {
		if e.Peca == "" && e.Compoe == "" {
			nome := e.Tipo
			if nome == "" {
				nome = e.Titulo
			}
			out = append(out, nome)
		}
	}
	return out
}

// objetivoDoProcesso é o resultado esperado do espelho; sem ele, o objetivo do pedido.
func objetivoDoProcesso(req Request, clar Clarification) string {
	if o := strings.TrimSpace(clar.Mirror.Outcome); o != "" {
		return o
	}
	return objetivoDe(req)
}

// intentDe renderiza o INTENT da entrevista com a natureza do processo, para que ele e o processo concordem.
func intentDe(name string, clar Clarification, natureza string, now time.Time) namedFile {
	date := now.Format("2006-01-02")
	slug := strings.TrimPrefix(name, namePrefix)
	file := fmt.Sprintf("%s_INTENT_%s.md", date, upperSnake(slug))
	doc := interview.RenderIntent(interview.IntentView{
		Theme: clar.Theme, Date: date, SessionID: "fabricar-" + slug, Confidence: clar.Confidence,
		Natureza: natureza, Mirror: &clar.Mirror, SpecRel: interview.SpecRelFor(file, clar.Theme, date),
	})
	return namedFile{Name: file, Data: []byte(doc)}
}

func upperSnake(slug string) string { return strings.ToUpper(strings.ReplaceAll(slug, "-", "_")) }

func memoriaDe(p processo.Processo) ([]byte, error) {
	ts := p.CriadoEm
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	return json.MarshalIndent(triagem.MemoriaExecucao{Processo: p.Nome, AtualizadoEm: ts}, "", "  ")
}

// conteudosDoProcesso renderiza os três manifestos de identidade do nascimento 5/5:
// o documento do cofre, a memória de execução e os anticorpos.
func conteudosDoProcesso(p processo.Processo) (pj, mem, ac []byte, err error) {
	if pj, err = p.Marshal(); err != nil {
		return nil, nil, nil, err
	}
	if mem, err = memoriaDe(p); err != nil {
		return nil, nil, nil, err
	}
	if ac, err = anticorposDe(p); err != nil {
		return nil, nil, nil, err
	}
	return pj, mem, ac, nil
}

func plannedFiles(roots Roots, p processo.Processo, pr *processo.Projecoes, sexteto [3]namedFile, peca string) ([]PlannedFile, error) {
	pj, mem, ac, err := conteudosDoProcesso(p)
	if err != nil {
		return nil, err
	}
	docs := func(sub, file string) string { return filepath.Join(roots.Docs, "docs", sub, file) }
	vault := func(parts ...string) string { return filepath.Join(append([]string{roots.Vault}, parts...)...) }
	files := []PlannedFile{
		{Kind: "skill", Path: vault("skills", p.Nome, "SKILL.md"), Data: []byte(pr.Skill)},
		{Kind: "loop", Path: vault(caminhos.DirProcessos, p.Nome, p.Nome+caminhos.SufixoStudio), Data: pr.Studio},
		{Kind: "dag", Path: vault(caminhos.DirProcessos, p.Nome, caminhos.ArquivoDAG), Data: pr.DAG},
		{Kind: "processo", Path: processo.CaminhoNoCofre(roots.Vault, p.Nome), Data: pj},
		{Kind: "interview", Path: docs("interviews", sexteto[0].Name), Data: sexteto[0].Data},
		{Kind: "intent", Path: docs("intents", sexteto[1].Name), Data: sexteto[1].Data},
		{Kind: "spec", Path: docs("specs", pr.SpecNome), Data: []byte(pr.Spec)},
		{Kind: "plan", Path: docs("plans", pr.PlanNome), Data: []byte(pr.Plan)},
		{Kind: "route", Path: docs("routes", pr.RouteNome), Data: pr.Route},
		{Kind: "dag_iso", Path: docs("dags", pr.DAGNome), Data: pr.DAG},
		{Kind: "report", Path: docs("reports", sexteto[2].Name), Data: sexteto[2].Data},
		{Kind: "triagem", Path: vault(caminhos.DirProcessos, p.Nome, "triagem.json"), Data: pr.Triagem},
		{Kind: "memoria", Path: vault(caminhos.DirProcessos, p.Nome, triagem.ArquivoMemoria), Data: mem},
		{Kind: "anticorpos", Path: vault(caminhos.DirProcessos, p.Nome, "anticorpos.json"), Data: ac},
		{Kind: "manual", Path: docs("manuals", pr.ManualNome), Data: []byte(pr.Manual)},
		{Kind: "livro", Path: docs("books", filepath.Join(p.Nome, "livro.json")), Data: pr.Livro},
	}
	if len(pr.DAGV5) > 0 {
		files = append(files, PlannedFile{Kind: "dag_v5", Path: docs("dags", pr.DAGV5Nome), Data: pr.DAGV5})
	}
	for _, f := range pr.Fichas {
		files = append(files, PlannedFile{Kind: "fichas_tecnicas", Path: docs("fichas", filepath.Join(p.Nome, f.EtapaID+".md")), Data: []byte(f.Conteudo)})
	}
	return ajustarPeca(files, roots, p, peca)
}
