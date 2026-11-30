package motion

import (
	"fmt"
	"strings"
)

// compositionBibliotecaTemplate monta a composição com as peças reais da biblioteca.
// %1 = imports, %2 = BrandTheme, %3 = pilha tipográfica, %4 = tabela PECAS, %5 = revisão.
const compositionBibliotecaTemplate = `import React from "react";
import {AbsoluteFill, Sequence, continueRender, delayRender, useVideoConfig} from "remotion";
import config from "../../scene-config.json";
%s
const BRAND: BrandTheme = %s;
const FONT_FAMILY = %q;
const FONT_STACK = %s;

%s

export const SceneComposition: React.FC = () => {
  const {fps} = useVideoConfig();
  const [handle] = React.useState(() => delayRender("fonte-da-marca"));
  React.useEffect(() => {
    Promise.all([400, 600, 700, 800].map((p) => document.fonts.load(p + " 64px " + FONT_FAMILY))).finally(() => continueRender(handle));
  }, [handle]);
  return (
    <AbsoluteFill style={{backgroundColor: BRAND.bg, fontFamily: FONT_STACK}} data-revision="%d">
      <style>{"@import url('https://fonts.googleapis.com/css2?family=" + FONT_FAMILY.replace(/ /g, "+") + ":wght@400;600;700;800&display=swap');"}</style>
      {(config.blocos as any[]).map((bloco, i) => {
        const Peca = PECAS[bloco.arquetipo];
        const frames = Math.max(1, Math.round(bloco.duration_sec * fps));
        return (
          <Sequence key={i} from={Math.round(bloco.start_sec * fps)} durationInFrames={frames}>
            {Peca ? (
              <Peca brand={BRAND} durationFrames={frames} {...bloco.props} />
            ) : (
              <AbsoluteFill style={{justifyContent: "center", alignItems: "center"}}>
                <div style={{fontSize: 64, fontWeight: 800, textAlign: "center", maxWidth: "84%%", padding: 48}}>{bloco.textos[0]}</div>
              </AbsoluteFill>
            )}
          </Sequence>
        );
      })}
    </AbsoluteFill>
  );
};
`

// renderCompositionBiblioteca emite a composição que usa as peças da biblioteca global.
func renderCompositionBiblioteca(plan ScenePlan, revision int) string {
	imports, entradas := cabecalhoBiblioteca(plan.Arquetipos)
	return fmt.Sprintf(compositionBibliotecaTemplate, imports, brandThemeLiteral(plan.Brand),
		fontFamilyName(plan.Brand.Font), fontStack(plan.Brand.Font), entradas, revision)
}

// propsDoBloco preenche os campos naturais de cada peça com os textos do bloco.
func propsDoBloco(arquetipo string, textos []string) map[string]any {
	if len(textos) == 0 {
		return map[string]any{}
	}
	switch arquetipo {
	case "A_lower_third_cards":
		return map[string]any{"boardTitle": textos[0], "modules": modulosDeTextos(textos)}
	case "B_social_proof_cloud":
		return map[string]any{
			"topWord": palavraChave(textos[0]), "bottomLine1": textos[0],
			"bottomLine2": textoEm(textos, 1), "ghostMessages": textos,
		}
	case "C_feature_glass_panel":
		return map[string]any{
			"cardTitle": textos[0], "scoreLabel": "100%", "criteria": criteriosDeTextos(textos),
		}
	}
	return map[string]any{"boardTitle": textos[0]}
}

func modulosDeTextos(textos []string) []map[string]any {
	mods := make([]map[string]any, 0, len(textos))
	for i, t := range textos {
		mods = append(mods, map[string]any{
			"tag": fmt.Sprintf("%02d", i+1), "title": t, "active": i == 0,
		})
	}
	return mods
}

func criteriosDeTextos(textos []string) []string {
	if len(textos) > 1 {
		return textos[1:]
	}
	return textos
}

// palavraChave devolve a palavra mais longa da frase, descartando pontuação.
func palavraChave(frase string) string {
	melhor := ""
	for _, campo := range strings.Fields(strings.TrimSpace(frase)) {
		p := strings.Trim(strings.ToLower(campo), ".,:;!?()\"")
		if len(p) > len(melhor) {
			melhor = p
		}
	}
	return melhor
}

func textoEm(textos []string, i int) string {
	if i < len(textos) {
		return textos[i]
	}
	if len(textos) > 0 {
		return textos[0]
	}
	return ""
}

// brandThemeLiteral emite o objeto BrandTheme da marca para a composição TSX.
func brandThemeLiteral(b BrandConfig) string {
	bg, fg := brandColorsPair(b.Colors)
	accent, accent2 := "#F59E0B", "#F97316"
	if len(b.Colors) >= 3 {
		accent = strings.ToUpper(b.Colors[2])
	}
	if len(b.Colors) >= 4 {
		accent2 = strings.ToUpper(b.Colors[3])
	} else {
		accent2 = accent
	}
	font := strings.TrimSpace(b.Font)
	if font == "" {
		font = "Inter"
	}
	canal := strings.TrimSpace(b.Channel)
	if canal == "" {
		canal = "LegoLoop"
	}
	return fmt.Sprintf(
		`{brandName: %q, handle: %q, tagline: %q, badge: %q, bg: %q, panel: %q, text: %q, muted: %q, accent: %q, accent2: %q, statusOk: %q, font: %q}`,
		canal, "@"+strings.ToLower(strings.ReplaceAll(canal, " ", "")),
		"Motion recriado com identidade da marca", "Identidade aplicada",
		bg, bg, fg, "#94A3B8", accent, accent2, accent, font,
	)
}

// cabecalhoBiblioteca emite imports e tabela de peças usadas neste plano.
func cabecalhoBiblioteca(arquetipos []string) (string, string) {
	var imports, entradas strings.Builder
	imports.WriteString("import {BrandTheme} from \"../library/theme\";\n")
	entradas.WriteString("const PECAS: Record<string, React.FC<any>> = {\n")
	usadas := map[string]bool{}
	for _, a := range arquetipos {
		nome := nomeComponente(a)
		if nome == "" || usadas[nome] {
			continue
		}
		usadas[nome] = true
		imports.WriteString(fmt.Sprintf("import {%s} from \"../library/%s\";\n", nome, nome))
		entradas.WriteString(fmt.Sprintf("  %q: %s,\n", a, nome))
	}
	entradas.WriteString("};\n")
	return imports.String(), entradas.String()
}
