import React from "react";
import { AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";

export interface ChaosCardItem {
  label: string;
  tag: string;
  cor: string;
  x: number;
  y: number;
  rot: number;
  delay: number;
}

export interface ChaosCardsHookProps {
  mode?: "light" | "dark";
  headlineTop: string;
  headlineAccent: string;
  cards: ChaosCardItem[];
}

/**
 * Cena reutilizável de gancho com cartões flutuando (borda uniforme nos 4 lados, zero borda unilateral).
 * Validada em WCAG AAA (>= 7:1) para modos Light e Dark.
 */
export const ChaosCardsHook: React.FC<ChaosCardsHookProps> = ({
  mode = "light",
  headlineTop,
  headlineAccent,
  cards,
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const isDark = mode === "dark";

  const bg = isDark ? "#09090B" : "#F8F9FA";
  const cardBg = isDark ? "#18181B" : "#FFFFFF";
  const cardBorder = isDark ? "#3F3F46" : "#94A3B8";
  const ink = isDark ? "#FAFAFA" : "#09090B";
  const accent = isDark ? "#96A0F8" : "#312E81";
  const tagBg = isDark ? "#450A0A" : "#FEE2E2";
  const tagFg = isDark ? "#FECACA" : "#7F1D1D";

  const sHero = spring({ frame, fps, config: { damping: 14, stiffness: 210, mass: 0.7 } });

  return (
    <AbsoluteFill style={{ backgroundColor: bg, alignItems: "center", justifyContent: "center", fontFamily: "Inter, 'Segoe UI', sans-serif" }}>
      {cards.map((c, idx) => {
        const sp = spring({ frame: Math.max(0, frame - c.delay), fps, config: { damping: 14, stiffness: 220 } });
        const floatY = Math.sin(frame * 0.07 + idx * 1.4) * 8;
        return (
          <div
            key={c.label}
            style={{
              position: "absolute",
              transform: `translate(${c.x}px, ${c.y + floatY}px) rotate(${c.rot}deg) scale(${sp})`,
              opacity: sp,
              background: cardBg,
              border: `1.5px solid ${cardBorder}`,
              borderRadius: 14,
              padding: "16px 22px",
              boxShadow: isDark ? "0 20px 44px rgba(0,0,0,0.55)" : "0 20px 44px rgba(9,9,11,0.14), 0 4px 12px rgba(9,9,11,0.08)",
              display: "flex",
              alignItems: "center",
              gap: 14,
            }}
          >
            <span style={{ width: 12, height: 12, borderRadius: 3, background: c.cor }} />
            <span style={{ fontSize: 20, fontWeight: 700, color: ink }}>{c.label}</span>
            <span
              style={{
                background: tagBg,
                color: tagFg,
                fontFamily: "'JetBrains Mono', monospace",
                fontSize: 13,
                fontWeight: 700,
                padding: "4px 8px",
                borderRadius: 6,
              }}
            >
              {c.tag}
            </span>
          </div>
        );
      })}

      <div
        style={{
          zIndex: 10,
          background: isDark ? "rgba(24, 24, 27, 0.96)" : "rgba(255, 255, 255, 0.96)",
          border: `1.5px solid ${cardBorder}`,
          borderRadius: 22,
          padding: "32px 46px",
          textAlign: "center",
          boxShadow: "0 22px 52px rgba(9,9,11,0.14)",
          transform: `scale(${interpolate(sHero, [0, 1], [0.85, 1])})`,
          opacity: sHero,
        }}
      >
        <div style={{ fontSize: 68, fontWeight: 900, letterSpacing: "-0.03em", lineHeight: 1.08, color: ink }}>
          {headlineTop}
          <br />
          <span style={{ color: accent }}>{headlineAccent}</span>
        </div>
      </div>
    </AbsoluteFill>
  );
};
