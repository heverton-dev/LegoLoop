import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme, Highlight} from "./theme";

export interface Cards3DProps {
  brand: BrandTheme;
  prefix: string;
  highlight: string;
  durationFrames?: number;
}

/**
 * Cards3DScene v2
 * Evoluído por legoloop-motion-audit:
 * - Specular sheen animado cruzando os cartões de vidro em 3D
 * - Ripple duplo no clique da pill + parallax diferencial por profundidade Z
 * - Headline central em masked reveal com spring calibrado
 */
export const Cards3DScene: React.FC<Cards3DProps> = ({brand, prefix, highlight, durationFrames = 180}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const enter = spring({frame, fps, config: {mass: 0.9, damping: 16, stiffness: 130}});
  const exit = interpolate(frame, [durationFrames - 15, durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const dolly = interpolate(frame, [0, durationFrames], [0.97, 1.07]);
  const pctCount = Math.round(interpolate(frame, [15, 130], [0, 100], {extrapolateLeft: "clamp", extrapolateRight: "clamp"}));
  const cursorP = spring({frame: Math.max(0, frame - 22), fps, config: {damping: 16, stiffness: 110}});
  const cursorX = interpolate(cursorP, [0, 1], [440, 290]);
  const cursorY = interpolate(cursorP, [0, 1], [360, 235]);
  const clickFrame = 78;
  const clicked = frame >= clickFrame && frame <= clickFrame + 10;
  const ripple = interpolate(frame, [clickFrame, clickFrame + 24], [0, 1], {extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const sheenPos = interpolate(frame, [0, durationFrames], [-40, 150]);
  const titleSpring = spring({frame: Math.max(0, frame - 10), fps, config: {mass: 0.7, damping: 15, stiffness: 150}});

  const cards = [
    {x: 160, y: 150, w: 410, h: 220, z: 0, blur: 0, title: "● PILL BUTTON", type: "pill"},
    {x: 1240, y: 120, w: 460, h: 230, z: 0, blur: 0, title: "● TIMELINE", type: "timeline"},
    {x: 690, y: 210, w: 420, h: 240, z: 10, blur: 0, title: "● RENDER ENGINE", type: "meter"},
    {x: 110, y: 690, w: 380, h: 210, z: 45, blur: 7, title: "● AUDIO 48 kHz", type: "bars"},
    {x: 1350, y: 670, w: 420, h: 220, z: 45, blur: 8, title: "● BRAND TOKENS", type: "bars"},
    {x: 680, y: 740, w: 460, h: 200, z: 20, blur: 0, title: "● PERFORMANCE", type: "bars"},
  ];

  return (
    <AbsoluteFill style={{perspective: 1200, opacity: enter * exit, transform: `scale(${dolly})`}}>
      {cards.map((c, idx) => {
        const s = spring({frame: Math.max(0, frame - idx * 5), fps, config: {mass: 0.85, damping: 15, stiffness: 140}});
        const depthFactor = 1 + c.z * 0.015;
        const floatY = Math.sin(frame / 16 + idx * 1.3) * 10 * depthFactor;
        const tiltY = (idx % 2 === 0 ? 5.5 : -5.5) + Math.sin(frame / 30 + idx) * 1.4;
        return (
          <div
            key={idx}
            style={{
              position: "absolute",
              left: c.x,
              top: c.y,
              width: c.w,
              height: c.h,
              borderRadius: 22,
              background: brand.panel,
              border: `1.5px solid ${brand.accent}55`,
              boxShadow: `0 24px 60px rgba(0,0,0,0.55), inset 0 1px 0 rgba(255,255,255,0.08)`,
              padding: 24,
              overflow: "hidden",
              transform: `translate3d(0, ${floatY + interpolate(s, [0, 1], [48, 0])}px, ${c.z}px) rotateY(${tiltY}deg)`,
              filter: c.blur ? `blur(${c.blur}px)` : undefined,
              opacity: s,
            }}
          >
            {/* Specular sheen dinâmico */}
            <div
              style={{
                position: "absolute",
                inset: 0,
                background: `linear-gradient(120deg, transparent ${sheenPos - 20}%, rgba(255,255,255,0.09) ${sheenPos}%, transparent ${sheenPos + 20}%)`,
                pointerEvents: "none",
              }}
            />
            <div style={{fontFamily: "monospace", fontSize: 16, color: brand.accent, letterSpacing: "0.1em"}}>{c.title}</div>
            {c.type === "pill" && (
              <div style={{position: "relative", marginTop: 48}}>
                <div
                  style={{
                    width: 190,
                    height: 58,
                    borderRadius: 999,
                    background: `linear-gradient(90deg, ${brand.accent}, ${brand.accent2})`,
                    boxShadow: `0 0 ${clicked ? 42 : 26}px ${brand.accent}88`,
                    transform: clicked ? "scale(0.91)" : "scale(1)",
                  }}
                />
                {ripple > 0 && ripple < 1 && (
                  <div
                    style={{
                      position: "absolute",
                      left: 95,
                      top: 29,
                      width: 24 + ripple * 110,
                      height: 24 + ripple * 110,
                      borderRadius: 999,
                      border: `2.5px solid ${brand.accent2}`,
                      transform: "translate(-50%, -50%)",
                      opacity: 1 - ripple,
                    }}
                  />
                )}
              </div>
            )}
            {c.type === "timeline" && (
              <div style={{marginTop: 30, display: "flex", flexDirection: "column", gap: 16}}>
                <div style={{height: 28, width: `${interpolate(frame, [0, durationFrames], [30, 95])}%`, borderRadius: 8, background: `linear-gradient(90deg, ${brand.accent}, ${brand.accent2})`}} />
                <div style={{height: 22, width: "68%", borderRadius: 8, background: "#334155"}} />
                <div style={{height: 22, width: "52%", borderRadius: 8, background: "#1E293B"}} />
              </div>
            )}
            {c.type === "meter" && (
              <div style={{marginTop: 22, display: "flex", alignItems: "center", justifyContent: "space-between"}}>
                <div style={{fontSize: 64, fontWeight: 800, color: brand.text}}>{pctCount}%</div>
                <div style={{fontFamily: "monospace", fontSize: 20, color: brand.statusOk}}>● 30 FPS</div>
              </div>
            )}
            {c.type === "bars" && (
              <div style={{marginTop: 32, display: "flex", alignItems: "flex-end", gap: 14, height: 90}}>
                {[0.5, 0.9, 0.65, 1.0, 0.75, 0.85].map((bh, bi) => (
                  <div
                    key={bi}
                    style={{
                      flex: 1,
                      height: `${Math.round((bh * 0.7 + 0.3 * Math.abs(Math.sin(frame / 10 + bi))) * 100)}%`,
                      borderRadius: 6,
                      background: bi % 2 === 0 ? brand.accent : "#334155",
                    }}
                  />
                ))}
              </div>
            )}
          </div>
        );
      })}
      <svg
        width={34}
        height={34}
        viewBox="0 0 24 24"
        style={{
          position: "absolute",
          left: cursorX,
          top: cursorY,
          transform: clicked ? "scale(0.84)" : "scale(1)",
          filter: "drop-shadow(0 4px 10px rgba(0,0,0,0.8))",
        }}
      >
        <path d="M4 2 L20 12 L13 14 L10 21 Z" fill="#FFFFFF" stroke="#0F172A" strokeWidth="1.5" />
      </svg>
      <div style={{position: "absolute", top: "51%", width: "100%", textAlign: "center", overflow: "hidden"}}>
        <div
          style={{
            fontSize: 74,
            fontWeight: 800,
            textShadow: "0 12px 40px rgba(0,0,0,0.85)",
            transform: `translateY(${interpolate(titleSpring, [0, 1], [105, 0])}%)`,
          }}
        >
          {prefix} <Highlight brand={brand}>{highlight}</Highlight>
        </div>
      </div>
    </AbsoluteFill>
  );
};
