package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/gate"
)

func TestVideoEstudioParametrosCompletosEOmitidosInterativos(t *testing.T) {
	var out, errb bytes.Buffer
	d := Deps{Stdout: &out, Stderr: &errb}
	code := Run(context.Background(), []string{
		"video-estudio",
		"--tema", "O que e MCP",
		"--canal", "@ByteByteGo",
		"--estilo", "diagrama-limpo-2d",
		"--template", "diagrama-continuo-svg",
		"--formato", "16:9",
		"--duracao", "flexivel",
		"--elenco", "original_historical",
		"--legendas", "clean-feed",
		"--voz", "pm_santa",
		"--motor", "diagrama-svg-canvas",
		"--creditos", "0",
		"--json",
	}, d)
	if code != 0 {
		t.Fatalf("video-estudio completo falhou (%d): %s", code, errb.String())
	}
	var got struct {
		Processo            string            `json:"processo"`
		SkillVersion        string            `json:"skill_version"`
		Author              string            `json:"author"`
		License             string            `json:"license"`
		SlashCommands       []string          `json:"slash_commands"`
		Informados          map[string]string `json:"informados"`
		OmitidosInterativos []string          `json:"omitidos_interativos"`
		ModoKickoff         string            `json:"modo_kickoff"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("JSON inválido: %v (%s)", err, out.String())
	}
	if got.Processo != "legoloop-video-estudio" || got.ModoKickoff != "completo_automatico" {
		t.Fatalf("contrato inesperado: %+v", got)
	}
	if got.SkillVersion != "1.5.0" || got.Author != "Heverton Eduardo Peres" || got.License != "MIT" {
		t.Fatalf("metadados de governança inesperados: version=%q author=%q license=%q", got.SkillVersion, got.Author, got.License)
	}
	if len(got.Informados) != 11 || len(got.OmitidosInterativos) != 0 {
		t.Fatalf("esperava 11 informados e 0 omitidos, obteve inf=%d omit=%d", len(got.Informados), len(got.OmitidosInterativos))
	}

	out.Reset()
	errb.Reset()
	code2 := Run(context.Background(), []string{"video-estudio", "--tema", "API REST", "--json"}, d)
	if code2 != 0 {
		t.Fatalf("video-estudio parcial falhou (%d): %s", code2, errb.String())
	}
	var got2 struct {
		Processo            string            `json:"processo"`
		SlashCommands       []string          `json:"slash_commands"`
		Informados          map[string]string `json:"informados"`
		OmitidosInterativos []string          `json:"omitidos_interativos"`
		ModoKickoff         string            `json:"modo_kickoff"`
	}
	if err := json.Unmarshal(out.Bytes(), &got2); err != nil {
		t.Fatalf("JSON parcial inválido: %v", err)
	}
	if got2.ModoKickoff != "interativo_parcial" || len(got2.Informados) != 1 || len(got2.OmitidosInterativos) != 10 {
		t.Fatalf("esperava interativo_parcial com 10 omitidos, obteve %+v", got2)
	}
}

func TestVideoRoteadorSemTetoTresEDescobreNovosProcessos(t *testing.T) {
	dirProc := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dirProc, "legoloop-video-custom"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	d := Deps{Stdout: &out, Stderr: &errb}
	code := Run(context.Background(), []string{
		"video",
		"--q", "explicar conceito abstrato api mcp svg",
		"--processos-dir", dirProc,
		"--formato", "16:9",
		"--creditos", "0",
		"--json",
	}, d)
	if code != 0 {
		t.Fatalf("legoloop video falhou (%d): %s", code, errb.String())
	}
	var got struct {
		TotalRotas          int      `json:"total_rotas"`
		ComandoEncaminhado  string   `json:"comando_encaminhado"`
		OmitidosInterativos []string `json:"omitidos_interativos"`
		Rotas               []struct {
			Slug string `json:"slug"`
		} `json:"rotas"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("JSON inválido do roteador: %v", err)
	}
	if got.TotalRotas <= 3 {
		t.Fatalf("esperava expansão além de 3 rotas, obteve %d", got.TotalRotas)
	}
	achouCustom := false
	for _, r := range got.Rotas {
		if r.Slug == "legoloop-video-custom" {
			achouCustom = true
			break
		}
	}
	if !achouCustom {
		t.Errorf("roteador não descobriu processo extra legoloop-video-custom em processos-dir")
	}
	if !strings.Contains(got.ComandoEncaminhado, "--formato 16:9") || !strings.Contains(got.ComandoEncaminhado, "--creditos 0") {
		t.Errorf("comando encaminhado não preservou flags: %s", got.ComandoEncaminhado)
	}
}

