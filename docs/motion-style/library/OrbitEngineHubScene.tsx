import React from "react";
import {AbsoluteFill, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface OrbitEngineHubSceneProps {
  brand: BrandTheme;
  engineName?: string;
  satellites?: string[];
  durationFrames?: number;
}

/**
 * OrbitEngineHubScene v2
 * Evoluído por legoloop-motion-audit (inspirado em Orbiting Circles):
 * - Radar ping radial pulsante saindo do núcleo central + conexões dinâmicas aos satélites
 * - Duplo anel contra-rotativo + destaque sequencial nos satélites + fade-out suave
 */
export const OrbitEngineHubScene: React.FC<OrbitEngineHubSceneProps> = ({
  brand,
  engineName = "LegoLoop One",
  satellites = ["BRAND", "SPEC", "DAG", "WAV"],
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;
  const enter = spring({frame, fps, config: {mass: 0.9, damping: 14, stiffness: 120}});
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const angleOffset = frame * 0.85;
  const radius = isWide ? 245 : 225;
  const cx = width / 2;
  const cy = height * 0.46;
  const ping = (frame % 60) / 60;
  const activeSat = Math.floor((frame / 30) % Math.max(1, satellites.length));

  return (
    <AbsoluteFill style={{backgroundColor: "#040A08", fontFamily: brand.font, overflow: "hidden", opacity: exit}}>
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <defs>
          <pattern id="orbitDotMatrixV2" width="38" height="38" patternUnits="userSpaceOnUse">
            <circle cx="19" cy="19" r="1.4" fill="#FFFFFF" fillOpacity="0.16" />
          </pattern>
          <radialGradient id="hubRadialV2" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor={brand.accent} stopOpacity="0.26" />
            <stop offset="100%" stopColor={brand.accent} stopOpacity="0" />
          </radialGradient>
        </defs>

        <rect width={width} height={height} fill="url(#orbitDotMatrixV2)" />
        <circle cx={cx} cy={cy} r={radius * 1.7} fill="url(#hubRadialV2)" />

        {/* Radar ping radial saindo do núcleo */}
        <circle
          cx={cx}
          cy={cy}
          r={88 + ping * (radius - 60)}
          fill="none"
          stroke={brand.accent}
          strokeWidth="2"
          strokeOpacity={(1 - ping) * 0.45}
        />

        {/* Anéis orbitais contra-rotativos */}
        <circle cx={cx} cy={cy} r={radius * enter} fill="none" stroke="#FFFFFF" strokeOpacity="0.32" strokeWidth="2" />
        <g transform={`rotate(${-frame * 0.5} ${cx} ${cy})`}>
          <circle
            cx={cx}
            cy={cy}
            r={(radius + 36) * enter}
            fill="none"
            stroke={brand.accent}
            strokeOpacity="0.35"
            strokeWidth="1.8"
            strokeDasharray="14 14"
          />
        </g>

        {/* Linhas radiais + satélites orbitando */}
        {satellites.map((label, idx) => {
          const deg = angleOffset + idx * (360 / satellites.length) - 135;
          const rad = (deg * Math.PI) / 180;
          const sx = cx + Math.cos(rad) * radius * enter;
          const sy = cy + Math.sin(rad) * radius * enter;
          const isActive = idx === activeSat;
          return (
            <g key={idx}>
              <line
                x1={cx}
                y1={cy}
                x2={sx}
                y2={sy}
                stroke={isActive ? brand.accent : "#FFFFFF"}
                strokeOpacity={isActive ? 0.45 : 0.12}
                strokeWidth={isActive ? 2 : 1}
                strokeDasharray="6 6"
              />
              <g transform={`translate(${sx}, ${sy}) scale(${isActive ? 1.12 : 1})`}>
                <circle
                  cx="0"
                  cy="0"
                  r="44"
                  fill="#0B1915"
                  stroke={isActive ? brand.accent : brand.accent2}
                  strokeWidth={isActive ? 3 : 2}
                />
                <text
                  x="0"
                  y="6"
                  textAnchor="middle"
                  fill="#FFFFFF"
                  fontSize="15"
                  fontWeight="800"
                  fontFamily="monospace"
                  letterSpacing="1"
                >
                  {label}
                </text>
              </g>
            </g>
          );
        })}

        {/* Núcleo do motor */}
        <g transform={`translate(${cx}, ${cy}) scale(${enter})`}>
          <circle cx="0" cy="0" r="88" fill={brand.bg} stroke={brand.accent} strokeWidth="2.8" />
          {!brand.logoPath && <polygon points="-24,-34 26,-34 10,36 -18,36 -8,-8 -28,-8" fill="#FFFFFF" />}
        </g>
      </svg>

      {brand.logoPath && (
        <div
          style={{
            position: "absolute",
            left: cx - 44,
            top: cy - 44,
            width: 88,
            height: 88,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            transform: `scale(${enter})`,
          }}
        >
          <Img src={staticFile(brand.logoPath)} style={{width: 68, height: 68, objectFit: "contain"}} />
        </div>
      )}

      <div style={{position: "absolute", bottom: isWide ? 105 : 280, left: 0, right: 0, textAlign: "center", overflow: "hidden"}}>
        <div
          style={{
            fontSize: 38,
            fontWeight: 800,
            color: brand.text,
            letterSpacing: "-0.02em",
            transform: `translateY(${interpolate(enter, [0, 1], [60, 0])}px)`,
            opacity: enter,
          }}
        >
          {engineName}
        </div>
        <div style={{fontFamily: "monospace", fontSize: 18, letterSpacing: "0.22em", color: brand.accent2, marginTop: 8, opacity: enter}}>
          {brand.tagline.toUpperCase()}
        </div>
      </div>
    </AbsoluteFill>
  );
};
