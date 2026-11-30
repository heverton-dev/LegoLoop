import React from "react";
import {AbsoluteFill, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme, Highlight} from "./theme";

export interface FlywheelStep {
  title: string;
  sub: string;
}

export interface FlywheelProps {
  brand: BrandTheme;
  prefix: string;
  highlight: string;
  centerLabel: string;
  steps: FlywheelStep[];
  durationFrames?: number;
}

/**
 * FlywheelScene v2 (Redesign Completo)
 * Evoluído por legoloop-motion-audit (inspirado em Magic UI Orbiting Circles + Linear Diagram):
 * - Substitui a elipse achatada da v1 por um anel circular perfeito 100% enquadrado na área segura 1080p
 * - Duplo anel orbital com beam luminoso contínuo + núcleo central com logo nativo opcional
 * - 4 cartões em grid equilibrado ao redor do núcleo com badge numerado e destaque sincronizado
 */
export const FlywheelScene: React.FC<FlywheelProps> = ({
  brand,
  prefix,
  highlight,
  centerLabel,
  steps,
  durationFrames = 195,
}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const enter = spring({frame, fps, config: {mass: 0.85, damping: 14, stiffness: 140}});
  const exit = interpolate(frame, [durationFrames - 15, durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const activeIdx = Math.floor((frame / 34) % Math.max(1, steps.length));
  const cx = 960;
  const cy = 585;
  const radius = 235;
  const ringRot = frame * 0.7;

  // Posições equilibradas em quadrantes (sem nunca cortar nas bordas 1080p!)
  const slots = [
    {x: 340, y: 310},
    {x: 1220, y: 310},
    {x: 1220, y: 690},
    {x: 340, y: 690},
  ];

  return (
    <AbsoluteFill style={{opacity: enter * exit}}>
      {/* Título em masked reveal */}
      <div style={{position: "absolute", top: 64, width: "100%", textAlign: "center", overflow: "hidden"}}>
        <div
          style={{
            fontSize: 66,
            fontWeight: 800,
            transform: `translateY(${interpolate(enter, [0, 1], [105, 0])}%)`,
          }}
        >
          {prefix} <Highlight brand={brand}>{highlight}</Highlight>
        </div>
      </div>

      {/* Anel orbital circular perfeito + beam luminoso contínuo */}
      <svg width={1920} height={1080} viewBox="0 0 1920 1080" style={{position: "absolute", inset: 0}}>
        <defs>
          <linearGradient id="fwGradV2" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor={brand.accent} />
            <stop offset="100%" stopColor={brand.accent2} />
          </linearGradient>
          <radialGradient id="fwCoreGlow" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor={brand.accent} stopOpacity="0.28" />
            <stop offset="100%" stopColor={brand.accent} stopOpacity="0" />
          </radialGradient>
        </defs>

        <circle cx={cx} cy={cy} r={radius + 70} fill="url(#fwCoreGlow)" />
        <circle cx={cx} cy={cy} r={radius} fill="none" stroke="#1E293B" strokeWidth="3" />
        <circle
          cx={cx}
          cy={cy}
          r={radius}
          fill="none"
          stroke="url(#fwGradV2)"
          strokeWidth="5"
          strokeDasharray="180 120"
          strokeDashoffset={-frame * 5.5}
          style={{filter: `drop-shadow(0 0 16px ${brand.accent}88)`}}
        />
        <g transform={`rotate(${-ringRot} ${cx} ${cy})`}>
          <circle cx={cx} cy={cy} r={148} fill="none" stroke={brand.accent} strokeOpacity="0.45" strokeWidth="2" strokeDasharray="42 20" />
        </g>
        <circle cx={cx} cy={cy} r={116} fill={brand.panel} stroke={brand.accent} strokeWidth="2.5" />
      </svg>

      {/* Núcleo central */}
      <div
        style={{
          position: "absolute",
          left: cx - 110,
          top: cy - 110,
          width: 220,
          height: 220,
          display: "flex",
          flexDirection: "column",
          justifyContent: "center",
          alignItems: "center",
          textAlign: "center",
          gap: 6,
        }}
      >
        {brand.logoPath ? (
          <Img src={staticFile(brand.logoPath)} style={{width: 56, height: 56, objectFit: "contain"}} />
        ) : (
          <div style={{fontFamily: "monospace", fontSize: 15, color: brand.accent, letterSpacing: "0.18em"}}>FLYWHEEL</div>
        )}
        <div style={{fontSize: 26, fontWeight: 900}}>{centerLabel}</div>
      </div>

      {/* 4 cartões glass bem distribuídos na área segura */}
      {steps.slice(0, 4).map((st, idx) => {
        const pos = slots[idx];
        const s = spring({frame: Math.max(0, frame - 8 - idx * 14), fps, config: {mass: 0.8, damping: 14, stiffness: 150}});
        const isActive = idx === activeIdx;
        return (
          <div
            key={idx}
            style={{
              position: "absolute",
              left: pos.x,
              top: pos.y,
              width: 360,
              borderRadius: 22,
              background: brand.panel,
              border: `2px solid ${isActive ? brand.accent : `${brand.accent}38`}`,
              boxShadow: isActive
                ? `0 22px 54px rgba(0,0,0,0.55), 0 0 40px ${brand.accent}48`
                : "0 16px 40px rgba(0,0,0,0.45)",
              padding: "24px 28px",
              transform: `scale(${interpolate(s, [0, 1], [0.82, isActive ? 1.04 : 1])})`,
              opacity: s,
            }}
          >
            <div style={{display: "flex", justifyContent: "space-between", alignItems: "center"}}>
              <div style={{fontFamily: "monospace", fontSize: 15, color: brand.accent, letterSpacing: "0.12em"}}>
                0{idx + 1} · CICLO
              </div>
              <div
                style={{
                  width: 10,
                  height: 10,
                  borderRadius: 999,
                  backgroundColor: isActive ? brand.accent2 : "#334155",
                  boxShadow: isActive ? `0 0 14px ${brand.accent}` : undefined,
                }}
              />
            </div>
            <div style={{fontSize: 30, fontWeight: 800, marginTop: 8}}>{st.title}</div>
            <div style={{fontSize: 19, color: brand.muted, marginTop: 6}}>{st.sub}</div>
          </div>
        );
      })}
    </AbsoluteFill>
  );
};
