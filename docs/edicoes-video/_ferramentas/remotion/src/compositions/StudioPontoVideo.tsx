import React from "react";
import {
  AbsoluteFill,
  Audio,
  continueRender,
  delayRender,
  Easing,
  Img,
  Internals,
  Sequence,
  interpolate,
  spring,
  staticFile,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import camData from "../../public/studio-ponto/camera_v01.json";
import { StudioAppsBlockIntro } from "../../../../../motion-style/library/StudioAppsBlockIntro";
import {
  DeviceMockup,
  FocusRing,
  mockupSize,
  mockupWidthForHeight,
} from "../../../../../motion-style/library/DeviceMockups";

/** Tokens da marca studio-ponto (brands/studio-ponto.json). Acento so em fundo ou borda. */
const C = {
  bg: "#F8F9FA",
  panel: "#FFFFFF",
  subtle: "#F3F4F6",
  border: "#E4E4E7",
  borderStrong: "#94A3B8",
  ink: "#111827",
  muted: "#4B5563",
  accent: "#FACC15",
  accent2: "#312E81",
  accent2Bg: "#E0E7FF",
  ok: "#064E3B",
  okBg: "#D1FAE5",
  danger: "#7F1D1D",
  dangerBg: "#FEE2E2",
};
const MONO = "'Noto Sans Mono', 'JetBrains Mono', monospace";
const DOMINIO = "studio-ponto.hevertonperes.org";
const A = (f: string) => staticFile(`studio-ponto/${f}`);
const NOWRAP: React.CSSProperties = { whiteSpace: "nowrap" };

/** Area util (regra anti-corte): titulo 56-190, conteudo 210-960, selos inferiores 960-1024; margem lateral 96 */
const CONTENT_TOP = 215;
const CONTENT_H = 735;

const ease = Easing.bezier(0.16, 1, 0.3, 1);

/** Entrada 12-18 frames com expo.out; devolve 0..1 */
const useIn = (start: number, dur = 15) => {
  const f = useCurrentFrame();
  return interpolate(f, [start, start + dur], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: ease,
  });
};

type CamItem = {
  id: string;
  de: number;
  ate: number;
  entra: number;
  sai: number;
  escala: number;
  tx: number;
  ty: number;
  janela: [number, number, number, number];
};
const CAMS = (camData as { cams: CamItem[] }).cams;
const pow2 = (p: number) => (p < 0.5 ? 2 * p * p : 1 - Math.pow(-2 * p + 2, 2) / 2);

/** Progresso 0..1 da camera no quadro absoluto: rampa de entrada, segura, rampa de saida (power2.inOut) */
const camAt = (abs: number): { c: CamItem; p: number } | null => {
  const c = CAMS.find((x) => abs >= x.de && abs <= x.ate);
  if (!c) return null;
  const pin = Math.min(1, (abs - c.de) / Math.max(1, c.entra));
  const pout = c.sai > 0 ? Math.min(1, (c.ate - abs) / c.sai) : 1;
  return { c, p: pow2(Math.max(0, Math.min(pin, pout))) };
};

/**
 * Deriva sutil (1.00x a 1.02x) mais a camera da etapa camera (aplicar_camera.py).
 * A camera so mexe nesta camada de conteudo: titulo e selos ficam fixos e nunca sao cortados nem cobertos.
 * A janela recorta so o excesso da camada, que o script ja garantiu estar dentro dela.
 */
const Drift: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const f = useCurrentFrame();
  const abs = Internals.useTimelinePosition();
  const { durationInFrames: d } = useVideoConfig();
  const s = interpolate(f, [0, d], [1, 1.02], { extrapolateRight: "clamp" });
  const cam = camAt(abs);
  const p = cam ? cam.p : 0;
  const sc = cam ? 1 + (cam.c.escala - 1) * p : 1;
  const tr = cam ? `translate(${cam.c.tx * p}px, ${cam.c.ty * p}px) scale(${sc})` : "none";
  const j = cam ? cam.c.janela : [0, 0, 1920, 1080];
  return (
    <AbsoluteFill style={{ transform: `scale(${s})`, clipPath: cam && p > 0 ? `inset(${j[1]}px ${1920 - j[2]}px ${1080 - j[3]}px ${j[0]}px)` : undefined }}>
      <AbsoluteFill style={{ transform: tr, transformOrigin: "0 0" }}>{children}</AbsoluteFill>
    </AbsoluteFill>
  );
};

const Grid: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const f = useCurrentFrame();
  return (
    <AbsoluteFill
      style={{
        backgroundColor: C.bg,
        backgroundImage:
          "linear-gradient(to right, rgba(228,228,231,0.65) 1px, transparent 1px), linear-gradient(to bottom, rgba(228,228,231,0.65) 1px, transparent 1px)",
        backgroundSize: "48px 48px",
        backgroundPosition: `${(f * 0.55) % 48}px ${(f * 0.3) % 48}px`,
        fontFamily: "Inter, 'Segoe UI', sans-serif",
        color: C.ink,
      }}
    >
      {children}
    </AbsoluteFill>
  );
};

/** Saida de cena: 6 frames de fade no fim */
const Wrap: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const f = useCurrentFrame();
  const { durationInFrames: d } = useVideoConfig();
  const o = interpolate(f, [d - 6, d], [1, 0], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  return <AbsoluteFill style={{ opacity: o }}>{children}</AbsoluteFill>;
};

