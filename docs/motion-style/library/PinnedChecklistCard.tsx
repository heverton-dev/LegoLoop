import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface PinnedChecklistCardProps {
  brand: BrandTheme;
  cardTitle?: string;
  items?: string[];
  durationFrames?: number;
}

export const PinnedChecklistCard: React.FC<PinnedChecklistCardProps> = ({
  brand,
  cardTitle = "Valor Real",
  items = ["Sem rastreio", "Sem impacto", "Sem escala"],
  durationFrames,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height, durationInFrames} = useVideoConfig();
  const totalFrames = durationFrames ?? durationInFrames;
  const isWide = width > height;

  // Staging: fita desenha -> cartão entra -> alfinete crava com impacto -> divisor cresce -> itens em cascata
  const ribbonDraw = interpolate(frame, [0, 26], [2800, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const cardEnter = spring({frame: Math.max(0, frame - 3), fps, config: {damping: 14, stiffness: 145}});
  const pinDrop = spring({frame: Math.max(0, frame - 10), fps, config: {damping: 11, stiffness: 220}});
  const pinImpact = interpolate(frame, [13, 16, 20], [0, 4, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const dividerScale = spring({frame: Math.max(0, frame - 14), fps, config: {damping: 16, stiffness: 160}});
  const badgeEnter = spring({frame: Math.max(0, frame - 24), fps, config: {damping: 16, stiffness: 150}});

  const sway = Math.sin(frame / 22) * 0.65;
  const exitOpacity = interpolate(frame, [Math.max(0, totalFrames - 12), totalFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const ribbonPath = isWide
    ? "M -60 880 C 420 820 680 220 1120 260 C 1460 290 1640 760 2020 720"
    : "M 160 -80 C 170 430 780 620 770 1070 C 760 1480 280 1610 260 2020";

  return (
    <AbsoluteFill
      style={{
        backgroundColor: "#F4F8F6",
        fontFamily: brand.font,
        overflow: "hidden",
        justifyContent: "center",
        alignItems: "center",
        opacity: exitOpacity,
      }}
    >
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <path
          d={ribbonPath}
          fill="none"
          stroke="#CBDAD4"
          strokeWidth="130"
          strokeLinecap="round"
          strokeDasharray="2800"
          strokeDashoffset={ribbonDraw}
        />
        <path
          d={ribbonPath}
          fill="none"
          stroke={brand.accent}
          strokeOpacity="0.22"
          strokeWidth="6"
          strokeDasharray="18 22"
          strokeDashoffset={-frame * 3}
        />
      </svg>

      <div
        style={{
          position: "relative",
          width: isWide ? 820 : 700,
          minHeight: isWide ? 620 : 740,
          backgroundColor: brand.bg,
          borderRadius: 16,
          padding: isWide ? "96px 72px 64px" : "110px 64px 72px",
          boxSizing: "border-box",
          boxShadow: `0 ${38 + pinImpact}px 74px rgba(4, 16, 13, 0.36), 0 0 0 2px ${brand.accent}44`,
          transform: `translateY(${pinImpact}px) scale(${interpolate(cardEnter, [0, 1], [0.84, 1])}) rotate(${interpolate(cardEnter, [0, 1], [-4, 0]) + sway}deg)`,
          transformOrigin: "50% 0%",
        }}
      >
        {/* Alfinete 3D cravando com spring atrasado e sombra reagindo */}
        <svg
          width="140"
          height="140"
          viewBox="0 0 140 140"
          style={{
            position: "absolute",
            top: -54,
            left: "50%",
            transform: `translateX(-50%) translateY(${interpolate(pinDrop, [0, 1], [-70, 0])}px) scale(${interpolate(pinDrop, [0, 1], [1.28, 1])})`,
            opacity: interpolate(pinDrop, [0, 0.25, 1], [0, 1, 1]),
            overflow: "visible",
          }}
        >
          <defs>
            <radialGradient id="pinHead" cx="35%" cy="30%" r="70%">
              <stop offset="0%" stopColor={brand.accent2} />
              <stop offset="60%" stopColor={brand.accent} />
              <stop offset="100%" stopColor="#065F46" />
            </radialGradient>
          </defs>
          <ellipse
            cx={interpolate(pinDrop, [0, 1], [108, 86])}
            cy={interpolate(pinDrop, [0, 1], [116, 96])}
            rx={interpolate(pinDrop, [0, 1], [18, 34])}
            ry={interpolate(pinDrop, [0, 1], [8, 14])}
            fill="#000000"
            fillOpacity={interpolate(pinDrop, [0, 1], [0.16, 0.44])}
          />
          <line x1="70" y1="68" x2="70" y2="100" stroke="#CBD5E1" strokeWidth="7" strokeLinecap="round" />
          <circle cx="70" cy="52" r="36" fill="url(#pinHead)" stroke="#04100D" strokeWidth="2" />
          <ellipse cx="58" cy="40" rx="11" ry="6" transform="rotate(-24 58 40)" fill="#FFFFFF" fillOpacity="0.6" />
        </svg>

        <div style={{overflow: "hidden"}}>
          <div
            style={{
              fontSize: isWide ? 74 : 78,
              fontWeight: 900,
              color: brand.text,
              textAlign: "center",
              letterSpacing: "-0.03em",
              transform: `translateY(${interpolate(cardEnter, [0, 1], [36, 0])}px)`,
            }}
          >
            {cardTitle}
          </div>
        </div>

        {/* Linha divisória crescendo a partir do centro */}
        <div
          style={{
            height: 6,
            width: "100%",
            background: `linear-gradient(90deg, ${brand.accent}, ${brand.accent2})`,
            borderRadius: 4,
            marginTop: 24,
            marginBottom: 44,
            transform: `scaleX(${dividerScale})`,
            transformOrigin: "center",
          }}
        />

        <div style={{display: "flex", flexDirection: "column", gap: isWide ? 32 : 40}}>
          {items.map((item, idx) => {
            const itemDelay = 16 + idx * 11;
            const itemSpring = spring({
              frame: Math.max(0, frame - itemDelay),
              fps,
              config: {damping: 14, stiffness: 175},
            });
            const glowPulse = interpolate(frame, [itemDelay, itemDelay + 8, itemDelay + 22], [0, 1, 0.25], {
              extrapolateLeft: "clamp",
              extrapolateRight: "clamp",
            });

            return (
              <div
                key={idx}
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: 26,
                  opacity: itemSpring,
                  transform: `translateX(${interpolate(itemSpring, [0, 1], [-40, 0])}px)`,
                }}
              >
                <div
                  style={{
                    width: 62,
                    height: 62,
                    borderRadius: 14,
                    backgroundColor: "rgba(16, 185, 129, 0.16)",
                    border: `2px solid ${brand.accent}`,
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    color: brand.accent2,
                    fontFamily: "monospace",
                    fontSize: 28,
                    fontWeight: 900,
                    flexShrink: 0,
                    boxShadow: `0 0 ${24 * glowPulse}px ${brand.accent}`,
                    transform: `scale(${interpolate(itemSpring, [0, 1], [0.75, 1])})`,
                  }}
                >
                  0{idx + 1}
                </div>
                <div style={{fontSize: 48, fontWeight: 700, color: brand.text, letterSpacing: "-0.02em"}}>
                  {item}
                </div>
              </div>
            );
          })}
        </div>
      </div>

      <div
        style={{
          position: "absolute",
          bottom: isWide ? 48 : 130,
          left: 0,
          right: 0,
          textAlign: "center",
          fontFamily: "monospace",
          fontSize: 20,
          letterSpacing: "0.22em",
          color: brand.bg,
          opacity: 0.72 * badgeEnter,
          transform: `translateY(${interpolate(badgeEnter, [0, 1], [14, 0])}px)`,
        }}
      >
        {brand.badge}
      </div>
    </AbsoluteFill>
  );
};
