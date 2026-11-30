import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface PortalChatBubblesSceneProps {
  brand: BrandTheme;
  messages?: string[];
  telemetryCode?: string;
  durationFrames?: number;
}

export const PortalChatBubblesScene: React.FC<PortalChatBubblesSceneProps> = ({
  brand,
  messages = ["Falta padrão...", "Sem testes reais...", "Entrega sem prova!"],
  telemetryCode = "456 JK / 789 O",
  durationFrames,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height, durationInFrames} = useVideoConfig();
  const totalFrames = durationFrames ?? durationInFrames;
  const isWide = width > height;

  const portalScale = spring({frame, fps, config: {damping: 14, stiffness: 130}});
  const cornerDraw = interpolate(frame, [0, 22], [1200, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const ringRotation = frame * 0.75;
  const radius = isWide ? 310 : 285;

  const exitOpacity = interpolate(frame, [Math.max(0, totalFrames - 12), totalFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  // Tempo de entrada do último balão para exibir o indicador de digitação antes dele estourar
  const lastIdx = Math.max(0, messages.length - 1);
  const lastBubbleFrame = lastIdx * 14 + 14;
  const typingStart = Math.max(8, lastBubbleFrame - 14);
  const showTyping = messages.length > 1 && frame >= typingStart && frame < lastBubbleFrame;
  const typingFade = interpolate(
    frame,
    [typingStart, typingStart + 4, lastBubbleFrame - 3, lastBubbleFrame],
    [0, 1, 1, 0],
    {extrapolateLeft: "clamp", extrapolateRight: "clamp"},
  );

  return (
    <AbsoluteFill
      style={{
        backgroundColor: "#F4F8F6",
        fontFamily: brand.font,
        justifyContent: "center",
        alignItems: "center",
        overflow: "hidden",
        opacity: exitOpacity,
      }}
    >
      {/* Linhas angulares desenhadas + portal circular com anel tracejado giratório */}
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <path
          d={isWide ? "M -40 320 L 340 160 L 420 -40" : "M -40 620 L 220 320 L 340 -40"}
          fill="none"
          stroke={brand.accent}
          strokeWidth="22"
          strokeLinejoin="round"
          strokeDasharray="1200"
          strokeDashoffset={cornerDraw}
        />
        <path
          d={
            isWide
              ? `M ${width + 40} 720 L ${width - 360} 890 L ${width - 420} 1120`
              : "M 1120 1380 L 820 1620 L 720 1960"
          }
          fill="none"
          stroke={brand.accent}
          strokeWidth="22"
          strokeLinejoin="round"
          strokeDasharray="1200"
          strokeDashoffset={cornerDraw}
        />
        <circle cx={width / 2} cy={height / 2} r={radius * portalScale} fill={brand.bg} />
        <g transform={`rotate(${ringRotation} ${width / 2} ${height / 2})`}>
          <circle
            cx={width / 2}
            cy={height / 2}
            r={(radius + 16) * portalScale}
            fill="none"
            stroke={brand.accent}
            strokeWidth="3.5"
            strokeDasharray="18 12"
          />
        </g>
        <g transform={`rotate(${-ringRotation * 0.6} ${width / 2} ${height / 2})`}>
          <circle
            cx={width / 2}
            cy={height / 2}
            r={(radius - 16) * portalScale}
            fill="none"
            stroke={brand.accent2}
            strokeOpacity="0.28"
            strokeWidth="2"
            strokeDasharray="6 18"
          />
        </g>
      </svg>

      {/* Balões de chat saltando do portal circular escuro */}
      <div
        style={{
          position: "relative",
          width: isWide ? 820 : 720,
          display: "flex",
          flexDirection: "column",
          gap: 24,
          alignItems: "center",
        }}
      >
        {messages.map((msg, idx) => {
          const isLast = idx === lastIdx;
          const startFrame = isLast && messages.length > 1 ? lastBubbleFrame : 4 + idx * 14;
          const s = spring({
            frame: Math.max(0, frame - startFrame),
            fps,
            config: isLast ? {damping: 11, stiffness: 210} : {damping: 13, stiffness: 170},
          });
          const offset = idx === 0 ? -90 : idx === 1 ? 80 : -20;
          const hoverY = Math.sin(frame / 16 + idx * 1.4) * 3;

          return (
            <div
              key={idx}
              style={{
                background: `linear-gradient(135deg, ${brand.accent}, ${brand.accent2})`,
                color: brand.bg,
                fontSize: isLast ? (isWide ? 44 : 40) : isWide ? 36 : 32,
                fontWeight: 900,
                padding: isLast ? "24px 44px" : "18px 34px",
                borderRadius: idx % 2 === 1 ? "28px 28px 6px 28px" : "28px 28px 28px 6px",
                boxShadow: isLast
                  ? `0 24px 52px rgba(4, 16, 13, 0.46), 0 0 28px ${brand.accent}88`
                  : "0 20px 44px rgba(4, 16, 13, 0.35)",
                transform: `translateX(${offset}px) translateY(${hoverY}px) scale(${s})`,
                opacity: s,
                letterSpacing: "-0.02em",
              }}
            >
              {msg}
            </div>
          );
        })}

        {/* Indicador de digitação com 3 pontos quicando antes do balão final */}
        {showTyping && (
          <div
            style={{
              position: "absolute",
              bottom: 6,
              backgroundColor: "rgba(6, 20, 16, 0.92)",
              border: `1.5px solid ${brand.accent}88`,
              borderRadius: 24,
              padding: "14px 26px",
              display: "flex",
              gap: 10,
              alignItems: "center",
              opacity: typingFade,
              boxShadow: "0 14px 30px rgba(0,0,0,0.35)",
            }}
          >
            {[0, 1, 2].map((dot) => {
              const bounce = Math.sin((frame - typingStart) * 0.55 - dot * 1.1) * 5;
              return (
                <span
                  key={dot}
                  style={{
                    width: 11,
                    height: 11,
                    borderRadius: "50%",
                    backgroundColor: brand.accent2,
                    transform: `translateY(${bounce}px)`,
                  }}
                />
              );
            })}
          </div>
        )}
      </div>

      <div
        style={{
          position: "absolute",
          right: 48,
          top: height * 0.5,
          transform: "rotate(90deg)",
          transformOrigin: "right center",
          fontFamily: "monospace",
          fontSize: 18,
          letterSpacing: "0.24em",
          color: brand.bg,
          opacity: 0.7,
        }}
      >
        {telemetryCode}
      </div>
    </AbsoluteFill>
  );
};
