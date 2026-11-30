package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/motion"
)

const motionStyleUsage = "uso: legoloop motion-style --source ARQ_OU_URL --out DIR [--brand BRAND.md] [--style ESTILO.json] [--library DIR] [--script TEXTO] [--json]"

func cmdMotionStyle(ctx context.Context, args []string, d Deps) int {
	input, asJSON, code := parseMotionStyleFlags(args, d)
	if code != 0 {
		return code
	}
	if err := input.Validate(); err != nil {
		fmt.Fprintf(d.Stderr, "erro: %v\n%s\n", err, motionStyleUsage)
		return 2
	}
	eng := motion.NewEngine(nil)
	eng.Renderer = d.MotionRenderer
	out, err := eng.Process(ctx, input)
	if err != nil {
		return fail(d, err)
	}
	return printMotionStyleOutput(out, asJSON, d)
}

func parseMotionStyleFlags(args []string, d Deps) (motion.MotionInput, bool, int) {
	fs := newFlags("motion-style", d)
	source := fs.String("source", "", "caminho do vídeo ou URL de referência")
	brand := fs.String("brand", "", "caminho do arquivo BRAND.md")
	style := fs.String("style", "", "caminho do arquivo de estilo decodificado")
	library := fs.String("library", "", "pasta da biblioteca global de peças de motion")
	script := fs.String("script", "", "roteiro ou texto das cenas")
	outDir := fs.String("out", "", "diretório de saída dos artefatos")
	asJSON := fs.Bool("json", false, "saída em formato JSON")
	fs.Usage = func() {
		fmt.Fprintln(d.Stderr, motionStyleUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return motion.MotionInput{}, false, 2
	}
	input := motion.MotionInput{
		SourcePath: strings.TrimSpace(*source),
		BrandPath:  strings.TrimSpace(*brand),
		StylePath:  strings.TrimSpace(*style),
		LibraryDir: strings.TrimSpace(*library),
		ScriptText: strings.TrimSpace(*script),
		OutputDir:  strings.TrimSpace(*outDir),
	}
	return input, *asJSON, 0
}

func printMotionStyleOutput(out motion.MotionOutput, asJSON bool, d Deps) int {
	if asJSON {
		return printJSON(d, out)
	}
	fmt.Fprintf(d.Stdout, "Vídeo: %s\n", out.RenderedVideoPath)
	fmt.Fprintf(d.Stdout, "AudioStems: %s (music=%s, sfx=%s)\n", out.AudioStemsPath, out.MusicWAVPath, out.SFXWAVPath)
	fmt.Fprintf(d.Stdout, "ScenePlan: %s\n", out.ScenePlanPath)
	fmt.Fprintf(d.Stdout, "VisualScore: %.2f (rodadas=%d)\n", out.VisualScore, out.AuditRounds)
	return 0
}
