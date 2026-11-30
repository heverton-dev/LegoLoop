package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/videofeature"
)

const videoFeatureUsage = "uso: legoloop video-feature --spec MANIFESTO.json [--raiz DIR] [--public DIR] [--remotion DIR] [--json]"

type videoFeatureFlags struct {
	specPath    string
	rootDir     string
	publicDir   string
	remotionDir string
	asJSON      bool
}

func cmdVideoFeature(ctx context.Context, args []string, d Deps) int {
	fl, code := parseVideoFeatureFlags(args, d)
	if code != 0 {
		return code
	}
	spec, err := loadFeatureSpecJSON(fl.specPath)
	if err != nil {
		fmt.Fprintf(d.Stderr, "erro: %v\n%s\n", err, videoFeatureUsage)
		return 2
	}
	runner := d.VideoFeatureRunner
	if runner == nil {
		runner = videofeature.SystemMediaRunner{RemotionDir: fl.remotionDir}
	}
	eng := videofeature.NewEngine(fl.rootDir, fl.publicDir, runner)
	res, err := eng.Run(ctx, spec)
	if err != nil {
		return fail(d, err)
	}
	return printVideoFeatureResult(res, fl.asJSON, d)
}

func parseVideoFeatureFlags(args []string, d Deps) (videoFeatureFlags, int) {
	fs := newFlags("video-feature", d)
	spec := fs.String("spec", "", "caminho do manifesto JSON da funcionalidade")
	raiz := fs.String("raiz", ".", "raiz do projeto para Path Jail")
	remotion := fs.String("remotion", filepath.FromSlash("docs/motion-style/5w1MaQHh-xc/scratch/out/remotion"), "diretório do bundle Remotion")
	pub := fs.String("public", "", "diretório public/ das capturas mobile (padrão: <remotion>/public)")
	asJSON := fs.Bool("json", false, "saída em formato JSON")
	fs.Usage = func() {
		fmt.Fprintln(d.Stderr, videoFeatureUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return videoFeatureFlags{}, 2
	}
	if strings.TrimSpace(*spec) == "" {
		fmt.Fprintln(d.Stderr, videoFeatureUsage)
		return videoFeatureFlags{}, 2
	}
	pubDir := strings.TrimSpace(*pub)
	if pubDir == "" {
		pubDir = filepath.Join(strings.TrimSpace(*remotion), "public")
	}
	return videoFeatureFlags{
		specPath:    strings.TrimSpace(*spec),
		rootDir:     strings.TrimSpace(*raiz),
		publicDir:   pubDir,
		remotionDir: strings.TrimSpace(*remotion),
		asJSON:      *asJSON,
	}, 0
}

func loadFeatureSpecJSON(path string) (videofeature.FeatureSpec, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return videofeature.FeatureSpec{}, err
	}
	var spec videofeature.FeatureSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return videofeature.FeatureSpec{}, err
	}
	return spec, nil
}

func printVideoFeatureResult(res videofeature.FeatureResult, asJSON bool, d Deps) int {
	if asJSON {
		return printJSON(d, res)
	}
	fmt.Fprintf(d.Stdout, "Vídeo 9:16: %s\n", res.FinalMP4Path)
	fmt.Fprintf(d.Stdout, "Timeline: %s\n", res.TimelinePath)
	fmt.Fprintf(d.Stdout, "Recibo: %s (%dx%d @ %dfps, %.2fs)\n", res.ReceiptPath, res.Receipt.Width, res.Receipt.Height, res.Receipt.FPS, res.Receipt.DurationSec)
	return 0
}
