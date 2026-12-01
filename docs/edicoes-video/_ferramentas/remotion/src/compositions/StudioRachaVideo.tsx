import React from "react";
import {
  AbsoluteFill,
  Audio,
  Easing,
  Img,
  Sequence,
  interpolate,
  spring,
  staticFile,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import { StudioAppsBlockIntro } from "../../../../../motion-style/library/StudioAppsBlockIntro";

/** Tokens WCAG AAA validados por auditar_wcag.py (studio-racha-light.json) */
const C = {
  bg: "#F8F9FA",
  panel: "#FFFFFF",
  subtle: "#F3F4F6",
  border: "#E4E4E7",
  borderStrong: "#94A3B8",
  ink: "#09090B",
  muted: "#3F3F46",
  accent: "#7C2D12",
  accentBg: "#FFEDD5",
  accent2: "#312E81",
  accent2Bg: "#E0E7FF",
  ok: "#065F46",
  okBg: "#D1FAE5",
  danger: "#7F1D1D",
  dangerBg: "#FEE2E2",
  m1: "#96A0F8",
  m2: "#5EEAD4",
  m3: "#FCD34D",
  m4: "#FDA4AF",
};

const DOMINIO = "studio-racha.hevertonperes.org";

/** Logo oficial Studio Racha com borda fina uniforme 1px (sem caixa pesada) */
const AppLogo: React.FC<{ size: number; radius?: number }> = ({ size, radius }) => (
  <div
    style={{
      width: size,
      height: size,
      borderRadius: radius ?? Math.round(size * 0.24),
      border: "1px solid #94A3B8",
      boxShadow: "0 10px 26px rgba(9,9,11,0.10)",
      overflow: "hidden",
      display: "flex",
      alignItems: "center",
      justifyContent: "center",
      background: "#FFFFFF",
      flexShrink: 0,
    }}
  >
    <Img
      src={staticFile("studio-racha/logo_studio_racha.png")}
      style={{ width: size, height: size, objectFit: "cover", display: "block" }}
    />
  </div>
);

/** Fundo editorial Light com grade arquitetônica em deriva contínua */
const EditorialGridBg: React.FC<{ children: React.ReactNode; padding?: number }> = ({
  children,
  padding = 0,
}) => {
  const frame = useCurrentFrame();
  const driftX = (frame * 0.55) % 48;
  const driftY = (frame * 0.3) % 48;

  return (
    <AbsoluteFill
      style={{
        backgroundColor: C.bg,
        backgroundImage:
          "linear-gradient(to right, rgba(228,228,231,0.65) 1px, transparent 1px), linear-gradient(to bottom, rgba(228,228,231,0.65) 1px, transparent 1px)",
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
          top: -90 + Math.sin(frame * 0.03) * 16,
          right: -70 + Math.cos(frame * 0.025) * 16,
          width: 340,
          height: 340,
          borderRadius: 64,
          border: `1.5px solid ${C.border}`,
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
          border: `1.5px solid ${C.border}`,
          transform: `rotate(${-18 - frame * 0.07}deg)`,
          pointerEvents: "none",
          opacity: 0.7,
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
    tx = interpolate(enter, [0, 1], [100, 0]) - exitProgress * 85;
  } else if (enterFrom === "bottom") {
    ty = interpolate(enter, [0, 1], [75, 0]) - exitProgress * 55;
  } else {
    sc = interpolate(enter, [0, 1], [1.06, 1]) * (1 - exitProgress * 0.04);
  }

  const opacity =
    interpolate(frame, [0, 7], [0, 1], { extrapolateRight: "clamp" }) * (1 - exitProgress);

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

const Badge: React.FC<{ text: string; dot?: string; fg?: string }> = ({
  text,
  dot = C.accent,
  fg = C.accent,
}) => (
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
      fontWeight: 700,
      letterSpacing: "0.04em",
      color: fg,
      textTransform: "uppercase",
    }}
  >
    <span style={{ width: 10, height: 10, borderRadius: 2, background: dot }} />
    {text}
  </div>
);

/** mo01 (frames 54..539, dur 485): Gancho — dores escalonadas -> wipe -> Studio Racha + 3 pilares */
const HookScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const wipeStart = 216;
  const isReveal = frame >= 232;
  const fRel = isReveal ? frame - 232 : frame;
  const sHero = spring({ frame: fRel, fps, config: { damping: 14, stiffness: 210, mass: 0.7 } });
  const driftScale = interpolate(frame, [0, 485], [1.0, 1.06], { extrapolateRight: "clamp" });

  // Escalonamento a cada ~42f (1,4s) para manter ritmo constante < 3s
  const chaosCards = [
    { label: "Comprovantes perdidos", tag: "SEM REGISTRO", cor: C.m4, x: -330, y: -135, rot: -4, delay: 10 },
    { label: "Planilha quebrada", tag: "#REF! ERRO", cor: C.m3, x: 310, y: -145, rot: 4, delay: 55 },
    { label: "Cobrança constrangedora", tag: "ATRASADO", cor: C.m1, x: -340, y: 125, rot: 3, delay: 105 },
    { label: "10 transferências cruzadas", tag: "CONFUSO", cor: C.m4, x: 320, y: 130, rot: -3, delay: 150 },
  ];

  const heroPillars = [
    { txt: "Segundos para dividir", bg: C.okBg, fg: C.ok, delay: 45 },
    { txt: "Sem planilha quebrada", bg: C.accent2Bg, fg: C.accent2, delay: 110 },
    { txt: "Zero cobrança chata", bg: C.accentBg, fg: C.accent, delay: 175 },
  ];

  const wipeOut = interpolate(frame, [wipeStart, 232], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <SceneMotionWrap durationInFrames={485} enterFrom="zoom">
      <EditorialGridBg padding={vertical ? 56 : 86}>
        <AbsoluteFill
          style={{
            alignItems: "center",
            justifyContent: "center",
            transform: `scale(${driftScale})`,
          }}
        >
          {!isReveal ? (
            <div
              style={{
                position: "relative",
                width: "100%",
                height: "100%",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                transform: `translateX(${-wipeOut * 460}px) scale(${1 - wipeOut * 0.08})`,
                opacity: 1 - wipeOut,
              }}
            >
              {chaosCards.map((c, idx) => {
                const sp = spring({
                  frame: Math.max(0, frame - c.delay),
                  fps,
                  config: { damping: 14, stiffness: 220 },
                });
                const floatY = Math.sin(frame * 0.08 + idx * 1.4) * 9;
                return (
                  <div
                    key={c.label}
                    style={{
                      position: "absolute",
                      transform: `translate(${vertical ? c.x * 0.45 : c.x}px, ${
                        (vertical ? c.y * 1.35 : c.y) + floatY
                      }px) rotate(${c.rot}deg) scale(${sp})`,
                      opacity: sp,
                      background: C.panel,
                      border: `1.5px solid ${C.borderStrong}`,
                      borderRadius: 16,
                      padding: vertical ? "14px 18px" : "18px 24px",
                      boxShadow: "0 18px 40px rgba(9,9,11,0.12), 0 4px 10px rgba(9,9,11,0.06)",
                      display: "flex",
                      alignItems: "center",
                      gap: 14,
                    }}
                  >
                    <span
                      style={{
                        width: 12,
                        height: 12,
                        borderRadius: 3,
                        background: c.cor,
                        flexShrink: 0,
                      }}
                    />
                    <span style={{ fontSize: vertical ? 20 : 23, fontWeight: 700, color: C.ink }}>
                      {c.label}
                    </span>
                    <span
                      style={{
                        fontFamily: "'JetBrains Mono', monospace",
                        fontSize: 13,
                        fontWeight: 700,
                        color: C.danger,
                        background: C.dangerBg,
                        padding: "5px 11px",
                        borderRadius: 8,
                      }}
                    >
                      {c.tag}
                    </span>
                  </div>
                );
              })}

              <div style={{ textAlign: "center", zIndex: 2, padding: "0 24px" }}>
                <Badge text="CHURRASCO • VIAGEM • CASA" dot={C.accent} />
                <div
                  style={{
                    marginTop: 18,
                    fontSize: vertical ? 48 : 66,
                    fontWeight: 900,
                    letterSpacing: "-0.03em",
                    lineHeight: 1.08,
                    color: C.ink,
                  }}
                >
                  Sem saber quem deve
                  <br />
                  <span style={{ color: C.accent }}>ou quanto pagar?</span>
                </div>
              </div>
            </div>
          ) : (
            <div
              style={{
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                gap: 24,
                textAlign: "center",
                transform: `scale(${interpolate(sHero, [0, 1], [0.88, 1])})`,
                opacity: sHero,
                padding: vertical ? "0 36px" : 0,
              }}
            >
              <Badge text="STUDIO APPS • DIVISÃO DE CONTAS" dot={C.ok} fg={C.accent2} />
              <div
                style={{
                  display: "flex",
                  flexDirection: vertical ? "column" : "row",
                  alignItems: "center",
                  gap: 28,
                  background: C.panel,
                  border: `1.5px solid ${C.border}`,
                  borderRadius: 28,
                  padding: vertical ? "28px 32px" : "26px 42px",
                  boxShadow: "0 24px 60px rgba(9,9,11,0.10)",
                }}
              >
                <AppLogo size={vertical ? 104 : 112} />
                <div style={{ textAlign: vertical ? "center" : "left" }}>
                  <div style={{ fontSize: vertical ? 54 : 70, letterSpacing: "-0.03em", color: C.ink }}>
                    <span style={{ fontWeight: 900 }}>Studio</span>
                    <span style={{ fontWeight: 300, marginLeft: 14 }}>Racha</span>
                  </div>
                  <div style={{ fontSize: vertical ? 21 : 24, color: C.muted, marginTop: 4 }}>
                    Divida qualquer conta em grupo em segundos
                  </div>
                </div>
              </div>

              {/* 3 pilares entrando em sequência (< 2,2s entre cada) */}
              <div style={{ display: "flex", gap: 14, flexWrap: "wrap", justifyContent: "center" }}>
                {heroPillars.map((p) => {
                  const sp = spring({
                    frame: Math.max(0, fRel - p.delay),
                    fps,
                    config: { damping: 14, stiffness: 210 },
                  });
                  return (
                    <div
                      key={p.txt}
                      style={{
                        background: p.bg,
                        color: p.fg,
                        border: `1px solid ${C.border}`,
                        borderRadius: 12,
                        padding: "10px 18px",
                        fontSize: 17,
                        fontWeight: 700,
                        opacity: sp,
                        transform: `translateY(${interpolate(sp, [0, 1], [16, 0])}px)`,
                      }}
                    >
                      {p.txt}
                    </div>
                  );
                })}
              </div>
            </div>
          )}
        </AbsoluteFill>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

/** mo02 (frames 539..1087, dur 548): Algoritmo de Transferências Mínimas + Captura Real */
const AlgoritmoScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const cardSpring = spring({ frame: Math.max(0, frame - 8), fps, config: { damping: 16, stiffness: 180 } });

  // Movimento contínuo + zoom focado no painel direito (Acertos) sincronizado com seg04-seg05
  const zoomFactor = interpolate(
    frame,
    [0, 140, 210, 390, 470, 548],
    [1.0, 1.03, 1.20, 1.22, 1.04, 1.0],
    { extrapolateLeft: "clamp", extrapolateRight: "clamp", easing: Easing.inOut(Easing.cubic) }
  );

  // Passos sincronizados com seg03 (0s), seg04 (~5s=150f), seg05 (~11,5s=345f)
  const steps = [
    { label: "10 transferências cruzadas", sub: "1. Registra despesas", bg: C.dangerBg, fg: C.danger, delay: 16 },
    { label: "Grafo de saldos mínimos", sub: "2. Algoritmo calcula", bg: C.accent2Bg, fg: C.accent2, delay: 155 },
    { label: "Apenas os Pix exatos", sub: "3. Saldo zerado", bg: C.okBg, fg: C.ok, delay: 330 },
  ];

  // Callout flutuante destacando redução 10 -> 3 Pix no momento do seg05
  const calloutSp = spring({
    frame: Math.max(0, frame - 345),
    fps,
    config: { damping: 14, stiffness: 210 },
  });

  return (
    <SceneMotionWrap durationInFrames={548} enterFrom="right">
      <EditorialGridBg padding={vertical ? 44 : 68}>
        <div
          style={{
            display: "flex",
            flexDirection: "column",
            height: "100%",
            justifyContent: "space-between",
            gap: vertical ? 24 : 20,
          }}
        >
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 16 }}>
            <div>
              <Badge text="ALGORITMO DE ACERTOS MÍNIMOS" dot={C.accent2} fg={C.accent2} />
              <div
                style={{
                  marginTop: 12,
                  fontSize: vertical ? 38 : 48,
                  fontWeight: 900,
                  letterSpacing: "-0.025em",
                  color: C.ink,
                }}
              >
                Menos transferências. <span style={{ color: C.accent }}>Zero confusão.</span>
              </div>
            </div>

            <div style={{ display: "flex", gap: 12, flexWrap: "wrap" }}>
              {steps.map((st) => {
                const sp = spring({
                  frame: Math.max(0, frame - st.delay),
                  fps,
                  config: { damping: 15, stiffness: 200 },
                });
                return (
                  <div
                    key={st.label}
                    style={{
                      background: C.panel,
                      border: `1.5px solid ${C.borderStrong}`,
                      borderRadius: 14,
                      padding: "10px 16px",
                      opacity: sp,
                      transform: `translateY(${interpolate(sp, [0, 1], [18, 0])}px)`,
                      boxShadow: "0 10px 24px rgba(9,9,11,0.08)",
                    }}
                  >
                    <div
                      style={{
                        fontSize: 13,
                        fontWeight: 700,
                        color: st.fg,
                        background: st.bg,
                        display: "inline-block",
                        padding: "3px 8px",
                        borderRadius: 6,
                      }}
                    >
                      {st.sub}
                    </div>
                    <div style={{ fontSize: 16, fontWeight: 700, color: C.ink, marginTop: 4 }}>
                      {st.label}
                    </div>
                  </div>
                );
              })}
            </div>
          </div>

          {/* Captura real do app em moldura Light com zoom cinético + callout */}
          <div
            style={{
              flex: 1,
              background: C.panel,
              border: `1.5px solid ${C.borderStrong}`,
              borderRadius: 22,
              overflow: "hidden",
              boxShadow: "0 24px 60px rgba(9,9,11,0.12)",
              display: "flex",
              flexDirection: "column",
              position: "relative",
              opacity: cardSpring,
              transform: `scale(${interpolate(cardSpring, [0, 1], [0.96, 1])})`,
            }}
          >
            <div
              style={{
                height: 38,
                background: C.subtle,
                borderBottom: `1px solid ${C.border}`,
                display: "flex",
                alignItems: "center",
                padding: "0 16px",
                gap: 8,
              }}
            >
              <span style={{ width: 10, height: 10, borderRadius: 99, background: C.m4 }} />
              <span style={{ width: 10, height: 10, borderRadius: 99, background: C.m3 }} />
              <span style={{ width: 10, height: 10, borderRadius: 99, background: C.m2 }} />
              <span
                style={{
                  marginLeft: 12,
                  fontFamily: "'JetBrains Mono', monospace",
                  fontSize: 13,
                  color: C.muted,
                }}
              >
                {DOMINIO} — Despesas e Acertos Mínimos
              </span>
            </div>
            <div style={{ flex: 1, overflow: "hidden", position: "relative", background: "#FFFFFF" }}>
              <Img
                src={staticFile("studio-racha/mo02_tela_despesas.png")}
                style={{
                  width: "100%",
                  height: "100%",
                  objectFit: "contain",
                  objectPosition: "center center",
                  transform: `scale(${zoomFactor})`,
                  transformOrigin: "82% 52%",
                }}
              />
              {/* Callout cinético no painel de acertos */}
              <div
                style={{
                  position: "absolute",
                  bottom: 24,
                  right: 28,
                  background: C.ink,
                  color: "#FAFAFA",
                  borderRadius: 14,
                  padding: "12px 20px",
                  fontFamily: "'JetBrains Mono', monospace",
                  fontSize: 16,
                  fontWeight: 700,
                  boxShadow: "0 14px 30px rgba(9,9,11,0.22)",
                  opacity: calloutSp,
                  transform: `translateY(${interpolate(calloutSp, [0, 1], [20, 0])}px)`,
                }}
              >
                10 transferências → apenas 3 Pix exatos
              </div>
            </div>
          </div>
        </div>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

/** mo03 (frames 1087..1681, dur 594): Pix Real EMVCo, WhatsApp e Link Público /r/{token} */
const PixWhatsappScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const showLink = frame >= 285;
  const tSwitch = interpolate(frame, [270, 300], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  // Movimento contínuo na parte 1 (0..300): zoom progressivo no QR Code + foco no Copia e Cola
  const zoomPix = interpolate(frame, [0, 90, 200, 285], [1.0, 1.14, 1.22, 1.08], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: Easing.inOut(Easing.cubic),
  });

  // Movimento contínuo na parte 2 (300..594 -> 00:46s a 00:56s):
  // Pan + zoom suave percorrendo resumo -> cards "Quem paga quem" -> botões Pix sem ficar 1s parado
  const zoomLink = interpolate(frame, [285, 360, 450, 540, 594], [1.02, 1.15, 1.24, 1.18, 1.08], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: Easing.inOut(Easing.cubic),
  });
  const panLinkY = interpolate(frame, [285, 380, 480, 594], [40, 0, -95, -55], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  // Pills da fase 1 (0..285) escalonados a cada ~2s
  const pillsPix = [
    { txt: "QR Code Pix EMVCo", bg: C.okBg, fg: C.ok, delay: 14 },
    { txt: "CRC16-CCITT Oficial", bg: C.accent2Bg, fg: C.accent2, delay: 80 },
    { txt: "Cobrança WhatsApp", bg: C.accentBg, fg: C.accent, delay: 155 },
  ];

  // Cartões da fase 2 (285..594 -> 00:46s a 00:56s) escalonados a cada ~2,5s!
  const linkSteps = [
    { txt: "Link exclusivo /r/{token}", bg: C.accent2Bg, fg: C.accent2, delay: 300 },
    { txt: "Sem criar conta ou login", bg: C.okBg, fg: C.ok, delay: 380 },
    { txt: "Confere e paga na hora", bg: C.accentBg, fg: C.accent, delay: 465 },
  ];

  const activeList = showLink ? linkSteps : pillsPix;

  return (
    <SceneMotionWrap durationInFrames={594} enterFrom="bottom">
      <EditorialGridBg padding={vertical ? 44 : 68}>
        <div
          style={{
            display: "flex",
            flexDirection: vertical ? "column" : "row",
            height: "100%",
            gap: 36,
            alignItems: "center",
          }}
        >
          {/* Coluna esquerda: narrativa + cartões escalonados a cada <= 2,7s */}
          <div
            style={{
              flex: vertical ? "none" : "0 0 42%",
              display: "flex",
              flexDirection: "column",
              gap: 18,
            }}
          >
            <Badge
              text={showLink ? "ACESSO SEM LOGIN" : "PIX REAL PADRÃO EMVCO"}
              dot={C.ok}
              fg={C.ok}
            />
            <div
              style={{
                fontSize: vertical ? 40 : 50,
                fontWeight: 900,
                letterSpacing: "-0.025em",
                lineHeight: 1.08,
                color: C.ink,
              }}
            >
              {showLink ? (
                <>
                  Link público para{" "}
                  <span style={{ color: C.accent }}>acompanhar tudo</span>
                </>
              ) : (
                <>
                  QR Code Pix pronto{" "}
                  <span style={{ color: C.accent }}>e envio no WhatsApp</span>
                </>
              )}
            </div>
            <div style={{ fontSize: vertical ? 21 : 23, color: C.muted, lineHeight: 1.45 }}>
              {showLink
                ? "Seus amigos conferem os valores e pagam na hora, sem criar conta nem baixar nada."
                : "Cada acerto gera QR Code compatível com qualquer banco e mensagem pronta de cobrança."}
            </div>

            <div style={{ display: "flex", flexDirection: "column", gap: 10, marginTop: 4 }}>
              {activeList.map((p, idx) => {
                const sp = spring({
                  frame: Math.max(0, frame - p.delay),
                  fps,
                  config: { damping: 14, stiffness: 220 },
                });
                return (
                  <div
                    key={p.txt}
                    style={{
                      display: "flex",
                      alignItems: "center",
                      gap: 12,
                      background: C.panel,
                      border: `1.5px solid ${C.borderStrong}`,
                      borderRadius: 12,
                      padding: "11px 16px",
                      opacity: sp,
                      transform: `translateX(${interpolate(sp, [0, 1], [-24, 0])}px)`,
                      boxShadow: "0 8px 20px rgba(9,9,11,0.06)",
                    }}
                  >
                    <span
                      style={{
                        background: p.bg,
                        color: p.fg,
                        fontFamily: "'JetBrains Mono', monospace",
                        fontSize: 13,
                        fontWeight: 800,
                        padding: "4px 9px",
                        borderRadius: 7,
                      }}
                    >
                      0{idx + 1}
                    </span>
                    <span style={{ fontSize: 17, fontWeight: 700, color: C.ink }}>{p.txt}</span>
                  </div>
                );
              })}
            </div>
          </div>

          {/* Coluna direita: alternância entre Modal Pix/WhatsApp e Link Público com pan/zoom contínuo */}
          <div
            style={{
              flex: 1,
              width: "100%",
              height: vertical ? "58%" : "100%",
              position: "relative",
              background: C.panel,
              border: `1.5px solid ${C.borderStrong}`,
              borderRadius: 24,
              overflow: "hidden",
              boxShadow: "0 24px 60px rgba(9,9,11,0.12)",
            }}
          >
            <Img
              src={staticFile("studio-racha/mo03_tela_pix_whatsapp.png")}
              style={{
                position: "absolute",
                inset: 0,
                width: "100%",
                height: "100%",
                objectFit: "cover",
                opacity: 1 - tSwitch,
                transform: `scale(${zoomPix})`,
              }}
            />
            <Img
              src={staticFile("studio-racha/mo03_link_publico.png")}
              style={{
                position: "absolute",
                inset: 0,
                width: "100%",
                height: "100%",
                objectFit: "contain",
                background: "#FFFFFF",
                opacity: tSwitch,
                transform: `scale(${zoomLink}) translateY(${panLinkY}px)`,
              }}
            />
          </div>
        </div>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

/** mo04 (frames 1681..2116, dur 435): Mockups reais Desktop + Tablet + Celular + Fluxo Go */
const MultiplataformaGoScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const deskSp = spring({ frame: Math.max(0, frame - 8), fps, config: { damping: 16, stiffness: 180 } });
  const tabSp = spring({ frame: Math.max(0, frame - 55), fps, config: { damping: 15, stiffness: 190 } });
  const mobSp = spring({ frame: Math.max(0, frame - 105), fps, config: { damping: 14, stiffness: 200 } });

  const driftYDesk = Math.sin(frame * 0.04) * 4;
  const driftYTab = Math.sin(frame * 0.05 + 1.2) * 6;
  const driftYMob = Math.sin(frame * 0.06 + 2.4) * 7;

  const archNodes = [
    { title: "Go Binary", sub: "//go:embed web", cor: C.m1, delay: 180 },
    { title: "PWA Instalável", sub: "Navegador • Offline", cor: C.m2, delay: 255 },
    { title: "Servidor Leve", sub: "Sem dependências", cor: C.m3, delay: 330 },
  ];

  const camScale = interpolate(frame, [0, 435], [1.0, 1.05], { extrapolateRight: "clamp" });

  return (
    <SceneMotionWrap durationInFrames={435} enterFrom="right">
      <EditorialGridBg padding={vertical ? 40 : 56}>
        <div
          style={{
            display: "flex",
            flexDirection: "column",
            height: "100%",
            justifyContent: "space-between",
            transform: `scale(${camScale})`,
          }}
        >
          <div style={{ textAlign: "center" }}>
            <Badge text="PWA MULTIPLATAFORMA • BINÁRIO ÚNICO GO" dot={C.accent2} fg={C.accent2} />
            <div
              style={{
                marginTop: 10,
                fontSize: vertical ? 38 : 48,
                fontWeight: 900,
                letterSpacing: "-0.025em",
                color: C.ink,
              }}
            >
              Direto no navegador.{" "}
              <span style={{ color: C.accent }}>Leve em qualquer servidor.</span>
            </div>
          </div>

          {/* Palco com 3 Mockups reais de Dispositivos: Monitor Desktop + Tablet + Celular */}
          <div style={{ flex: 1, position: "relative", display: "flex", alignItems: "center", justifyContent: "center" }}>
            {/* 1. MOCKUP MONITOR DESKTOP */}
            <div
              style={{
                position: "absolute",
                left: vertical ? 24 : 56,
                top: vertical ? 30 : 18,
                width: vertical ? 920 : 1120,
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                opacity: deskSp,
                transform: `translateY(${interpolate(deskSp, [0, 1], [36, 0]) + driftYDesk}px) scale(${interpolate(deskSp, [0, 1], [0.94, 1])})`,
              }}
            >
              <div
                style={{
                  width: "100%",
                  height: vertical ? 480 : 600,
                  background: "#18181B",
                  borderRadius: 22,
                  padding: 13,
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
                      height: 28,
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
                    <Img
                      src={staticFile("studio-racha/mo04_desktop.png")}
                      style={{ width: "100%", height: "100%", objectFit: "cover", objectPosition: "top center" }}
                    />
                  </div>
                </div>
              </div>
              <div style={{ width: 140, height: 22, background: "#D4D4D8", borderBottomLeftRadius: 6, borderBottomRightRadius: 6 }} />
              <div style={{ width: 290, height: 9, background: "#A1A1AA", borderRadius: 99 }} />
            </div>

            {/* 2. MOCKUP TABLET */}
            <div
              style={{
                position: "absolute",
                right: vertical ? 110 : 250,
                bottom: vertical ? 180 : 18,
                width: vertical ? 380 : 375,
                height: vertical ? 500 : 505,
                background: "#18181B",
                borderRadius: 26,
                padding: 12,
                boxShadow: "0 28px 66px rgba(9,9,11,0.28)",
                opacity: tabSp,
                transform: `translateX(${interpolate(tabSp, [0, 1], [110, 0])}px) translateY(${driftYTab}px) scale(${interpolate(tabSp, [0, 1], [0.9, 1])})`,
                zIndex: 10,
                display: "flex",
                flexDirection: "column",
              }}
            >
              <div style={{ flex: 1, borderRadius: 16, overflow: "hidden", background: C.panel }}>
                <Img
                  src={staticFile("studio-racha/mo04_tablet.png")}
                  style={{ width: "100%", height: "100%", objectFit: "cover", objectPosition: "top" }}
                />
              </div>
              <div
                style={{
                  position: "absolute",
                  bottom: -13,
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

            {/* 3. MOCKUP CELULAR */}
            <div
              style={{
                position: "absolute",
                right: vertical ? 24 : 44,
                bottom: vertical ? 60 : 12,
                width: 228,
                height: 462,
                background: "#09090B",
                borderRadius: 34,
                padding: 9,
                boxShadow: "0 30px 72px rgba(9,9,11,0.34)",
                opacity: mobSp,
                transform: `translateY(${interpolate(mobSp, [0, 1], [120, 0]) + driftYMob}px) scale(${interpolate(mobSp, [0, 1], [0.88, 1])})`,
                zIndex: 20,
                display: "flex",
                flexDirection: "column",
              }}
            >
              <div
                style={{
                  position: "absolute",
                  top: 15,
                  left: "50%",
                  transform: "translateX(-50%)",
                  width: 68,
                  height: 15,
                  borderRadius: 99,
                  background: "#09090B",
                  zIndex: 5,
                }}
              />
              <div style={{ flex: 1, borderRadius: 25, overflow: "hidden", background: C.panel }}>
                <Img
                  src={staticFile("studio-racha/mo04_mobile.png")}
                  style={{ width: "100%", height: "100%", objectFit: "cover", objectPosition: "top" }}
                />
              </div>
              <div
                style={{
                  position: "absolute",
                  bottom: -13,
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

          {/* Fluxo arquitetural escalonado ao longo da fala seg10 */}
          <div
            style={{
              display: "flex",
              justifyContent: "center",
              alignItems: "center",
              gap: 16,
              flexWrap: "wrap",
              marginTop: 10,
            }}
          >
            {archNodes.map((n, idx) => {
              const sp = spring({
                frame: Math.max(0, frame - n.delay),
                fps,
                config: { damping: 16, stiffness: 210 },
              });
              return (
                <React.Fragment key={n.title}>
                  <div
                    style={{
                      background: C.panel,
                      border: `1.5px solid ${C.borderStrong}`,
                      borderRadius: 14,
                      padding: "10px 20px",
                      display: "flex",
                      alignItems: "center",
                      gap: 12,
                      opacity: sp,
                      transform: `scale(${interpolate(sp, [0, 1], [0.9, 1])})`,
                      boxShadow: "0 10px 24px rgba(9,9,11,0.08)",
                    }}
                  >
                    <span style={{ width: 12, height: 12, borderRadius: 3, background: n.cor }} />
                    <div>
                      <div style={{ fontSize: 17, fontWeight: 800, color: C.ink }}>{n.title}</div>
                      <div
                        style={{
                          fontFamily: "'JetBrains Mono', monospace",
                          fontSize: 12,
                          color: C.muted,
                        }}
                      >
                        {n.sub}
                      </div>
                    </div>
                  </div>
                  {idx < archNodes.length - 1 && (
                    <span style={{ fontSize: 22, fontWeight: 800, color: C.accent, opacity: sp }}>
                      →
                    </span>
                  )}
                </React.Fragment>
              );
            })}
          </div>
        </div>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

/** mo05 (frames 2116..2440, dur 324): Fechamento editorial padrão Studio Apps (2 logos + plataformas + URL) */
const OutroScene: React.FC<{ vertical: boolean }> = ({ vertical }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const s0 = spring({ frame, fps, config: { damping: 15, stiffness: 200 } });
  const s1 = spring({ frame: Math.max(0, frame - 25), fps, config: { damping: 16, stiffness: 200 } });
  const s2 = spring({ frame: Math.max(0, frame - 85), fps, config: { damping: 16, stiffness: 200 } });
  const s3 = spring({ frame: Math.max(0, frame - 160), fps, config: { damping: 16, stiffness: 200 } });
  const camZoom = interpolate(frame, [0, 324], [1.0, 1.05], { extrapolateRight: "clamp" });

  return (
    <SceneMotionWrap durationInFrames={324} enterFrom="zoom">
      <EditorialGridBg padding={72}>
        <AbsoluteFill
          style={{
            alignItems: "center",
            justifyContent: "center",
            padding: 40,
            transform: `scale(${camZoom})`,
          }}
        >
          <div
            style={{
              display: "flex",
              flexDirection: "column",
              alignItems: "center",
              gap: 26,
              textAlign: "center",
            }}
          >
            {/* Dois logos: Studio Racha • Studio Apps */}
            <div
              style={{
                display: "flex",
                alignItems: "center",
                gap: 24,
                opacity: s0,
                transform: `scale(${interpolate(s0, [0, 1], [0.85, 1])})`,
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
              <span style={{ fontWeight: 300, letterSpacing: "-0.02em", marginLeft: 16 }}>Racha</span>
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
                opacity: s3,
                transform: `translateY(${interpolate(s3, [0, 1], [20, 0])}px)`,
                boxShadow: "0 14px 36px rgba(9,9,11,0.16)",
              }}
            >
              {DOMINIO}
            </div>
            <div
              style={{
                fontFamily: "'JetBrains Mono', monospace",
                fontSize: 16,
                color: C.accent,
                fontWeight: 700,
                opacity: s3,
              }}
            >
              SUÍTE STUDIO APPS • hevertonperes.org • LICENÇA MIT
            </div>
          </div>
        </AbsoluteFill>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};

export const StudioRachaVideo: React.FC<{ vertical?: boolean }> = ({ vertical = false }) => {
  return (
    <AbsoluteFill style={{ backgroundColor: C.bg }}>
      {/* VOZ PRINCIPAL v01 (Thalita) */}
      <Sequence from={54}>
        <Audio src={staticFile("studio-racha/voz_v01.wav")} volume={1.0} />
      </Sequence>

      {/* CAMADA SFX (sincronizada por frame com eventos visíveis e transições) */}
      <Sequence from={6} durationInFrames={10}><Audio src={staticFile("studio-racha/sfx/bloco_01.wav")} volume={0.42} /></Sequence>
      <Sequence from={11} durationInFrames={10}><Audio src={staticFile("studio-racha/sfx/bloco_02.wav")} volume={0.44} /></Sequence>
      <Sequence from={16} durationInFrames={10}><Audio src={staticFile("studio-racha/sfx/bloco_03.wav")} volume={0.46} /></Sequence>
      <Sequence from={22} durationInFrames={18}><Audio src={staticFile("studio-racha/sfx/trava_45.wav")} volume={0.55} /></Sequence>
      <Sequence from={46} durationInFrames={14}><Audio src={staticFile("studio-racha/sfx/whoosh_editorial.wav")} volume={0.28} /></Sequence>
      <Sequence from={64} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={109} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={159} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={204} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={265} durationInFrames={10}><Audio src={staticFile("studio-racha/sfx/whoosh_rapido.wav")} volume={0.28} /></Sequence>
      <Sequence from={299} durationInFrames={16}><Audio src={staticFile("studio-racha/sfx/confirm_suave.wav")} volume={0.32} /></Sequence>
      <Sequence from={344} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={409} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={474} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={531} durationInFrames={14}><Audio src={staticFile("studio-racha/sfx/whoosh_editorial.wav")} volume={0.28} /></Sequence>
      <Sequence from={555} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={694} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={869} durationInFrames={16}><Audio src={staticFile("studio-racha/sfx/confirm_suave.wav")} volume={0.30} /></Sequence>
      <Sequence from={1079} durationInFrames={14}><Audio src={staticFile("studio-racha/sfx/whoosh_editorial.wav")} volume={0.28} /></Sequence>
      <Sequence from={1101} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={1167} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={1242} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={1367} durationInFrames={10}><Audio src={staticFile("studio-racha/sfx/whoosh_rapido.wav")} volume={0.28} /></Sequence>
      <Sequence from={1387} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={1467} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={1552} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={1673} durationInFrames={14}><Audio src={staticFile("studio-racha/sfx/whoosh_editorial.wav")} volume={0.28} /></Sequence>
      <Sequence from={1689} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={1736} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={1786} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_card.wav")} volume={0.26} /></Sequence>
      <Sequence from={1861} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={1936} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={2011} durationInFrames={8}><Audio src={staticFile("studio-racha/sfx/pop_tag.wav")} volume={0.25} /></Sequence>
      <Sequence from={2108} durationInFrames={14}><Audio src={staticFile("studio-racha/sfx/whoosh_editorial.wav")} volume={0.28} /></Sequence>
      <Sequence from={2116} durationInFrames={20}><Audio src={staticFile("studio-racha/sfx/confirm_suave.wav")} volume={0.36} /></Sequence>

      {/* mo00: Vinheta Studio Apps (1,8s = 54 frames) */}
      <Sequence from={0} durationInFrames={54}>
        <StudioAppsBlockIntro />
      </Sequence>

      {/* mo01: Gancho de dores -> Studio Racha */}
      <Sequence from={54} durationInFrames={485}>
        <HookScene vertical={vertical} />
      </Sequence>

      {/* mo02: Algoritmo de transferências mínimas + captura real */}
      <Sequence from={539} durationInFrames={548}>
        <AlgoritmoScene vertical={vertical} />
      </Sequence>

      {/* mo03: QR Code Pix EMVCo + WhatsApp + Link Público /r/{token} */}
      <Sequence from={1087} durationInFrames={594}>
        <PixWhatsappScene vertical={vertical} />
      </Sequence>

      {/* mo04: Trio PWA Multiplataforma + Binário Único Go */}
      <Sequence from={1681} durationInFrames={435}>
        <MultiplataformaGoScene vertical={vertical} />
      </Sequence>

      {/* mo05: Fechamento CTA */}
      <Sequence from={2116} durationInFrames={324}>
        <OutroScene vertical={vertical} />
      </Sequence>
    </AbsoluteFill>
  );
};
