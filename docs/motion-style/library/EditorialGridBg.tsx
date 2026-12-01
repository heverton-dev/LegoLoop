import React from "react";
import { AbsoluteFill, useCurrentFrame } from "remotion";

export interface EditorialGridBgProps {
  children: React.ReactNode;
  padding?: number;
  mode?: "light" | "dark";
  gridSize?: number;
}

/** Fundo editorial com grade arquitetônica em deriva contínua e formas geométricas suaves */
export const EditorialGridBg: React.FC<EditorialGridBgProps> = ({
  children,
  padding = 0,
  mode = "light",
  gridSize = 48,
}) => {
  const frame = useCurrentFrame();
  const isDark = mode === "dark";
  const bg = isDark ? "#09090B" : "#F8F9FA";
  const ink = isDark ? "#FAFAFA" : "#09090B";
  const border = isDark ? "#27272A" : "#E4E4E7";
  const lineColor = isDark ? "rgba(63,63,70,0.45)" : "rgba(228,228,231,0.65)";

  const driftX = (frame * 0.55) % gridSize;
  const driftY = (frame * 0.3) % gridSize;

  return (
    <AbsoluteFill
      style={{
        backgroundColor: bg,
        backgroundImage: `linear-gradient(to right, ${lineColor} 1px, transparent 1px), linear-gradient(to bottom, ${lineColor} 1px, transparent 1px)`,
        backgroundSize: `${gridSize}px ${gridSize}px`,
        backgroundPosition: `${driftX}px ${driftY}px`,
        fontFamily: "Inter, 'Segoe UI', sans-serif",
        color: ink,
        padding,
        overflow: "hidden",
      }}
    >
      <div
        style={{
          position: "absolute",
          top: -90 + Math.sin(frame * 0.03) * 16,
          right: -70 + Math.cos(frame * 0.025) * 16,
          width: 340,
          height: 340,
          borderRadius: 64,
          border: `1.5px solid ${border}`,
          transform: `rotate(${12 + frame * 0.08}deg)`,
          pointerEvents: "none",
          opacity: 0.75,
        }}
      />
      <div
        style={{
          position: "absolute",
          bottom: -110 + Math.cos(frame * 0.026) * 14,
          left: -90 + Math.sin(frame * 0.02) * 14,
          width: 280,
          height: 280,
          borderRadius: 54,
          border: `1.5px solid ${border}`,
          transform: `rotate(${-18 - frame * 0.07}deg)`,
          pointerEvents: "none",
          opacity: 0.7,
        }}
      />
      {children}
    </AbsoluteFill>
  );
};
