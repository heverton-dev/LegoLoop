import React from "react";
import {AbsoluteFill, Easing, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface EditorialObjectRevealProps {
  brand: BrandTheme;
  prefix?: string;
  highlight?: string;
  codeLabel?: string;
  durationFrames?: number;
}

/**
 * EditorialObjectReveal v2
 * Evoluído por legoloop-motion-audit:
 * - Staging em 4 batidas (grade suíça desenhada -> lâmpada com antecipação/spring -> ignição progressiva do filamento -> masked reveal palavra por palavra)
 * - Micro-rotação orgânica e sombra reativa no objeto flutuante
 * - Saída suave calibrada em durationFrames
 */
export const EditorialObjectReveal: React.FC<EditorialObjectRevealProps> = ({
  brand,
  prefix = "Você já tem as ideias",
  highlight = "e o conteúdo",
  codeLabel = "HD · 4K · 48KHZ",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;

  // Batida 1 (0..18f): grade editorial desenhada progressivamente
  const gridDraw = interpolate(frame, [0, 20], [1, 0], {
    easing: Easing.bezier(0.22, 1, 0.36, 1),
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  // Batida 2 (4..28f): lâmpada com antecipação sutil + spring editorial calibrado
  const bulbSpring = spring({
    frame: Math.max(0, frame - 4),
    fps,
    config: {mass: 0.9, damping: 14, stiffness: 125},
  });
  const bulbX = interpolate(bulbSpring, [0, 1], [-290, 0]);
  const bulbRot = interpolate(bulbSpring, [0, 1], [-7, 0]) + Math.sin(frame * 0.05) * 0.6;

  // Batida 3 (14..34f): ignição elétrica do filamento + halo radial reativo
  const ignition = interpolate(frame, [14, 28], [0, 1], {
    easing: Easing.bezier(0.16, 1, 0.3, 1),
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const flicker = frame >= 16 && frame <= 23 ? (frame % 2 === 0 ? 0.55 : 1.0) : 1.0;
  const filamentPower = ignition * flicker * (0.92 + 0.08 * Math.sin(frame * 0.22));

  // Batida 4: elemento flutuante com sombra reativa e saída suave
  const floatY = Math.sin(frame * 0.12) * 11;
  const floatRot = Math.sin(frame * 0.09) * 5;
  const shadowScale = interpolate(floatY, [-11, 11], [0.84, 1.12]);
  const underlineWidth = interpolate(frame, [26, 46], [0, 100], {
    easing: Easing.bezier(0.22, 1, 0.36, 1),
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const exitOpacity = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const prefixWords = prefix.split(" ");
  const highlightWords = highlight.split(" ");
  const barcodeXs = [0, 12, 20, 34, 42, 50, 66, 74, 88, 96, 108, 120, 134, 146, 156, 170, 182, 196, 208];

  return (
    <AbsoluteFill
      style={{
        backgroundColor: "#F4F8F6",
        fontFamily: brand.font,
        overflow: "hidden",
        opacity: exitOpacity,
      }}
    >
      {/* Halo de luz quente/accent projetado pela ignição do filamento */}
      <div
        style={{
          position: "absolute",
          left: isWide ? -60 : -120,
          top: isWide ? 240 : 520,
          width: 780,
          height: 780,
          borderRadius: "50%",
          background: `radial-gradient(circle, ${brand.accent}33 0%, ${brand.accent2}12 45%, transparent 72%)`,
          opacity: filamentPower,
          transform: `scale(${0.85 + filamentPower * 0.22})`,
          pointerEvents: "none",
        }}
      />

      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <defs>
          <pattern id="editorialDotsV2" width="56" height="56" patternUnits="userSpaceOnUse">
            <circle cx="28" cy="28" r="2.1" fill={brand.bg} fillOpacity="0.14" />
          </pattern>
          <radialGradient id="bulbGlassV2" cx="42%" cy="38%" r="62%">
            <stop offset="0%" stopColor="#FFFFFF" stopOpacity="0.96" />
            <stop offset="55%" stopColor="#DDE8E4" stopOpacity="0.88" />
            <stop offset="100%" stopColor="#9DB2AA" stopOpacity="0.92" />
          </radialGradient>
          <filter id="softShadowV2" x="-20%" y="-20%" width="150%" height="150%">
            <feDropShadow dx="18" dy="26" stdDeviation="24" floodColor="#04100D" floodOpacity="0.22" />
          </filter>
          <filter id="filamentGlowV2" x="-40%" y="-40%" width="180%" height="180%">
            <feGaussianBlur stdDeviation="12" result="blur" />
            <feMerge>
              <feMergeNode in="blur" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
        </defs>

        {/* Grade suíça com entrada desenhada */}
        <rect
          x={isWide ? 620 : 260}
          y={isWide ? 220 : 640}
          width={isWide ? 1060 : 560}
          height={620}
          fill="url(#editorialDotsV2)"
          opacity={1 - gridDraw * 0.7}
        />
        <g stroke={brand.bg} strokeOpacity="0.10" strokeWidth="1.5">
          {[0, 1, 2, 3, 4].map((i) => {
            const y = (isWide ? 276 : 696) + i * 112;
            const len = isWide ? 1060 : 560;
            return (
              <line
                key={i}
                x1={isWide ? 620 : 260}
                y1={y}
                x2={isWide ? 1680 : 820}
                y2={y}
                strokeDasharray={len}
                strokeDashoffset={len * gridDraw}
              />
            );
          })}
        </g>

        {/* Código de barras técnico com cascata (stagger) */}
        <g transform={isWide ? "translate(1520, 108)" : "translate(650, 310)"} fill={brand.bg}>
          {barcodeXs.map((x, idx) => {
            const barP = spring({frame: Math.max(0, frame - idx), fps, config: {damping: 16, stiffness: 200}});
            const h = 76 * barP;
            return <rect key={idx} x={x} y={76 - h} width={idx % 3 === 0 ? 7 : 3.5} height={h} opacity={0.85} />;
          })}
        </g>

        {/* Lâmpada editorial com física de massa + ignição do filamento */}
        <g
          transform={
            isWide
              ? `translate(${bulbX}, -60) rotate(${bulbRot} 120 500) scale(0.92)`
              : `translate(${bulbX}, 340) rotate(${bulbRot} 120 500)`
          }
          filter="url(#softShadowV2)"
        >
          <rect x="-20" y="20" width="235" height="36" rx="14" fill="#33413C" />
          <rect x="-20" y="66" width="245" height="36" rx="14" fill="#4B5D56" />
          <rect x="-20" y="112" width="255" height="36" rx="14" fill="#2A3631" />
          <rect x="-20" y="158" width="265" height="46" rx="12" fill="#647870" />
          <path
            d="M -30 204 L 245 204 C 290 360 520 490 520 790 C 520 1070 310 1230 85 1230 C -50 1230 -120 1170 -120 1170 Z"
            fill="url(#bulbGlassV2)"
            stroke="#FFFFFF"
            strokeWidth="4"
          />
          <path d="M 95 204 L 95 560 M 145 204 L 145 560" stroke="#4D665D" strokeWidth="6" strokeOpacity="0.55" />
          <path
            d="M -10 680 Q 65 650 110 700 T 230 685"
            fill="none"
            stroke={brand.accent}
            strokeWidth={7 + filamentPower * 4}
            strokeLinecap="round"
            opacity={0.22 + filamentPower * 0.78}
            filter="url(#filamentGlowV2)"
          />
          <path
            d="M 220 340 C 370 480 460 660 440 880"
            fill="none"
            stroke="#FFFFFF"
            strokeOpacity="0.72"
            strokeWidth="14"
            strokeLinecap="round"
          />
        </g>

        {/* Elemento flutuante com sombra reativa e micro-rotação */}
        <g transform={isWide ? "translate(1480, 670) scale(1.15)" : "translate(660, 955)"}>
          <ellipse cx="0" cy="76" rx={34 * shadowScale} ry={11 * shadowScale} fill={brand.bg} fillOpacity={0.18 * shadowScale} />
          <g transform={`translate(0, ${floatY}) rotate(${floatRot})`}>
            <path d="M 0 0 C -45 -48 -80 -10 -44 26 C -22 44 -6 22 0 10 Z" fill={brand.accent} />
            <path d="M 0 0 C 48 -44 82 -4 42 28 C 20 44 6 22 0 10 Z" fill={brand.accent2} />
            <circle cx="0" cy="6" r="6" fill={brand.bg} />
          </g>
        </g>
      </svg>

      {/* Headline editorial com masked reveal palavra por palavra */}
      <div
        style={{
          position: "absolute",
          left: isWide ? 640 : 290,
          right: 100,
          top: isWide ? 350 : 700,
        }}
      >
        <div
          style={{
            display: "flex",
            flexWrap: "wrap",
            columnGap: 20,
            fontSize: isWide ? 84 : 64,
            fontWeight: 700,
            color: brand.bg,
            letterSpacing: "-0.03em",
            lineHeight: 1.08,
          }}
        >
          {prefixWords.map((word, idx) => {
            const wp = spring({
              frame: Math.max(0, frame - 8 - idx * 3),
              fps,
              config: {mass: 0.6, stiffness: 160, damping: 15},
            });
            return (
              <span key={idx} style={{overflow: "hidden", display: "inline-block"}}>
                <span
                  style={{
                    display: "inline-block",
                    transform: `translateY(${interpolate(wp, [0, 1], [105, 0])}%)`,
                    opacity: wp,
                  }}
                >
                  {word}
                </span>
              </span>
            );
          })}
        </div>

        <div
          style={{
            display: "flex",
            flexWrap: "wrap",
            columnGap: 22,
            fontSize: isWide ? 96 : 68,
            fontWeight: 900,
            color: brand.accent,
            letterSpacing: "-0.03em",
            lineHeight: 1.08,
            marginTop: 10,
            textShadow: `0 0 28px ${brand.accent}44`,
          }}
        >
          {highlightWords.map((word, idx) => {
            const wp = spring({
              frame: Math.max(0, frame - 18 - idx * 4),
              fps,
              config: {mass: 0.55, stiffness: 170, damping: 14},
            });
            return (
              <span key={idx} style={{overflow: "hidden", display: "inline-block"}}>
                <span
                  style={{
                    display: "inline-block",
                    transform: `translateY(${interpolate(wp, [0, 1], [110, 0])}%)`,
                    opacity: wp,
                  }}
                >
                  {word}
                </span>
              </span>
            );
          })}
        </div>

        {/* Filete editorial sublinhado animado */}
        <div
          style={{
            marginTop: 22,
            height: 6,
            width: `${underlineWidth * 0.42}%`,
            borderRadius: 99,
            background: `linear-gradient(90deg, ${brand.accent}, ${brand.accent2})`,
          }}
        />
      </div>

      {/* Selo técnico inferior com entrada atrasada */}
      <div
        style={{
          position: "absolute",
          bottom: isWide ? 72 : 170,
          left: 0,
          right: 0,
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
          gap: 18,
          fontFamily: "monospace",
          fontSize: 20,
          fontWeight: 700,
          letterSpacing: "0.16em",
          color: brand.bg,
          opacity: interpolate(frame, [24, 38], [0, 0.68], {extrapolateLeft: "clamp", extrapolateRight: "clamp"}),
        }}
      >
        <span style={{border: `2px solid ${brand.bg}`, padding: "4px 10px", borderRadius: 6}}>
          {brand.brandName.toUpperCase()}
        </span>
        <span>{codeLabel}</span>
      </div>
    </AbsoluteFill>
  );
};
