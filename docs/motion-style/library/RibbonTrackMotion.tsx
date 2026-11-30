import React from "react";
import {AbsoluteFill, Easing, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface RibbonTrackMotionProps {
  brand: BrandTheme;
  lead?: string;
  highlight?: string;
  tagLabel?: string;
  durationFrames?: number;
}

/**
 * RibbonTrackMotion v2
 * Evoluído por legoloop-motion-audit:
 * - Fita SVG desenhada progressivamente (strokeDashoffset) + trilha pontilhada correndo continuamente
 * - Stickers brotando em cascata com spring e rotação orgânica contínua + masked reveal no texto + fade-out
 */
export const RibbonTrackMotion: React.FC<RibbonTrackMotionProps> = ({
  brand,
  lead = "é apenas",
  highlight = "ruído",
  tagLabel = "SEM AUDIÊNCIA · SEM SINAL",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;

  const ribbonDraw = interpolate(frame, [0, 24], [1, 0], {
    easing: Easing.bezier(0.22, 1, 0.36, 1),
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const textSpring = spring({frame: Math.max(0, frame - 8), fps, config: {mass: 0.75, damping: 14, stiffness: 150}});
  const drift = Math.sin(frame * 0.06) * 28;
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const Sticker: React.FC<{x: number; y: number; rot: number; scale?: number; icon: string; delay: number}> = ({
    x,
    y,
    rot,
    scale = 1,
    icon,
    delay,
  }) => {
    const s = spring({frame: Math.max(0, frame - delay), fps, config: {mass: 0.7, damping: 12, stiffness: 170}});
    const wobble = Math.sin(frame * 0.1 + delay) * 4;
    return (
      <g transform={`translate(${x}, ${y}) rotate(${rot + wobble}) scale(${scale * s})`} opacity={s}>
        <circle cx="0" cy="0" r="98" fill="#FFFFFF" stroke={brand.bg} strokeWidth="6" filter="url(#stickerShadowV2)" />
        <circle cx="0" cy="0" r="82" fill={brand.bg} />
        <circle cx="0" cy="0" r="72" fill="none" stroke={brand.accent} strokeWidth="3" strokeDasharray="10 8" />
        <text x="0" y="18" textAnchor="middle" fill={brand.accent2} fontSize="52" fontWeight="900" fontFamily="monospace">
          {icon}
        </text>
      </g>
    );
  };

  const ribbonPath = isWide
    ? "M -80 260 C 380 240 620 820 1040 800 C 1420 780 1560 260 2020 290"
    : "M 180 -60 C 200 420 790 610 790 1050 C 790 1440 310 1590 290 2000";

  return (
    <AbsoluteFill style={{backgroundColor: "#F4F8F6", fontFamily: brand.font, overflow: "hidden", opacity: exit}}>
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <defs>
          <pattern id="ribbonDotsV2" width="44" height="44" patternUnits="userSpaceOnUse">
            <circle cx="22" cy="22" r="2" fill={brand.bg} fillOpacity="0.16" />
          </pattern>
          <filter id="stickerShadowV2" x="-30%" y="-30%" width="160%" height="160%">
            <feDropShadow dx="0" dy="18" stdDeviation="16" floodColor="#04100D" floodOpacity="0.22" />
          </filter>
        </defs>

        <rect
          x={isWide ? 420 : 240}
          y={isWide ? 240 : 760}
          width={isWide ? 1080 : 600}
          height={isWide ? 580 : 460}
          fill="url(#ribbonDotsV2)"
        />

        <path
          d={ribbonPath}
          fill="none"
          stroke="#CBDAD4"
          strokeWidth="126"
          strokeLinecap="round"
          strokeDasharray="2800"
          strokeDashoffset={2800 * ribbonDraw}
        />
        <path
          d={ribbonPath}
          fill="none"
          stroke={brand.accent}
          strokeOpacity="0.28"
          strokeWidth="10"
          strokeDasharray="24 20"
          strokeDashoffset={-frame * 3.2}
        />

        {isWide ? (
          <>
            <Sticker x={260 + drift} y={280 + drift * 0.3} rot={-12} scale={0.94} icon="00" delay={10} />
            <Sticker x={960} y={760 + drift * 0.2} rot={6} scale={1.12} icon="!!" delay={16} />
            <Sticker x={1650 - drift} y={320 - drift * 0.3} rot={-8} scale={0.96} icon="?!" delay={22} />
          </>
        ) : (
          <>
            <Sticker x={860 - drift} y={240 + drift} rot={-12} scale={0.92} icon="00" delay={10} />
            <Sticker x={540} y={1080 + drift * 0.4} rot={6} scale={1.18} icon="!!" delay={16} />
            <Sticker x={220 + drift} y={1680 - drift} rot={-8} scale={0.96} icon="?!" delay={22} />
          </>
        )}
      </svg>

      <div style={{position: "absolute", top: isWide ? 365 : 720, left: 0, right: 0, textAlign: "center", overflow: "hidden"}}>
        <div style={{transform: `translateY(${interpolate(textSpring, [0, 1], [105, 0])}%)`}}>
          <span style={{fontSize: isWide ? 94 : 78, fontWeight: 700, color: brand.bg, letterSpacing: "-0.03em"}}>
            {lead}{" "}
          </span>
          <span
            style={{
              fontSize: isWide ? 122 : 96,
              fontWeight: 900,
              color: brand.accent,
              letterSpacing: "-0.04em",
              textShadow: `0 0 24px ${brand.accent}44`,
            }}
          >
            {highlight}
          </span>
        </div>
      </div>

      <div
        style={{
          position: "absolute",
          top: isWide ? 60 : 100,
          left: 80,
          fontFamily: "monospace",
          fontSize: 20,
          fontWeight: 700,
          letterSpacing: "0.2em",
          color: brand.bg,
          opacity: textSpring * 0.65,
        }}
      >
        {tagLabel}
      </div>
    </AbsoluteFill>
  );
};
