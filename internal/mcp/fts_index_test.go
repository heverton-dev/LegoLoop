package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func escreverProcessoTeste(t *testing.T, root, slug, desc, ref, chave, cmd string) {
	t.Helper()
	dir := filepath.Join(root, slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	dag := map[string]any{
		"id":          slug,
		"name":        slug,
		"description": desc,
		"nodes": []map[string]any{
			{
				"id":          "n01_inicio",
				"name":        "Etapa inicial de " + slug,
				"ref":         ref,
				"context_out": []string{"out/veredito_" + slug + ".json"},
			},
		},
	}
	dagBytes, err := json.Marshal(dag)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, arquivoDAGProcesso), dagBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	tri := map[string]any{
		"processo": slug,
		"regras_deterministicas": []map[string]any{
			{"comandos_cli": []string{cmd}},
		},
		"etapas": []map[string]any{
			{"id": "n01_inicio", "palavras_chave": []string{chave}, "slash_command": "/" + slug},
		},
	}
	triBytes, err := json.Marshal(tri)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, arquivoTriagemProcesso), triBytes, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFTS5DiacriticosEQueryEspecial(t *testing.T) {
	e := indexarRank(t, map[string]string{
		"legoloop-cadeia-fabricacao": fmSkill("legoloop-cadeia-fabricacao", "Hiperprocesso completo de fabricação e canonização."),
		"legoloop-outro":             fmSkill("legoloop-outro", "Rotina auxiliar de limpeza."),
	})
	defer e.Close()

	got := e.Search("fabricacao canoniz", 3)
	if len(got) == 0 || got[0].ID != "legoloop-cadeia-fabricacao" {
		t.Fatalf("diacriticos/prefixo falhou: %+v", got)
	}
	if got := e.Search(`"foo:bar" -baz (teste) *`, 3); len(got) != 0 {
		t.Fatalf("query especial inesperada: %+v", got)
	}
}

func TestIndexacaoProcessosMergeECallSkill(t *testing.T) {
	skillsRoot := t.TempDir()
	procRoot := t.TempDir()

	escreverSkill(t, skillsRoot, "proc-com-skill", "Resumo da skill existente", "processo")
	escreverProcessoTeste(t, procRoot, "proc-com-skill", "Desc DAG", "sub-alfa", "auditoria-profunda", "legoloop proc-com-skill")
	escreverProcessoTeste(t, procRoot, "proc-sem-skill", "Processo somente DAG de homologação", "sub-beta", "verificacao-final", "legoloop proc-sem-skill")

	engine := NewSkillEngine()
	defer engine.Close()
	if err := engine.IndexDirectory(skillsRoot); err != nil {
		t.Fatal(err)
	}
	if err := engine.IndexProcessosDirectory(procRoot); err != nil {
		t.Fatal(err)
	}

	gotMerge := engine.Search("auditoria-profunda", 3)
	if len(gotMerge) == 0 || gotMerge[0].ID != "proc-com-skill" || gotMerge[0].DAGPath == "" {
		t.Fatalf("merge skill+processo falhou: %+v", gotMerge)
	}

	gotSolo := engine.Search("verificacao-final", 3)
	if len(gotSolo) == 0 || gotSolo[0].ID != "proc-sem-skill" || len(gotSolo[0].Subprocessos) == 0 {
		t.Fatalf("processo sem skill nao encontrado: %+v", gotSolo)
	}

	r := NewRouter(nil, nil)
	r.SetSkills(engine, skillsRoot)
	r.SetProcessoRoots([]string{procRoot})

	respSkill := chamarRouter(t, r, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"call_skill","arguments":{"skill_id":"proc-com-skill"}}}`)
	if respSkill.Result.IsError || !strings.Contains(respSkill.Result.Content[0].Text, "# corpo proc-com-skill") {
		t.Fatalf("call_skill para skill mesclada falhou: %+v", respSkill.Result)
	}

	respProc := chamarRouter(t, r, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"call_skill","arguments":{"skill_id":"proc-sem-skill"}}}`)
	if respProc.Result.IsError || !strings.Contains(respProc.Result.Content[0].Text, "sub-beta") {
		t.Fatalf("call_skill para processo sem SKILL.md falhou: %+v", respProc.Result)
	}
}

func TestRecargaAutomaticaSemReiniciarMCP(t *testing.T) {
	skillsRoot := t.TempDir()
	procRoot := t.TempDir()

	engine := NewSkillEngine()
	defer engine.Close()
	if err := engine.IndexDirectory(skillsRoot); err != nil {
		t.Fatal(err)
	}
	if err := engine.IndexProcessosDirectory(procRoot); err != nil {
		t.Fatal(err)
	}
	if got := engine.Search("nova-peca-dinamica", 3); len(got) != 0 {
		t.Fatalf("nao deveria existir antes de gravar em disco: %+v", got)
	}

	escreverSkill(t, skillsRoot, "nova-skill-dinamica", "Skill adicionada com servidor ativo", "build")
	escreverProcessoTeste(t, procRoot, "novo-processo-dinamico", "Processo adicionado com servidor ativo", "sub-novo", "nova-peca-dinamica", "legoloop dinamico")

	gotSkill := engine.Search("nova-skill-dinamica", 3)
	if len(gotSkill) == 0 || gotSkill[0].ID != "nova-skill-dinamica" {
		t.Fatalf("reload automatico da skill falhou: %+v", gotSkill)
	}
	gotProc := engine.Search("nova-peca-dinamica", 3)
	if len(gotProc) == 0 || gotProc[0].ID != "novo-processo-dinamico" {
		t.Fatalf("reload automatico do processo falhou: %+v", gotProc)
	}
}

func TestFTS5IndiceProcessosReaisDoRepositorio(t *testing.T) {
	procDir := filepath.Join("..", "..", "processos")
	if _, err := os.Stat(procDir); err != nil {
		t.Skip("diretorio processos ausente")
	}
	engine := NewSkillEngine()
	defer engine.Close()
	if err := engine.IndexProcessosDirectory(procDir); err != nil {
		t.Fatal(err)
	}
	casos := map[string]string{
		"cadeia fabricacao hiperprocesso": "legoloop-cadeia-fabricacao",
		"fabricar pecas canonizar":        "legoloop-fabricar-pecas",
		"fabricar processos auditoria":    "legoloop-fabricar-processos",
		"fabricar apps studio":            "legoloop-fabricar-apps",
		"piece upgrader elevar":           "legoloop-piece-upgrader",
		"auditoria processos":             "legoloop-auditoria-processos",
	}
	for query, esperado := range casos {
		got := engine.Search(query, 5)
		achou := false
		for _, m := range got {
			if m.ID == esperado {
				achou = true
				break
			}
		}
		if !achou {
			t.Errorf("query %q nao retornou %s no top 5: %+v", query, esperado, got)
		}
	}
}
