import React from "react";
import {AbsoluteFill, Easing, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface FeatureOutroCtaProps {
  brand: BrandTheme;
  headline: string;
  accent: string;
  ctaLabel?: string;
  durationFrames?: number;
}

/**
 * FeatureOutroCta — Ato 3 nativo 9:16 (1080x1920) com assinatura Atelier e CTA mobile.
 * Mantem todos os textos e o botao dentro da Safe Zone de Reels/TikTok/Shorts.
 */
export const FeatureOutroCta: React.FC<FeatureOutroCtaProps> = ({
  brand,
  headline,
  accent,
  ctaLabel,
  durationFrames,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height, durationInFrames} = useVideoConfig();
  const total = durationFrames ?? durationInFrames;
  const easeOut = Easing.bezier(0.16, 1, 0.3, 1);

  const safeLeft = 64;
  const safeRight = 116;
  const centerX = (width - safeRight + safeLeft) / 2;
  const centerY = 860;

  const logoP = spring({frame: Math.max(0, frame - 2), fps, config: {mass: 0.85, damping: 14, stiffness: 150}});
  const textY = interpolate(frame, [6, 26], [106, 0], {easing: easeOut, extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const pillP = spring({frame: Math.max(0, frame - 16), fps, config: {damping: 15, stiffness: 145}});
  const outFade = interpolate(frame, [Math.max(0, total - 10), total], [1, 0], {extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const sheenX = interpolate(frame % 70, [0, 28, 70], [-220, 620, 620]);
  const nudge = Math.sin(frame * 0.18) * 5;

  return (
    <AbsoluteFill style={{backgroundColor: brand.bg, color: brand.text, fontFamily: brand.font, opacity: outFade, overflow: "hidden"}}>
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <line x1={centerX} y1={0} x2={centerX} y2={height} stroke="#FFFFFF" strokeOpacity="0.05" strokeWidth="1" />
        <line x1={0} y1={centerY} x2={width} y2={centerY} stroke="#FFFFFF" strokeOpacity="0.05" strokeWidth="1" />
        <g transform={`translate(${centerX}, ${centerY}) rotate(${frame * 0.35})`}>
          <circle r={340} fill="none" stroke={brand.accent} strokeOpacity="0.22" strokeWidth="1.2" strokeDasharray="10 14" />
        </g>
        <g transform={`translate(${centerX}, ${centerY}) rotate(${-frame * 0.2})`}>
          <circle r={430} fill="none" stroke="#FFFFFF" strokeOpacity="0.08" strokeWidth="1" strokeDasharray="22 18" />
        </g>
      </svg>

      <div
        style={{
          position: "absolute",
          top: 440,
          left: safeLeft,
          right: safeRight,
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          textAlign: "center",
        }}
      >
        <div
          style={{
            width: 164,
            height: 164,
            borderRadius: 38,
            backgroundColor: brand.logoPath ? "rgba(255,255,255,0.06)" : brand.accent,
            border: `1.5px solid ${brand.accent}77`,
            boxShadow: "0 28px 60px rgba(0,0,0,0.5)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            opacity: logoP,
            transform: `scale(${interpolate(logoP, [0, 1], [0.76, 1])})`,
          }}
        >
          {brand.logoPath ? (
            <Img src={staticFile(brand.logoPath)} style={{width: 116, height: 116, objectFit: "contain"}} />
          ) : (
            <span style={{fontSize: 60, fontWeight: 900, color: "#0F172A"}}>{brand.brandName.slice(0, 1)}</span>
          )}
        </div>

        <div style={{marginTop: 32, fontFamily: "monospace", fontSize: 17, letterSpacing: "0.24em", color: brand.accent, opacity: logoP}}>
          {brand.badge}
        </div>

        <div style={{overflow: "hidden", marginTop: 22, paddingBottom: 10}}>
          <div style={{fontSize: 74, fontWeight: 800, letterSpacing: "-0.04em", lineHeight: 1.08, transform: `translateY(${textY}%)`}}>
            <span>{headline} </span>
            <span style={{color: brand.accent}}>{accent}</span>
          </div>
        </div>

        <div
          style={{
            position: "relative",
            marginTop: 44,
            padding: "22px 38px",
            borderRadius: 999,
            backgroundColor: "rgba(255,255,255,0.06)",
            border: `2px solid ${brand.accent}`,
            display: "flex",
            alignItems: "center",
            gap: 16,
            opacity: pillP,
            transform: `translateY(${interpolate(pillP, [0, 1], [22, 0])}px)`,
            overflow: "hidden",
          }}
        >
          <div
            style={{
              position: "absolute",
              top: -40,
              left: sheenX,
              width: 120,
              height: 180,
              background: "linear-gradient(90deg, transparent, rgba(255,255,255,0.16), transparent)",
              transform: "rotate(22deg)",
              pointerEvents: "none",
            }}
          />
          <span style={{width: 12, height: 12, borderRadius: 999, backgroundColor: brand.statusOk}} />
          <span style={{fontSize: 28, fontWeight: 700, color: brand.text}}>{ctaLabel || brand.handle}</span>
          <span style={{fontSize: 28, fontWeight: 800, color: brand.accent, transform: `translateX(${nudge}px)`}}>→</span>
        </div>

        <div style={{marginTop: 38, fontFamily: "monospace", fontSize: 15, letterSpacing: "0.18em", color: brand.muted, opacity: pillP}}>
          {brand.brandName.toUpperCase()} · {brand.tagline.toUpperCase()}
        </div>
      </div>
    </AbsoluteFill>
  );
};
