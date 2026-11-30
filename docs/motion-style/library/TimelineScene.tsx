import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme, Highlight} from "./theme";

export interface TimelineProps {
  brand: BrandTheme;
  prefix: string;
  highlight: string;
  startOffsetSec?: number;
  durationFrames?: number;
}

/**
 * TimelineScene v2
 * Evoluído por legoloop-motion-audit:
 * - Barras de waveform reagem com pulso de impacto no instante em que o playhead passa por elas
 * - Masked reveal no título + entrada progressiva da régua de precisão
 */
export const TimelineScene: React.FC<TimelineProps> = ({
  brand,
  prefix,
  highlight,
  startOffsetSec = 4.5,
  durationFrames = 165,
}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const enter = spring({frame, fps, config: {mass: 0.85, damping: 15, stiffness: 170}});
  const exit = interpolate(frame, [durationFrames - 15, durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const playheadPct = interpolate(frame, [8, durationFrames - 13], [4, 96], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const timeSec = (startOffsetSec + frame / fps).toFixed(2).padStart(5, "0");

  return (
    <AbsoluteFill style={{justifyContent: "center", alignItems: "center", opacity: enter * exit}}>
      <div style={{overflow: "hidden", marginBottom: 150}}>
        <div
          style={{
            fontSize: 82,
            fontWeight: 800,
            textAlign: "center",
            transform: `translateY(${interpolate(enter, [0, 1], [105, 0])}%)`,
          }}
        >
          {prefix} <Highlight brand={brand}>{highlight}</Highlight>
        </div>
      </div>

      <div
        style={{
          position: "absolute",
          bottom: 180,
          width: "80%",
          height: 120,
          borderBottom: `1.5px solid ${brand.accent}88`,
          display: "flex",
          alignItems: "flex-end",
          justifyContent: "space-between",
          transform: `scaleX(${enter})`,
        }}
      >
        {Array.from({length: 60}).map((_, i) => {
          const pct = (i / 60) * 100;
          const active = pct <= playheadPct;
          const dist = Math.abs(pct - playheadPct);
          const nearBoost = dist < 4 ? (1 - dist / 4) * 26 : 0;
          const isPeak = i === 12 || i === 26 || i === 38 || i === 49;
          const baseH = isPeak ? 82 : i % 4 === 0 ? 40 : 18;
          const h = baseH + nearBoost;
          return (
            <div
              key={i}
              style={{
                width: isPeak ? 6 : 3,
                height: h,
                borderRadius: 3,
                backgroundColor: active ? (isPeak || nearBoost > 10 ? brand.accent : "#CBD5E1") : "#1E293B",
                boxShadow: active && (isPeak || nearBoost > 10) ? `0 0 18px ${brand.accent}` : undefined,
              }}
            />
          );
        })}
        <div
          style={{
            position: "absolute",
            left: `${playheadPct}%`,
            bottom: 0,
            width: 3,
            height: 138,
            backgroundColor: brand.accent,
            boxShadow: `0 0 24px ${brand.accent}`,
          }}
        >
          <div
            style={{
              width: 14,
              height: 14,
              borderRadius: 99,
              backgroundColor: brand.accent,
              position: "absolute",
              top: -7,
              left: -5.5,
            }}
          />
        </div>
        <div style={{position: "absolute", right: 0, top: -38, fontFamily: "monospace", fontSize: 24, color: brand.accent}}>
          00:{timeSec}
        </div>
        <div style={{position: "absolute", left: "20%", bottom: -40, fontFamily: "monospace", fontSize: 20, color: brand.accent}}>
          00:05.80
        </div>
        <div style={{position: "absolute", left: "62%", bottom: -40, fontFamily: "monospace", fontSize: 20, color: brand.accent}}>
          00:08.15
        </div>
      </div>
    </AbsoluteFill>
  );
};
