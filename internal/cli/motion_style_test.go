package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/motion"
)

type fakeMotionRenderer struct {
	output []byte
}

func (f *fakeMotionRenderer) RenderVideo(_ context.Context, _ motion.ScenePlan, _, _, _, videoPath string) error {
	return os.WriteFile(videoPath, f.output, 0o644)
}

func depsMotionStyle(out, errBuf *bytes.Buffer) Deps {
	return Deps{
		Stdout:         out,
		Stderr:         errBuf,
		MotionRenderer: &fakeMotionRenderer{output: []byte("\x00\x00\x00\x18ftypisomisomiso2")},
	}
}

func TestMotionStyleEntradaVazia(t *testing.T) {
	var out, errBuf bytes.Buffer
	d := depsMotionStyle(&out, &errBuf)
	code := Run(context.Background(), []string{"motion-style"}, d)
	if code == 0 {
		t.Fatalf("esperava exit != 0 para entrada vazia, obteve 0 (stdout=%q)", out.String())
	}
	if errBuf.Len() == 0 {
		t.Fatalf("esperava mensagem de erro em stderr")
	}

	out.Reset()
	errBuf.Reset()
	code = Run(context.Background(), []string{"motion-style", "--out", t.TempDir()}, d)
	if code == 0 {
		t.Fatalf("esperava exit != 0 sem --source, obteve 0")
	}
}

func criarFixtureMotionStyle(t *testing.T) (string, string, string) {
	t.Helper()
	base := t.TempDir()
	src := filepath.Join(base, "ref.mp4")
	if err := os.WriteFile(src, []byte("mp4-ref"), 0o644); err != nil {
		t.Fatalf("erro criando fonte: %v", err)
	}
	brand := filepath.Join(base, "BRAND.md")
	conteudo := "# BRAND\nCanal: LegoLoop\nFormato: 16:9\nFPS: 30\nCores: #0F172A, #38BDF8\nFonte: Inter\nEnergia: alta\nSom: sintetizador\n"
	if err := os.WriteFile(brand, []byte(conteudo), 0o644); err != nil {
		t.Fatalf("erro criando BRAND.md: %v", err)
	}
	outDir := filepath.Join(base, "saida")
	return src, brand, outDir
}

func TestMotionStyleExecucaoCompletaJSON(t *testing.T) {
	src, brand, outDir := criarFixtureMotionStyle(t)
	var out, errBuf bytes.Buffer
	d := depsMotionStyle(&out, &errBuf)

	args := []string{
		"motion-style",
		"--source", src,
		"--brand", brand,
		"--script", "Recrie este motion graphic com clareza visual.",
		"--out", outDir,
		"--json",
	}
	code := Run(context.Background(), args, d)
	if code != 0 {
		t.Fatalf("esperava exit 0, obteve %d (stderr=%s)", code, errBuf.String())
	}

	var res motion.MotionOutput
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("saida JSON invalida: %v (raw=%s)", err, out.String())
	}
	validarResultadoMotionStyle(t, res)
}

func validarResultadoMotionStyle(t *testing.T, res motion.MotionOutput) {
	t.Helper()
	if res.VisualScore < 8.0 {
		t.Errorf("VisualScore esperado >= 8.0, obteve %.2f", res.VisualScore)
	}
	if res.AuditRounds < 1 || res.AuditRounds > 2 {
		t.Errorf("AuditRounds esperado entre 1 e 2, obteve %d", res.AuditRounds)
	}
	if err := motion.ValidateAudioSpec(res.MusicWAVPath); err != nil {
		t.Errorf("music.wav invalido (%s): %v", res.MusicWAVPath, err)
	}
	if err := motion.ValidateAudioSpec(res.SFXWAVPath); err != nil {
		t.Errorf("sfx.wav invalido (%s): %v", res.SFXWAVPath, err)
	}
}

func TestMotionStyleSaidaTexto(t *testing.T) {
	src, brand, outDir := criarFixtureMotionStyle(t)
	var out, errBuf bytes.Buffer
	d := depsMotionStyle(&out, &errBuf)

	args := []string{"motion-style", "--source", src, "--brand", brand, "--out", outDir}
	code := Run(context.Background(), args, d)
	if code != 0 {
		t.Fatalf("esperava exit 0, obteve %d (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "VisualScore") && !strings.Contains(out.String(), "Audio") {
		t.Errorf("saida texto incompleta: %s", out.String())
	}
}
