import React from "react";
import {AbsoluteFill, Easing, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface HalftoneStampImpactSceneProps {
  brand: BrandTheme;
  leadLine?: string;
  stampWord?: string;
  footerTag?: string;
  durationFrames?: number;
}

/**
 * HalftoneStampImpactScene v2
 * Evoluído por legoloop-motion-audit:
 * - Formas halftone entrando pelas laterais + rotas desenhadas via strokeDashoffset
 * - Carimbo pesado (scale 1.55 -> 1, rot -5deg -> -1.5deg) + micro-shake de impacto nos frames 10..16 + fade-out
 */
export const HalftoneStampImpactScene: React.FC<HalftoneStampImpactSceneProps> = ({
  brand,
  leadLine = "sem método, você vira só",
  stampWord = "MAIS UM",
  footerTag = "DIFERENCIAÇÃO POR ENGENHARIA",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;

  const sideEnter = spring({frame, fps, config: {mass: 0.9, damping: 16, stiffness: 140}});
  const routeDraw = interpolate(frame, [2, 22], [1, 0], {
    easing: Easing.bezier(0.22, 1, 0.36, 1),
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const slam = spring({frame: Math.max(0, frame - 8), fps, config: {mass: 0.85, damping: 10, stiffness: 220}});
  const shakeAmt = frame >= 10 && frame <= 16 ? Math.sin(frame * 14) * (16 - frame) * 1.4 : 0;
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <AbsoluteFill
      style={{
        backgroundColor: "#F4F8F6",
        fontFamily: brand.font,
        justifyContent: "center",
        alignItems: "center",
        overflow: "hidden",
        opacity: exit,
        transform: `translate(${shakeAmt}px, ${-shakeAmt * 0.5}px)`,
      }}
    >
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <defs>
          <pattern id="stampHalftoneV2" width="14" height="14" patternUnits="userSpaceOnUse">
            <circle cx="7" cy="7" r="4.2" fill={brand.bg} />
          </pattern>
        </defs>

        <g transform={`translate(${interpolate(sideEnter, [0, 1], [-180, 0])}, 0)`}>
          <polygon
            points={isWide ? "0,0 440,0 180,1080 0,1080" : "0,0 320,0 110,900 0,900"}
            fill="url(#stampHalftoneV2)"
            opacity="0.88"
          />
        </g>
        <g transform={`translate(${interpolate(sideEnter, [0, 1], [180, 0])}, 0)`}>
          <polygon
            points={isWide ? `${width},0 ${width - 260},0 ${width - 420},1080 ${width},1080` : "1080,900 840,1920 1080,1920"}
            fill="url(#stampHalftoneV2)"
            opacity="0.88"
          />
        </g>

        <path
          d={isWide ? "M -40 240 L 680 410 L 1360 190 L 1980 340" : "M -40 520 L 420 710 L 1120 460"}
          fill="none"
          stroke={brand.accent}
          strokeWidth="6"
          strokeDasharray="18 14"
          strokeDashoffset={-frame * 2.5}
        />
        <path
          d={isWide ? "M -40 860 L 820 710 L 1480 940 L 1980 780" : "M -40 1360 L 620 1180 L 1120 1440"}
          fill="none"
          stroke={brand.accent}
          strokeWidth="18"
          strokeDasharray="2400"
          strokeDashoffset={2400 * routeDraw}
        />
      </svg>

      <div style={{position: "relative", textAlign: "center"}}>
        <div
          style={{
            fontSize: isWide ? 48 : 42,
            fontWeight: 700,
            color: brand.bg,
            letterSpacing: "-0.02em",
            opacity: sideEnter,
          }}
        >
          {leadLine}
        </div>
        <div
          style={{
            fontSize: isWide ? 164 : 124,
            fontWeight: 900,
            fontStyle: "italic",
            color: brand.accent,
            letterSpacing: "-0.04em",
            lineHeight: 0.96,
            marginTop: 10,
            textShadow: `8px 8px 0px ${brand.bg}`,
            transform: `scale(${interpolate(slam, [0, 1], [1.52, 1])}) rotate(${interpolate(slam, [0, 1], [-6, -1.5])}deg)`,
            opacity: slam,
          }}
        >
          {stampWord}
        </div>
      </div>

      <div
        style={{
          position: "absolute",
          bottom: isWide ? 60 : 140,
          fontFamily: "monospace",
          fontSize: 20,
          fontWeight: 700,
          letterSpacing: "0.24em",
          color: brand.bg,
          opacity: slam,
        }}
      >
        {footerTag}
      </div>
    </AbsoluteFill>
  );
};
