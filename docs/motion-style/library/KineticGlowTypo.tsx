import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface KineticGlowTypoProps {
  brand: BrandTheme;
  leadText?: string;
  anchorWord?: string;
  subLead?: string;
  durationFrames?: number;
}

/**
 * KineticGlowTypo v2
 * Evoluído por legoloop-motion-audit (inspirado em remotion-kinetic-kit):
 * - Staging em 3 batidas: leadText (masked) -> anchorWord (spring de impacto + tracking breathing) -> subLead + filete
 * - Saída suave em durationFrames
 */
export const KineticGlowTypo: React.FC<KineticGlowTypoProps> = ({
  brand,
  leadText = "Porque código sem",
  anchorWord = "processo",
  subLead = "gera apenas retrabalho",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;

  const leadSpring = spring({frame, fps, config: {mass: 0.7, damping: 15, stiffness: 165}});
  const anchorSpring = spring({frame: Math.max(0, frame - 9), fps, config: {mass: 0.85, damping: 12, stiffness: 175}});
  const subSpring = spring({frame: Math.max(0, frame - 20), fps, config: {damping: 15, stiffness: 145}});
  const pulse = interpolate(Math.sin(frame * 0.18), [-1, 1], [0.9, 1.12]);
  const track = interpolate(frame, [10, durationFrames], [-0.045, -0.025], {extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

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
      <div
        style={{
          position: "absolute",
          width: isWide ? 1160 : 780,
          height: isWide ? 400 : 340,
          borderRadius: "50%",
          background: `radial-gradient(circle, ${brand.accent}55 0%, ${brand.accent2}16 48%, transparent 72%)`,
          filter: "blur(38px)",
          transform: `scale(${pulse * anchorSpring})`,
        }}
      />

      <div style={{textAlign: "center", padding: "0 70px"}}>
        <div style={{overflow: "hidden"}}>
          <div
            style={{
              fontSize: isWide ? 74 : 64,
              fontWeight: 600,
              color: brand.text,
              letterSpacing: "-0.02em",
              transform: `translateY(${interpolate(leadSpring, [0, 1], [105, 0])}%)`,
              opacity: leadSpring,
            }}
          >
            {leadText}
          </div>
        </div>

        <div
          style={{
            fontSize: isWide ? 168 : 126,
            fontWeight: 900,
            background: `linear-gradient(95deg, ${brand.accent}, ${brand.accent2})`,
            WebkitBackgroundClip: "text",
            WebkitTextFillColor: "transparent",
            filter: `drop-shadow(0 0 30px ${brand.accent}66)`,
            letterSpacing: `${track}em`,
            lineHeight: 1.0,
            marginTop: 8,
            transform: `scale(${interpolate(anchorSpring, [0, 1], [0.78, 1])})`,
            opacity: anchorSpring,
          }}
        >
          {anchorWord}
        </div>

        <div
          style={{
            margin: "22px auto 0",
            height: 4,
            width: `${subSpring * 260}px`,
            borderRadius: 99,
            background: `linear-gradient(90deg, transparent, ${brand.accent}, transparent)`,
          }}
        />

        <div
          style={{
            fontSize: isWide ? 42 : 36,
            fontWeight: 500,
            color: brand.muted,
            letterSpacing: "0.02em",
            marginTop: 22,
            transform: `translateY(${interpolate(subSpring, [0, 1], [20, 0])}px)`,
            opacity: subSpring,
          }}
        >
          {subLead}
        </div>
      </div>

      <div
        style={{
          position: "absolute",
          bottom: isWide ? 68 : 120,
          fontFamily: "monospace",
          fontSize: 20,
          letterSpacing: "0.26em",
          color: brand.accent,
          opacity: subSpring * 0.72,
        }}
      >
        {brand.handle.toUpperCase()} · {brand.tagline.toUpperCase()}
      </div>
    </AbsoluteFill>
  );
};
