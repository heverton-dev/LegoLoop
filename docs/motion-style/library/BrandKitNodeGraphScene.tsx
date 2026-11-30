import React from "react";
import {AbsoluteFill, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface BrandKitNodeGraphSceneProps {
  brand: BrandTheme;
  kitTitle?: string;
  outputTitle?: string;
  sampleTiles?: {title: string; metric: string}[];
  durationFrames?: number;
}

/**
 * BrandKitNodeGraphScene v2
 * Evoluído por legoloop-motion-audit (inspirado em Magic UI Animated Beam & React Flow):
 * - Logo nativo (brand.logoPath) ou iniciais dinâmicas no nó Brand Kit
 * - Animated Beam com pacote de luz viajando na conexão entre os nós
 * - Stagger em cascata nos 4 tiles de saída + fade-out suave
 */
export const BrandKitNodeGraphScene: React.FC<BrandKitNodeGraphSceneProps> = ({
  brand,
  kitTitle = "Brand Kit Esmeralda",
  outputTitle = "Gerado com o Brand Kit",
  sampleTiles = [
    {title: "Abertura HUD", metric: "9.4/10"},
    {title: "Cards 3D", metric: "16:9"},
    {title: "Editorial", metric: "48kHz"},
    {title: "Outro CTA", metric: "GATE OK"},
  ],
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const enterLeft = spring({frame, fps, config: {mass: 0.85, damping: 14, stiffness: 140}});
  const enterRight = spring({frame: Math.max(0, frame - 12), fps, config: {mass: 0.85, damping: 14, stiffness: 130}});
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const dashOffset = -frame * 2.4;
  const beamT = (frame % 48) / 48;
  const x1 = width * 0.42;
  const x2 = width * 0.56;
  const cy = height * 0.5;
  const beamX = interpolate(beamT, [0, 1], [x1, x2]);
  const initials = brand.brandName.slice(0, 2).toUpperCase();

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
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <defs>
          <pattern id="nodeDotsV2" width="34" height="34" patternUnits="userSpaceOnUse">
            <circle cx="17" cy="17" r="1.2" fill="#FFFFFF" fillOpacity="0.14" />
          </pattern>
          <filter id="beamGlowV2" x="-50%" y="-50%" width="200%" height="200%">
            <feGaussianBlur stdDeviation="8" result="b" />
            <feMerge>
              <feMergeNode in="b" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
        </defs>
        <rect width={width} height={height} fill="url(#nodeDotsV2)" />

        {/* Trilha base + Animated Beam */}
        <line x1={x1} y1={cy} x2={x2} y2={cy} stroke={brand.accent} strokeOpacity="0.22" strokeWidth="4" />
        <line
          x1={x1}
          y1={cy}
          x2={x2}
          y2={cy}
          stroke={brand.accent}
          strokeWidth="3.5"
          strokeDasharray="10 8"
          strokeDashoffset={dashOffset}
        />
        <circle cx={beamX} cy={cy} r="9" fill={brand.accent2} filter="url(#beamGlowV2)" />
        <circle cx={x1} cy={cy} r="7" fill={brand.accent2} />
        <circle cx={x2} cy={cy} r="7" fill={brand.accent2} />
      </svg>

      <div style={{display: "flex", alignItems: "center", gap: 130, zIndex: 2}}>
        {/* Nó Esquerdo: Brand Kit */}
        <div
          style={{
            width: 500,
            backgroundColor: "#0B1714",
            border: `1.5px solid ${brand.accent}66`,
            borderRadius: 24,
            padding: 32,
            boxShadow: `0 28px 64px rgba(0,0,0,0.6), 0 0 36px ${brand.accent}22`,
            transform: `scale(${enterLeft})`,
            position: "relative",
          }}
        >
          <div style={{display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 24}}>
            <span style={{fontSize: 22, fontWeight: 700, color: brand.muted}}>{kitTitle}</span>
            <span
              style={{
                width: 34,
                height: 34,
                borderRadius: "50%",
                backgroundColor: brand.accent,
                color: brand.bg,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                fontWeight: 900,
                fontSize: 20,
                boxShadow: `0 0 18px ${brand.accent}`,
              }}
            >
              ✓
            </span>
          </div>

          <div style={{display: "grid", gridTemplateColumns: "1fr 1fr", gap: 18, marginBottom: 20}}>
            <div
              style={{
                height: 150,
                borderRadius: 16,
                backgroundColor: brand.bg,
                border: `1px solid ${brand.accent}44`,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                fontSize: 54,
                fontWeight: 900,
                color: brand.accent2,
              }}
            >
              {brand.logoPath ? (
                <Img src={staticFile(brand.logoPath)} style={{width: 86, height: 86, objectFit: "contain"}} />
              ) : (
                initials
              )}
            </div>
            <div
              style={{
                height: 150,
                borderRadius: 16,
                backgroundColor: brand.bg,
                border: "1px solid rgba(255,255,255,0.12)",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                fontSize: 64,
                fontWeight: 800,
                color: brand.text,
              }}
            >
              Abc
            </div>
          </div>

          {/* Paleta animada */}
          <div style={{display: "flex", height: 96, borderRadius: 14, overflow: "hidden", border: "1px solid rgba(255,255,255,0.1)"}}>
            {["#F4F8F6", brand.accent2, brand.accent, "#0B2921", brand.bg].map((col, ci) => {
              const sw = spring({frame: Math.max(0, frame - 8 - ci * 3), fps, config: {damping: 16, stiffness: 180}});
              return <div key={ci} style={{flex: 1, backgroundColor: col, transform: `scaleY(${sw})`, transformOrigin: "bottom"}} />;
            })}
          </div>
        </div>

        {/* Nó Direito: Saídas geradas */}
        <div
          style={{
            width: 720,
            backgroundColor: "#0B1714",
            border: "1.5px solid rgba(255,255,255,0.14)",
            borderRadius: 24,
            padding: 32,
            boxShadow: "0 28px 64px rgba(0,0,0,0.6)",
            transform: `scale(${enterRight})`,
            opacity: enterRight,
          }}
        >
          <div style={{fontSize: 22, fontWeight: 700, color: brand.accent2, marginBottom: 22}}>{outputTitle}</div>
          <div style={{display: "grid", gridTemplateColumns: "1fr 1fr", gap: 18}}>
            {sampleTiles.map((tile, idx) => {
              const ts = spring({frame: Math.max(0, frame - 18 - idx * 5), fps, config: {damping: 14, stiffness: 150}});
              return (
                <div
                  key={idx}
                  style={{
                    height: 156,
                    borderRadius: 16,
                    background: `linear-gradient(145deg, #0E2921 0%, ${brand.bg} 100%)`,
                    border: `1.5px solid ${brand.accent}44`,
                    padding: 22,
                    boxSizing: "border-box",
                    display: "flex",
                    flexDirection: "column",
                    justifyContent: "space-between",
                    transform: `translateY(${interpolate(ts, [0, 1], [22, 0])}px)`,
                    opacity: ts,
                  }}
                >
                  <div style={{fontFamily: "monospace", fontSize: 16, color: brand.accent2, letterSpacing: "0.14em"}}>
                    {tile.metric}
                  </div>
                  <div style={{fontSize: 30, fontWeight: 800, color: brand.text}}>{tile.title}</div>
                </div>
              );
            })}
          </div>
        </div>
      </div>
    </AbsoluteFill>
  );
};
