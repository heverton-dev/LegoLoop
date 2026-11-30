import React from "react";
import {AbsoluteFill, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface SocialProfileCardProps {
  brand: BrandTheme;
  roleTitle?: string;
  bioLines?: string[];
  notifications?: string;
  stats?: {label: string; value: string}[];
  durationFrames?: number;
}

/**
 * SocialProfileCard v2
 * Evoluído por legoloop-motion-audit:
 * - Avatar usa logo oficial nativo (brand.logoPath) ou iniciais reais de brand.brandName
 * - Anel orbital giratório ao redor do avatar + pill flutuante + specular sheen no cartão
 * - Stagger em cascata nos stats e nas linhas da bio + saída suave
 */
export const SocialProfileCard: React.FC<SocialProfileCardProps> = ({
  brand,
  roleTitle = "Arquitetura de Processos · Motion",
  bioLines = [
    "Orquestração determinística com gates mecânicos",
    "Especialista em Remotion + áudio WAV 48 kHz",
    "Chame no comando para ativar seu estilo",
  ],
  notifications = "9+",
  stats = [
    {value: "48", label: "processos"},
    {value: "100%", label: "gates ok"},
    {value: "48kHz", label: "áudio WAV"},
  ],
  durationFrames = 150,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;
  const enter = spring({frame, fps, config: {mass: 0.85, damping: 14, stiffness: 140}});
  const exit = interpolate(frame, [Math.max(1, durationFrames - 12), durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const badgePulse = interpolate(Math.sin(frame * 0.22), [-1, 1], [0.94, 1.09]);
  const pillFloat = Math.sin(frame * 0.14) * 4;
  const sheen = interpolate(frame, [8, durationFrames - 8], [-35, 145]);
  const initials = brand.brandName.slice(0, 2).toUpperCase();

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
          width: isWide ? 1280 : 900,
          height: isWide ? 680 : 620,
          borderRadius: "50%",
          background: `radial-gradient(circle, ${brand.accent}33 0%, transparent 70%)`,
          filter: "blur(50px)",
        }}
      />

      <div
        style={{
          width: isWide ? 1140 : 920,
          backgroundColor: "#0B1D18",
          borderRadius: 42,
          padding: isWide ? "52px 64px 58px" : "46px 48px 54px",
          boxSizing: "border-box",
          border: `2px solid ${brand.accent}44`,
          boxShadow: `0 36px 90px rgba(0,0,0,0.65), 0 0 40px ${brand.accent}22`,
          transform: `scale(${interpolate(enter, [0, 1], [0.88, 1])}) translateY(${interpolate(enter, [0, 1], [35, 0])}px)`,
          position: "relative",
          overflow: "hidden",
        }}
      >
        <div
          style={{
            position: "absolute",
            inset: 0,
            background: `linear-gradient(120deg, transparent ${sheen - 18}%, rgba(255,255,255,0.07) ${sheen}%, transparent ${sheen + 18}%)`,
            pointerEvents: "none",
          }}
        />

        <div style={{display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 44}}>
          <div style={{display: "flex", alignItems: "center", gap: 14}}>
            <span style={{fontSize: 42, fontWeight: 800, color: brand.text, letterSpacing: "-0.02em"}}>
              {brand.handle.replace("@", "")}
            </span>
            <span style={{fontSize: 24, color: brand.accent2}}>▾</span>
          </div>

          <div style={{display: "flex", alignItems: "center", gap: 26}}>
            <div style={{position: "relative"}}>
              <div
                style={{
                  width: 48,
                  height: 48,
                  borderRadius: "50%",
                  border: `3px solid ${brand.text}`,
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  color: brand.text,
                  fontWeight: 900,
                  fontSize: 24,
                }}
              >
                @
              </div>
              <div
                style={{
                  position: "absolute",
                  top: -12,
                  right: -16,
                  backgroundColor: brand.accent,
                  color: brand.bg,
                  fontWeight: 900,
                  fontSize: 20,
                  padding: "4px 10px",
                  borderRadius: 999,
                  transform: `scale(${badgePulse})`,
                  boxShadow: `0 0 18px ${brand.accent}`,
                }}
              >
                {notifications}
              </div>
            </div>
            <div
              style={{
                width: 46,
                height: 46,
                borderRadius: 12,
                border: `3px solid ${brand.text}`,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                color: brand.text,
                fontSize: 30,
                fontWeight: 700,
              }}
            >
              +
            </div>
          </div>
        </div>

        <div style={{display: "flex", alignItems: "center", gap: 48, marginBottom: 38}}>
          <div style={{position: "relative"}}>
            <div
              style={{
                position: "absolute",
                top: -28 + pillFloat,
                left: 14,
                backgroundColor: "#14352B",
                color: brand.accent2,
                fontSize: 18,
                fontWeight: 700,
                padding: "8px 16px",
                borderRadius: 18,
                border: `1px solid ${brand.accent}55`,
                whiteSpace: "nowrap",
                zIndex: 2,
              }}
            >
              Estilo ativo
            </div>
            <div
              style={{
                width: 172,
                height: 172,
                borderRadius: "50%",
                background: `linear-gradient(135deg, ${brand.bg}, #11382C)`,
                border: `4px solid ${brand.accent}`,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                fontSize: 52,
                fontWeight: 900,
                color: brand.accent2,
                boxShadow: `0 0 32px ${brand.accent}44`,
                overflow: "hidden",
              }}
            >
              {brand.logoPath ? (
                <Img src={staticFile(brand.logoPath)} style={{width: 112, height: 112, objectFit: "contain"}} />
              ) : (
                initials
              )}
            </div>
          </div>

          <div style={{flex: 1}}>
            <div style={{fontSize: 34, fontWeight: 800, color: brand.text, marginBottom: 20}}>
              {brand.brandName} | {roleTitle}
            </div>
            <div style={{display: "flex", justifyContent: "space-between", paddingRight: 28}}>
              {stats.map((s, idx) => {
                const ss = spring({frame: Math.max(0, frame - 10 - idx * 5), fps, config: {damping: 15, stiffness: 160}});
                return (
                  <div key={idx} style={{transform: `translateY(${interpolate(ss, [0, 1], [20, 0])}px)`, opacity: ss}}>
                    <div style={{fontSize: 40, fontWeight: 900, color: brand.text}}>{s.value}</div>
                    <div style={{fontSize: 22, color: brand.muted, marginTop: 2}}>{s.label}</div>
                  </div>
                );
              })}
            </div>
          </div>
        </div>

        <div style={{fontSize: 26, fontWeight: 700, color: brand.accent2, marginBottom: 10}}>{brand.tagline}</div>
        {bioLines.map((line, idx) => {
          const ls = spring({frame: Math.max(0, frame - 18 - idx * 5), fps, config: {damping: 16, stiffness: 150}});
          return (
            <div
              key={idx}
              style={{
                fontSize: 26,
                color: "#E2E8F0",
                lineHeight: 1.44,
                transform: `translateY(${interpolate(ls, [0, 1], [16, 0])}px)`,
                opacity: ls,
              }}
            >
              {line}
            </div>
          );
        })}
      </div>
    </AbsoluteFill>
  );
};
