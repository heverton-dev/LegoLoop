package videorea_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/brain"
	"github.com/heverton-dev/LegoLoop/internal/interview"
	"github.com/heverton-dev/LegoLoop/internal/videorea"
)

func TestExtractForensicsPrompts(t *testing.T) {
	input := videorea.VideoInput{
		URL: "https://www.youtube.com/watch?v=FJZkfjM8WhI",
	}
	transcript := "Neste video vamos usar o Higgsfield e animar cartoes 3D com blur 16px e corte a 40ms. Use o prompt: futuristic glass panel UI."
	description := "Assets e skills gratis na descricao. Model: claude-3-5-sonnet. Pika Labs integration."

	dossier, err := videorea.ExtractForensics(input, transcript, description)
	if err != nil {
		t.Fatalf("ExtractForensics falhou: %v", err)
	}

	if len(dossier.ExplicitPrompts) == 0 {
		t.Errorf("esperava ao menos 1 prompt explicito detectado")
	}
	if len(dossier.HiddenPrompts) == 0 {
		t.Errorf("esperava prompts ocultos deduzidos a partir do contexto")
	}
	if len(dossier.ToolsIdentified) == 0 {
		t.Errorf("esperava ferramentas identificadas (ex: Higgsfield, claude-3-5-sonnet)")
	}
}

func TestInspectAssetsAndOCR(t *testing.T) {
	ocrFrames := []string{
		"ffmpeg -i input.mp4 -af silenceremove=stop_periods=-1:stop_duration=0.4:stop_threshold=-30dB",
		"const glassPanel = styled.div`backdrop-filter: blur(16px); box-shadow: 0 8px 32px rgba(0,0,0,0.37);`",
	}

	dossier := &videorea.ForensicsDossier{
		Title: "Tutorial Motion",
	}

	err := videorea.EnrichWithOCR(dossier, ocrFrames)
	if err != nil {
		t.Fatalf("EnrichWithOCR falhou: %v", err)
	}

	if len(dossier.OCRFindings) != 2 {
		t.Errorf("esperava 2 achados de OCR, obteve %d", len(dossier.OCRFindings))
	}
	if len(dossier.HiddenTools) == 0 {
		t.Errorf("esperava ferramentas ocultas inferidas do OCR (ex: ffmpeg, styled-components)")
	}
}

func TestExtractForensics_EmptyValidation(t *testing.T) {
	_, err := videorea.ExtractForensics(videorea.VideoInput{}, "", "")
	if err != videorea.ErrEmptyDossier {
		t.Errorf("esperava ErrEmptyDossier para input vazio, obteve %v", err)
	}
}

type fakeBrain struct {
	called   bool
	response string
}

func (f *fakeBrain) Infer(ctx context.Context, prompt string) (string, error) {
	f.called = true
	return f.response, nil
}
func (f *fakeBrain) Chat(ctx context.Context, msgs []interview.Message) (string, error) {
	f.called = true
	return f.response, nil
}
func (f *fakeBrain) Name() string           { return "fake-brain" }
func (f *fakeBrain) Model() string          { return "fake-model" }
func (f *fakeBrain) Timeout() time.Duration { return time.Second }
func (f *fakeBrain) Effort() brain.Effort   { return brain.EffortHigh }

func TestExtractForensicsWithBrain(t *testing.T) {
	fb := &fakeBrain{
		response: "PROMPT_OCULTO: Cinematic hyperrealistic render of glass panel in 8k\nFERRAMENTA_OCULTA: Blender 3D",
	}
	input := videorea.VideoInput{URL: "https://youtube.com/watch?v=123"}
	dossier, err := videorea.ExtractForensicsWithBrain(context.Background(), input, "audio narrando edição", "descrição curta", fb)
	if err != nil {
		t.Fatalf("ExtractForensicsWithBrain falhou: %v", err)
	}
	if !fb.called {
		t.Errorf("esperava que o brain fosse chamado para inferência avançada")
	}
	foundPrompt := false
	for _, p := range dossier.HiddenPrompts {
		if strings.Contains(p, "Cinematic hyperrealistic") {
			foundPrompt = true
			break
		}
	}
	if !foundPrompt {
		t.Errorf("esperava prompt oculto inferido pelo cérebro em dossier.HiddenPrompts, obteve: %v", dossier.HiddenPrompts)
	}
}