const Title: React.FC<{ kicker: string; title: string; at?: number }> = ({ kicker, title, at = 0 }) => {
  const o = useIn(at);
  return (
    <div
      style={{
        position: "absolute",
        left: 96,
        top: 56,
        opacity: o,
        transform: `translateY(${(1 - o) * 18}px)`,
        ...NOWRAP,
      }}
    >
      <div style={{ fontFamily: MONO, fontSize: 22, fontWeight: 700, color: C.accent2, letterSpacing: "0.08em" }}>
        {kicker}
      </div>
      <div style={{ fontSize: 60, fontWeight: 900, letterSpacing: "-0.03em", marginTop: 8 }}>{title}</div>
    </div>
  );
};

type Tone = "accent" | "indigo" | "ok" | "danger" | "plain";

/** Pastilha de uma linha so: texto escuro, acento so no fundo ou borda */
const Chip: React.FC<{ text: string; at: number; tone?: Tone; size?: number }> = ({
  text,
  at,
  tone = "plain",
  size = 30,
}) => {
  const o = useIn(at, 14);
  const t = {
    accent: { bg: C.accent, fg: C.ink, bd: "#CA8A04" },
    indigo: { bg: C.accent2Bg, fg: C.accent2, bd: C.accent2 },
    ok: { bg: C.okBg, fg: C.ok, bd: C.ok },
    danger: { bg: C.dangerBg, fg: C.danger, bd: C.danger },
    plain: { bg: C.panel, fg: C.ink, bd: C.borderStrong },
  }[tone];
  return (
    <div
      style={{
        display: "inline-flex",
        alignItems: "center",
        background: t.bg,
        color: t.fg,
        border: `1px solid ${t.bd}`,
        borderRadius: 999,
        padding: "12px 26px",
        fontSize: size,
        fontWeight: 800,
        opacity: o,
        transform: `translateY(${(1 - o) * 16}px) scale(${0.92 + 0.08 * o})`,
        boxShadow: "0 8px 22px rgba(17,24,39,0.08)",
        ...NOWRAP,
      }}
    >
      {text}
    </div>
  );
};

const Card: React.FC<{
  at: number;
  w: number;
  h?: number;
  children: React.ReactNode;
  style?: React.CSSProperties;
  active?: boolean;
}> = ({ at, w, h, children, style, active }) => {
  const o = useIn(at, 16);
  return (
    <div
      style={{
        width: w,
        height: h,
        boxSizing: "border-box",
        background: C.panel,
        border: `1px solid ${active ? C.accent2 : C.borderStrong}`,
        borderRadius: 24,
        padding: 28,
        opacity: o,
        transform: `translateY(${(1 - o) * 28}px)`,
        boxShadow: "0 14px 36px rgba(17,24,39,0.10)",
        overflow: "hidden",
        ...style,
      }}
    >
      {children}
    </div>
  );
};

/** Posiciona um filho no centro horizontal da area util */
const Stage: React.FC<{ children: React.ReactNode; top?: number; height?: number; row?: boolean; gap?: number; align?: string }> = ({
  children,
  top = CONTENT_TOP,
  height = CONTENT_H,
  row,
  gap = 28,
  align = "center",
}) => (
  <div
    style={{
      position: "absolute",
      left: 96,
      right: 96,
      top,
      height,
      display: "flex",
      flexDirection: row ? "row" : "column",
      alignItems: align,
      justifyContent: "center",
      gap,
    }}
  >
    {children}
  </div>
);

const Logo: React.FC<{ size: number }> = ({ size }) => (
  <div
    style={{
      width: size,
      height: size,
      borderRadius: Math.round(size * 0.24),
      border: `1px solid ${C.borderStrong}`,
      overflow: "hidden",
      background: C.panel,
      boxShadow: "0 12px 30px rgba(17,24,39,0.12)",
      flexShrink: 0,
    }}
  >
    <Img src={A("mo03_logo_studio_ponto.png")} style={{ width: size, height: size, objectFit: "cover" }} />
  </div>
);

/* ---------- mo01: gancho (175 f) ---------- */
const PaperCard: React.FC<{ at: number; x: number; y: number; rot: number; label: string; body: React.ReactNode }> = ({
  at,
  x,
  y,
  rot,
  label,
  body,
}) => {
  const f = useCurrentFrame();
  const o = useIn(at, 16);
  const bob = Math.sin((f + x) / 16) * 8;
  return (
    <div
      style={{
        position: "absolute",
        left: x,
        top: y + bob,
        width: 440,
        boxSizing: "border-box",
        background: C.panel,
        border: `1px solid ${C.borderStrong}`,
        borderRadius: 20,
        padding: 26,
        opacity: o,
        transform: `rotate(${rot * o}deg) scale(${0.85 + 0.15 * o})`,
        boxShadow: "0 18px 44px rgba(17,24,39,0.14)",
      }}
    >
      <div style={{ fontFamily: MONO, fontSize: 20, fontWeight: 700, color: C.muted, marginBottom: 14, ...NOWRAP }}>{label}</div>
      {body}
    </div>
  );
};