func TestVideoEstudioGateEntregaSchemaENoStubs(t *testing.T) {
	schemaBytes, err := os.ReadFile(filepath.Join("..", "..", "schemas", "video_entrega.v1.json"))
	if err != nil {
		t.Fatalf("ler schema video_entrega.v1.json: %v", err)
	}
	exprText := `file_exists('out/08_entrega.json') && schema_valid('schemas/video_entrega.v1.json', 'out/08_entrega.json') && no_stubs('out/08_entrega.json') && has_pattern('out/08_entrega.json', '"exit_code":\\s*0')`
	compiled, err := gate.Compile(exprText)
	if err != nil {
		t.Fatalf("compilar gate: %v", err)
	}

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "schemas"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "schemas", "video_entrega.v1.json"), schemaBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	valido := `{
  "schema_version": "video_entrega.v1",
  "exit_code": 0,
  "episodio_slug": "ep-014-teste-estudio",
  "template_id": "cortes-diretos-blueprint",
  "style_id": "cartum-minimalista-2d",
  "cast_mode": "original_historical",
  "motor": "flow",
  "creditos_gastos": 50,
  "entregaveis": {
    "mp4_clean_feed": "episodios/ep-014-teste-estudio/05-entrega/ep-014-teste-estudio.mp4",
    "srt_externo": "episodios/ep-014-teste-estudio/05-entrega/ep-014-teste-estudio.srt",
    "thumb_9x16": "episodios/ep-014-teste-estudio/05-entrega/thumbnail-9x16.png",
    "thumb_16x9": "episodios/ep-014-teste-estudio/05-entrega/thumbnail-16x9.png",
    "episodio_manifesto": "episodios/ep-014-teste-estudio/05-entrega/08_entrega.json"
  },
  "qc": {
    "aprovado": true,
    "lufs": -14.0,
    "mean_diff_min": 1.25,
    "console_errors": 0,
    "clean_feed_verified": true
  },
  "checksum_sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
}`
	alvo := filepath.Join(root, "out", "08_entrega.json")
	if err := os.WriteFile(alvo, []byte(valido), 0o644); err != nil {
		t.Fatal(err)
	}
	rootFS, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rootFS.Close() })

	ok, err := compiled.Eval(gate.Env{Root: rootFS})
	if err != nil || !ok {
		t.Fatalf("gate deveria aprovar manifesto válido (ok=%v, err=%v)", ok, err)
	}

	incompleto := `{"schema_version":"video_entrega.v1","exit_code":0}`
	if err := os.WriteFile(alvo, []byte(incompleto), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, err := compiled.Eval(gate.Env{Root: rootFS}); err != nil || ok {
		t.Fatalf("gate deveria reprovar manifesto incompleto (ok=%v, err=%v)", ok, err)
	}

	comStub := strings.Replace(valido, "ep-014-teste-estudio", "TODO-preencher", 1)
	if err := os.WriteFile(alvo, []byte(comStub), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, err := compiled.Eval(gate.Env{Root: rootFS}); err != nil || ok {
		t.Fatalf("gate deveria reprovar manifesto com stub TODO (ok=%v, err=%v)", ok, err)
	}
}

func TestVideoEstudioValidacaoEstritaMotoresENonInteractive(t *testing.T) {
	motoresValidos := []string{
		"auto", "flow", "flow-music", "museai", "google-vids",
		"filme-py", "threejs", "blender", "diagrama-svg-canvas",
		"hyperframes", "remotion", "blender-threejs-hyperframes",
	}
	for _, m := range motoresValidos {
		var out, errb bytes.Buffer
		code := Run(context.Background(), []string{"video-estudio", "--motor", m, "--json"}, Deps{Stdout: &out, Stderr: &errb})
		if code != 0 {
			t.Fatalf("motor %q deveria passar, falhou (%d): %s", m, code, errb.String())
		}
	}

	invalidos := [][]string{
		{"video-estudio", "--motor", "desconhecido"},
		{"video-estudio", "--estilo", "Estilo Com Espaco"},
		{"video-estudio", "--estilo", "um-dois-tres-quatro"},
		{"video-estudio", "--duracao", "curta"},
		{"video-estudio", "--non-interactive"},
	}
	for _, args := range invalidos {
		var out, errb bytes.Buffer
		if code := Run(context.Background(), args, Deps{Stdout: &out, Stderr: &errb}); code != 2 {
			t.Errorf("args %v deveriam retornar exit 2, retornou %d (stderr=%s)", args, code, errb.String())
		}
	}

	var out, errb bytes.Buffer
	code := Run(context.Background(), []string{
		"video-estudio", "--tema", "Teste", "--voz", "f5-tts-pt-br", "--non-interactive", "--json",
	}, Deps{Stdout: &out, Stderr: &errb})
	if code != 0 {
		t.Fatalf("non-interactive com --tema falhou (%d): %s", code, errb.String())
	}
	var got struct {
		NonInteractive bool     `json:"non_interactive"`
		Avisos         []string `json:"avisos"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if !got.NonInteractive || len(got.Avisos) == 0 || !strings.Contains(got.Avisos[0], "AC-ROTAS-22") {
		t.Fatalf("esperava non_interactive=true e aviso AC-ROTAS-22, obteve %+v", got)
	}
}
