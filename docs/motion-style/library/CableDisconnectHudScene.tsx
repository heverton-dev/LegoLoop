import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface CableDisconnectHudSceneProps {
  brand: BrandTheme;
  yearTag?: string;
  mainStatement?: string;
  telemetryCode?: string;
  durationFrames?: number;
}

/**
 * CableDisconnectHudScene v2
 * Evoluído por legoloop-motion-audit:
 * - Staging narrativo real: tensão -> desconexão física dos cabos -> arco elétrico multi-raio -> impacto na headline
 * - Barras técnicas laterais com animação em cascata + fade-out suave
 */
export const CableDisconnectHudScene: React.FC<CableDisconnectHudSceneProps> = ({
  brand,
  yearTag = "EM 2026",
  mainStatement = "o caos acabou!",
  telemetryCode = "456 JK / 789 O",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;

  const pull = spring({frame: Math.max(0, frame - 10), fps, config: {mass: 0.9, damping: 12, stiffness: 125}});
  const gap = interpolate(pull, [0, 1], [16, isWide ? 250 : 145]);
  const sparkOpacity = interpolate(frame, [9, 15, 34], [0, 1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const sparkRot = frame * 11;
  const statementSpring = spring({frame: Math.max(0, frame - 16), fps, config: {mass: 0.7, damping: 13, stiffness: 170}});
  const yearSpring = spring({frame: Math.max(0, frame - 4), fps, config: {damping: 15, stiffness: 160}});
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const midY = height * 0.44;
  const midX = width * 0.5;

  return (
    <AbsoluteFill style={{backgroundColor: brand.bg, fontFamily: brand.font, overflow: "hidden", opacity: exit}}>
      <div
        style={{
          position: "absolute",
          inset: 0,
          background: `radial-gradient(circle at 50% 44%, ${brand.accent}${sparkOpacity > 0.3 ? "44" : "24"} 0%, transparent 60%)`,
        }}
      />

      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <g stroke={brand.text} strokeOpacity="0.45" strokeWidth="2" fill="none">
          <path d="M 56 96 L 56 56 L 96 56" />
          <path d={`M ${width - 96} 56 L ${width - 56} 56 L ${width - 56} 96`} />
          <path d={`M 56 ${height - 96} L 56 ${height - 56} L 96 ${height - 56}`} />
          <path d={`M ${width - 96} ${height - 56} L ${width - 56} ${height - 56} L ${width - 56} ${height - 96}`} />
        </g>

        <g transform={`translate(${width - 92}, ${height * 0.24})`} stroke={brand.accent2} strokeWidth="3">
          {Array.from({length: 12}).map((_, idx) => {
            const active = (frame / 3 + idx) % 12 < 6;
            return <line key={idx} x1="0" y1={idx * 14} x2="26" y2={idx * 14 - 8} strokeOpacity={active ? 0.95 : 0.25} />;
          })}
        </g>

        {/* Cabo Esquerdo */}
        <g transform={`translate(${midX - gap}, ${midY})`}>
          <rect x="-700" y="-20" width="560" height="40" fill="#182C26" stroke="#335348" strokeWidth="2" />
          <rect x="-150" y="-34" width="95" height="68" rx="8" fill="#2A443B" stroke={brand.accent} strokeWidth="2.5" />
          <rect x="-55" y="-26" width="55" height="52" rx="6" fill={brand.accent2} />
          <line x1="-120" y1="-34" x2="-120" y2="34" stroke={brand.bg} strokeWidth="4" />
          <line x1="-90" y1="-34" x2="-90" y2="34" stroke={brand.bg} strokeWidth="4" />
        </g>

        {/* Cabo Direito */}
        <g transform={`translate(${midX + gap}, ${midY})`}>
          <rect x="140" y="-20" width="560" height="40" fill="#182C26" stroke="#335348" strokeWidth="2" />
          <rect x="55" y="-34" width="95" height="68" rx="8" fill="#2A443B" stroke={brand.accent} strokeWidth="2.5" />
          <rect x="0" y="-26" width="55" height="52" rx="6" fill={brand.accent2} />
          <line x1="90" y1="-34" x2="90" y2="34" stroke={brand.bg} strokeWidth="4" />
          <line x1="120" y1="-34" x2="120" y2="34" stroke={brand.bg} strokeWidth="4" />
        </g>

        {/* Arco elétrico multi-raio na ruptura */}
        <g transform={`translate(${midX}, ${midY}) rotate(${sparkRot}) scale(${0.7 + sparkOpacity * 0.6})`} opacity={sparkOpacity}>
          <circle cx="0" cy="0" r="24" fill={brand.accent2} />
          <line x1="-58" y1="-26" x2="58" y2="26" stroke="#FFFFFF" strokeWidth="4" />
          <line x1="-48" y1="34" x2="48" y2="-34" stroke={brand.accent2} strokeWidth="3.5" />
          <line x1="0" y1="-62" x2="0" y2="62" stroke={brand.accent} strokeWidth="2.5" />
        </g>
      </svg>

      <div
        style={{
          position: "absolute",
          right: 48,
          top: height * 0.56,
          transform: "rotate(90deg)",
          transformOrigin: "right center",
          fontFamily: "monospace",
          fontSize: 18,
          letterSpacing: "0.26em",
          color: brand.muted,
          opacity: yearSpring,
        }}
      >
        {telemetryCode}
      </div>

      <div
        style={{
          position: "absolute",
          top: isWide ? 140 : 420,
          left: 0,
          right: 0,
          textAlign: "center",
          fontFamily: "monospace",
          fontSize: isWide ? 36 : 32,
          fontWeight: 700,
          letterSpacing: "0.28em",
          color: brand.accent2,
          opacity: yearSpring,
          transform: `translateY(${interpolate(yearSpring, [0, 1], [-18, 0])}px)`,
        }}
      >
        {yearTag}
      </div>

      <div style={{position: "absolute", top: isWide ? 640 : 1080, left: 0, right: 0, textAlign: "center", overflow: "hidden"}}>
        <div
          style={{
            fontSize: isWide ? 104 : 84,
            fontWeight: 900,
            color: brand.text,
            letterSpacing: "-0.04em",
            textShadow: `0 0 36px ${brand.accent}BB`,
            transform: `translateY(${interpolate(statementSpring, [0, 1], [105, 0])}%) scale(${interpolate(statementSpring, [0, 1], [0.92, 1])})`,
          }}
        >
          {mainStatement}
        </div>
      </div>
    </AbsoluteFill>
  );
};