const Hook: React.FC = () => {
  const sheet = [
    ["DIA", "HORAS", "EXTRA"],
    ["02", "8,0", "0,5"],
    ["03", "8,3", "0,8"],
    ["04", "7,9", "--"],
  ];
  return (
    <Wrap>
      <Grid>
        <Drift>
          <PaperCard
            at={0}
            x={130}
            y={250}
            rot={-4}
            label="CARTÃO DE PONTO"
            body={["08:02", "12:04", "13:01", "--:--"].map((t, i) => (
              <div key={i} style={{ fontFamily: MONO, fontSize: 34, fontWeight: 700, padding: "4px 0", borderBottom: `1px dashed ${C.borderStrong}`, ...NOWRAP }}>
                {t}
              </div>
            ))}
          />
          <PaperCard
            at={8}
            x={740}
            y={190}
            rot={3}
            label="CALCULADORA"
            body={
              <div style={{ fontFamily: MONO, fontSize: 52, fontWeight: 700, textAlign: "right", background: C.subtle, border: `1px solid ${C.border}`, borderRadius: 12, padding: 16, ...NOWRAP }}>
                7,5 × 1,5
              </div>
            }
          />
          <PaperCard
            at={16}
            x={1300}
            y={290}
            rot={-2}
            label="PLANILHA"
            body={sheet.map((row, i) => (
              <div key={i} style={{ display: "flex", marginBottom: 6 }}>
                {row.map((cell, j) => (
                  <div
                    key={j}
                    style={{
                      flex: 1,
                      height: 42,
                      boxSizing: "border-box",
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "center",
                      fontFamily: MONO,
                      fontSize: i === 0 ? 17 : 24,
                      fontWeight: 700,
                      color: i === 0 ? C.accent2 : C.ink,
                      background: i === 0 ? C.accent2Bg : C.panel,
                      border: `1px solid ${C.borderStrong}`,
                      ...NOWRAP,
                    }}
                  >
                    {cell}
                  </div>
                ))}
              </div>
            ))}
          />
        </Drift>
        <div style={{ position: "absolute", left: 0, right: 0, bottom: 150, display: "flex", justifyContent: "center", gap: 28 }}>
          <Chip text="Horas extras" at={5} tone="accent" size={38} />
          <Chip text="Intervalo" at={42} tone="indigo" size={38} />
          <Chip text="Adicional noturno" at={84} tone="plain" size={38} />
        </div>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo02: linha do dia (113 f) ---------- */
const DayLine: React.FC = () => {
  const f = useCurrentFrame();
  const marks = [
    { t: "08:00", x: 0.1, miss: false, l: "entrada" },
    { t: "12:00", x: 0.38, miss: false, l: "intervalo" },
    { t: "13:00", x: 0.62, miss: false, l: "volta" },
    { t: "--:--", x: 0.9, miss: true, l: "batida esquecida" },
  ];
  const bar = useIn(0, 30);
  const W = 1500;
  const wrong = useIn(101, 12);
  return (
    <Wrap>
      <Grid>
        <Title kicker="O DIA DE TRABALHO" title="Quatro batidas, uma esquecida" />
        <Drift>
          <Stage>
            <div style={{ position: "relative", width: W, height: 200 }}>
              <div style={{ position: "absolute", left: 0, top: 96, width: W * bar, height: 8, background: C.borderStrong, borderRadius: 4 }} />
              {marks.map((m, i) => {
                const o = useIn(10 + i * 12, 12);
                const pulse = m.miss ? 1 + 0.06 * Math.sin(f / 4) : 1;
                return (
                  <div key={i} style={{ position: "absolute", left: m.x * W - 130, top: 20, width: 260, textAlign: "center", opacity: o, ...NOWRAP }}>
                    <div style={{ fontFamily: MONO, fontSize: 30, fontWeight: 700, color: m.miss ? C.danger : C.ink }}>{m.t}</div>
                    <div
                      style={{
                        width: 44,
                        height: 44,
                        margin: "12px auto",
                        borderRadius: 22,
                        background: m.miss ? C.dangerBg : C.accent,
                        border: `2px ${m.miss ? "dashed" : "solid"} ${m.miss ? C.danger : "#CA8A04"}`,
                        transform: `scale(${pulse})`,
                      }}
                    />
                    <div style={{ fontSize: 24, fontWeight: 700, color: m.miss ? C.danger : C.muted }}>{m.l}</div>
                  </div>
                );
              })}
            </div>
          </Stage>
        </Drift>
        <div style={{ position: "absolute", left: 0, right: 0, bottom: 110, display: "flex", justifyContent: "center", opacity: wrong }}>
          <Chip text="Banco de horas: saldo errado" at={101} tone="danger" size={38} />
        </div>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo03: revelacao do logo (59 f) ---------- */
const Reveal: React.FC = () => {
  const f = useCurrentFrame();
  const { fps } = useVideoConfig();
  const s = spring({ frame: f, fps, config: { damping: 16, stiffness: 180, mass: 0.8 } });
  const w = useIn(18, 14);
  return (
    <Wrap>
      <Grid>
        <Drift>
          <Stage row gap={36}>
            <div style={{ transform: `scale(${0.6 + 0.4 * s})`, opacity: s }}>
              <Logo size={200} />
            </div>
            <div style={{ fontSize: 120, letterSpacing: "-0.04em", opacity: w, transform: `translateX(${(1 - w) * -30}px)`, ...NOWRAP }}>
              <span style={{ fontWeight: 900 }}>Studio</span>
              <span style={{ fontWeight: 300, marginLeft: 20 }}>Ponto</span>
            </div>
          </Stage>
        </Drift>
      </Grid>
    </Wrap>
  );
};

/* ---------- capturas em mockup de desktop: mo04, mo05, mo06, mo12 ---------- */
/** Botao principal "Registrar" e link "Saida Direta" na captura 1920x1080 (em % da tela, medido por pixels) */
const RING_PRIMARY = { x: 53.2, y: 19.0, w: 23.9, h: 4.8 };
const RING_SAIDA = { x: 53.2, y: 24.6, w: 5.8, h: 2.9 };

const DesktopShot: React.FC<{
  src: string;
  ring?: { x: number; y: number; w: number; h: number; at: number };
}> = ({ src, ring }) => {
  const o = useIn(0, 14);
  const w = mockupWidthForHeight("desktop", CONTENT_H - 10);
  const ro = ring ? useIn(ring.at, 12) : 0;
  return (
    <div style={{ position: "absolute", left: (1920 - w) / 2, top: CONTENT_TOP, opacity: o, transform: `translateY(${(1 - o) * 24}px)` }}>
      <DeviceMockup kind="desktop" width={w} src={src}>
        {ring && <FocusRing x={ring.x} y={ring.y} w={ring.w} h={ring.h} opacity={ro} />}
      </DeviceMockup>
    </div>
  );
};

const ShotScene: React.FC<{
  kicker: string;
  title: string;
  images: { src: string; at: number }[];
  ring?: { x: number; y: number; w: number; h: number; at: number };
  chips?: { text: string; at: number; tone?: Tone }[];
  callout?: { text: string; at: number };
}> = ({ kicker, title, images, ring, chips = [], callout }) => {
  const f = useCurrentFrame();
  const cur = [...images].reverse().find((im) => f >= im.at) ?? images[0];
  const chip = [...chips].reverse().find((c) => f >= c.at);
  const co = callout ? useIn(callout.at, 14) : 0;
  return (
    <Wrap>
      <Grid>
        <Title kicker={kicker} title={title} />
        <Drift>
          <DesktopShot src={A(cur.src)} ring={ring} />
        </Drift>
        <div style={{ position: "absolute", right: 96, top: 78 }}>
          {chip && <Chip key={chip.text} text={chip.text} at={chip.at} tone={chip.tone} size={34} />}
          {callout && (
            <div
              style={{
                background: C.ink,
                color: "#FAFAFA",
                fontFamily: MONO,
                fontSize: 32,
                fontWeight: 700,
                padding: "16px 28px",
                borderRadius: 14,
                opacity: co,
                transform: `translateY(${(1 - co) * 20}px)`,
                ...NOWRAP,
              }}
            >
              {callout.text}
            </div>
          )}
        </div>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo07: KPIs (146 f) ---------- */
const Kpis: React.FC = () => {
  const kp = [
    { l: "BANCO DE HORAS", v: "+03h 20min", at: 14, tone: C.ok },
    { l: "ADICIONAL NOTURNO", v: "02h 45min", at: 71, tone: C.accent2 },
    { l: "VALOR ESTIMADO", v: "R$ 1.284,00", at: 116, tone: C.ink },
  ];
  const f = useCurrentFrame();
  return (
    <Wrap>
      <Grid>
        <Title kicker="FIM DO DIA" title="O painel faz a conta" />
        <Drift>
          <Stage row gap={36}>
            {kp.map((k, i) => {
              const n = interpolate(f, [k.at, k.at + 20], [0.85, 1], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
              return (
                <Card key={i} at={k.at} w={520} h={300} active={f >= k.at}>
                  <div style={{ fontFamily: MONO, fontSize: 24, fontWeight: 700, color: C.muted, ...NOWRAP }}>{k.l}</div>
                  <div style={{ fontSize: 62, fontWeight: 900, letterSpacing: "-0.03em", color: k.tone, marginTop: 56, transform: `scale(${n})`, transformOrigin: "left", ...NOWRAP }}>
                    {k.v}
                  </div>
                </Card>
              );
            })}
          </Stage>
        </Drift>
        <div style={{ position: "absolute", right: 96, bottom: 70, fontFamily: MONO, fontSize: 22, color: C.muted, ...NOWRAP }}>
          Valores fictícios para demonstração
        </div>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo08: escalas (116 f) ---------- */
const Escalas: React.FC = () => {
  const items = ["5x2", "6x1", "12x36", "24x72", "Doméstica LC 150", "Autônomo"];
  const f = useCurrentFrame();
  return (
    <Wrap>
      <Grid>
        <Title kicker="ESCALA" title="Seis regimes de trabalho" />
        <Drift>
          <Stage>
            <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 440px)", gap: 32 }}>
              {items.map((t, i) => {
                const o = useIn(i * 7, 16);
                const hot = (i === 0 && f >= 60) || (f >= 87 && i > 0);
                return (
                  <div
                    key={t}
                    style={{
                      height: 190,
                      background: hot ? C.accent : C.panel,
                      color: C.ink,
                      border: `1px solid ${hot ? "#CA8A04" : C.borderStrong}`,
                      borderRadius: 24,
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "center",
                      fontSize: t.length > 8 ? 38 : 64,
                      fontWeight: 900,
                      opacity: o,
                      transform: `translateY(${(1 - o) * 30}px)`,
                      boxShadow: "0 14px 36px rgba(17,24,39,0.10)",
                      ...NOWRAP,
                    }}
                  >
                    {t}
                  </div>
                );
              })}
            </div>
          </Stage>
        </Drift>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo09: adicional noturno (204 f) ---------- */
const Noturno: React.FC = () => {
  const f = useCurrentFrame();
  const band = useIn(49, 20);
  const mins = Math.round(interpolate(f, [145, 175], [60, 52.5], { extrapolateLeft: "clamp", extrapolateRight: "clamp" }) * 10) / 10;
  const H = 130; // px por hora, 20h a 07h
  const marks = [
    ["20h", 0],
    ["22h", 2],
    ["00h", 4],
    ["02h", 6],
    ["04h", 8],
    ["05h", 9],
    ["07h", 11],
  ] as [string, number][];
  return (
    <Wrap>
      <Grid>
        <Title kicker="ADICIONAL NOTURNO" title="A hora noturna é mais curta" />
        <Drift>
          <Stage>
            <div style={{ position: "relative", width: 11 * H, height: 200 }}>
              <div style={{ position: "absolute", left: 0, top: 70, width: 11 * H, height: 60, boxSizing: "border-box", background: C.panel, border: `1px solid ${C.borderStrong}`, borderRadius: 14 }} />
              <div style={{ position: "absolute", left: 2 * H, top: 70, width: 7 * H * band, height: 60, background: C.accent2, borderRadius: 14, overflow: "hidden" }}>
                <div style={{ fontFamily: MONO, fontSize: 30, fontWeight: 700, color: "#FAFAFA", lineHeight: "60px", textAlign: "center", ...NOWRAP }}>22h – 05h</div>
              </div>
              {marks.map(([h, k]) => (
                <div key={h} style={{ position: "absolute", left: k * H - 40, top: 150, width: 80, textAlign: "center", fontFamily: MONO, fontSize: 24, fontWeight: 700, color: C.muted, ...NOWRAP }}>
                  {h}
                </div>
              ))}
            </div>
          </Stage>
        </Drift>
        <div style={{ position: "absolute", left: 0, right: 0, bottom: 110, display: "flex", justifyContent: "center", gap: 28, alignItems: "center" }}>
          <Chip text={`60 min → ${mins.toFixed(1).replace(".", ",")} min`} at={145} tone="accent" size={44} />
          <Chip text="Adicional de 20%" at={160} tone="indigo" size={36} />
        </div>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo10: tolerancia (132 f) ---------- */
const Tolerancia: React.FC = () => {
  const rule = useIn(0, 30);
  const bar = useIn(40, 16);
  const seal = useIn(67, 14);
  const art = useIn(67, 12);
  const hint = useIn(20, 14);
  return (
    <Wrap>
      <Grid>
        <Title kicker="TOLERÂNCIA" title="Dez minutos que não contam" />
        <Drift>
          <Stage>
            <div style={{ position: "relative", width: 1500, height: 220 }}>
              <div style={{ position: "absolute", left: 0, top: 90, width: 1500 * rule, height: 8, background: C.borderStrong, borderRadius: 4 }} />
              <div style={{ position: "absolute", left: 420, top: 60, width: 400 * bar, height: 70, background: C.accent, border: "1px solid #CA8A04", borderRadius: 12 }} />
              <div style={{ position: "absolute", left: 420, top: 150, width: 400, textAlign: "center", fontFamily: MONO, fontSize: 30, fontWeight: 700, opacity: bar, ...NOWRAP }}>10 min</div>
              <div style={{ position: "absolute", left: 880, top: 52, opacity: seal }}>
                <Chip text="Dentro da tolerância" at={67} tone="ok" size={34} />
              </div>
              <div style={{ position: "absolute", left: 0, top: 150, fontFamily: MONO, fontSize: 26, fontWeight: 700, color: C.accent2, opacity: art, ...NOWRAP }}>
                CLT, art. 58
              </div>
            </div>
          </Stage>
        </Drift>
        <div style={{ position: "absolute", left: 0, right: 0, bottom: 110, display: "flex", justifyContent: "center" }}>
          <div style={{ fontSize: 32, color: C.muted, fontWeight: 600, opacity: hint, ...NOWRAP }}>
            A variação de até 10 minutos é absorvida
          </div>
        </div>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo11: extras (128 f) ---------- */
const Extras: React.FC = () => {
  const f = useCurrentFrame();
  const arrow = useIn(103, 14);
  const big: React.CSSProperties = { fontSize: 92, fontWeight: 900, marginTop: 44, letterSpacing: "-0.02em", ...NOWRAP };
  const lab: React.CSSProperties = { fontFamily: MONO, fontSize: 24, fontWeight: 700, color: C.muted, ...NOWRAP };
  return (
    <Wrap>
      <Grid>
        <Title kicker="HORAS EXTRAS" title="Dois adicionais, um valor hora" />
        <Drift>
          <Stage row gap={36}>
            <Card at={52} w={440} h={300} active={f >= 52}>
              <div style={lab}>DIA ÚTIL</div>
              <div style={big}>+50%</div>
            </Card>
            <Card at={76} w={440} h={300} active={f >= 76}>
              <div style={lab}>DOMINGO E FERIADO</div>
              <div style={big}>+100%</div>
            </Card>
            <div style={{ fontSize: 72, fontWeight: 900, opacity: arrow, color: C.accent2, ...NOWRAP }}>→</div>
            <Card at={103} w={520} h={300} active>
              <div style={lab}>VALOR HORA</div>
              <div style={{ ...big, fontSize: 84 }}>R$ 38,50</div>
              <div style={{ fontSize: 22, color: C.muted, marginTop: 10, ...NOWRAP }}>valor fictício</div>
            </Card>
          </Stage>
        </Drift>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo13: tres arquivos (179 f) ---------- */
const Arquivos: React.FC = () => {
  const f = useCurrentFrame();
  const files = [
    { n: "PDF", s: "Prévia em modal", ic: "mo13_icone_pdf.svg", at: 28 },
    { n: "Folha em branco", s: "Para assinatura", ic: "mo13_icone_folha_branca.svg", at: 73 },
    { n: "CSV", s: "Horas decimais", ic: "mo13_icone_csv.svg", at: 118 },
  ];
  return (
    <Wrap>
      <Grid>
        <Title kicker="EXPORTAÇÃO" title="Do espelho para três arquivos" />
        <Drift>
          <Stage row gap={40}>
            {files.map((x, i) => (
              <Card key={i} at={x.at} w={480} h={380} active={f >= x.at && (i === 2 || f < files[i + 1].at)}>
                <Img src={A(x.ic)} style={{ width: 120, height: 120 }} />
                <div style={{ fontSize: 44, fontWeight: 900, marginTop: 28, ...NOWRAP }}>{x.n}</div>
                <div style={{ fontSize: 28, color: C.muted, marginTop: 8, ...NOWRAP }}>{x.s}</div>
              </Card>
            ))}
          </Stage>
        </Drift>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo14: link publico no celular (154 f) ---------- */
const LinkPublico: React.FC = () => {
  const phone = useIn(20, 18);
  const w = mockupWidthForHeight("phone-portrait", CONTENT_H - 10);
  return (
    <Wrap>
      <Grid>
        <Title kicker="COMPROVANTE PÚBLICO" title="Abre sem login" />
        <Drift>
          <div style={{ position: "absolute", left: 360, top: CONTENT_TOP, opacity: phone, transform: `translateY(${(1 - phone) * 50}px)` }}>
            <DeviceMockup kind="phone-portrait" width={w} src={A("mo14_link_publico_mobile.png")} />
          </div>
          <div style={{ position: "absolute", left: 360 + w + 110, top: CONTENT_TOP + 150, display: "flex", flexDirection: "column", gap: 28, alignItems: "flex-start" }}>
            <div style={{ fontFamily: MONO, fontSize: 30, fontWeight: 700, background: C.ink, color: "#FAFAFA", padding: "16px 26px", borderRadius: 12, opacity: useIn(47, 14), ...NOWRAP }}>
              /p/a1b2c3d4e5f6
            </div>
            <Chip text="Comprovante público verificado" at={47} tone="ok" size={32} />
            <Chip text="Selo SHA-256" at={80} tone="indigo" size={32} />
            <Chip text="Enviar pelo WhatsApp" at={116} tone="accent" size={32} />
            <div style={{ fontSize: 22, color: C.muted, opacity: useIn(47, 14), ...NOWRAP }}>Token fictício</div>
          </div>
        </Drift>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo15: trio de dispositivos (162 f) ---------- */
const Trio: React.FC = () => {
  const f = useCurrentFrame();
  const dark = f >= 80;
  const t = dark ? "escuro" : "claro";
  const mode = dark ? "dark" : "light";
  const dw = 760;
  const tw = mockupWidthForHeight("tablet-portrait", 560);
  const pw = mockupWidthForHeight("phone-portrait", 560);
  const dh = mockupSize("desktop", dw).height;
  return (
    <Wrap>
      <Grid>
        <Title kicker="MULTIPLATAFORMA" title="Computador, tablet e celular" />
        <Drift>
          <Stage row gap={56} height={620} align="flex-end">
            <div style={{ opacity: useIn(37, 14), height: dh }}>
              <DeviceMockup kind="desktop" width={dw} src={A(`mo15_desktop_${t}.png`)} mode={mode} />
            </div>
            <div style={{ opacity: useIn(50, 14) }}>
              <DeviceMockup kind="tablet-portrait" width={tw} src={A(`mo15_tablet_${t}.png`)} mode={mode} />
            </div>
            <div style={{ opacity: useIn(62, 14) }}>
              <DeviceMockup kind="phone-portrait" width={pw} src={A(`mo15_mobile_${t}.png`)} mode={mode} />
            </div>
          </Stage>
        </Drift>
        <div style={{ position: "absolute", left: 0, right: 0, bottom: 70, display: "flex", justifyContent: "center", gap: 24 }}>
          <Chip text="Instalar app (PWA)" at={94} tone="accent" size={34} />
          <Chip text="Android e iPhone" at={118} tone="indigo" size={34} />
          <Chip text={dark ? "Tema escuro" : "Tema claro"} at={0} tone="plain" size={34} />
        </div>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo16: fluxo (210 f) ---------- */
const Fluxo: React.FC = () => {
  const nodes = [
    { t: "Binário único Go", at: 61 },
    { t: "Interface embarcada", at: 115 },
    { t: "Login único Studio Apps", at: 148 },
  ];
  const f = useCurrentFrame();
  return (
    <Wrap>
      <Grid>
        <Title kicker="ARQUITETURA" title="Um arquivo, nenhuma dependência" />
        <Drift>
          <Stage row gap={0}>
            {nodes.map((n, i) => {
              const line = useIn(n.at - 14, 14);
              return (
                <React.Fragment key={i}>
                  {i > 0 && <div style={{ width: 90 * line, height: 6, background: C.accent2, borderRadius: 3 }} />}
                  <Card at={n.at} w={500} h={200} active={f >= n.at} style={{ display: "flex", alignItems: "center", justifyContent: "center", textAlign: "center" }}>
                    <div style={{ fontSize: 30, fontWeight: 900, lineHeight: 1.15, ...NOWRAP }}>{n.t}</div>
                  </Card>
                </React.Fragment>
              );
            })}
          </Stage>
        </Drift>
      </Grid>
    </Wrap>
  );
};

/* ---------- mo17: fechamento no padrao Studio Apps (269 f) ---------- */
const Outro: React.FC = () => {
  const phrase = useIn(2, 18);
  const phraseOut = interpolate(useCurrentFrame(), [90, 100], [1, 0], { extrapolateLeft: "clamp", extrapolateRight: "clamp" });
  const s0 = useIn(103, 16);
  const s1 = useIn(112, 16);
  const s2 = useIn(135, 16);
  const s3 = useIn(169, 16);
  const s4 = useIn(178, 16);
  return (
    <Wrap>
      <Grid>
        <AbsoluteFill style={{ justifyContent: "center", alignItems: "center", opacity: phrase * phraseOut }}>
          <div style={{ fontSize: 80, fontWeight: 900, letterSpacing: "-0.03em", textAlign: "center", lineHeight: 1.12, transform: `translateY(${(1 - phrase) * 24}px)`, ...NOWRAP }}>
            Menos conta de cabeça,
            <br />
            mais jornada comprovada
          </div>
        </AbsoluteFill>
        <AbsoluteFill style={{ justifyContent: "center", alignItems: "center", flexDirection: "column", gap: 26 }}>
          <div style={{ display: "flex", alignItems: "center", gap: 24, opacity: s0, transform: `scale(${0.85 + 0.15 * s0})` }}>
            <Logo size={118} />
            <span style={{ fontSize: 38, fontWeight: 300, color: C.muted }}>•</span>
            <svg width={118} height={118} viewBox="0 0 128 128">
              <rect x="4" y="4" width="120" height="120" rx="28" fill="#09090B" />
              <rect x="24" y="30" width="34" height="34" rx="2" fill="#96A0F8" />
              <rect x="24" y="69" width="34" height="34" rx="2" fill="#5EEAD4" />
              <rect x="63" y="69" width="34" height="34" rx="2" fill="#FCD34D" />
              <rect x="69" y="25" width="31" height="31" rx="2" fill="#FDA4AF" transform="rotate(45 84.5 40.5)" />
            </svg>
          </div>
          <div style={{ fontSize: 84, letterSpacing: "-0.03em", opacity: s1, ...NOWRAP }}>
            <span style={{ fontWeight: 900 }}>Studio</span>
            <span style={{ fontWeight: 300, letterSpacing: "-0.02em", marginLeft: 16 }}>Ponto</span>
          </div>
          <div style={{ fontSize: 30, color: C.muted, opacity: s2, ...NOWRAP }}>Windows • macOS • Linux • iOS • Android</div>
          <div
            style={{
              marginTop: 6,
              background: C.ink,
              color: "#FAFAFA",
              borderRadius: 14,
              padding: "18px 34px",
              fontFamily: MONO,
              fontSize: 28,
              fontWeight: 700,
              opacity: s3,
              transform: `translateY(${(1 - s3) * 20}px)`,
              boxShadow: "0 14px 36px rgba(17,24,39,0.16)",
              ...NOWRAP,
            }}
          >
            {DOMINIO}
          </div>
          <div style={{ fontFamily: MONO, fontSize: 18, color: C.accent2, fontWeight: 700, opacity: s4, ...NOWRAP }}>
            SUÍTE STUDIO APPS • hevertonperes.org • LICENÇA MIT
          </div>
        </AbsoluteFill>
      </Grid>
    </Wrap>
  );
};

/** Verificador de layout (so com audit=true): loga texto que sai da moldura, quebra de linha em selo ou fuga da area segura */
const Guard: React.FC = () => {
  const f = useCurrentFrame();
  const ref = React.useRef<HTMLDivElement>(null);
  const run = () => {
    const root = ref.current?.parentElement;
    if (!root) return;
    const issues: string[] = [];
    root.querySelectorAll<HTMLElement>("*").forEach((el) => {
      if (el.closest("svg") || el.children.length > 0) return;
      const txt = (el.textContent || "").trim();
      if (!txt) return;
      const rr = el.getBoundingClientRect();
      if (rr.width === 0) return;
      const r = rr;
      const lineH = parseFloat(getComputedStyle(el).lineHeight) || parseFloat(getComputedStyle(el).fontSize) * 1.2;
      const lines = Math.round(r.height / lineH);
      const nowrap = getComputedStyle(el).whiteSpace === "nowrap";
      if (!nowrap && lines > 1) issues.push(`QUEBRA "${txt}" (${lines} linhas)`);
      if (r.left < 40 || r.right > 1880 || r.top < 30 || r.bottom > 1050) issues.push(`FORA_DA_AREA "${txt}" [${Math.round(r.left)},${Math.round(r.top)},${Math.round(r.right)},${Math.round(r.bottom)}]`);
      let p = el.parentElement;
      while (p && p !== root) {
        const cs = getComputedStyle(p);
        if (parseFloat(cs.borderTopWidth) > 0 && cs.backgroundColor !== "rgba(0, 0, 0, 0)") {
          const pr = p.getBoundingClientRect();
          if (rr.left < pr.left - 1 || rr.right > pr.right + 1 || rr.top < pr.top - 1 || rr.bottom > pr.bottom + 1) {
            issues.push(`TRANSBORDA "${txt}" na moldura (${Math.round(rr.right - pr.right)}px dir, ${Math.round(rr.bottom - pr.bottom)}px baixo)`);
          }
          break;
        }
        p = p.parentElement;
      }
    });
    issues.forEach((m) => console.log(`AUDIT f${f} ${m}`));
    if (issues.length === 0) console.log(`AUDIT f${f} OK`);
  };
  React.useEffect(() => {
    const h = delayRender("audit");
    const t = setTimeout(() => {
      try {
        run();
      } finally {
        continueRender(h);
      }
    }, 600);
    return () => clearTimeout(t);
  }, [f]);
  return <div ref={ref} style={{ display: "none" }} />;
};

/* ---------- composicao completa (2605 f) ---------- */
export const StudioPontoVideo: React.FC<{ audio?: boolean; audit?: boolean }> = ({ audio = true, audit = false }) => {
  return (
    <AbsoluteFill style={{ backgroundColor: C.bg }}>
      {audit && <Guard />}
      {audio && (
        <Sequence from={54}>
          <Audio src={A("voz_cortes_v01.wav")} volume={1.0} />
        </Sequence>
      )}
      <Sequence from={0} durationInFrames={54}><StudioAppsBlockIntro /></Sequence>
      <Sequence from={54} durationInFrames={175}><Hook /></Sequence>
      <Sequence from={229} durationInFrames={113}><DayLine /></Sequence>
      <Sequence from={342} durationInFrames={59}><Reveal /></Sequence>
      <Sequence from={401} durationInFrames={104}>
        <ShotScene kicker="BATER PONTO" title="Um toque" images={[{ src: "mo04_bater_ponto.png", at: 0 }]} ring={{ ...RING_PRIMARY, at: 70 }} chips={[{ text: "Registrar entrada", at: 91, tone: "accent" }]} />
      </Sequence>
      <Sequence from={505} durationInFrames={212}>
        <ShotScene
          kicker="QUATRO CLIQUES"
          title="O mesmo botão muda"
          images={[
            { src: "mo05_bater_ponto_1.png", at: 0 },
            { src: "mo05_bater_ponto_2.png", at: 27 },
            { src: "mo05_bater_ponto_3.png", at: 70 },
            { src: "mo05_bater_ponto_4.png", at: 97 },
            { src: "mo05_bater_ponto_5.png", at: 120 },
          ]}
          ring={{ ...RING_PRIMARY, at: 0 }}
          chips={[
            { text: "Entrada", at: 4, tone: "accent" },
            { text: "Iniciar intervalo", at: 27, tone: "indigo" },
            { text: "Voltar do intervalo", at: 70, tone: "plain" },
            { text: "Registrar saída", at: 97, tone: "ok" },
          ]}
        />
      </Sequence>
      <Sequence from={717} durationInFrames={97}>
        <ShotScene kicker="SEM INTERVALO" title="Saída direta" images={[{ src: "mo06_saida_direta.png", at: 0 }]} ring={{ ...RING_SAIDA, at: 60 }} callout={{ text: "Sem intervalo → Saída direta", at: 75 }} />
      </Sequence>
      <Sequence from={814} durationInFrames={146}><Kpis /></Sequence>
      <Sequence from={960} durationInFrames={116}><Escalas /></Sequence>
      <Sequence from={1076} durationInFrames={204}><Noturno /></Sequence>
      <Sequence from={1280} durationInFrames={132}><Tolerancia /></Sequence>
      <Sequence from={1412} durationInFrames={128}><Extras /></Sequence>
      <Sequence from={1540} durationInFrames={91}>
        <ShotScene
          kicker="ESPELHO MENSAL"
          title="O mês inteiro numa tabela"
          images={[
            { src: "mo12_espelho_mensal.png", at: 0 },
            { src: "mo12_modal_batida.png", at: 50 },
          ]}
          chips={[{ text: "Edite a batida esquecida", at: 50, tone: "accent" }]}
        />
      </Sequence>
      <Sequence from={1631} durationInFrames={179}><Arquivos /></Sequence>
      <Sequence from={1810} durationInFrames={154}><LinkPublico /></Sequence>
      <Sequence from={1964} durationInFrames={162}><Trio /></Sequence>
      <Sequence from={2126} durationInFrames={210}><Fluxo /></Sequence>
      <Sequence from={2336} durationInFrames={269}><Outro /></Sequence>
    </AbsoluteFill>
  );
};
