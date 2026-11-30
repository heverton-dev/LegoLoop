import React from "react";
import {AbsoluteFill, Easing, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface AtelierSignatureOutroSceneProps {
  brand: BrandTheme;
  headlineTop?: string;
  headlineAccent?: string;
  ctaLabel?: string;
  durationFrames?: number;
}

/**
 * AtelierSignatureOutroScene — Fechamento autoral pareado ao AtelierTitleIntroScene.
 * Preserva identidade nativa do logo oficial em palco neutro limpo,
 * geometria fina 1px com rotação contra-rotativa, masked reveal tipográfico
 * e pílula de URL com specular sheen contínuo.
 */
export const AtelierSignatureOutroScene: React.FC<AtelierSignatureOutroSceneProps> = ({
  brand,
  headlineTop = "Divisão justa, rápida e",
  headlineAccent = "sem atrito",
  ctaLabel,
  durationFrames,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height, durationInFrames} = useVideoConfig();
  const totalFrames = durationFrames ?? durationInFrames;
  const isWide = width > height;
  const isTall = height >= 1600;

  const easeOutExpo = Easing.bezier(0.16, 1, 0.3, 1);

  const logoSpring = spring({
    frame: Math.max(0, frame - 4),
    fps,
    config: {mass: 0.85, damping: 14, stiffness: 145},
  });

  const revealLine = interpolate(frame, [10, 32], [105, 0], {
    easing: easeOutExpo,
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const pillSpring = spring({
    frame: Math.max(0, frame - 24),
    fps,
    config: {damping: 15, stiffness: 140},
  });

  const ringRot = frame * 0.35;
  const outerRingRot = -frame * 0.2;
  const arrowNudge = Math.sin(frame * 0.16) * 5;
  const sheenX = interpolate(frame % 76, [0, 30, 76], [-260, 560, 560]);
  const dotPulse = 0.65 + Math.sin(frame / 8) * 0.35;

  const outFade = interpolate(frame, [Math.max(0, totalFrames - 12), totalFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <AbsoluteFill
      style={{
        backgroundColor: brand.bg,
        fontFamily: brand.font,
        color: brand.text,
        justifyContent: "center",
        alignItems: "center",
        overflow: "hidden",
        opacity: outFade,
      }}
    >
      {/* Grade arquitetural sutil + anéis geométricos finos 1px contra-rotativos */}
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <line x1={width / 2} y1={0} x2={width / 2} y2={height} stroke="#FFFFFF" strokeOpacity="0.05" strokeWidth="1" />
        <line x1={0} y1={height / 2} x2={width} y2={height / 2} stroke="#FFFFFF" strokeOpacity="0.05" strokeWidth="1" />
        <g transform={`translate(${width / 2}, ${height / 2 - (isWide ? 40 : isTall ? 60 : 20)}) rotate(${ringRot})`}>
          <circle r={isWide ? 340 : isTall ? 380 : 260} fill="none" stroke={brand.accent} strokeOpacity="0.22" strokeWidth="1.2" strokeDasharray="10 14" />
        </g>
        <g transform={`translate(${width / 2}, ${height / 2 - (isWide ? 40 : isTall ? 60 : 20)}) rotate(${outerRingRot})`}>
          <circle r={isWide ? 420 : isTall ? 490 : 330} fill="none" stroke="#FFFFFF" strokeOpacity="0.08" strokeWidth="1" strokeDasharray="24 18" />
        </g>
      </svg>

      {/* Conteúdo central */}
      <div
        style={{
          position: "relative",
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          textAlign: "center",
          padding: isWide ? "0 120px" : isTall ? "0 36px" : "0 40px",
        }}
      >
        {/* Squircle oficial do app preservando identidade nativa do logo */}
        <div
          style={{
            width: isWide ? 120 : isTall ? 154 : 100,
            height: isWide ? 120 : isTall ? 154 : 100,
            borderRadius: isWide ? 28 : isTall ? 34 : 22,
            backgroundColor: brand.logoPath ? "rgba(255,255,255,0.06)" : brand.accent,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            transform: `scale(${interpolate(logoSpring, [0, 1], [0.75, 1])})`,
            opacity: logoSpring,
            border: brand.logoPath ? `1.5px solid ${brand.accent}66` : "1px solid rgba(255,255,255,0.22)",
            boxShadow: `0 26px 56px rgba(0,0,0,0.5), 0 0 36px ${brand.accent}33`,
          }}
        >
          {brand.logoPath ? (
            <Img src={staticFile(brand.logoPath)} style={{width: isWide ? 86 : isTall ? 110 : 70, height: isWide ? 86 : isTall ? 110 : 70, objectFit: "contain"}} />
          ) : (
            <span style={{fontSize: isWide ? 44 : isTall ? 54 : 36, fontWeight: 900, color: "#111827"}}>{brand.brandName.slice(0, 1)}</span>
          )}
        </div>

        <div
          style={{
            marginTop: isWide ? 28 : isTall ? 32 : 20,
            fontFamily: "monospace",
            fontSize: isWide ? 16 : isTall ? 17 : 14,
            letterSpacing: "0.24em",
            color: brand.accent,
            opacity: logoSpring,
          }}
        >
          {brand.badge}
        </div>

        <div style={{overflow: "hidden", marginTop: isWide ? 18 : isTall ? 24 : 14, paddingBottom: 10}}>
          <div
            style={{
              fontSize: isWide ? 84 : isTall ? 72 : 54,
              fontWeight: 800,
              letterSpacing: "-0.04em",
              lineHeight: 1.08,
              transform: `translateY(${revealLine}%)`,
            }}
          >
            <span>{headlineTop} </span>
            <span style={{color: brand.accent}}>{headlineAccent}</span>
          </div>
        </div>

        {/* Pílula de URL com seta cinética e specular sheen */}
        <div
          style={{
            position: "relative",
            marginTop: isWide ? 38 : isTall ? 44 : 26,
            display: "flex",
            alignItems: "center",
            gap: isWide ? 18 : isTall ? 16 : 12,
            padding: isWide ? "16px 34px" : isTall ? "18px 40px" : "12px 26px",
            borderRadius: 999,
            backgroundColor: "rgba(255,255,255,0.05)",
            border: `1.5px solid ${brand.accent}`,
            transform: `translateY(${interpolate(pillSpring, [0, 1], [20, 0])}px)`,
            opacity: pillSpring,
            overflow: "hidden",
          }}
        >
          <div
            style={{
              position: "absolute",
              top: -40,
              left: sheenX,
              width: 110,
              height: 160,
              background: "linear-gradient(90deg, transparent, rgba(255,255,255,0.16), transparent)",
              transform: "rotate(22deg)",
              pointerEvents: "none",
            }}
          />
          <span
            style={{
              width: isTall ? 12 : 10,
              height: isTall ? 12 : 10,
              borderRadius: "50%",
              backgroundColor: brand.statusOk,
              opacity: dotPulse,
              boxShadow: `0 0 10px ${brand.statusOk}`,
            }}
          />
          <span style={{fontSize: isWide ? 26 : isTall ? 28 : 22, fontWeight: 700, letterSpacing: "-0.01em", color: brand.text}}>
            {ctaLabel || brand.handle}
          </span>
          <span
            style={{
              fontSize: isWide ? 26 : isTall ? 28 : 22,
              fontWeight: 700,
              color: brand.accent,
              transform: `translateX(${arrowNudge}px)`,
            }}
          >
            →
          </span>
        </div>

        <div
          style={{
            marginTop: isWide ? 34 : isTall ? 40 : 22,
            fontFamily: "monospace",
            fontSize: isWide ? 15 : isTall ? 15 : 13,
            letterSpacing: "0.16em",
            color: brand.muted,
            opacity: pillSpring,
          }}
        >
          {brand.brandName.toUpperCase()} · {brand.tagline.toUpperCase()}
        </div>
      </div>
    </AbsoluteFill>
  );
};
