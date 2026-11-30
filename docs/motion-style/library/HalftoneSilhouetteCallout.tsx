import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface HalftoneSilhouetteCalloutProps {
  brand: BrandTheme;
  questionTop?: string;
  questionHighlight?: string;
  bottomBlurWord?: string;
  durationFrames?: number;
}

/**
 * HalftoneSilhouetteCallout v2
 * Evoluído por legoloop-motion-audit:
 * - Staging em 3 batidas: silhueta halftone -> balão circular com overshoot -> foco nítido (12px -> 0px) no diagnóstico
 * - Saída suave em durationFrames
 */
export const HalftoneSilhouetteCallout: React.FC<HalftoneSilhouetteCalloutProps> = ({
  brand,
  questionTop = "Mas sua entrega",
  questionHighlight = "ainda trava?",
  bottomBlurWord = "ainda manual",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;

  const suitEnter = spring({frame, fps, config: {mass: 0.9, damping: 14, stiffness: 135}});
  const circleEnter = spring({frame: Math.max(0, frame - 8), fps, config: {mass: 0.75, damping: 11, stiffness: 165}});
  const diagEnter = spring({frame: Math.max(0, frame - 16), fps, config: {damping: 15, stiffness: 145}});
  const blurAmount = interpolate(frame, [14, 34], [14, 0], {extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const cx = isWide ? 560 : 540;
  const cy = isWide ? 350 : 560;
  const radius = isWide ? 210 : 265;

  return (
    <AbsoluteFill style={{backgroundColor: brand.bg, fontFamily: brand.font, overflow: "hidden", opacity: exit}}>
      <div
        style={{
          position: "absolute",
          inset: 0,
          background: `radial-gradient(circle at ${isWide ? "30% 45%" : "50% 44%"}, ${brand.accent}28 0%, transparent 58%)`,
        }}
      />

      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        <defs>
          <pattern id="halftoneSuitV2" width="18" height="18" patternUnits="userSpaceOnUse">
            <circle cx="9" cy="9" r="3.4" fill="#FFFFFF" fillOpacity="0.88" />
          </pattern>
          <pattern id="halftoneTieV2" width="14" height="14" patternUnits="userSpaceOnUse">
            <circle cx="7" cy="7" r="4.2" fill={brand.accent} />
          </pattern>
          <filter id="circleGlowV2" x="-30%" y="-30%" width="160%" height="160%">
            <feDropShadow dx="0" dy="0" stdDeviation="32" floodColor={brand.accent2} floodOpacity="0.35" />
          </filter>
        </defs>

        <g
          transform={
            isWide
              ? `translate(20, ${interpolate(suitEnter, [0, 1], [110, 0])}) scale(0.78) translate(160, -140)`
              : `translate(0, ${interpolate(suitEnter, [0, 1], [110, 0])})`
          }
          opacity={suitEnter}
        >
          <path
            d="M 190 1560 L 240 990 C 260 885 350 835 450 820 L 630 820 C 730 835 820 885 840 990 L 890 1560 Z"
            fill="url(#halftoneSuitV2)"
          />
          <polygon points="440,815 640,815 540,1135" fill="#F4F8F6" />
          <polygon points="518,840 562,840 578,1075 540,1130 502,1075" fill="url(#halftoneTieV2)" />
          <rect x="235" y="1145" width="325" height="115" rx="54" transform="rotate(14 390 1200)" fill={brand.bg} stroke="#FFFFFF" strokeWidth="3" strokeDasharray="8 8" />
          <rect x="520" y="1145" width="325" height="115" rx="54" transform="rotate(-14 680 1200)" fill={brand.bg} stroke={brand.accent2} strokeWidth="3" strokeDasharray="8 8" />
        </g>

        <g transform={`translate(${cx}, ${cy}) scale(${interpolate(circleEnter, [0, 1], [0.65, 1])})`} filter="url(#circleGlowV2)" opacity={circleEnter}>
          <circle cx="0" cy="0" r={radius} fill="#F4F8F6" />
        </g>
      </svg>

      {isWide ? (
        <>
          <div
            style={{
              position: "absolute",
              top: 260,
              left: 365,
              width: 390,
              textAlign: "center",
              transform: `scale(${interpolate(circleEnter, [0, 1], [0.65, 1])})`,
              opacity: circleEnter,
            }}
          >
            <div style={{fontSize: 46, fontWeight: 700, color: brand.bg, letterSpacing: "-0.03em", lineHeight: 1.06}}>
              {questionTop}
            </div>
            <div style={{fontSize: 60, fontWeight: 900, color: brand.accent, letterSpacing: "-0.04em", lineHeight: 1.04, marginTop: 6}}>
              {questionHighlight}
            </div>
          </div>

          <div
            style={{
              position: "absolute",
              left: 960,
              right: 120,
              top: 340,
              opacity: diagEnter,
              transform: `translateX(${interpolate(diagEnter, [0, 1], [32, 0])}px)`,
            }}
          >
            <div style={{fontFamily: "monospace", fontSize: 22, letterSpacing: "0.24em", color: brand.accent2, marginBottom: 22}}>
              ● DIAGNÓSTICO DE GARGALO
            </div>
            <div
              style={{
                fontSize: 112,
                fontWeight: 900,
                color: "#FFFFFF",
                letterSpacing: "-0.03em",
                lineHeight: 1.02,
                filter: `blur(${blurAmount}px)`,
              }}
            >
              {bottomBlurWord}
            </div>
            <div style={{marginTop: 24, height: 6, width: `${diagEnter * 340}px`, borderRadius: 99, background: `linear-gradient(90deg, ${brand.accent}, transparent)`}} />
          </div>
        </>
      ) : (
        <>
          <div
            style={{
              position: "absolute",
              top: 430,
              left: 280,
              width: 520,
              textAlign: "center",
              transform: `scale(${interpolate(circleEnter, [0, 1], [0.65, 1])})`,
              opacity: circleEnter,
            }}
          >
            <div style={{fontSize: 66, fontWeight: 700, color: brand.bg, letterSpacing: "-0.03em", lineHeight: 1.05}}>
              {questionTop}
            </div>
            <div style={{fontSize: 82, fontWeight: 900, color: brand.accent, letterSpacing: "-0.04em", lineHeight: 1.04, marginTop: 6}}>
              {questionHighlight}
            </div>
          </div>

          <div
            style={{
              position: "absolute",
              bottom: 245,
              left: 110,
              fontSize: 92,
              fontWeight: 800,
              color: "#FFFFFF",
              letterSpacing: "-0.03em",
              filter: `blur(${blurAmount}px)`,
              opacity: diagEnter,
            }}
          >
            {bottomBlurWord}
          </div>
        </>
      )}

      <div
        style={{
          position: "absolute",
          top: isWide ? 54 : 90,
          left: 0,
          right: 0,
          textAlign: "center",
          fontFamily: "monospace",
          fontSize: 20,
          letterSpacing: "0.24em",
          color: brand.accent2,
          opacity: suitEnter * 0.75,
        }}
      >
        {brand.badge}
      </div>
    </AbsoluteFill>
  );
};
