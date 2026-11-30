import React from "react";
import {AbsoluteFill, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme, Highlight} from "./theme";

export interface OutroLogoProps {
  brand: BrandTheme;
  prefix: string;
  highlight: string;
  durationFrames?: number;
}

/**
 * OutroLogoScene v2
 * Evoluído por legoloop-motion-audit:
 * - Staging em 4 tempos: logo grande nativo -> pill -> headline em masked reveal -> card URL com specular sheen
 * - Preserva 100% as cores nativas do logo oficial (regra palco_marca x identidade_nativa)
 */
export const OutroLogoScene: React.FC<OutroLogoProps> = ({brand, prefix, highlight, durationFrames = 180}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const logoSpring = spring({frame, fps, config: {mass: 0.85, damping: 14, stiffness: 145}});
  const badgeSpring = spring({frame: Math.max(0, frame - 8), fps, config: {damping: 15, stiffness: 160}});
  const titleSpring = spring({frame: Math.max(0, frame - 14), fps, config: {mass: 0.8, damping: 15, stiffness: 150}});
  const urlSpring = spring({frame: Math.max(0, frame - 22), fps, config: {damping: 14, stiffness: 150}});
  const sheen = interpolate(frame, [20, durationFrames - 10], [-35, 145]);
  const exit = interpolate(frame, [durationFrames - 20, durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <AbsoluteFill style={{justifyContent: "center", alignItems: "center", gap: 28, opacity: exit}}>
      {brand.logoPath ? (
        <div
          style={{
            padding: 22,
            borderRadius: 36,
            background: brand.panel,
            border: `2px solid ${brand.accent}77`,
            boxShadow: `0 24px 70px rgba(0,0,0,0.6), 0 0 56px ${brand.accent}55`,
            transform: `scale(${interpolate(logoSpring, [0, 1], [0.72, 1])})`,
            opacity: logoSpring,
          }}
        >
          <Img src={staticFile(brand.logoPath)} style={{height: 156, width: 156, objectFit: "contain", display: "block"}} />
        </div>
      ) : (
        <div
          style={{
            width: 148,
            height: 148,
            borderRadius: 34,
            background: `linear-gradient(135deg, ${brand.accent}, ${brand.accent2})`,
            display: "flex",
            justifyContent: "center",
            alignItems: "center",
            fontSize: 64,
            fontWeight: 900,
            color: brand.bg,
            boxShadow: `0 0 48px ${brand.accent}77`,
            transform: `scale(${interpolate(logoSpring, [0, 1], [0.72, 1])})`,
            opacity: logoSpring,
          }}
        >
          {brand.brandName.slice(0, 2).toUpperCase()}
        </div>
      )}

      <div
        style={{
          padding: "12px 34px",
          borderRadius: 999,
          border: `1.5px solid ${brand.accent}`,
          background: `${brand.accent}1A`,
          color: brand.accent,
          fontFamily: "monospace",
          fontSize: 22,
          letterSpacing: "0.14em",
          opacity: badgeSpring,
          transform: `translateY(${interpolate(badgeSpring, [0, 1], [14, 0])}px)`,
        }}
      >
        {brand.badge}
      </div>

      <div style={{overflow: "hidden", maxWidth: "82%"}}>
        <div
          style={{
            fontSize: 78,
            fontWeight: 800,
            textAlign: "center",
            lineHeight: 1.1,
            transform: `translateY(${interpolate(titleSpring, [0, 1], [105, 0])}%)`,
          }}
        >
          {prefix} <Highlight brand={brand}>{highlight}</Highlight>
        </div>
      </div>

      <div
        style={{
          padding: "16px 42px",
          borderRadius: 16,
          background: brand.panel,
          border: `1.5px solid ${brand.accent}88`,
          boxShadow: `0 0 32px ${brand.accent}33`,
          fontSize: 38,
          fontWeight: 700,
          color: brand.accent,
          fontFamily: "monospace",
          letterSpacing: "0.04em",
          transform: `scale(${interpolate(urlSpring, [0, 1], [0.88, 1])})`,
          opacity: urlSpring,
          position: "relative",
          overflow: "hidden",
        }}
      >
        <div
          style={{
            position: "absolute",
            inset: 0,
            background: `linear-gradient(120deg, transparent ${sheen - 20}%, rgba(255,255,255,0.14) ${sheen}%, transparent ${sheen + 20}%)`,
            pointerEvents: "none",
          }}
        />
        {brand.handle}
      </div>

      <div style={{fontSize: 24, color: brand.muted, fontFamily: "monospace", opacity: urlSpring}}>
        {brand.brandName} · {brand.tagline}
      </div>
    </AbsoluteFill>
  );
};
