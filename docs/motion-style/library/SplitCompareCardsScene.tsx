import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface SplitCompareCardsSceneProps {
  brand: BrandTheme;
  goodBadge?: string;
  badBadge?: string;
  goodHeadline?: string;
  badHeadline?: string;
  durationFrames?: number;
}

/**
 * SplitCompareCardsScene v2
 * Evoluído por legoloop-motion-audit:
 * - Perspectiva 3D oposta nos dois cartões + divisor central VS animado
 * - Stagger individual nas 4 tags de cada cartão + specular sheen no cartão aprovado
 * - Saída suave em durationFrames
 */
export const SplitCompareCardsScene: React.FC<SplitCompareCardsSceneProps> = ({
  brand,
  goodBadge = "COM BRAND KIT · LEGOLOOP",
  badBadge = "SEM BRAND KIT · IMPROVISO",
  goodHeadline = "Identidade consistente em cada cena",
  badHeadline = "Estilos quebrados e cores aleatórias",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const leftEnter = spring({frame, fps, config: {mass: 0.9, damping: 14, stiffness: 135}});
  const rightEnter = spring({frame: Math.max(0, frame - 9), fps, config: {mass: 0.9, damping: 14, stiffness: 135}});
  const vsEnter = spring({frame: Math.max(0, frame - 14), fps, config: {damping: 12, stiffness: 180}});
  const sheen = interpolate(frame, [10, durationFrames - 10], [-35, 145]);
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const goodTags = [`Paleta ${brand.accent}`, "Tipografia Coesa", "Áudio 48 kHz", "Nota >= 9/10"];
  const badTags = ["Cores soltas", "Fontes mistas", "Sem stems WAV", "Retrabalho manual"];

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
      <div style={{display: "flex", gap: 64, alignItems: "center", perspective: 1500, position: "relative"}}>
        {/* Lado Aprovado */}
        <div
          style={{
            width: 680,
            transform: `translateY(${interpolate(leftEnter, [0, 1], [48, 0])}px) rotateY(${interpolate(leftEnter, [0, 1], [10, 2.5])}deg)`,
            opacity: leftEnter,
          }}
        >
          <div
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: 10,
              padding: "10px 22px",
              borderRadius: 999,
              backgroundColor: `${brand.accent}26`,
              border: `2px solid ${brand.accent}`,
              color: brand.accent2,
              fontFamily: "monospace",
              fontSize: 18,
              fontWeight: 800,
              letterSpacing: "0.14em",
              marginBottom: 20,
            }}
          >
            ✓ {goodBadge}
          </div>

          <div
            style={{
              height: 620,
              borderRadius: 28,
              background: `linear-gradient(160deg, #0D2D24 0%, ${brand.bg} 100%)`,
              border: `2.5px solid ${brand.accent}`,
              boxShadow: `0 28px 70px rgba(0,0,0,0.6), 0 0 46px ${brand.accent}33`,
              padding: 46,
              boxSizing: "border-box",
              display: "flex",
              flexDirection: "column",
              justifyContent: "space-between",
              position: "relative",
              overflow: "hidden",
            }}
          >
            <div
              style={{
                position: "absolute",
                inset: 0,
                background: `linear-gradient(115deg, transparent ${sheen - 18}%, rgba(255,255,255,0.09) ${sheen}%, transparent ${sheen + 18}%)`,
                pointerEvents: "none",
              }}
            />
            <div>
              <div style={{fontFamily: "monospace", fontSize: 18, color: brand.accent2, marginBottom: 18}}>
                {brand.brandName.toUpperCase()} · DESIGN SYSTEM ATIVO
              </div>
              <div style={{fontSize: 50, fontWeight: 900, color: brand.text, lineHeight: 1.1}}>{goodHeadline}</div>
            </div>

            <div style={{display: "grid", gridTemplateColumns: "1fr 1fr", gap: 18}}>
              {goodTags.map((tag, idx) => {
                const ts = spring({frame: Math.max(0, frame - 14 - idx * 4), fps, config: {damping: 15, stiffness: 160}});
                return (
                  <div
                    key={idx}
                    style={{
                      backgroundColor: `${brand.accent}22`,
                      border: `1.5px solid ${brand.accent}55`,
                      borderRadius: 14,
                      padding: "18px 20px",
                      fontSize: 22,
                      fontWeight: 700,
                      color: brand.text,
                      transform: `translateY(${interpolate(ts, [0, 1], [18, 0])}px)`,
                      opacity: ts,
                    }}
                  >
                    {tag}
                  </div>
                );
              })}
            </div>
          </div>
        </div>

        {/* Badge central VS */}
        <div
          style={{
            position: "absolute",
            left: "50%",
            top: "53%",
            transform: `translate(-50%, -50%) scale(${interpolate(vsEnter, [0, 1], [0.4, 1])})`,
            width: 72,
            height: 72,
            borderRadius: 999,
            backgroundColor: brand.bg,
            border: `2px solid ${brand.accent}`,
            boxShadow: `0 0 30px ${brand.accent}55`,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            fontFamily: "monospace",
            fontSize: 24,
            fontWeight: 900,
            color: brand.accent,
            zIndex: 5,
            opacity: vsEnter,
          }}
        >
          VS
        </div>

        {/* Lado Reprovado */}
        <div
          style={{
            width: 680,
            transform: `translateY(${interpolate(rightEnter, [0, 1], [48, 0])}px) rotateY(${interpolate(rightEnter, [0, 1], [-10, -2.5])}deg)`,
            opacity: rightEnter * 0.86,
          }}
        >
          <div
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: 10,
              padding: "10px 22px",
              borderRadius: 999,
              backgroundColor: "rgba(239, 68, 68, 0.14)",
              border: "2px solid #EF4444",
              color: "#FCA5A5",
              fontFamily: "monospace",
              fontSize: 18,
              fontWeight: 800,
              letterSpacing: "0.14em",
              marginBottom: 20,
            }}
          >
            ✕ {badBadge}
          </div>

          <div
            style={{
              height: 620,
              borderRadius: 28,
              background: "linear-gradient(160deg, #241315 0%, #0D090A 100%)",
              border: "2.5px solid #EF444488",
              boxShadow: "0 28px 70px rgba(0,0,0,0.6)",
              padding: 46,
              boxSizing: "border-box",
              display: "flex",
              flexDirection: "column",
              justifyContent: "space-between",
            }}
          >
            <div>
              <div style={{fontFamily: "monospace", fontSize: 18, color: "#FCA5A5", marginBottom: 18}}>
                SEM PADRÃO · SEM AUDITORIA
              </div>
              <div style={{fontSize: 50, fontWeight: 900, color: "#E2E8F0", lineHeight: 1.1, opacity: 0.78}}>
                {badHeadline}
              </div>
            </div>

            <div style={{display: "grid", gridTemplateColumns: "1fr 1fr", gap: 18}}>
              {badTags.map((tag, idx) => {
                const ts = spring({frame: Math.max(0, frame - 20 - idx * 4), fps, config: {damping: 15, stiffness: 160}});
                return (
                  <div
                    key={idx}
                    style={{
                      backgroundColor: "rgba(239, 68, 68, 0.12)",
                      border: "1.5px solid #EF444444",
                      borderRadius: 14,
                      padding: "18px 20px",
                      fontSize: 22,
                      fontWeight: 700,
                      color: "#CBD5E1",
                      transform: `translateY(${interpolate(ts, [0, 1], [18, 0])}px)`,
                      opacity: ts,
                    }}
                  >
                    {tag}
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      </div>
    </AbsoluteFill>
  );
};