func TestExtractForensics_StackLocalDeVideo(t *testing.T) {
	input := videorea.VideoInput{URL: "https://www.youtube.com/watch?v=7rzGKcHY1a0"}
	transcript := "Rodando Minimx H3 no Confi Portable da versao Windows. " +
		"Baixe o VAE e o diffusion model e jogue na pasta do Confi. " +
		"No final testamos o novo Flux 3 no PC fraco."
	description := "Adeus IAs pagas: Nova IA gera videos em PC fraco 100% gratis"

	dossier, err := videorea.ExtractForensics(input, transcript, description)
	if err != nil {
		t.Fatalf("ExtractForensics falhou: %v", err)
	}

	for _, want := range []string{"ComfyUI", "MiniMax H3", "FLUX"} {
		found := false
		for _, got := range dossier.ToolsIdentified {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("esperava detectar %q na stack, obteve %v", want, dossier.ToolsIdentified)
		}
	}

	if !strings.HasPrefix(dossier.Title, "Adeus IAs pagas") {
		t.Errorf("esperava titulo vindo da descricao, obteve %q", dossier.Title)
	}
	if len(dossier.SuggestedSlugs) == 0 {
		t.Errorf("esperava suggested_slugs preenchidos")
	}
}

func TestExtractForensics_SemEvidenciaNaoInventaPrompts(t *testing.T) {
	input := videorea.VideoInput{URL: "https://www.youtube.com/watch?v=J-S1JqGaY1s"}
	transcript := "Meu prompt foi simples e eu pedi para ele criar o video."

	dossier, err := videorea.ExtractForensics(input, transcript, "")
	if err != nil {
		t.Fatalf("ExtractForensics falhou: %v", err)
	}
	if len(dossier.ExplicitPrompts) != 0 {
		t.Errorf("sem aspas no texto nao ha prompt explicito, obteve %v", dossier.ExplicitPrompts)
	}
	if len(dossier.HiddenPrompts) != 0 {
		t.Errorf("sem evidencia nao ha prompt oculto, obteve %v", dossier.HiddenPrompts)
	}
}

func TestExtractForensics_TituloDoInputTemPrioridade(t *testing.T) {
	input := videorea.VideoInput{
		URL:   "https://www.youtube.com/watch?v=J-S1JqGaY1s",
		Title: "Automatizei a edicao dos meus videos com Claude Code",
	}
	dossier, err := videorea.ExtractForensics(input, "fala qualquer", "Higgsfield link da descricao")
	if err != nil {
		t.Fatalf("ExtractForensics falhou: %v", err)
	}
	if dossier.Title != input.Title {
		t.Errorf("esperava titulo do input, obteve %q", dossier.Title)
	}
}

func TestExtractForensics_DetectaHeyGenElevenLabsEKling(t *testing.T) {
	input := videorea.VideoInput{URL: "https://www.youtube.com/watch?v=J-S1JqGaY1s"}
	text := "Usei o HeyGen para clonar a voz, poderia ser o Eleven Labs, e o Kling no Higgsfield."
	dossier, err := videorea.ExtractForensics(input, text, "")
	if err != nil {
		t.Fatalf("ExtractForensics falhou: %v", err)
	}
	for _, want := range []string{"HeyGen", "ElevenLabs", "Kling", "Higgsfield"} {
		ok := false
		for _, got := range dossier.ToolsIdentified {
			ok = ok || got == want
		}
		if !ok {
			t.Errorf("esperava %q em %v", want, dossier.ToolsIdentified)
		}
	}
}

func TestExtractForensics_NormalizaQuebraDeLinhaWindows(t *testing.T) {
	input := videorea.VideoInput{URL: "https://www.youtube.com/watch?v=J-S1JqGaY1s"}
	dossier, err := videorea.ExtractForensics(input, "linha um\r\nlinha dois\r\n", "")
	if err != nil {
		t.Fatalf("ExtractForensics falhou: %v", err)
	}
	if strings.Contains(dossier.TranscribedText, "\r") {
		t.Errorf("transcricao nao deve conter CR: %q", dossier.TranscribedText)
	}
}

