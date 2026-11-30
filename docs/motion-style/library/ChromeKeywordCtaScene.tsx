import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface ChromeKeywordCtaSceneProps {
  brand: BrandTheme;
  actionPrefix?: string;
  keyword?: string;
  bottomNote?: string;
  durationFrames?: number;
}

/**
 * ChromeKeywordCtaScene v2
 * Evoluído por legoloop-motion-audit (inspirado em remotion-bits metallic shimmer):
 * - Shimmer metálico contínuo em ciclo + light-sweep na moldura cinematográfica
 * - Staging em 3 batidas (prefixo -> palavra cromo com peso -> badge CTA) + fade-out limpo
 */
export const ChromeKeywordCtaScene: React.FC<ChromeKeywordCtaSceneProps> = ({
  brand,
  actionPrefix = "ATIVE AGORA",
  keyword = "2026",
  bottomNote = "LEGOLOOP · MOTION STYLE ESMERALDA",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;

  const prefixSpring = spring({frame, fps, config: {damping: 15, stiffness: 160}});
  const chromeSpring = spring({frame: Math.max(0, frame - 8), fps, config: {mass: 0.9, damping: 13, stiffness: 145}});
  const pillSpring = spring({frame: Math.max(0, frame - 20), fps, config: {damping: 14, stiffness: 150}});
  const sheen = 20 + 65 * ((Math.sin(frame * 0.08 - Math.PI / 2) + 1) / 2);
  const frameSweep = interpolate(frame, [0, durationFrames], [-30, 130]);
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <AbsoluteFill
      style={{
        backgroundColor: "#020806",
        fontFamily: brand.font,
        justifyContent: "center",
        alignItems: "center",
        overflow: "hidden",
        opacity: exit,
      }}
    >
      {/* Moldura cinematográfica com light-sweep */}
      <div
        style={{
          position: "absolute",
          width: isWide ? 1320 : 860,
          height: isWide ? 760 : 1220,
          borderRadius: 26,
          background: `radial-gradient(circle at 50% 42%, #0C2A21 0%, ${brand.bg} 72%)`,
          border: `2px solid ${brand.accent}44`,
          boxShadow: `0 0 110px ${brand.accent}24`,
          overflow: "hidden",
        }}
      >
        <div
          style={{
            position: "absolute",
            inset: 0,
            background: `linear-gradient(120deg, transparent ${frameSweep - 16}%, rgba(255,255,255,0.06) ${frameSweep}%, transparent ${frameSweep + 16}%)`,
            pointerEvents: "none",
          }}
        />
      </div>

      <div style={{position: "relative", textAlign: "center"}}>
        <div
          style={{
            fontSize: isWide ? 40 : 34,
            fontWeight: 700,
            letterSpacing: "0.26em",
            color: brand.text,
            marginBottom: 14,
            opacity: prefixSpring * 0.9,
            transform: `translateY(${interpolate(prefixSpring, [0, 1], [-18, 0])}px)`,
          }}
        >
          {actionPrefix}
        </div>

        <div style={{transform: `scale(${interpolate(chromeSpring, [0, 1], [0.8, 1])})`, opacity: chromeSpring}}>
          <svg
            width={isWide ? 1180 : 820}
            height={isWide ? 260 : 210}
            viewBox={isWide ? "0 0 1180 260" : "0 0 820 210"}
            style={{display: "block", margin: "0 auto", overflow: "visible"}}
          >
            <defs>
              <linearGradient id="chromeMetalGradV2" x1="0%" y1="0%" x2="100%" y2="100%">
                <stop offset="0%" stopColor="#FFFFFF" />
                <stop offset={`${sheen}%`} stopColor={brand.accent2} />
                <stop offset={`${Math.min(95, sheen + 14)}%`} stopColor="#E6FFF6" />
                <stop offset="86%" stopColor={brand.accent} />
                <stop offset="100%" stopColor="#FFFFFF" />
              </linearGradient>
              <filter id="chromeGlowV2" x="-20%" y="-20%" width="140%" height="140%">
                <feDropShadow dx="0" dy="14" stdDeviation="14" floodColor="#000000" floodOpacity="0.72" />
                <feDropShadow dx="0" dy="0" stdDeviation="18" floodColor={brand.accent} floodOpacity="0.6" />
              </filter>
            </defs>
            <text
              x="50%"
              y={isWide ? 205 : 165}
              textAnchor="middle"
              fill="url(#chromeMetalGradV2)"
              stroke="#FFFFFF"
              strokeOpacity="0.35"
              strokeWidth="2"
              fontSize={isWide ? 216 : 162}
              fontWeight="900"
              fontFamily={brand.font}
              letterSpacing="-8"
              filter="url(#chromeGlowV2)"
            >
              “{keyword}”
            </text>
          </svg>
        </div>

        <div
          style={{
            marginTop: 42,
            display: "inline-block",
            padding: "12px 28px",
            borderRadius: 999,
            border: `1.5px solid ${brand.accent}88`,
            backgroundColor: `${brand.accent}22`,
            fontFamily: "monospace",
            fontSize: 20,
            fontWeight: 700,
            letterSpacing: "0.2em",
            color: brand.accent2,
            transform: `translateY(${interpolate(pillSpring, [0, 1], [22, 0])}px)`,
            opacity: pillSpring,
          }}
        >
          {bottomNote}
        </div>
      </div>
    </AbsoluteFill>
  );
};
