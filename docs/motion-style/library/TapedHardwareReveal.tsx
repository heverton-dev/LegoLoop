import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface TapedHardwareRevealProps {
  brand: BrandTheme;
  topText?: string;
  accentText?: string;
  ctaHint?: string;
  durationFrames?: number;
}

/**
 * TapedHardwareReveal v2
 * Evoluído por legoloop-motion-audit:
 * - Teclas mecânicas animadas sendo pressionadas ao vivo em sequência (afundamento + brilho brand.accent)
 * - Masked reveal no texto editorial + fita adesiva colando com spring atrasado + saída suave
 */
export const TapedHardwareReveal: React.FC<TapedHardwareRevealProps> = ({
  brand,
  topText = "Seu fluxo trabalha",
  accentText = "no limite",
  ctaHint = "Ative o processo para escalar",
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;

  const kbEnter = spring({frame, fps, config: {mass: 0.9, damping: 14, stiffness: 135}});
  const textSpring = spring({frame: Math.max(0, frame - 6), fps, config: {mass: 0.75, damping: 15, stiffness: 155}});
  const tapeSpring = spring({frame: Math.max(0, frame - 14), fps, config: {damping: 13, stiffness: 170}});
  const ctaSpring = spring({frame: Math.max(0, frame - 20), fps, config: {damping: 14, stiffness: 160}});
  const kbY = interpolate(kbEnter, [0, 1], [210, 0]);
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const rows = [
    ["ESC", "F1", "F2", "F3", "F4", "F5", "F6", "F7"],
    ["1", "2", "3", "4", "5", "6", "7", "8"],
    ["TAB", "Q", "W", "E", "R", "T", "Y", "U"],
    ["CAPS", "A", "S", "D", "F", "G", "H", "J"],
    ["SHIFT", "Z", "X", "C", "V", "B", "N", "M"],
  ];

  // Sequência de teclas pressionadas ao vivo
  const typingSeq = ["0-0", "2-3", "2-4", "3-3", "3-5", "4-2"];
  const activeKeyId = typingSeq[Math.floor(frame / 16) % typingSeq.length];

  return (
    <AbsoluteFill style={{backgroundColor: "#F4F8F6", fontFamily: brand.font, overflow: "hidden", opacity: exit}}>
      <div
        style={{
          position: "absolute",
          top: isWide ? 72 : 230,
          left: isWide ? 96 : 0,
          right: isWide ? "auto" : 0,
          display: "flex",
          justifyContent: isWide ? "flex-start" : "center",
          alignItems: "center",
          gap: 16,
          fontFamily: "monospace",
          fontSize: 19,
          fontWeight: 700,
          letterSpacing: "0.18em",
          color: brand.bg,
          opacity: kbEnter * 0.65,
        }}
      >
        <span style={{border: `2px solid ${brand.bg}`, padding: "3px 9px", borderRadius: 6}}>HD</span>
        <span>{brand.badge}</span>
      </div>

      <div
        style={{
          position: "absolute",
          top: isWide ? 250 : 660,
          left: isWide ? 96 : 70,
          right: isWide ? 960 : 70,
          textAlign: isWide ? "left" : "center",
        }}
      >
        <div style={{overflow: "hidden"}}>
          <div
            style={{
              fontSize: isWide ? 74 : 66,
              fontWeight: 600,
              color: brand.bg,
              letterSpacing: "-0.03em",
              lineHeight: 1.08,
              transform: `translateY(${interpolate(textSpring, [0, 1], [105, 0])}%)`,
            }}
          >
            {topText}
          </div>
        </div>
        <div style={{overflow: "hidden", marginTop: 8}}>
          <div
            style={{
              fontSize: isWide ? 116 : 112,
              fontWeight: 900,
              color: brand.accent,
              letterSpacing: "-0.04em",
              lineHeight: 1.0,
              textShadow: `0 0 28px ${brand.accent}44`,
              transform: `translateY(${interpolate(textSpring, [0, 1], [105, 0])}%)`,
            }}
          >
            {accentText}
          </div>
        </div>
        <div
          style={{
            marginTop: 38,
            display: "inline-block",
            backgroundColor: brand.bg,
            color: brand.accent2,
            fontFamily: "monospace",
            fontSize: 22,
            fontWeight: 700,
            letterSpacing: "0.14em",
            padding: "14px 28px",
            borderRadius: 999,
            transform: `translateY(${interpolate(ctaSpring, [0, 1], [20, 0])}px)`,
            opacity: ctaSpring,
          }}
        >
          {ctaHint.toUpperCase()}
        </div>
      </div>

      <div
        style={{
          position: "absolute",
          bottom: isWide ? -60 : -70,
          left: isWide ? 940 : 110,
          width: isWide ? 1040 : 1020,
          transform: `translateY(${kbY}px) rotate(-12deg)`,
        }}
      >
        <div
          style={{
            backgroundColor: "#0B1915",
            borderRadius: 34,
            padding: "34px 36px 46px",
            boxShadow: "0 34px 70px rgba(4, 16, 13, 0.36)",
            border: "3px solid #1D352D",
          }}
        >
          <div style={{display: "flex", flexDirection: "column", gap: 16}}>
            {rows.map((row, rIdx) => (
              <div key={rIdx} style={{display: "flex", gap: 14}}>
                {row.map((keyLabel, kIdx) => {
                  const keyId = `${rIdx}-${kIdx}`;
                  const isPressed = keyId === activeKeyId;
                  const isAccentKey = isPressed || (rIdx === 0 && kIdx === 0) || (rIdx === 2 && kIdx === 3);
                  return (
                    <div
                      key={kIdx}
                      style={{
                        flex: kIdx === 0 && rIdx >= 2 ? 1.45 : 1,
                        height: 82,
                        borderRadius: 12,
                        backgroundColor: isAccentKey ? brand.accent : "#172923",
                        borderBottom: `${isPressed ? 2 : 6}px solid ${isAccentKey ? "#047857" : "#07100D"}`,
                        transform: isPressed ? "translateY(4px)" : "translateY(0px)",
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "center",
                        color: isAccentKey ? brand.bg : "#E2E8F0",
                        fontFamily: "monospace",
                        fontSize: 22,
                        fontWeight: 800,
                        boxShadow: isPressed ? `0 0 28px ${brand.accent}` : isAccentKey ? `0 0 18px ${brand.accent}77` : "none",
                      }}
                    >
                      {keyLabel}
                    </div>
                  );
                })}
              </div>
            ))}
          </div>
        </div>

        <div
          style={{
            position: "absolute",
            left: -46,
            bottom: 150,
            width: 240,
            height: 62,
            backgroundColor: "rgba(218, 198, 152, 0.88)",
            transform: `rotate(-42deg) scale(${interpolate(tapeSpring, [0, 1], [1.25, 1])})`,
            opacity: tapeSpring,
            boxShadow: "0 6px 16px rgba(4, 16, 13, 0.22)",
            borderLeft: "4px dashed rgba(120, 100, 60, 0.35)",
            borderRight: "4px dashed rgba(120, 100, 60, 0.35)",
          }}
        />
      </div>
    </AbsoluteFill>
  );
};
