import React from "react";
import {AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme, Highlight} from "./theme";

export interface TerminalKPIProps {
  brand: BrandTheme;
  command: string;
  successLine: string;
  kpis: {label: string; value: string}[];
  durationFrames?: number;
}

/**
 * TerminalKPIScene v2
 * Evoluído por legoloop-motion-audit:
 * - Specular sheen na janela do terminal + barra de progresso animada antes da confirmação ✓
 * - Entrada com spring na linha de sucesso e stagger refinado nos 3 cards de KPI
 */
export const TerminalKPIScene: React.FC<TerminalKPIProps> = ({
  brand,
  command,
  successLine,
  kpis,
  durationFrames = 180,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;
  const isTall = height >= 1600;
  const enter = spring({frame, fps, config: {mass: 0.85, damping: 15, stiffness: 150}});
  const exit = interpolate(frame, [durationFrames - 15, durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const shownChars = Math.min(command.length, Math.floor(frame * 1.2));
  const execProgress = interpolate(frame, [46, 68], [0, 100], {extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const okSpring = spring({frame: Math.max(0, frame - 68), fps, config: {damping: 15, stiffness: 170}});
  const sheen = interpolate(frame, [8, durationFrames - 8], [-35, 145]);

  return (
    <AbsoluteFill style={{justifyContent: "center", alignItems: "center", gap: isWide ? 46 : isTall ? 36 : 24, padding: isTall ? "0 48px" : "0 24px", opacity: enter * exit}}>
      <div
        style={{
          width: isWide ? "76%" : "100%",
          borderRadius: 22,
          background: brand.panel,
          border: `1.5px solid ${brand.accent}55`,
          padding: isWide ? "28px 36px" : isTall ? "32px 36px" : "20px 24px",
          boxShadow: `0 24px 60px rgba(0,0,0,0.5), 0 0 32px ${brand.accent}18`,
          position: "relative",
          overflow: "hidden",
        }}
      >
        <div
          style={{
            position: "absolute",
            inset: 0,
            background: `linear-gradient(115deg, transparent ${sheen - 18}%, rgba(255,255,255,0.06) ${sheen}%, transparent ${sheen + 18}%)`,
            pointerEvents: "none",
          }}
        />
        <div style={{display: "flex", gap: 10, marginBottom: isWide ? 22 : 14}}>
          <div style={{width: 14, height: 14, borderRadius: 99, background: "#EF4444"}} />
          <div style={{width: 14, height: 14, borderRadius: 99, background: brand.accent}} />
          <div style={{width: 14, height: 14, borderRadius: 99, background: brand.statusOk}} />
        </div>
        <div style={{fontFamily: "monospace", fontSize: isWide ? 30 : isTall ? 24 : 20, color: brand.text, wordBreak: "break-all"}}>
          <span style={{color: brand.accent}}>$ </span>
          {command.slice(0, shownChars)}
          <span style={{opacity: Math.floor(frame / 10) % 2 === 0 ? 1 : 0, color: brand.accent}}>▌</span>
        </div>

        {/* Barra de execução rápida entre a digitação e o ✓ */}
        {frame > 46 && frame < 72 && (
          <div style={{marginTop: 18, height: 6, width: "100%", borderRadius: 99, background: "#1E293B", overflow: "hidden"}}>
            <div style={{height: "100%", width: `${execProgress}%`, background: `linear-gradient(90deg, ${brand.accent}, ${brand.accent2})`}} />
          </div>
        )}

        {frame >= 68 && (
          <div
            style={{
              fontFamily: "monospace",
              fontSize: isWide ? 24 : isTall ? 18 : 16,
              color: brand.statusOk,
              marginTop: 18,
              transform: `translateY(${interpolate(okSpring, [0, 1], [12, 0])}px)`,
              opacity: okSpring,
            }}
          >
            ✓ {successLine}
          </div>
        )}
      </div>

      <div style={{display: "flex", gap: isWide ? 36 : isTall ? 20 : 14, width: isWide ? "76%" : "100%"}}>
        {kpis.map((k, ki) => {
          const ks = spring({frame: Math.max(0, frame - 22 - ki * 10), fps, config: {mass: 0.8, damping: 14, stiffness: 150}});
          return (
            <div
              key={ki}
              style={{
                flex: 1,
                borderRadius: 20,
                background: brand.panel,
                border: `1.5px solid ${brand.accent}44`,
                boxShadow: `0 18px 45px rgba(0,0,0,0.45)`,
                padding: isWide ? 32 : isTall ? 24 : 18,
                textAlign: "center",
                transform: `scale(${interpolate(ks, [0, 1], [0.85, 1])}) translateY(${interpolate(ks, [0, 1], [24, 0])}px)`,
                opacity: ks,
              }}
            >
              <div style={{fontFamily: "monospace", fontSize: isWide ? 18 : isTall ? 14 : 12, color: brand.muted, letterSpacing: "0.12em"}}>{k.label}</div>
              <div style={{fontSize: isWide ? 64 : isTall ? 46 : 38, fontWeight: 800, marginTop: 8}}>
                <Highlight brand={brand}>{k.value}</Highlight>
              </div>
            </div>
          );
        })}
      </div>
    </AbsoluteFill>
  );
};
