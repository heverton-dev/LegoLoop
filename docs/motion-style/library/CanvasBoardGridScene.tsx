import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface CanvasBoardGridSceneProps {
  brand: BrandTheme;
  boardTitle?: string;
  modules?: {tag: string; title: string; active?: boolean}[];
  durationFrames?: number;
}

/**
 * CanvasBoardGridScene v2
 * Evoluído por legoloop-motion-audit:
 * - Stagger diagonal nos 8 módulos do canvas + barra de progresso animada individual
 * - Foco luminoso dinâmico percorrendo os módulos + specular sheen no cartão ativo + fade-out limpo
 */
export const CanvasBoardGridScene: React.FC<CanvasBoardGridSceneProps> = ({
  brand,
  boardTitle = "LEGOLOOP CANVAS · 27 ESTILOS PRONTOS",
  modules = [
    {tag: "HUD", title: "Orbit Engine"},
    {tag: "GRAPH", title: "Brand Kit Node", active: true},
    {tag: "DIFF", title: "Split Compare"},
    {tag: "SCORE", title: "Brand 100%"},
    {tag: "FLOW", title: "Coming Up"},
    {tag: "CYBER", title: "Portal Chat"},
    {tag: "PRINT", title: "Halftone Callout"},
    {tag: "CTA", title: "Chrome 2026"},
  ],
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const topEnter = spring({frame, fps, config: {damping: 15, stiffness: 150}});
  const zoom = interpolate(frame, [0, durationFrames], [0.97, 1.035]);
  const sheen = interpolate(frame, [10, durationFrames - 10], [-30, 140]);
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <AbsoluteFill style={{backgroundColor: "#040A08", fontFamily: brand.font, overflow: "hidden", opacity: exit}}>
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <defs>
          <pattern id="canvasDotsV2" width="32" height="32" patternUnits="userSpaceOnUse">
            <circle cx="16" cy="16" r="1.2" fill="#FFFFFF" fillOpacity="0.14" />
          </pattern>
        </defs>
        <rect width={width} height={height} fill="url(#canvasDotsV2)" />
      </svg>

      {/* Topbar minimalista de canvas */}
      <div
        style={{
          position: "absolute",
          top: 38,
          left: 64,
          right: 64,
          height: 68,
          borderRadius: 18,
          backgroundColor: "rgba(11, 25, 21, 0.9)",
          border: `1px solid ${brand.accent}44`,
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          padding: "0 28px",
          transform: `translateY(${interpolate(topEnter, [0, 1], [-28, 0])}px)`,
          opacity: topEnter,
        }}
      >
        <div style={{display: "flex", alignItems: "center", gap: 14}}>
          <span style={{width: 14, height: 14, borderRadius: "50%", backgroundColor: brand.accent2, boxShadow: `0 0 12px ${brand.accent}`}} />
          <span style={{fontFamily: "monospace", fontSize: 20, fontWeight: 800, color: brand.text, letterSpacing: "0.14em"}}>
            {boardTitle}
          </span>
        </div>
        <span style={{fontFamily: "monospace", fontSize: 18, color: brand.accent2}}>{brand.handle} · 16:9</span>
      </div>

      {/* Grade modular de 8 cards com stagger diagonal */}
      <div
        style={{
          position: "absolute",
          top: 155,
          left: 90,
          right: 90,
          bottom: 85,
          display: "grid",
          gridTemplateColumns: "repeat(4, 1fr)",
          gap: 28,
          transform: `scale(${zoom})`,
        }}
      >
        {modules.map((m, idx) => {
          const row = Math.floor(idx / 4);
          const col = idx % 4;
          const delay = 6 + (row + col) * 4;
          const cs = spring({frame: Math.max(0, frame - delay), fps, config: {mass: 0.8, damping: 14, stiffness: 150}});
          const barW = interpolate(cs, [0, 1], [0, m.active ? 100 : 52]);
          return (
            <div
              key={idx}
              style={{
                borderRadius: 22,
                background: m.active
                  ? `linear-gradient(155deg, ${brand.accent}44 0%, ${brand.bg} 100%)`
                  : "linear-gradient(155deg, #0D201B 0%, #050E0C 100%)",
                border: m.active ? `2.5px solid ${brand.accent2}` : "1.5px solid rgba(255,255,255,0.12)",
                boxShadow: m.active ? `0 0 42px ${brand.accent}44` : "0 18px 40px rgba(0,0,0,0.45)",
                padding: 30,
                boxSizing: "border-box",
                display: "flex",
                flexDirection: "column",
                justifyContent: "space-between",
                transform: `scale(${interpolate(cs, [0, 1], [0.84, 1])}) translateY(${interpolate(cs, [0, 1], [24, 0])}px)`,
                opacity: cs,
                position: "relative",
                overflow: "hidden",
              }}
            >
              {m.active && (
                <div
                  style={{
                    position: "absolute",
                    inset: 0,
                    background: `linear-gradient(120deg, transparent ${sheen - 20}%, rgba(255,255,255,0.12) ${sheen}%, transparent ${sheen + 20}%)`,
                    pointerEvents: "none",
                  }}
                />
              )}
              <div style={{display: "flex", justifyContent: "space-between", alignItems: "center"}}>
                <span
                  style={{
                    fontFamily: "monospace",
                    fontSize: 16,
                    fontWeight: 800,
                    padding: "6px 12px",
                    borderRadius: 8,
                    backgroundColor: m.active ? brand.accent : "rgba(255,255,255,0.08)",
                    color: m.active ? brand.bg : brand.accent2,
                  }}
                >
                  {m.tag}
                </span>
                <span style={{fontFamily: "monospace", fontSize: 16, color: brand.muted}}>0{idx + 1}</span>
              </div>

              <div>
                <div style={{fontSize: 34, fontWeight: 900, color: brand.text, letterSpacing: "-0.02em"}}>{m.title}</div>
                <div
                  style={{
                    height: 6,
                    width: `${barW}%`,
                    borderRadius: 4,
                    backgroundColor: m.active ? brand.accent2 : `${brand.accent}66`,
                    marginTop: 18,
                  }}
                />
              </div>
            </div>
          );
        })}
      </div>
    </AbsoluteFill>
  );
};
