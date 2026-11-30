import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface BrandScoreCardSceneProps {
  brand: BrandTheme;
  cardTitle?: string;
  scoreLabel?: string;
  criteria?: string[];
  durationFrames?: number;
}

/**
 * BrandScoreCardScene v2
 * Evoluído por legoloop-motion-audit (inspirado em remotion-templates circular gauges):
 * - Progresso do anel guiado por spring() com filtro SVG glow neon
 * - Critérios entrando em cascata com selo ✓ acendendo via spring + specular sheen + fade-out
 */
export const BrandScoreCardScene: React.FC<BrandScoreCardSceneProps> = ({
  brand,
  cardTitle = "Conhece sua marca",
  scoreLabel = "Aderência ao Brand",
  criteria = ["Logo & Símbolo", "Tipografia Montserrat", "Paleta Esmeralda", "Tom de voz soberano"],
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const enter = spring({frame, fps, config: {mass: 0.85, damping: 14, stiffness: 135}});
  const gaugeSpring = spring({frame: Math.max(0, frame - 6), fps, config: {mass: 1.1, damping: 18, stiffness: 80}});
  const pct = Math.min(100, Math.round(gaugeSpring * 100));
  const circumference = 2 * Math.PI * 52;
  const dashOffset = circumference * (1 - gaugeSpring);
  const sheen = interpolate(frame, [8, durationFrames - 8], [-35, 145]);
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <AbsoluteFill
      style={{
        backgroundColor: "#040A08",
        fontFamily: brand.font,
        justifyContent: "center",
        alignItems: "center",
        overflow: "hidden",
        opacity: exit,
      }}
    >
      <div
        style={{
          position: "absolute",
          width: 920,
          height: 620,
          borderRadius: "50%",
          background: `radial-gradient(circle, ${brand.accent}28 0%, transparent 68%)`,
          filter: "blur(44px)",
        }}
      />

      <div
        style={{
          width: 820,
          backgroundColor: "rgba(11, 25, 21, 0.92)",
          borderRadius: 32,
          border: `1.5px solid ${brand.accent}55`,
          padding: "52px 58px",
          boxSizing: "border-box",
          boxShadow: "0 36px 90px rgba(0,0,0,0.65)",
          transform: `scale(${enter})`,
          position: "relative",
          overflow: "hidden",
        }}
      >
        <div
          style={{
            position: "absolute",
            inset: 0,
            background: `linear-gradient(120deg, transparent ${sheen - 18}%, rgba(255,255,255,0.06) ${sheen}%, transparent ${sheen + 18}%)`,
            pointerEvents: "none",
          }}
        />
        <div style={{fontSize: 38, fontWeight: 800, color: brand.text, marginBottom: 34}}>{cardTitle}</div>

        {/* Anel de progresso com spring + glow SVG */}
        <div style={{display: "flex", alignItems: "center", gap: 34, marginBottom: 40}}>
          <svg width="136" height="136" viewBox="0 0 136 136">
            <defs>
              <filter id="gaugeGlowV2" x="-30%" y="-30%" width="160%" height="160%">
                <feGaussianBlur stdDeviation="4" result="b" />
                <feMerge>
                  <feMergeNode in="b" />
                  <feMergeNode in="SourceGraphic" />
                </feMerge>
              </filter>
            </defs>
            <circle cx="68" cy="68" r="52" fill="none" stroke="rgba(255,255,255,0.12)" strokeWidth="10" />
            <circle
              cx="68"
              cy="68"
              r="52"
              fill="none"
              stroke={brand.accent2}
              strokeWidth="10"
              strokeLinecap="round"
              strokeDasharray={circumference}
              strokeDashoffset={dashOffset}
              transform="rotate(-90 68 68)"
              filter="url(#gaugeGlowV2)"
            />
            <text x="68" y="77" textAnchor="middle" fill="#FFFFFF" fontSize="30" fontWeight="900" fontFamily="monospace">
              {pct}%
            </text>
          </svg>
          <div>
            <div style={{fontSize: 30, fontWeight: 800, color: brand.accent2}}>{scoreLabel}</div>
            <div style={{fontSize: 22, color: brand.muted, marginTop: 6}}>{brand.badge}</div>
          </div>
        </div>

        <div style={{display: "flex", flexDirection: "column", gap: 20}}>
          {criteria.map((c, idx) => {
            const itemSpring = spring({frame: Math.max(0, frame - 10 - idx * 6), fps, config: {damping: 14, stiffness: 165}});
            const on = frame >= 14 + idx * 7;
            return (
              <div
                key={idx}
                style={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center",
                  padding: "18px 24px",
                  borderRadius: 16,
                  backgroundColor: "rgba(255,255,255,0.04)",
                  border: `1px solid ${on ? brand.accent + "66" : "rgba(255,255,255,0.08)"}`,
                  transform: `translateX(${interpolate(itemSpring, [0, 1], [-24, 0])}px)`,
                  opacity: itemSpring,
                }}
              >
                <span style={{fontSize: 26, fontWeight: 600, color: brand.text}}>{c}</span>
                <span
                  style={{
                    width: 28,
                    height: 28,
                    borderRadius: "50%",
                    backgroundColor: on ? brand.accent2 : "#334155",
                    color: brand.bg,
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    fontSize: 16,
                    fontWeight: 900,
                    boxShadow: on ? `0 0 16px ${brand.accent}` : "none",
                  }}
                >
                  {on ? "✓" : ""}
                </span>
              </div>
            );
          })}
        </div>
      </div>
    </AbsoluteFill>
  );
};
