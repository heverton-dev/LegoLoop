import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme, Highlight} from "./theme";

export interface HudScanProps {
  brand: BrandTheme;
  kicker?: string;
  prefix: string;
  highlight: string;
  suffix?: string;
  durationFrames?: number;
}

/**
 * HudScanScene v2
 * Evoluído por legoloop-motion-audit:
 * - Cone de varredura radar SVG giratório + retícula viewfinder nos 4 cantos
 * - Masked reveal no título principal com spring editorial
 */
export const HudScanScene: React.FC<HudScanProps> = ({
  brand,
  kicker = "DECODIFICAÇÃO DE ESTILO EM TEMPO REAL",
  prefix,
  highlight,
  suffix = "",
  durationFrames = 135,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const enter = spring({frame, fps, config: {mass: 0.85, damping: 14, stiffness: 150}});
  const titleSpring = spring({frame: Math.max(0, frame - 6), fps, config: {mass: 0.75, damping: 15, stiffness: 155}});
  const exit = interpolate(frame, [durationFrames - 15, durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const rot1 = frame * 0.55;
  const rot2 = -frame * 0.35;
  const sweepDeg = frame * 2.4;
  const scanY = interpolate(frame % 70, [0, 70], [-220, 220]);

  return (
    <AbsoluteFill style={{justifyContent: "center", alignItems: "center", opacity: enter * exit}}>
      {/* Viewfinder HUD nos 4 cantos */}
      <svg width={width} height={height} style={{position: "absolute", inset: 0, pointerEvents: "none"}}>
        <g stroke={brand.accent} strokeOpacity="0.32" strokeWidth="2" fill="none">
          <path d="M 52 94 L 52 52 L 94 52" />
          <path d={`M ${width - 94} 52 L ${width - 52} 52 L ${width - 52} 94`} />
          <path d={`M 52 ${height - 94} L 52 ${height - 52} L 94 ${height - 52}`} />
          <path d={`M ${width - 94} ${height - 52} L ${width - 52} ${height - 52} L ${width - 52} ${height - 94}`} />
        </g>
      </svg>

      {/* Anéis HUD + Cone de varredura radar */}
      <svg
        width={680}
        height={680}
        viewBox="0 0 680 680"
        style={{position: "absolute", opacity: 0.56, transform: `scale(${interpolate(enter, [0, 1], [0.8, 1.02])})`}}
      >
        <g transform={`rotate(${sweepDeg} 340 340)`}>
          <path d="M 340 340 L 340 50 A 290 290 0 0 1 630 340 Z" fill={brand.accent} fillOpacity="0.10" />
        </g>
        <g transform={`rotate(${rot1} 340 340)`}>
          <circle cx="340" cy="340" r="290" fill="none" stroke={brand.accent} strokeWidth="2.5" strokeDasharray="130 45 25 35" />
          <circle cx="340" cy="340" r="245" fill="none" stroke={brand.accent2} strokeWidth="1.5" strokeDasharray="70 30" />
        </g>
        <g transform={`rotate(${rot2} 340 340)`}>
          <circle cx="340" cy="340" r="195" fill="none" stroke={brand.text} strokeOpacity="0.25" strokeWidth="1.5" strokeDasharray="16 14" />
        </g>
        <line x1="120" y1={340 + scanY} x2="560" y2={340 + scanY} stroke={brand.accent} strokeOpacity="0.45" strokeWidth="2" />
      </svg>

      <div
        style={{
          fontFamily: "monospace",
          fontSize: 22,
          letterSpacing: "0.24em",
          color: brand.accent,
          marginBottom: 20,
          textTransform: "uppercase",
          opacity: enter,
        }}
      >
        ● {kicker}
      </div>

      <div style={{overflow: "hidden", maxWidth: "78%"}}>
        <div
          style={{
            fontSize: 88,
            fontWeight: 800,
            textAlign: "center",
            lineHeight: 1.1,
            letterSpacing: "-0.025em",
            transform: `translateY(${interpolate(titleSpring, [0, 1], [105, 0])}%)`,
          }}
        >
          {prefix} <Highlight brand={brand}>{highlight}</Highlight> {suffix}
        </div>
      </div>
    </AbsoluteFill>
  );
};
