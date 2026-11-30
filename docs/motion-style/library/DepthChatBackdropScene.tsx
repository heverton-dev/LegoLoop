import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface DepthChatBackdropSceneProps {
  brand: BrandTheme;
  topWord?: string;
  bottomLine1?: string;
  bottomLine2?: string;
  ghostMessages?: string[];
  durationFrames?: number;
}

export const DepthChatBackdropScene: React.FC<DepthChatBackdropSceneProps> = ({
  brand,
  topWord = "improviso",
  bottomLine1 = "se você ainda opera",
  bottomLine2 = "sem processo",
  ghostMessages = [
    "Oi, consegue ajustar hoje?",
    "Faltou validar o gate...",
    "Onde está a versão final?",
    "Precisamos refazer tudo",
  ],
  durationFrames,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height, durationInFrames} = useVideoConfig();
  const totalFrames = durationFrames ?? durationInFrames;
  const isWide = width > height;

  // Staging em 3 tempos para o foco tipográfico central
  const topEnter = spring({frame: Math.max(0, frame - 2), fps, config: {damping: 14, stiffness: 155}});
  const line1Enter = spring({frame: Math.max(0, frame - 10), fps, config: {damping: 15, stiffness: 160}});
  const line2Enter = spring({frame: Math.max(0, frame - 17), fps, config: {damping: 13, stiffness: 170}});

  // Linha vetorial curva desenhando-se pela profundidade
  const curveDraw = interpolate(frame, [0, 32], [2600, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  // Drift contínuo infinito sem travar no frame 90
  const continuousDrift = -frame * 0.35;
  const exitOpacity = interpolate(frame, [Math.max(0, totalFrames - 12), totalFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const bubblePositions = isWide
    ? [
        {x: 160, y: 180, blur: 5.5, op: 0.38, phase: 0},
        {x: 1200, y: 205, blur: 3.8, op: 0.46, phase: 1.4},
        {x: 220, y: 760, blur: 4.5, op: 0.42, phase: 2.7},
        {x: 1160, y: 740, blur: 6.5, op: 0.34, phase: 4.1},
      ]
    : [
        {x: 110, y: 330, blur: 5.5, op: 0.38, phase: 0},
        {x: 410, y: 510, blur: 3.8, op: 0.46, phase: 1.4},
        {x: 90, y: 1260, blur: 4.5, op: 0.42, phase: 2.7},
        {x: 370, y: 1440, blur: 6.5, op: 0.34, phase: 4.1},
      ];

  const curvePath = isWide
    ? "M -40 160 C 560 40 1280 980 1980 760"
    : "M -40 240 C 320 180 780 1560 1120 1320";

  return (
    <AbsoluteFill
      style={{
        backgroundColor: brand.bg,
        fontFamily: brand.font,
        overflow: "hidden",
        opacity: exitOpacity,
      }}
    >
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <defs>
          <pattern id="depthGrid" width="80" height="80" patternUnits="userSpaceOnUse">
            <path d="M 80 0 L 0 0 0 80" fill="none" stroke={brand.accent} strokeOpacity="0.1" strokeWidth="1" />
          </pattern>
        </defs>
        <rect width={width} height={height} fill="url(#depthGrid)" />
        {/* Linha vetorial curva desenhada via strokeDashoffset */}
        <path
          d={curvePath}
          fill="none"
          stroke={brand.accent2}
          strokeOpacity="0.45"
          strokeWidth="3.2"
          strokeDasharray="2600"
          strokeDashoffset={curveDraw}
        />
      </svg>

      {/* Halo suave central para separar a tipografia do fundo */}
      <div
        style={{
          position: "absolute",
          inset: 0,
          background: `radial-gradient(circle at 50% 50%, ${brand.accent}24 0%, transparent 56%)`,
          pointerEvents: "none",
        }}
      />

      {/* Balões de chat desfocados em profundidade com entrada escalonada e parallax orgânico */}
      {ghostMessages.map((msg, idx) => {
        const pos = bubblePositions[idx % bubblePositions.length];
        const bubbleIn = spring({
          frame: Math.max(0, frame - (4 + idx * 6)),
          fps,
          config: {damping: 16, stiffness: 135},
        });
        const floatY = Math.sin(frame / 18 + pos.phase) * 10;
        const floatX = Math.cos(frame / 24 + pos.phase) * 8;
        const dirY = idx % 2 === 0 ? 1 : -0.65;

        return (
          <div
            key={idx}
            style={{
              position: "absolute",
              left: pos.x + floatX,
              top: pos.y + continuousDrift * dirY + floatY,
              backgroundColor: `${brand.accent}26`,
              border: `1.5px solid ${brand.accent}66`,
              borderRadius: 28,
              padding: "18px 30px",
              color: brand.text,
              fontSize: 28,
              fontWeight: 600,
              opacity: pos.op * bubbleIn,
              filter: `blur(${pos.blur}px)`,
              transform: `scale(${interpolate(bubbleIn, [0, 1], [0.82, 1])})`,
              display: "flex",
              alignItems: "center",
              gap: 14,
            }}
          >
            <span
              style={{
                width: 14,
                height: 14,
                borderRadius: "50%",
                backgroundColor: brand.accent2,
                boxShadow: `0 0 12px ${brand.accent}`,
                opacity: 0.65 + Math.sin(frame / 8 + idx) * 0.35,
              }}
            />
            {msg}
          </div>
        );
      })}

      {/* Foco central tipográfico em 3 tempos */}
      <div
        style={{
          position: "absolute",
          inset: 0,
          display: "flex",
          flexDirection: "column",
          justifyContent: "center",
          alignItems: "center",
        }}
      >
        <div style={{overflow: "hidden", padding: "6px 16px"}}>
          <div
            style={{
              fontSize: isWide ? 118 : 94,
              fontWeight: 900,
              color: brand.text,
              letterSpacing: "-0.04em",
              textShadow: `0 0 38px ${brand.accent}AA`,
              lineHeight: 1.0,
              opacity: topEnter,
              transform: `translateY(${interpolate(topEnter, [0, 1], [54, 0])}px) scale(${interpolate(topEnter, [0, 1], [0.92, 1])})`,
            }}
          >
            {topWord}
          </div>
        </div>

        <div
          style={{
            marginTop: 18,
            fontSize: isWide ? 46 : 38,
            fontWeight: 500,
            color: brand.muted,
            letterSpacing: "-0.01em",
            opacity: line1Enter,
            transform: `translateY(${interpolate(line1Enter, [0, 1], [24, 0])}px)`,
          }}
        >
          {bottomLine1}
        </div>

        <div
          style={{
            fontSize: isWide ? 64 : 54,
            fontWeight: 800,
            color: brand.accent2,
            letterSpacing: "-0.02em",
            textShadow: `0 0 30px ${brand.accent}`,
            opacity: line2Enter,
            transform: `translateY(${interpolate(line2Enter, [0, 1], [26, 0])}px) scale(${interpolate(line2Enter, [0, 1], [0.9, 1])})`,
          }}
        >
          {bottomLine2}
        </div>
      </div>
    </AbsoluteFill>
  );
};
