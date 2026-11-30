import React from "react";
import {AbsoluteFill, Easing, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface FeatureHookIntroProps {
  brand: BrandTheme;
  featureLabel?: string;
  headline: string;
  accent: string;
  subline?: string;
  stepCount?: number;
  durationFrames?: number;
}

/**
 * FeatureHookIntro — Ato 1 nativo 9:16 (1080x1920) para Reels, TikTok e Shorts.
 * Respeita rigorosamente a Safe Zone (left>=64, right>=116, top>=150, bottom>=230)
 * com tipografia Swiss Kinetic solida sem glow excessivo.
 */
export const FeatureHookIntro: React.FC<FeatureHookIntroProps> = ({
  brand,
  featureLabel = "FUNCIONALIDADE EM FOCO",
  headline,
  accent,
  subline = "Veja na tela real do celular, passo a passo.",
  stepCount = 2,
  durationFrames,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height, durationInFrames} = useVideoConfig();
  const total = durationFrames ?? durationInFrames;
  const easeOut = Easing.bezier(0.16, 1, 0.3, 1);

  const safeLeft = 64;
  const safeRight = 116;
  const safeTop = 156;
  const safeBottom = 236;

  const gridP = interpolate(frame, [0, 18], [0, 1], {easing: easeOut, extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const rev1 = interpolate(frame, [4, 22], [108, 0], {easing: easeOut, extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const rev2 = interpolate(frame, [10, 28], [108, 0], {easing: easeOut, extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const barW = interpolate(frame, [16, 36], [0, 100], {easing: easeOut, extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const subP = spring({frame: Math.max(0, frame - 18), fps, config: {damping: 16, stiffness: 140}});
  const cardP = spring({frame: Math.max(0, frame - 22), fps, config: {damping: 15, stiffness: 135}});
  const outFade = interpolate(frame, [Math.max(0, total - 10), total], [1, 0], {extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const nudge = Math.sin(frame * 0.2) * 5;

  return (
    <AbsoluteFill style={{backgroundColor: brand.bg, color: brand.text, fontFamily: brand.font, opacity: outFade, overflow: "hidden"}}>
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        {[0.25, 0.5, 0.75].map((r, i) => (
          <line key={i} x1={width * r} y1={0} x2={width * r} y2={height * gridP} stroke="#FFFFFF" strokeOpacity="0.045" strokeWidth="1" />
        ))}
        <line x1={safeLeft} y1={safeTop + 190} x2={safeLeft} y2={safeTop + 190 + 620 * gridP} stroke={brand.accent} strokeWidth="4" />
      </svg>

      {/* Topo dentro da Safe Zone */}
      <div
        style={{
          position: "absolute",
          top: safeTop,
          left: safeLeft,
          right: safeRight,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          opacity: gridP,
        }}
      >
        <div style={{display: "flex", alignItems: "center", gap: 18}}>
          {brand.logoPath && (
            <div
              style={{
                width: 68,
                height: 68,
                borderRadius: 18,
                backgroundColor: "rgba(255,255,255,0.06)",
                border: `1.5px solid ${brand.accent}66`,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
              }}
            >
              <Img src={staticFile(brand.logoPath)} style={{width: 48, height: 48, objectFit: "contain"}} />
            </div>
          )}
          <div>
            <div style={{fontSize: 30, fontWeight: 800, letterSpacing: "-0.02em"}}>{brand.brandName}</div>
            <div style={{fontFamily: "monospace", fontSize: 15, letterSpacing: "0.18em", color: brand.accent, marginTop: 4}}>
              {featureLabel}
            </div>
          </div>
        </div>
      </div>

      {/* Bloco central de impacto */}
      <div
        style={{
          position: "absolute",
          top: safeTop + 210,
          left: safeLeft + 28,
          right: safeRight,
        }}
      >
        <div style={{overflow: "hidden", paddingBottom: 10}}>
          <div
            style={{
              fontSize: 84,
              fontWeight: 800,
              letterSpacing: "-0.04em",
              lineHeight: 1.04,
              color: brand.text,
              transform: `translateY(${rev1}%)`,
            }}
          >
            {headline}
          </div>
        </div>
        <div style={{overflow: "hidden", paddingBottom: 14}}>
          <div
            style={{
              fontSize: 84,
              fontWeight: 800,
              letterSpacing: "-0.04em",
              lineHeight: 1.04,
              color: brand.accent,
              transform: `translateY(${rev2}%)`,
            }}
          >
            {accent}
          </div>
        </div>

        <div style={{marginTop: 32, width: 320, height: 6, borderRadius: 3, backgroundColor: "rgba(255,255,255,0.1)", overflow: "hidden"}}>
          <div style={{width: `${barW}%`, height: "100%", backgroundColor: brand.accent}} />
        </div>

        {subline && (
          <div
            style={{
              marginTop: 34,
              fontSize: 32,
              lineHeight: 1.42,
              color: brand.muted,
              opacity: subP,
              transform: `translateY(${interpolate(subP, [0, 1], [20, 0])}px)`,
            }}
          >
            {subline}
          </div>
        )}
      </div>

      {/* Card inferior de chamada para a demonstracao, acima da Safe Zone de legenda */}
      <div
        style={{
          position: "absolute",
          bottom: safeBottom,
          left: safeLeft,
          right: safeRight,
          padding: "28px 32px",
          borderRadius: 24,
          backgroundColor: brand.panel,
          border: `1.5px solid ${brand.accent}66`,
          boxShadow: "0 24px 56px rgba(0,0,0,0.45)",
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          opacity: cardP,
          transform: `translateY(${interpolate(cardP, [0, 1], [32, 0])}px)`,
        }}
      >
        <div>
          <div style={{fontFamily: "monospace", fontSize: 15, letterSpacing: "0.2em", color: brand.accent}}>
            DEMONSTRAÇÃO AO VIVO
          </div>
          <div style={{fontSize: 28, fontWeight: 700, marginTop: 6}}>
            Resolvido em {stepCount} {stepCount === 1 ? "toque" : "toques"} no celular
          </div>
        </div>
        <div
          style={{
            width: 58,
            height: 58,
            borderRadius: 999,
            backgroundColor: `${brand.accent}22`,
            border: `1.5px solid ${brand.accent}`,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            fontSize: 28,
            fontWeight: 800,
            color: brand.accent,
            transform: `translateX(${nudge}px)`,
          }}
        >
          →
        </div>
      </div>
    </AbsoluteFill>
  );
};
