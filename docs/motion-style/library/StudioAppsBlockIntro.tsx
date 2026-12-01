import React from "react";
import { AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";

export interface StudioAppsBlockIntroProps {
  mode?: "light" | "dark";
  bg?: string;
  showGrid?: boolean;
  suitePrefix?: string;
  suiteSuffix?: string;
}

/**
 * Vinheta oficial Studio Apps (1,8s = 54 frames em 30fps).
 * Suporta modos Light (#F8F9FA) e Dark (#09090B) com contraste WCAG AAA (> 18:1).
 * Squircle oficial + 4 módulos (#96A0F8, #5EEAD4, #FCD34D, #FDA4AF a 45°).
 */
export const StudioAppsBlockIntro: React.FC<StudioAppsBlockIntroProps> = ({
  mode = "light",
  bg,
  showGrid = true,
  suitePrefix = "Studio",
  suiteSuffix = "Apps",
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const isDark = mode === "dark";
  const bgColor = bg ?? (isDark ? "#09090B" : "#F8F9FA");
  const inkColor = isDark ? "#FAFAFA" : "#09090B";
  const squircleFill = isDark ? "#18181B" : "#09090B";
  const squircleStroke = isDark ? "#3F3F46" : "none";
  const gridLine = isDark ? "rgba(63,63,70,0.38)" : "rgba(228,228,231,0.55)";

  const sqSpring = spring({ frame, fps, config: { damping: 18, stiffness: 260, mass: 0.7 } });
  const b1 = spring({ frame: Math.max(0, frame - 6), fps, config: { damping: 16, stiffness: 280, mass: 0.6 } });
  const b2 = spring({ frame: Math.max(0, frame - 11), fps, config: { damping: 16, stiffness: 280, mass: 0.6 } });
  const b3 = spring({ frame: Math.max(0, frame - 16), fps, config: { damping: 16, stiffness: 280, mass: 0.6 } });
  const b4 = spring({ frame: Math.max(0, frame - 22), fps, config: { damping: 12, stiffness: 240, mass: 0.75 } });
  const wordSpring = spring({ frame: Math.max(0, frame - 29), fps, config: { damping: 18, stiffness: 210, mass: 0.7 } });

  const sqScale = interpolate(sqSpring, [0, 1], [0.74, 1]);
  const sqOpacity = interpolate(frame, [0, 6], [0, 1], { extrapolateRight: "clamp" });

  const b1X = interpolate(b1, [0, 1], [-22, 0]);
  const b1Y = interpolate(b1, [0, 1], [-22, 0]);
  const b2X = interpolate(b2, [0, 1], [-22, 0]);
  const b2Y = interpolate(b2, [0, 1], [22, 0]);
  const b3X = interpolate(b3, [0, 1], [22, 0]);
  const b3Y = interpolate(b3, [0, 1], [22, 0]);
  const b4X = interpolate(b4, [0, 1], [28, 0]);
  const b4Y = interpolate(b4, [0, 1], [-28, 0]);
  const b4Rot = interpolate(b4, [0, 1], [10, 45]);
  const b4Scale = interpolate(b4, [0, 1], [0.82, 1]);

  const lockupShift = interpolate(wordSpring, [0, 1], [140, 0]);
  const wordOpacity = interpolate(wordSpring, [0, 1], [0, 1]);
  const wordTranslateX = interpolate(wordSpring, [0, 1], [-28, 0]);
  const fadeOut = interpolate(frame, [48, 54], [1, 0], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });

  return (
    <AbsoluteFill
      style={{
        backgroundColor: bgColor,
        backgroundImage: showGrid
          ? `linear-gradient(to right, ${gridLine} 1px, transparent 1px), linear-gradient(to bottom, ${gridLine} 1px, transparent 1px)`
          : undefined,
        backgroundSize: "48px 48px",
        alignItems: "center",
        justifyContent: "center",
        fontFamily: "Inter, 'Segoe UI', sans-serif",
      }}
    >
      <div
        style={{
          display: "flex",
          alignItems: "center",
          gap: 36,
          transform: `translateX(${lockupShift}px)`,
          opacity: fadeOut,
        }}
      >
        <svg width={184} height={184} viewBox="0 0 128 128" style={{ overflow: "visible" }}>
          <g transform={`translate(64 64) scale(${sqScale}) translate(-64 -64)`} opacity={sqOpacity}>
            <rect x="4" y="4" width="120" height="120" rx="28" fill={squircleFill} stroke={squircleStroke} strokeWidth={isDark ? 2 : 0} />
            <rect x="24" y="30" width="34" height="34" rx="2" fill="#96A0F8" opacity={frame >= 6 ? 1 : 0} transform={`translate(${b1X} ${b1Y})`} />
            <rect x="24" y="69" width="34" height="34" rx="2" fill="#5EEAD4" opacity={frame >= 11 ? 1 : 0} transform={`translate(${b2X} ${b2Y})`} />
            <rect x="63" y="69" width="34" height="34" rx="2" fill="#FCD34D" opacity={frame >= 16 ? 1 : 0} transform={`translate(${b3X} ${b3Y})`} />
            <g opacity={frame >= 22 ? 1 : 0} transform={`translate(${b4X} ${b4Y}) translate(84.5 40.5) rotate(${b4Rot}) scale(${b4Scale}) translate(-84.5 -40.5)`}>
              <rect x="69" y="25" width="31" height="31" rx="2" fill="#FDA4AF" />
            </g>
          </g>
        </svg>

        <div
          style={{
            opacity: wordOpacity,
            transform: `translateX(${wordTranslateX}px)`,
            fontSize: 108,
            color: inkColor,
            display: "flex",
            alignItems: "baseline",
            lineHeight: 1,
          }}
        >
          <span style={{ fontWeight: 900, letterSpacing: "-0.03em" }}>{suitePrefix}</span>
          <span style={{ fontWeight: 300, letterSpacing: "-0.02em", marginLeft: 18 }}>{suiteSuffix}</span>
        </div>
      </div>
    </AbsoluteFill>
  );
};
