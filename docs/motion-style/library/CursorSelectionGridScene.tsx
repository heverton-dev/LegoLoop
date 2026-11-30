import React from "react";
import {AbsoluteFill, Easing, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface CursorSelectionGridSceneProps {
  brand: BrandTheme;
  topSmall?: string;
  selectedBlock?: string;
  subCaption?: string;
  durationFrames?: number;
}

/**
 * CursorSelectionGridScene v2
 * Evoluído por legoloop-motion-audit:
 * - Caixa de seleção desenhada progressivamente (marquee drag) com alças surgindo em spring
 * - Movimento orgânico nos cursores + varredura do reflexo anamórfico + saída suave
 */
export const CursorSelectionGridScene: React.FC<CursorSelectionGridSceneProps> = ({
  brand,
  topSmall = "milhares de times repetem o mesmo",
  selectedBlock = "GARGALO",
  subCaption = "sem rastreabilidade nem gates",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;

  const boxDrag = interpolate(frame, [4, 24], [0, 1], {
    easing: Easing.bezier(0.22, 1, 0.36, 1),
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const handleSpring = spring({frame: Math.max(0, frame - 20), fps, config: {damping: 12, stiffness: 190}});
  const subSpring = spring({frame: Math.max(0, frame - 26), fps, config: {damping: 15, stiffness: 150}});
  const flareX = interpolate(frame, [0, durationFrames], [-30, 130]);
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const Cursor: React.FC<{x: number; y: number; rot: number; scale?: number}> = ({x, y, rot, scale = 1}) => (
    <g transform={`translate(${x}, ${y}) rotate(${rot}) scale(${scale})`}>
      <polygon points="0,0 0,68 18,52 34,82 46,76 30,46 54,46" fill={brand.bg} stroke={brand.accent2} strokeWidth="3.5" />
    </g>
  );

  return (
    <AbsoluteFill
      style={{
        backgroundColor: brand.bg,
        fontFamily: brand.font,
        justifyContent: "center",
        alignItems: "center",
        overflow: "hidden",
        opacity: exit,
      }}
    >
      {/* Reflexo anamórfico animado */}
      <div
        style={{
          position: "absolute",
          top: height * 0.34,
          left: 0,
          right: 0,
          height: 6,
          background: `linear-gradient(90deg, transparent ${flareX - 25}%, ${brand.accent}99 ${flareX}%, #FFFFFF ${flareX + 10}%, transparent ${flareX + 35}%)`,
          filter: "blur(5px)",
          opacity: 0.9,
        }}
      />

      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <defs>
          <pattern id="selGridV2" width="48" height="48" patternUnits="userSpaceOnUse">
            <path d="M 48 0 L 0 0 0 48" fill="none" stroke={brand.accent} strokeOpacity="0.12" strokeWidth="1" />
          </pattern>
        </defs>
        <rect width={width} height={height} fill="url(#selGridV2)" />

        <Cursor x={isWide ? 310 + Math.sin(frame / 22) * 30 : 160} y={isWide ? 240 + Math.cos(frame / 26) * 18 : 480} rot={-18} scale={1.1} />
        <Cursor x={isWide ? 1480 - Math.sin(frame / 24) * 26 : 760} y={isWide ? 210 + Math.sin(frame / 20) * 16 : 520} rot={24} scale={1.0} />
        <Cursor x={isWide ? 1360 + Math.cos(frame / 25) * 24 : 680} y={isWide ? 740 + Math.sin(frame / 28) * 18 : 1280} rot={-32} scale={1.15} />
      </svg>

      <div style={{position: "relative", textAlign: "center"}}>
        <div
          style={{
            fontSize: isWide ? 42 : 34,
            fontWeight: 500,
            color: brand.text,
            marginBottom: 22,
            opacity: boxDrag,
          }}
        >
          {topSmall}
        </div>

        <div
          style={{
            position: "relative",
            display: "inline-block",
            padding: isWide ? "20px 54px" : "18px 36px",
            border: `3px solid ${brand.accent}`,
            backgroundColor: `${brand.accent}16`,
            transform: `scale(${interpolate(boxDrag, [0, 1], [0.65, 1])})`,
            transformOrigin: "top left",
            opacity: boxDrag,
          }}
        >
          {[
            {top: -9, left: -9},
            {top: -9, right: -9},
            {bottom: -9, left: -9},
            {bottom: -9, right: -9},
          ].map((pos, idx) => (
            <div
              key={idx}
              style={{
                position: "absolute",
                width: 16,
                height: 16,
                backgroundColor: "#FFFFFF",
                border: `3px solid ${brand.accent}`,
                transform: `scale(${handleSpring})`,
                ...pos,
              }}
            />
          ))}

          <div
            style={{
              fontSize: isWide ? 124 : 96,
              fontWeight: 900,
              fontStyle: "italic",
              color: brand.accent,
              letterSpacing: "-0.03em",
              lineHeight: 1.0,
            }}
          >
            {selectedBlock}
          </div>
        </div>

        <div
          style={{
            marginTop: 28,
            fontFamily: "monospace",
            fontSize: 22,
            letterSpacing: "0.2em",
            color: brand.muted,
            transform: `translateY(${interpolate(subSpring, [0, 1], [16, 0])}px)`,
            opacity: subSpring,
          }}
        >
          {subCaption.toUpperCase()}
        </div>
      </div>
    </AbsoluteFill>
  );
};
