import React from "react";
import {
  AbsoluteFill,
  Audio,
  Easing,
  Img,
  OffthreadVideo,
  Sequence,
  interpolate,
  spring,
  staticFile,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import { StudioAppsBlockIntro } from "../../../../../motion-style/library/StudioAppsBlockIntro";

const C = {
  bg: "#F8F9FA",
  panel: "#FFFFFF",
  subtle: "#F3F4F6",
  border: "#E4E4E7",
  ink: "#09090B",
  muted: "#3F3F46",
  accent: "#312E81",
  m1: "#96A0F8",
  m2: "#5EEAD4",
  m3: "#FCD34D",
  m4: "#FDA4AF",
  ok: "#10B981",
};

const DOMINIO = "studio-terminal.hevertonperes.org";

/** Logo oficial Studio Terminal vetorial (Assets/icon.svg) fiel ao original com borda fina */
const AppLogo: React.FC<{ size: number; radius?: number }> = ({ size, radius }) => (
  <div
    style={{
      width: size,
      height: size,
      borderRadius: radius ?? Math.round(size * 0.25),
      border: "1px solid #94A3B8",
      boxShadow: "0 10px 24px rgba(9,9,11,0.12)",
      overflow: "hidden",
      display: "flex",
      alignItems: "center",
      justifyContent: "center",
      background: "#E2E8F0",
      flexShrink: 0,
    }}
  >
    <svg viewBox="0 0 64 64" width={size} height={size}>
      <rect width="64" height="64" rx="16" fill="#E2E8F0" />
      <g fill="none" stroke="#18181B" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round">
        <rect x="12" y="14" width="40" height="36" rx="5" />
        <line x1="12" y1="23" x2="52" y2="23" />
        <line x1="23" y1="29" x2="23" y2="44" />
        <rect x="20.5" y="32" width="5" height="8" rx="1" />
        <line x1="32" y1="27" x2="32" y2="43" />
        <rect x="29.5" y="30" width="5" height="9" rx="1" />
        <line x1="41" y1="26" x2="41" y2="41" />
        <rect x="38.5" y="28" width="5" height="7" rx="1" />
      </g>
    </svg>
  </div>
);

/** Fundo editorial Light com grade arquitetônica em deriva contínua */
const EditorialGridBg: React.FC<{ children: React.ReactNode; padding?: number }> = ({
  children,
  padding = 0,
}) => {
  const frame = useCurrentFrame();
  const driftX = (frame * 0.45) % 48;
  const driftY = (frame * 0.25) % 48;

  return (
    <AbsoluteFill
      style={{
        backgroundColor: C.bg,
        backgroundImage:
          "linear-gradient(to right, rgba(228,228,231,0.62) 1px, transparent 1px), linear-gradient(to bottom, rgba(228,228,231,0.62) 1px, transparent 1px)",
        backgroundSize: "48px 48px",
        backgroundPosition: `${driftX}px ${driftY}px`,
        fontFamily: "Inter, 'Segoe UI', sans-serif",
        color: C.ink,
        padding,
        overflow: "hidden",
      }}
    >
      <div
        style={{
          position: "absolute",
          top: -90 + Math.sin(frame * 0.025) * 14,
          right: -70 + Math.cos(frame * 0.02) * 14,
          width: 340,
          height: 340,
          borderRadius: 64,
          border: `1.5px solid ${C.border}`,
          transform: `rotate(${12 + frame * 0.06}deg)`,
          pointerEvents: "none",
          opacity: 0.7,
        }}
      />
      <div
        style={{
          position: "absolute",
          bottom: -110 + Math.cos(frame * 0.022) * 12,
          left: -90 + Math.sin(frame * 0.018) * 12,
          width: 280,
          height: 280,
          borderRadius: 54,
          border: `1.5px solid ${C.border}`,
          transform: `rotate(${-18 - frame * 0.05}deg)`,
          pointerEvents: "none",
          opacity: 0.65,
        }}
      />
      {children}
    </AbsoluteFill>
  );
};

/** Transição cinética de entrada/saída */
const SceneMotionWrap: React.FC<{
  children: React.ReactNode;
  durationInFrames: number;
  enterFrom?: "right" | "bottom" | "zoom";
}> = ({ children, durationInFrames, enterFrom = "right" }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const enter = spring({
    frame,
    fps,
    config: { damping: 18, stiffness: 210, mass: 0.7 },
  });

  const exitProgress = interpolate(
    frame,
    [durationInFrames - 10, durationInFrames],
    [0, 1],
    { extrapolateLeft: "clamp", extrapolateRight: "clamp", easing: Easing.in(Easing.cubic) }
  );

  let tx = 0;
  let ty = 0;
  let sc = 1;
  if (enterFrom === "right") {
    tx = interpolate(enter, [0, 1], [110, 0]) - exitProgress * 90;
  } else if (enterFrom === "bottom") {
    ty = interpolate(enter, [0, 1], [80, 0]) - exitProgress * 60;
  } else {
    sc = interpolate(enter, [0, 1], [1.07, 1]) * (1 - exitProgress * 0.04);
  }

  const opacity = interpolate(frame, [0, 7], [0, 1], { extrapolateRight: "clamp" }) * (1 - exitProgress);

  return (
    <AbsoluteFill
      style={{
        opacity,
        transform: `translate3d(${tx}px, ${ty}px, 0) scale(${sc})`,
      }}
    >
      {children}
    </AbsoluteFill>
  );
};

const Badge: React.FC<{ text: string; dot?: string }> = ({ text, dot = C.accent }) => (
  <div
    style={{
      display: "inline-flex",
      alignItems: "center",
      gap: 10,
      background: C.panel,
      border: `1.5px solid ${C.border}`,
      borderRadius: 999,
      padding: "9px 18px",
      fontFamily: "'JetBrains Mono', 'Noto Sans Mono', monospace",
      fontSize: 16,
      fontWeight: 600,
      letterSpacing: "0.04em",
      color: C.accent,
      textTransform: "uppercase",
    }}
  >
    <span style={{ width: 10, height: 10, borderRadius: 2, background: dot }} />
    {text}
  </div>
);

/** mo01: Gancho cinético — caos de abas -> wipe -> logo Studio Terminal (borda fina) */
const HookScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const isReveal = frame >= 225;
  const fRel = isReveal ? frame - 225 : frame;
  const sHero = spring({ frame: fRel, fps, config: { damping: 14, stiffness: 210, mass: 0.7 } });
  const driftScale = 1 + frame * 0.00018;

  const chaosCards = [
    { label: "BCB_Selic_2026_FINAL_v3.xlsx", tag: "#REF! ERRO", cor: C.m4, x: -340, y: -120, rot: -5, delay: 8 },
    { label: "Portal Inflação IPCA — 14 abas", tag: "LENTO 12s", cor: C.m3, x: 310, y: -145, rot: 4, delay: 18 },
    { label: "Câmbio PTAX / EUR manual", tag: "DESATUALIZADO", cor: C.m1, x: -360, y: 125, rot: 3, delay: 28 },
    { label: "Múltiplos B3 • Cópia 2.csv", tag: "QUEBRADO", cor: C.m4, x: 320, y: 130, rot: -4, delay: 38 },
  ];

  const wipeOut = interpolate(frame, [210, 225], [0, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const bars = [38, 54, 46, 72, 66, 88, 79, 96, 84, 100];

  return (
    <SceneMotionWrap durationInFrames={486} enterFrom="zoom">
      <EditorialGridBg padding={vertical ? 60 : 90}>
        <AbsoluteFill style={{ alignItems: "center", justifyContent: "center", transform: `scale(${driftScale})` }}>
          {!isReveal ? (
            <div
              style={{
                position: "relative",
                width: "100%",
                height: "100%",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                transform: `translateX(${-wipeOut * 480}px) scale(${1 - wipeOut * 0.08})`,
                opacity: 1 - wipeOut,
              }}
            >
              {chaosCards.map((c, idx) => {
                const sp = spring({
                  frame: Math.max(0, frame - c.delay),
                  fps,
                  config: { damping: 14, stiffness: 220 },
                });
                const floatY = Math.sin(frame * 0.07 + idx * 1.4) * 8;
                return (
                  <div
                    key={c.label}
                    style={{
                      position: "absolute",
                      transform: `translate(${vertical ? c.x * 0.48 : c.x}px, ${c.y + floatY}px) rotate(${c.rot}deg) scale(${sp})`,
                      opacity: sp,
                      background: "#FFFFFF",
                      border: "1.5px solid #94A3B8",
                      borderRadius: 14,
                      padding: "16px 22px",
                      boxShadow: "0 20px 44px rgba(9,9,11,0.15), 0 4px 12px rgba(9,9,11,0.08)",
                      display: "flex",
                      alignItems: "center",
                      gap: 14,
                    }}
                  >
                    <span style={{ width: 12, height: 12, borderRadius: 3, background: c.cor }} />
                    <span style={{ fontSize: 20, fontWeight: 700, color: C.ink }}>{c.label}</span>
                    <span
                      style={{
                        background: "#FEE2E2",
                        color: "#7F1D1D",
                        fontFamily: "'JetBrains Mono', monospace",
                        fontSize: 13,
                        fontWeight: 700,
                        padding: "4px 8px",
                        borderRadius: 6,
                      }}
                    >
                      {c.tag}
                    </span>
                  </div>
                );
              })}

              <div
                style={{
                  zIndex: 10,
                  background: "rgba(248, 249, 250, 0.94)",
                  border: "1.5px solid #94A3B8",
                  borderRadius: 22,
                  padding: "32px 46px",
                  textAlign: "center",
                  boxShadow: "0 22px 52px rgba(9,9,11,0.14)",
                  transform: `scale(${interpolate(sHero, [0, 1], [0.85, 1])})`,
                  opacity: sHero,
                }}
              >
                <div style={{ fontSize: vertical ? 54 : 68, fontWeight: 900, letterSpacing: "-0.03em", lineHeight: 1.08 }}>
                  Dezenas de abas.
                  <br />
                  <span style={{ color: C.accent }}>Planilhas quebradas.</span>
                </div>
              </div>
            </div>
          ) : (
            <div
              style={{
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                gap: 28,
                textAlign: "center",
                maxWidth: 1280,
                transform: `scale(${interpolate(sHero, [0, 1], [0.86, 1])})`,
                opacity: sHero,
              }}
            >
              <div style={{ display: "flex", alignItems: "center", gap: 24 }}>
                <AppLogo size={114} radius={26} />
                <div style={{ textAlign: "left" }}>
                  <Badge text="STUDIO APPS • FINANCAS" dot={C.m2} />
                  <div style={{ fontSize: vertical ? 64 : 86, letterSpacing: "-0.03em", marginTop: 8, lineHeight: 1 }}>
                    <span style={{ fontWeight: 900 }}>Studio</span>
                    <span style={{ fontWeight: 300, letterSpacing: "-0.02em", marginLeft: 16 }}>Terminal</span>
                  </div>
                </div>
              </div>

              <div style={{ fontSize: vertical ? 30 : 36, fontWeight: 600, color: C.muted }}>
                Rápido, limpo e 100% sob o seu controle.
              </div>

              <div
                style={{
                  display: "flex",
                  alignItems: "flex-end",
                  gap: 14,
                  height: 120,
                  marginTop: 8,
                  padding: "16px 28px",
                  background: C.panel,
                  border: `1.5px solid ${C.border}`,
                  borderRadius: 16,
                }}
              >
                {bars.map((h, i) => {
                  const bSp = spring({
                    frame: Math.max(0, fRel - 12 - i * 4),
                    fps,
                    config: { damping: 14, stiffness: 200 },
                  });
                  const pulse = 1 + Math.sin(fRel * 0.1 + i * 0.6) * 0.06;
                  const colors = [C.m1, C.m2, C.m3, C.m4];
                  return (
                    <div
                      key={i}
                      style={{
                        width: 24,
                        height: Math.max(10, h * bSp * pulse),
                        borderRadius: 6,
                        background: colors[i % colors.length],
                      }}
                    />
                  );
                })}
                <div style={{ marginLeft: 18, textAlign: "left", alignSelf: "center" }}>
                  <div style={{ fontFamily: "'JetBrains Mono', monospace", fontSize: 16, color: C.accent, fontWeight: 700 }}>
                    {DOMINIO}
                  </div>
                  <div style={{ fontSize: 16, color: C.muted }}>Dados BCB SGS • Watchlists • MCP</div>
                </div>
              </div>
            </div>
          )}
        </AbsoluteFill>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

/** mo02: VÍDEO REAL operando Macro BCB dentro de mockup Desktop + 6 pílulas sincronizadas */
const MacroVideoScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const approach = spring({ frame, fps, config: { damping: 20, stiffness: 120 } });
  const zoom = interpolate(approach, [0, 1], [1.0, 1.07]) + frame * 0.00014;

  const kpis = [
    { nome: "SELIC", val: "14,25%", cor: C.m1, at: 186 },
    { nome: "CDI", val: "14,15%", cor: C.m2, at: 207 },
    { nome: "IPCA", val: "4,83%", cor: C.m3, at: 234 },
    { nome: "IGP-M", val: "6,54%", cor: C.m4, at: 261 },
    { nome: "PTAX", val: "R$ 5,78", cor: C.m1, at: 291 },
    { nome: "EURO", val: "R$ 6,24", cor: C.m2, at: 315 },
  ];

  const pathProgress = interpolate(frame, [20, 420], [560, 0], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });

  return (
    <SceneMotionWrap durationInFrames={602} enterFrom="right">
      <EditorialGridBg padding={vertical ? 38 : 48}>
        <div style={{ display: "flex", flexDirection: "column", height: "100%", gap: 16 }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
            <div style={{ display: "flex", alignItems: "center", gap: 14 }}>
              <AppLogo size={44} radius={10} />
              <Badge text="BCB SGS • DADOS OFICIAIS AO VIVO" dot={C.m2} />
            </div>
            <svg width={220} height={38} viewBox="0 0 220 38">
              <path
                d="M 4 30 Q 45 8, 84 22 T 156 12 T 216 6"
                fill="none"
                stroke={C.accent}
                strokeWidth={3.5}
                strokeLinecap="round"
                strokeDasharray={560}
                strokeDashoffset={pathProgress}
              />
            </svg>
          </div>

          {/* Mockup completo de Computador (moldura + tela + base do monitor) */}
          <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", minHeight: 0 }}>
            <div
              style={{
                flex: 1,
                width: "100%",
                minHeight: 0,
                background: "#18181B",
                borderRadius: 22,
                padding: 14,
                boxShadow: "0 24px 60px rgba(9,9,11,0.16)",
                display: "flex",
                flexDirection: "column",
              }}
            >
              <div
                style={{
                  flex: 1,
                  minHeight: 0,
                  position: "relative",
                  background: C.panel,
                  borderRadius: 12,
                  overflow: "hidden",
                  display: "flex",
                  flexDirection: "column",
                }}
              >
                <div
                  style={{
                    height: 36,
                    background: C.subtle,
                    borderBottom: `1px solid ${C.border}`,
                    display: "flex",
                    alignItems: "center",
                    padding: "0 16px",
                    gap: 8,
                  }}
                >
                  <span style={{ width: 10, height: 10, borderRadius: "50%", background: C.m4 }} />
                  <span style={{ width: 10, height: 10, borderRadius: "50%", background: C.m3 }} />
                  <span style={{ width: 10, height: 10, borderRadius: "50%", background: C.m2 }} />
                  <span style={{ marginLeft: 12, fontFamily: "'JetBrains Mono', monospace", fontSize: 13, color: C.muted }}>
                    https://{DOMINIO}
                  </span>
                </div>

                <div style={{ flex: 1, overflow: "hidden", position: "relative" }}>
                  <OffthreadVideo
                    src={staticFile("studio-terminal/demo_macro_bcb.mp4")}
                    muted
                    style={{
                      width: "100%",
                      height: "100%",
                      objectFit: "cover",
                      transformOrigin: "32% 28%",
                      transform: `scale(${zoom})`,
                    }}
                  />

                  <div
                    style={{
                      position: "absolute",
                      top: 22,
                      right: 22,
                      display: "flex",
                      flexDirection: "column",
                      gap: 10,
                    }}
                  >
                    {kpis.map((k) => {
                      const sp = spring({
                        frame: Math.max(0, frame - k.at),
                        fps,
                        config: { damping: 13, stiffness: 250 },
                      });
                      if (frame < k.at) return null;
                      return (
                        <div
                          key={k.nome}
                          style={{
                            background: "rgba(9, 9, 11, 0.92)",
                            color: "#FAFAFA",
                            borderRadius: 12,
                            padding: "10px 18px",
                            display: "flex",
                            alignItems: "center",
                            justifyContent: "space-between",
                            gap: 18,
                            minWidth: 215,
                            transform: `translateX(${interpolate(sp, [0, 1], [140, 0])}px) scale(${interpolate(sp, [0, 1], [0.85, 1])})`,
                            opacity: sp,
                            boxShadow: "0 10px 24px rgba(9,9,11,0.22)",
                          }}
                        >
                          <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
                            <span style={{ width: 10, height: 10, borderRadius: 2, background: k.cor }} />
                            <span style={{ fontFamily: "'JetBrains Mono', monospace", fontSize: 16, fontWeight: 700 }}>
                              {k.nome}
                            </span>
                          </div>
                          <span style={{ fontFamily: "'JetBrains Mono', monospace", fontSize: 17, fontWeight: 700, color: k.cor }}>
                            {k.val}
                          </span>
                        </div>
                      );
                    })}
                  </div>
                </div>
              </div>
            </div>
            {/* Base do monitor */}
            <div style={{ width: 156, height: 22, background: "#D4D4D8", borderBottomLeftRadius: 6, borderBottomRightRadius: 6 }} />
            <div style={{ width: 320, height: 9, background: "#A1A1AA", borderRadius: 99 }} />
          </div>
        </div>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

/** mo03: TRIO DE DISPOSITIVOS (Computador + Tablet + Celular) com vídeo/telas reais + selos OS */
const MultiDeviceScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const deskSp = spring({ frame: Math.max(0, frame - 6), fps, config: { damping: 16, stiffness: 190 } });
  const tabSp = spring({ frame: Math.max(0, frame - 90), fps, config: { damping: 15, stiffness: 200 } });
  const mobSp = spring({ frame: Math.max(0, frame - 165), fps, config: { damping: 14, stiffness: 210 } });
  const badgeSp = spring({ frame: Math.max(0, frame - 210), fps, config: { damping: 16, stiffness: 210 } });

  const driftYDesk = Math.sin(frame * 0.04) * 4;
  const driftYTab = Math.sin(frame * 0.045 + 1.2) * 6;
  const driftYMob = Math.sin(frame * 0.05 + 2.4) * 7;

  return (
    <SceneMotionWrap durationInFrames={540} enterFrom="bottom">
      <EditorialGridBg padding={vertical ? 38 : 48}>
        <div style={{ display: "flex", flexDirection: "column", height: "100%", gap: 18 }}>
          {/* Cabeçalho com logo fina + badges multiplataforma */}
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", flexWrap: "wrap", gap: 12 }}>
            <div style={{ display: "flex", alignItems: "center", gap: 14 }}>
              <AppLogo size={44} radius={10} />
              <Badge text="MULTIPLATAFORMA • EM QUALQUER TELA" dot={C.m3} />
            </div>

            <div style={{ display: "flex", gap: 10, opacity: badgeSp, transform: `translateY(${interpolate(badgeSp, [0, 1], [-16, 0])}px)` }}>
              <div
                style={{
                  background: C.ink,
                  color: "#FAFAFA",
                  borderRadius: 10,
                  padding: "9px 16px",
                  fontFamily: "'JetBrains Mono', monospace",
                  fontSize: 14,
                  fontWeight: 700,
                  display: "flex",
                  alignItems: "center",
                  gap: 8,
                }}
              >
                <span style={{ width: 8, height: 8, borderRadius: 2, background: C.m1 }} />
                DESKTOP • WINDOWS • macOS • LINUX
              </div>
              <div
                style={{
                  background: C.panel,
                  color: C.ink,
                  border: `1.5px solid ${C.border}`,
                  borderRadius: 10,
                  padding: "9px 16px",
                  fontFamily: "'JetBrains Mono', monospace",
                  fontSize: 14,
                  fontWeight: 700,
                  display: "flex",
                  alignItems: "center",
                  gap: 8,
                }}
              >
                <span style={{ width: 8, height: 8, borderRadius: 2, background: C.m2 }} />
                TABLET &amp; CELULAR • iOS • ANDROID
              </div>
            </div>
          </div>

          {/* Palco com 3 Mockups de Dispositivos: Computador + Tablet + Celular */}
          <div style={{ flex: 1, position: "relative", display: "flex", alignItems: "center", justifyContent: "center" }}>
            {/* 1. MOCKUP COMPUTADOR (Desktop) com vídeo real operando o app */}
            <div
              style={{
                position: "absolute",
                left: vertical ? 24 : 36,
                top: vertical ? 40 : 18,
                width: vertical ? 920 : 1190,
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                opacity: deskSp,
                transform: `translateY(${interpolate(deskSp, [0, 1], [40, 0]) + driftYDesk}px) scale(${interpolate(deskSp, [0, 1], [0.94, 1])})`,
              }}
            >
              {/* Moldura Monitor */}
              <div
                style={{
                  width: "100%",
                  height: vertical ? 540 : 690,
                  background: "#18181B",
                  borderRadius: 22,
                  padding: 14,
                  boxShadow: "0 26px 64px rgba(9,9,11,0.18)",
                  display: "flex",
                  flexDirection: "column",
                }}
              >
                <div
                  style={{
                    flex: 1,
                    background: C.panel,
                    borderRadius: 12,
                    overflow: "hidden",
                    display: "flex",
                    flexDirection: "column",
                  }}
                >
                  <div
                    style={{
                      height: 30,
                      background: C.subtle,
                      borderBottom: `1px solid ${C.border}`,
                      display: "flex",
                      alignItems: "center",
                      padding: "0 12px",
                      gap: 6,
                    }}
                  >
                    <span style={{ width: 8, height: 8, borderRadius: "50%", background: C.m4 }} />
                    <span style={{ width: 8, height: 8, borderRadius: "50%", background: C.m3 }} />
                    <span style={{ width: 8, height: 8, borderRadius: "50%", background: C.m2 }} />
                    <span style={{ marginLeft: 10, fontFamily: "'JetBrains Mono', monospace", fontSize: 11, color: C.muted }}>
                      {DOMINIO} — Desktop (Windows • macOS • Linux)
                    </span>
                  </div>
                  <div style={{ flex: 1, overflow: "hidden" }}>
                    <OffthreadVideo
                      src={staticFile("studio-terminal/demo_watchlists_app.mp4")}
                      muted
                      style={{ width: "100%", height: "100%", objectFit: "cover" }}
                    />
                  </div>
                </div>
              </div>
              {/* Base do Monitor */}
              <div style={{ width: 150, height: 26, background: "#D4D4D8", borderBottomLeftRadius: 6, borderBottomRightRadius: 6 }} />
              <div style={{ width: 320, height: 10, background: "#A1A1AA", borderRadius: 99 }} />
            </div>

            {/* 2. MOCKUP TABLET (iOS / Android) */}
            <div
              style={{
                position: "absolute",
                right: vertical ? 90 : 240,
                bottom: vertical ? 200 : 28,
                width: vertical ? 410 : 410,
                height: vertical ? 560 : 570,
                background: "#18181B",
                borderRadius: 28,
                padding: 13,
                boxShadow: "0 28px 66px rgba(9,9,11,0.28)",
                opacity: tabSp,
                transform: `translateX(${interpolate(tabSp, [0, 1], [120, 0])}px) translateY(${driftYTab}px) scale(${interpolate(tabSp, [0, 1], [0.9, 1])})`,
                zIndex: 10,
                display: "flex",
                flexDirection: "column",
              }}
            >
              <div style={{ flex: 1, borderRadius: 18, overflow: "hidden", background: C.panel }}>
                <Img
                  src={staticFile("studio-terminal/mo03_tablet.png")}
                  style={{ width: "100%", height: "100%", objectFit: "cover", objectPosition: "top" }}
                />
              </div>
              <div
                style={{
                  position: "absolute",
                  bottom: -14,
                  left: "50%",
                  transform: "translateX(-50%)",
                  background: C.ink,
                  color: "#FAFAFA",
                  fontFamily: "'JetBrains Mono', monospace",
                  fontSize: 12,
                  fontWeight: 700,
                  padding: "4px 12px",
                  borderRadius: 99,
                  whiteSpace: "nowrap",
                }}
              >
                TABLET • iPadOS • Android
              </div>
            </div>

            {/* 3. MOCKUP CELULAR (Smartphone iOS / Android) */}
            <div
              style={{
                position: "absolute",
                right: vertical ? 24 : 34,
                bottom: vertical ? 80 : 18,
                width: 248,
                height: 506,
                background: "#09090B",
                borderRadius: 36,
                padding: 10,
                boxShadow: "0 30px 72px rgba(9,9,11,0.34)",
                opacity: mobSp,
                transform: `translateY(${interpolate(mobSp, [0, 1], [140, 0]) + driftYMob}px) scale(${interpolate(mobSp, [0, 1], [0.88, 1])})`,
                zIndex: 20,
                display: "flex",
                flexDirection: "column",
              }}
            >
              {/* Notch discreto */}
              <div
                style={{
                  position: "absolute",
                  top: 16,
                  left: "50%",
                  transform: "translateX(-50%)",
                  width: 72,
                  height: 16,
                  borderRadius: 99,
                  background: "#09090B",
                  zIndex: 5,
                }}
              />
              <div style={{ flex: 1, borderRadius: 27, overflow: "hidden", background: C.panel }}>
                <Img
                  src={staticFile("studio-terminal/mo03_mobile.png")}
                  style={{ width: "100%", height: "100%", objectFit: "cover", objectPosition: "top" }}
                />
              </div>
              <div
                style={{
                  position: "absolute",
                  bottom: -14,
                  left: "50%",
                  transform: "translateX(-50%)",
                  background: C.accent,
                  color: "#FAFAFA",
                  fontFamily: "'JetBrains Mono', monospace",
                  fontSize: 12,
                  fontWeight: 700,
                  padding: "4px 12px",
                  borderRadius: 99,
                  whiteSpace: "nowrap",
                }}
              >
                iOS • Android
              </div>
            </div>
          </div>
        </div>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

/** mo04: Arquitetura Go + API REST + MCP com trilhos SVG e pulsos viajando por trás dos nós */
const ArchitectureScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const nodes = [
    { id: "01", title: "Go Binary", sub: "Binário único • 100% soberano", cor: C.m1, at: 20 },
    { id: "02", title: "API REST /v1", sub: "Séries BCB • Watchlists", cor: C.m2, at: 75 },
    { id: "03", title: "MCP Nativo", sub: "Namespace studioTerminal", cor: C.m3, at: 135 },
    { id: "04", title: "Agentes IA", sub: "Consulta automatizada", cor: C.m4, at: 205 },
  ];

  const pulseX = (frame * 12) % 1600;
  const deploySp = spring({ frame: Math.max(0, frame - 375), fps, config: { damping: 14, stiffness: 220 } });
  const deployBar = interpolate(frame, [385, 470], [0, 100], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });

  return (
    <SceneMotionWrap durationInFrames={573} enterFrom="right">
      <EditorialGridBg padding={vertical ? 56 : 86}>
        <div style={{ display: "flex", flexDirection: "column", justifyContent: "center", height: "100%", gap: 30 }}>
          <div style={{ display: "flex", alignItems: "center", gap: 16 }}>
            <AppLogo size={54} radius={12} />
            <Badge text="ARQUITETURA SOBERANA • GO + API + MCP" dot={C.m1} />
          </div>

          <div style={{ fontSize: vertical ? 52 : 66, fontWeight: 900, letterSpacing: "-0.03em", lineHeight: 1.08 }}>
            Feito para humanos e <span style={{ color: C.accent }}>agentes de IA.</span>
          </div>

          <div style={{ position: "relative", marginTop: 6 }}>
            {!vertical && (
              <svg
                width="100%"
                height={180}
                viewBox="0 0 1600 180"
                style={{ position: "absolute", top: 30, left: 0, zIndex: 0, pointerEvents: "none" }}
              >
                <line x1="120" y1="90" x2="1480" y2="90" stroke={C.border} strokeWidth={4} strokeDasharray="10 10" />
                <circle cx={120 + (pulseX % 1360)} cy="90" r="10" fill={C.accent} />
                <circle cx={120 + ((pulseX + 680) % 1360)} cy="90" r="7" fill={C.ok} />
              </svg>
            )}

            <div
              style={{
                position: "relative",
                zIndex: 2,
                display: "grid",
                gridTemplateColumns: vertical ? "1fr" : "repeat(4, 1fr)",
                gap: 22,
              }}
            >
              {nodes.map((n, idx) => {
                const sp = spring({ frame: Math.max(0, frame - n.at), fps, config: { damping: 14, stiffness: 230 } });
                const hasEntered = frame >= n.at;
                const isLit = frame >= n.at && frame < n.at + 95;
                const bob = Math.sin(frame * 0.06 + idx) * 4;
                return (
                  <div
                    key={n.id}
                    style={{
                      background: C.panel,
                      border: `2px solid ${hasEntered ? n.cor : C.border}`,
                      borderRadius: 18,
                      padding: 26,
                      display: "flex",
                      flexDirection: "column",
                      gap: 12,
                      boxShadow: hasEntered
                        ? `0 16px 38px ${n.cor}55, 0 6px 16px rgba(9,9,11,0.08)`
                        : "0 10px 26px rgba(9,9,11,0.06)",
                      opacity: sp,
                      transform: `translateY(${interpolate(sp, [0, 1], [34, 0]) + bob}px) scale(${isLit ? 1.03 : 1})`,
                    }}
                  >
                    <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
                      <span style={{ fontFamily: "'JetBrains Mono', monospace", fontSize: 16, fontWeight: 700, color: C.accent }}>
                        {n.id}
                      </span>
                      <span style={{ width: 20, height: 20, borderRadius: 5, background: n.cor }} />
                    </div>
                    <div style={{ fontSize: 28, fontWeight: 800, color: C.ink }}>{n.title}</div>
                    <div style={{ fontSize: 19, color: C.muted }}>{n.sub}</div>
                  </div>
                );
              })}
            </div>
          </div>

          {frame >= 375 && (
            <div
              style={{
                background: C.ink,
                color: "#FAFAFA",
                borderRadius: 16,
                padding: "20px 28px",
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                gap: 24,
                opacity: deploySp,
                transform: `translateY(${interpolate(deploySp, [0, 1], [28, 0])}px)`,
              }}
            >
              <div style={{ display: "flex", alignItems: "center", gap: 16 }}>
                <span style={{ width: 14, height: 14, borderRadius: "50%", background: C.ok }} />
                <div>
                  <div style={{ fontSize: 23, fontWeight: 800 }}>Deploy em 1 clique no Studio Launcher ou local</div>
                  <div style={{ fontFamily: "'JetBrains Mono', monospace", fontSize: 15, color: C.m2 }}>
                    {DOMINIO} • Docker Swarm + Traefik
                  </div>
                </div>
              </div>
              <div style={{ width: 220, height: 12, background: "#27272A", borderRadius: 99, overflow: "hidden" }}>
                <div style={{ width: `${deployBar}%`, height: "100%", background: C.ok }} />
              </div>
            </div>
          )}
        </div>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

/** mo05: Fechamento editorial com LOGO STUDIO TERMINAL (borda fina) + STUDIO APPS + domínio correto */
const OutroScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const s1 = spring({ frame, fps, config: { damping: 16, stiffness: 200 } });
  const s2 = spring({ frame: Math.max(0, frame - 16), fps, config: { damping: 16, stiffness: 190 } });
  const drift = 1 + frame * 0.0002;

  return (
    <SceneMotionWrap durationInFrames={360} enterFrom="zoom">
      <EditorialGridBg padding={72}>
        <AbsoluteFill style={{ alignItems: "center", justifyContent: "center", transform: `scale(${drift})` }}>
          <div style={{ display: "flex", flexDirection: "column", alignItems: "center", gap: 26, textAlign: "center" }}>
            <div
              style={{
                display: "flex",
                alignItems: "center",
                gap: 24,
                opacity: s1,
                transform: `scale(${interpolate(s1, [0, 1], [0.85, 1])})`,
              }}
            >
              <AppLogo size={118} radius={26} />
              <span style={{ fontSize: 38, fontWeight: 300, color: C.muted }}>•</span>
              <svg width={118} height={118} viewBox="0 0 128 128">
                <rect x="4" y="4" width="120" height="120" rx="28" fill="#09090B" />
                <rect x="24" y="30" width="34" height="34" rx="2" fill="#96A0F8" />
                <rect x="24" y="69" width="34" height="34" rx="2" fill="#5EEAD4" />
                <rect x="63" y="69" width="34" height="34" rx="2" fill="#FCD34D" />
                <rect x="69" y="25" width="31" height="31" rx="2" fill="#FDA4AF" transform="rotate(45 84.5 40.5)" />
              </svg>
            </div>

            <div style={{ fontSize: vertical ? 62 : 78, letterSpacing: "-0.03em", color: C.ink, opacity: s1 }}>
              <span style={{ fontWeight: 900 }}>Studio</span>
              <span style={{ fontWeight: 300, letterSpacing: "-0.02em", marginLeft: 16 }}>Terminal</span>
            </div>

            <div style={{ fontSize: vertical ? 26 : 30, color: C.muted, maxWidth: 880, opacity: s2 }}>
              Windows • macOS • Linux • iOS • Android
            </div>

            <div
              style={{
                marginTop: 6,
                background: C.ink,
                color: "#FAFAFA",
                borderRadius: 14,
                padding: "18px 34px",
                fontFamily: "'JetBrains Mono', monospace",
                fontSize: vertical ? 22 : 25,
                fontWeight: 700,
                opacity: s2,
                transform: `translateY(${interpolate(s2, [0, 1], [20, 0])}px)`,
                boxShadow: "0 14px 36px rgba(9,9,11,0.16)",
              }}
            >
              {DOMINIO}
            </div>
            <div style={{ fontFamily: "'JetBrains Mono', monospace", fontSize: 16, color: C.accent, fontWeight: 600, opacity: s2 }}>
              SUITE STUDIO APPS • hevertonperes.org • LICENCA MIT
            </div>
          </div>
        </AbsoluteFill>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

export const StudioTerminalVideo: React.FC<{ vertical?: boolean }> = ({ vertical = false }) => {
  return (
    <AbsoluteFill style={{ backgroundColor: C.bg }}>
      {/* VOZ PRINCIPAL v02 (Thalita sem "escuro", com multiplataforma) */}
      <Sequence from={54}>
        <Audio src={staticFile("studio-terminal/voz_v02.wav")} volume={1.0} />
      </Sequence>

      {/* CAMADA DE SFX TÁTEIS SINCRONIZADOS AO FRAME */}
      <Sequence from={6} durationInFrames={10}><Audio src={staticFile("studio-terminal/sfx/bloco_01.wav")} volume={0.42} /></Sequence>
      <Sequence from={11} durationInFrames={10}><Audio src={staticFile("studio-terminal/sfx/bloco_02.wav")} volume={0.44} /></Sequence>
      <Sequence from={16} durationInFrames={10}><Audio src={staticFile("studio-terminal/sfx/bloco_03.wav")} volume={0.46} /></Sequence>
      <Sequence from={22} durationInFrames={18}><Audio src={staticFile("studio-terminal/sfx/trava_45.wav")} volume={0.55} /></Sequence>
      <Sequence from={48} durationInFrames={18}><Audio src={staticFile("studio-terminal/sfx/whoosh_editorial.wav")} volume={0.30} /></Sequence>
      <Sequence from={279} durationInFrames={18}><Audio src={staticFile("studio-terminal/sfx/trava_45.wav")} volume={0.42} /></Sequence>
      <Sequence from={532} durationInFrames={18}><Audio src={staticFile("studio-terminal/sfx/whoosh_editorial.wav")} volume={0.30} /></Sequence>
      <Sequence from={726} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_tag.wav")} volume={0.28} /></Sequence>
      <Sequence from={747} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_tag.wav")} volume={0.28} /></Sequence>
      <Sequence from={774} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_tag.wav")} volume={0.28} /></Sequence>
      <Sequence from={801} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_tag.wav")} volume={0.28} /></Sequence>
      <Sequence from={831} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_tag.wav")} volume={0.28} /></Sequence>
      <Sequence from={855} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_tag.wav")} volume={0.28} /></Sequence>
      <Sequence from={1134} durationInFrames={14}><Audio src={staticFile("studio-terminal/sfx/whoosh_rapido.wav")} volume={0.28} /></Sequence>
      <Sequence from={1232} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_card.wav")} volume={0.28} /></Sequence>
      <Sequence from={1307} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_card.wav")} volume={0.28} /></Sequence>
      <Sequence from={1674} durationInFrames={18}><Audio src={staticFile("studio-terminal/sfx/whoosh_editorial.wav")} volume={0.30} /></Sequence>
      <Sequence from={1702} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_card.wav")} volume={0.28} /></Sequence>
      <Sequence from={1757} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_card.wav")} volume={0.28} /></Sequence>
      <Sequence from={1817} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_card.wav")} volume={0.28} /></Sequence>
      <Sequence from={1887} durationInFrames={8}><Audio src={staticFile("studio-terminal/sfx/pop_card.wav")} volume={0.28} /></Sequence>
      <Sequence from={2057} durationInFrames={16}><Audio src={staticFile("studio-terminal/sfx/confirm_suave.wav")} volume={0.30} /></Sequence>
      <Sequence from={2248} durationInFrames={18}><Audio src={staticFile("studio-terminal/sfx/whoosh_editorial.wav")} volume={0.30} /></Sequence>
      <Sequence from={2266} durationInFrames={20}><Audio src={staticFile("studio-terminal/sfx/confirm_suave.wav")} volume={0.36} /></Sequence>

      {/* CENAS (sem legenda queimada no 16:9!) */}
      <Sequence from={0} durationInFrames={54}>
        <StudioAppsBlockIntro />
      </Sequence>

      <Sequence from={54} durationInFrames={486}>
        <HookScene vertical={vertical} />
      </Sequence>

      <Sequence from={540} durationInFrames={602}>
        <MacroVideoScene vertical={vertical} />
      </Sequence>

      <Sequence from={1142} durationInFrames={540}>
        <MultiDeviceScene vertical={vertical} />
      </Sequence>

      <Sequence from={1682} durationInFrames={573}>
        <ArchitectureScene vertical={vertical} />
      </Sequence>

      <Sequence from={2255} durationInFrames={360}>
        <OutroScene vertical={vertical} />
      </Sequence>
    </AbsoluteFill>
  );
};
