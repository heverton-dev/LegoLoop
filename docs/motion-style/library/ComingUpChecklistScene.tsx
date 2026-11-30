import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface ComingUpChecklistSceneProps {
  brand: BrandTheme;
  kicker?: string;
  items?: string[];
  durationFrames?: number;
}

export const ComingUpChecklistScene: React.FC<ComingUpChecklistSceneProps> = ({
  brand,
  kicker = "A SEGUIR NO PROCESSO:",
  items = ["Custos", "Eficiência", "Casos de uso"],
  durationFrames,
}) => {
  const frame = useCurrentFrame();
  const {fps, durationInFrames} = useVideoConfig();
  const totalFrames = durationFrames ?? durationInFrames;

  const enter = spring({frame, fps, config: {damping: 14, stiffness: 135}});
  const kickerReveal = spring({frame: Math.max(0, frame - 4), fps, config: {damping: 16, stiffness: 170}});
  const cardFloat = Math.sin(frame / 18) * 3.5;

  const sheenX = interpolate(frame % 80, [0, 34, 80], [-420, 1180, 1180]);
  const exitOpacity = interpolate(frame, [Math.max(0, totalFrames - 12), totalFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  // Barra vertical de progresso acompanhando a conclusão dos itens
  const totalCheckSpan = Math.max(1, items.length * 14 + 10);
  const progressHeight = interpolate(frame, [8, 8 + totalCheckSpan], [0, 100], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <AbsoluteFill
      style={{
        backgroundColor: "#040A08",
        fontFamily: brand.font,
        justifyContent: "center",
        alignItems: "center",
        overflow: "hidden",
        opacity: exitOpacity,
      }}
    >
      {/* Brilho ambiental radial sincronizado com a marca */}
      <div
        style={{
          position: "absolute",
          width: 960,
          height: 960,
          borderRadius: "50%",
          background: `radial-gradient(circle, ${brand.accent}22 0%, transparent 66%)`,
          filter: "blur(36px)",
          transform: `scale(${0.92 + Math.sin(frame / 22) * 0.06})`,
        }}
      />

      <div
        style={{
          position: "relative",
          width: 860,
          background: "linear-gradient(165deg, rgba(16, 36, 30, 0.94) 0%, rgba(6, 16, 13, 0.97) 100%)",
          borderRadius: 34,
          border: `1.5px solid ${brand.accent}55`,
          padding: "54px 66px",
          boxSizing: "border-box",
          boxShadow: `0 40px 96px rgba(0,0,0,0.72), inset 0 1px 0 rgba(255,255,255,0.12)`,
          transform: `translateY(${cardFloat}px) scale(${interpolate(enter, [0, 1], [0.88, 1])})`,
          overflow: "hidden",
        }}
      >
        {/* Specular sheen diagonal */}
        <div
          style={{
            position: "absolute",
            top: -120,
            left: sheenX,
            width: 200,
            height: 900,
            background: "linear-gradient(90deg, transparent, rgba(255,255,255,0.09), transparent)",
            transform: "rotate(22deg)",
            pointerEvents: "none",
          }}
        />

        {/* Kicker em masked reveal */}
        <div style={{overflow: "hidden", marginBottom: 46, textAlign: "center"}}>
          <div
            style={{
              fontFamily: "monospace",
              fontSize: 22,
              fontWeight: 700,
              letterSpacing: "0.24em",
              color: brand.accent2,
              transform: `translateY(${interpolate(kickerReveal, [0, 1], [34, 0])}px)`,
              opacity: kickerReveal,
            }}
          >
            {kicker}
          </div>
        </div>

        <div style={{position: "relative", display: "flex", flexDirection: "column", gap: 36, paddingLeft: 28}}>
          {/* Trilho vertical de progresso */}
          <div
            style={{
              position: "absolute",
              left: 0,
              top: 14,
              bottom: 24,
              width: 4,
              borderRadius: 4,
              backgroundColor: "rgba(255,255,255,0.08)",
              overflow: "hidden",
            }}
          >
            <div
              style={{
                width: "100%",
                height: `${progressHeight}%`,
                background: `linear-gradient(180deg, ${brand.accent}, ${brand.accent2})`,
                boxShadow: `0 0 14px ${brand.accent}`,
              }}
            />
          </div>

          {items.map((item, idx) => {
            const itemDelay = 8 + idx * 14;
            const s = spring({frame: Math.max(0, frame - itemDelay), fps, config: {damping: 14, stiffness: 165}});
            const checkDraw = interpolate(frame, [itemDelay + 5, itemDelay + 17], [38, 0], {
              extrapolateLeft: "clamp",
              extrapolateRight: "clamp",
            });
            const badgePop = spring({
              frame: Math.max(0, frame - (itemDelay + 3)),
              fps,
              config: {damping: 12, stiffness: 210},
            });

            return (
              <div
                key={idx}
                style={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center",
                  paddingBottom: 24,
                  borderBottom: idx < items.length - 1 ? "1px solid rgba(255,255,255,0.09)" : "none",
                  opacity: interpolate(s, [0, 1], [0.12, 1]),
                  transform: `translateY(${interpolate(s, [0, 1], [22, 0])}px)`,
                }}
              >
                <div style={{display: "flex", alignItems: "baseline", gap: 22}}>
                  <span style={{fontFamily: "monospace", fontSize: 24, color: brand.accent2, fontWeight: 800}}>
                    0{idx + 1}
                  </span>
                  <span style={{fontSize: 52, fontWeight: 800, color: brand.text, letterSpacing: "-0.02em"}}>
                    {item}
                  </span>
                </div>

                {/* Checkmark SVG com traço desenhado em strokeDashoffset */}
                <div
                  style={{
                    width: 56,
                    height: 56,
                    borderRadius: "50%",
                    background: `linear-gradient(135deg, ${brand.accent}, ${brand.accent2})`,
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    transform: `scale(${badgePop})`,
                    boxShadow: `0 0 26px ${brand.accent}88`,
                    flexShrink: 0,
                  }}
                >
                  <svg width="28" height="28" viewBox="0 0 28 28" fill="none">
                    <path
                      d="M 5 14.5 L 11.5 21 L 23 8"
                      stroke={brand.bg}
                      strokeWidth="4.2"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      strokeDasharray="38"
                      strokeDashoffset={checkDraw}
                    />
                  </svg>
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </AbsoluteFill>
  );
};
