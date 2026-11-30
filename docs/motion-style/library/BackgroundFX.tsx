import React from "react";
import {AbsoluteFill, useCurrentFrame} from "remotion";
import {BrandTheme} from "./theme";

export const BackgroundFX: React.FC<{brand: BrandTheme}> = ({brand}) => {
  const frame = useCurrentFrame();
  const drift = -(frame * 0.22) % 90;
  const marks = [
    [10, 16], [24, 78], [38, 22], [56, 84], [74, 18], [88, 70], [16, 52], [82, 42], [48, 48],
  ];
  return (
    <AbsoluteFill style={{backgroundColor: brand.bg, pointerEvents: "none"}}>
      <div
        style={{
          position: "absolute",
          inset: 0,
          backgroundImage: `radial-gradient(circle at 18% 22%, ${brand.accent}26 0%, transparent 44%), radial-gradient(circle at 82% 78%, ${brand.accent2}1C 0%, transparent 48%)`,
        }}
      />
      <div
        style={{
          position: "absolute",
          inset: 0,
          backgroundImage:
            "linear-gradient(rgba(148,163,184,0.045) 1px, transparent 1px), linear-gradient(90deg, rgba(148,163,184,0.045) 1px, transparent 1px)",
          backgroundSize: "90px 90px",
          transform: `translateY(${drift}px)`,
        }}
      />
      {marks.map(([x, y], i) => (
        <div
          key={i}
          style={{
            position: "absolute",
            left: `${x}%`,
            top: `calc(${y}% + ${drift}px)`,
            color: brand.accent,
            opacity: 0.28 + 0.16 * Math.sin(frame / 14 + i),
            fontFamily: "monospace",
            fontSize: 22,
          }}
        >
          +
        </div>
      ))}
    </AbsoluteFill>
  );
};