func TestDossierValidateStrict(t *testing.T) {
	empty := &videorea.ForensicsDossier{VideoURL: "https://youtu.be/x"}
	if err := empty.ValidateStrict(); !errors.Is(err, videorea.ErrIncompleteDossier) {
		t.Fatalf("dossiê sem achados deve falhar com ErrIncompleteDossier, obteve %v", err)
	}
	campos := map[string]*videorea.ForensicsDossier{
		"tools":    {ToolsIdentified: []string{"x"}},
		"hidden":   {HiddenTools: []string{"x"}},
		"explicit": {ExplicitPrompts: []string{"x"}},
		"hprompt":  {HiddenPrompts: []string{"x"}},
		"ocr":      {OCRFindings: []string{"x"}},
	}
	for nome, d := range campos {
		if err := d.ValidateStrict(); err != nil {
			t.Errorf("%s: achado válido deve passar, obteve %v", nome, err)
		}
	}
}

func TestExtractForensics_ConceitosProcessosRepositorios(t *testing.T) {
	input := videorea.VideoInput{URL: "https://www.youtube.com/watch?v=FJZkfjM8WhI"}
	transcript := "Conceito: DAG acíclico de execução. Processo: ingestão, transcrição e corte. " +
		"O código está em github.com/obra/superpowers. Veja também https://github.com/mattpocock/skills."
	dossier, err := videorea.ExtractForensics(input, transcript, "Conceito: DAG acíclico de execução.")
	if err != nil {
		t.Fatalf("ExtractForensics falhou: %v", err)
	}
	if len(dossier.Concepts) != 1 || dossier.Concepts[0] != "DAG acíclico de execução" {
		t.Errorf("conceitos = %v, esperado 1 conceito sem duplicata", dossier.Concepts)
	}
	if len(dossier.Processes) != 1 || dossier.Processes[0] != "ingestão, transcrição e corte" {
		t.Errorf("processos = %v", dossier.Processes)
	}
	want := []string{"github.com/obra/superpowers", "github.com/mattpocock/skills"}
	if strings.Join(dossier.Repositories, "|") != strings.Join(want, "|") {
		t.Errorf("repositórios = %v, esperado %v", dossier.Repositories, want)
	}
}

func TestForensicsDossier_ValidateStrictAceitaSoRepositorio(t *testing.T) {
	d := &videorea.ForensicsDossier{Repositories: []string{"github.com/obra/superpowers"}}
	if err := d.ValidateStrict(); err != nil {
		t.Fatalf("dossiê só com repositório deve valer: %v", err)
	}
	vazio := &videorea.ForensicsDossier{}
	if err := vazio.ValidateStrict(); err == nil {
		t.Fatal("dossiê vazio deve ser recusado")
	}
}

func TestExtractForensicsWithBrain_LePrefixosNovos(t *testing.T) {
	resp := "CONCEITO: Gate mecânico\nPROCESSO: Fechar em 9 etapas\nREPOSITORIO: github.com/obra/superpowers"
	d, err := videorea.ExtractForensicsWithBrain(context.Background(),
		videorea.VideoInput{URL: "https://youtu.be/x"}, "texto qualquer", "", &fakeBrain{response: resp})
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Concepts) != 1 || len(d.Processes) != 1 || len(d.Repositories) != 1 {
		t.Errorf("cérebro: conceitos=%v processos=%v repositórios=%v", d.Concepts, d.Processes, d.Repositories)
	}
}

func TestExtractForensicsWithBrain_PriorizaPassosEstruturados(t *testing.T) {
	resp := "PASSO: 1. Direção e Nicho | Definir canal e persona com prompt 30s\n" +
		"PASSO: 2. Roteiro de Retenção | Gancho 15s e 3 regras sem filler\n" +
		"PASSO: 3. Título e Thumbnail 3D | 3 variações para Test & Compare"
	transcript := "Step 1 is random text. Step two is scripting. Step three is packaging."
	d, err := videorea.ExtractForensicsWithBrain(context.Background(),
		videorea.VideoInput{URL: "https://youtu.be/abc"}, transcript, "", &fakeBrain{response: resp})
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Processes) != 3 {
		t.Fatalf("esperava 3 PASSOs estruturados do cérebro, obteve %d: %v", len(d.Processes), d.Processes)
	}
	if !strings.Contains(d.Processes[2], "Thumbnail 3D") {
		t.Errorf("esperava Passo 3 de Thumbnail preservado, obteve %q", d.Processes[2])
	}
}
