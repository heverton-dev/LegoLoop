import React from "react";
import {
  AbsoluteFill,
  interpolate,
  spring,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import { TransitionSeries, springTiming } from "@remotion/transitions";
import { slide } from "@remotion/transitions/slide";
import { wipe } from "@remotion/transitions/wipe";
import {
  CURVA_PRO,
  FONTES,
  GraoSutil,
  RevelarLinha,
  TrilhaComFade,
  useEspectro,
} from "./shared";

// ============================================================================
// 01. EDITORIAL MONOCROMATICO (Claro Papel & Tinta - 480f = 16s @ 30fps)
// ============================================================================
export const Lab01EditorialMono: React.FC = () => {
  const frame = useCurrentFrame();
  const { bass } = useEspectro("editorial-dinamica-01.wav", 32);
  const linha = interpolate(frame, [10, 60], [0, 100], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });
  const bloco = Math.floor(frame / 160);
  const subProgress = interpolate(frame % 160, [0, 28], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });

  const capitulos = [
    {
      num: "CAP. 01",
      leve: "Tipografia como",
      forte: "arquitetura",
      italico: "pura.",
      nota: "Papel #F7F5F0 e Tinta #0B0B0B com contraste 18.2:1",
    },
    {
      num: "CAP. 02",
      leve: "Ritmo visual em",
      forte: "cortes secos",
      italico: "precisos.",
      nota: "Hierarquia editorial 300 / 800 / Instrument Serif",
    },
    {
      num: "CAP. 03",
      leve: "Zero ruido,",
      forte: "maxima",
      italico: "clareza.",
      nota: "Exportacao Clean Feed 1080x1920 @ CRF 14",
    },
  ];
  const atual = capitulos[Math.min(2, bloco)];

  return (
    <AbsoluteFill style={{ backgroundColor: "#F7F5F0", padding: "120px 76px" }}>
      <TrilhaComFade arquivo="editorial-dinamica-01.wav" />
      <GraoSutil opacidade={0.03} id="grao01" />

      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          borderBottom: "2px solid #0B0B0B",
          paddingBottom: 20,
          fontFamily: FONTES.mono,
          fontSize: 20,
          color: "#0B0B0B",
        }}
      >
        <span>EDICAO MONO // 01</span>
        <span>{atual.num}</span>
      </div>

      <div
        style={{
          flex: 1,
          display: "flex",
          flexDirection: "column",
          justifyContent: "center",
          gap: 24,
          opacity: subProgress,
          transform: `translateY(${(1 - subProgress) * 28}px)`,
        }}
      >
        <div
          style={{
            fontFamily: FONTES.sans,
            fontWeight: 300,
            fontSize: 78,
            lineHeight: 1.05,
            color: "#3F3F46",
            letterSpacing: -2,
          }}
        >
          {atual.leve}
        </div>
        <div
          style={{
            fontFamily: FONTES.sans,
            fontWeight: 800,
            fontSize: 92,
            lineHeight: 1.0,
            color: "#0B0B0B",
            letterSpacing: -3,
          }}
        >
          {atual.forte}
        </div>
        <div
          style={{
            fontFamily: FONTES.serifItalic,
            fontStyle: "italic",
            fontSize: 108,
            lineHeight: 1.0,
            color: "#0B0B0B",
          }}
        >
          {atual.italico}
        </div>

        <div
          style={{
            height: 3,
            width: `${linha}%`,
            backgroundColor: "#0B0B0B",
            marginTop: 20,
          }}
        />
        <div
          style={{
            fontFamily: FONTES.mono,
            fontSize: 22,
            color: "#27272A",
            lineHeight: 1.5,
          }}
        >
          {atual.nota}
        </div>
      </div>

      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          borderTop: "1px solid rgba(11,11,11,0.22)",
          paddingTop: 22,
          fontFamily: FONTES.mono,
          fontSize: 19,
          color: "#0B0B0B",
        }}
      >
        <span>LEGOLOOP // EDITORIAL</span>
        <div
          style={{
            width: 54,
            height: 10,
            backgroundColor: "#0B0B0B",
            transform: `scaleX(${0.6 + bass * 1.4})`,
            transformOrigin: "right",
          }}
        />
      </div>
    </AbsoluteFill>
  );
};

// ============================================================================
// 02. HARDWARE 3D ESPECULAR (Escuro Grafite + Cobre/Ambar - 540f = 18s)
// ============================================================================
export const Lab02Hardware3D: React.FC = () => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const { bass } = useEspectro("futurista-pulse-01.wav", 32);

  const entrada = spring({
    frame,
    fps,
    config: { damping: 24, stiffness: 120 },
  });
  const rotY = interpolate(frame, [0, 540], [-14, 14]);
  const rotX = 12 + Math.sin(frame / 35) * 4;
  const reflexo = interpolate(frame % 180, [0, 180], [-120, 220]);

  const specs = [
    { rotulo: "NUCLEO", valor: "REACT 4.0.548" },
    { rotulo: "CODEC", valor: "H.264 CRF 14" },
    { rotulo: "PRECISAO", valor: "0.00 MS DRIFT" },
  ];

  return (
    <AbsoluteFill style={{ backgroundColor: "#0B0D10", padding: "110px 76px" }}>
      <TrilhaComFade arquivo="futurista-pulse-01.wav" />
      <GraoSutil opacidade={0.03} id="grao02" />

      <div
        style={{
          fontFamily: FONTES.mono,
          fontSize: 20,
          color: "#FBBF24",
          letterSpacing: 2.5,
        }}
      >
        HARDWARE SHOWCASE // PERSPECTIVA 3D
      </div>

      <div style={{ marginTop: 22 }}>
        <RevelarLinha delay={4}>
          <div
            style={{
              fontFamily: FONTES.sans,
              fontWeight: 800,
              fontSize: 74,
              lineHeight: 1.05,
              color: "#F8FAFC",
              letterSpacing: -2,
            }}
          >
            Modulo Render
          </div>
        </RevelarLinha>
        <RevelarLinha delay={10}>
          <div
            style={{
              fontFamily: FONTES.serifItalic,
              fontStyle: "italic",
              fontSize: 76,
              color: "#FBBF24",
            }}
          >
            Engine Pro.
          </div>
        </RevelarLinha>
      </div>

      {/* Placa 3D com reflexo especular */}
      <div
        style={{
          flex: 1,
          perspective: 1400,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
        }}
      >
        <div
          style={{
            width: "100%",
            height: 620,
            borderRadius: 34,
            background: "linear-gradient(145deg, #1A1F26 0%, #0E1116 100%)",
            border: "1px solid rgba(251, 191, 36, 0.35)",
            boxShadow: `0 45px 90px rgba(0,0,0,0.85), inset 0 1px 0 rgba(255,255,255,0.12)`,
            transform: `rotateX(${rotX}deg) rotateY(${rotY}deg) scale(${
              0.92 + entrada * 0.08
            })`,
            position: "relative",
            overflow: "hidden",
            padding: 42,
            display: "flex",
            flexDirection: "column",
            justifyContent: "space-between",
          }}
        >
          {/* Reflexo especular */}
          <div
            style={{
              position: "absolute",
              top: -100,
              left: `${reflexo}%`,
              width: 140,
              height: "140%",
              background:
                "linear-gradient(90deg, transparent, rgba(255,255,255,0.09), transparent)",
              transform: "rotate(22deg)",
              pointerEvents: "none",
            }}
          />

          <div
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
            }}
          >
            <span
              style={{
                fontFamily: FONTES.mono,
                fontSize: 20,
                color: "#CBD5E1",
              }}
            >
              SN // LL-REMOTION-02
            </span>
            <div
              style={{
                width: 18,
                height: 18,
                borderRadius: "50%",
                backgroundColor: "#F59E0B",
                boxShadow: `0 0 ${14 + bass * 30}px #F59E0B`,
              }}
            />
          </div>

          {/* Chip central */}
          <div
            style={{
              alignSelf: "center",
              width: 240,
              height: 240,
              borderRadius: 28,
              backgroundColor: "#0B0D10",
              border: "2px solid #F59E0B",
              display: "flex",
              flexDirection: "column",
              alignItems: "center",
              justifyContent: "center",
              boxShadow: `0 0 ${24 + bass * 45}px rgba(245,158,11,0.22)`,
            }}
          >
            <span
              style={{
                fontFamily: FONTES.mono,
                fontSize: 22,
                color: "#FBBF24",
              }}
            >
              UNIT 02
            </span>
            <span
              style={{
                fontFamily: FONTES.sans,
                fontWeight: 800,
                fontSize: 54,
                color: "#F8FAFC",
              }}
            >
              4.0
            </span>
          </div>

          {/* Callouts inferiores */}
          <div style={{ display: "flex", gap: 16 }}>
            {specs.map((s) => (
              <div
                key={s.rotulo}
                style={{
                  flex: 1,
                  padding: "16px 14px",
                  borderRadius: 14,
                  backgroundColor: "rgba(255,255,255,0.04)",
                  border: "1px solid rgba(255,255,255,0.08)",
                }}
              >
                <div
                  style={{
                    fontFamily: FONTES.mono,
                    fontSize: 15,
                    color: "#94A3B8",
                  }}
                >
                  {s.rotulo}
                </div>
                <div
                  style={{
                    fontFamily: FONTES.sans,
                    fontWeight: 700,
                    fontSize: 19,
                    color: "#F8FAFC",
                    marginTop: 4,
                  }}
                >
                  {s.valor}
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      <div
        style={{
          fontFamily: FONTES.mono,
          fontSize: 19,
          color: "#94A3B8",
          textAlign: "center",
        }}
      >
        CAMADA DE REFLEXO ESPECULAR + PERSPECTIVA 1400PX
      </div>
    </AbsoluteFill>
  );
};

// ============================================================================
// 03. ANALYTICS VIVO (Escuro Navy + Esmeralda/Coral/Indigo - 540f = 18s)
// ============================================================================
export const Lab03AnalyticsVivo: React.FC = () => {
  const frame = useCurrentFrame();
  const { bass } = useEspectro("blueprint-cinetico-01.wav", 32);
  const prog = interpolate(frame, [10, 140], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });

  const receita = Math.round(prog * 148200)
    .toLocaleString("pt-BR");
  const barras = [0.42, 0.58, 0.51, 0.74, 0.68, 0.89, 0.96];
  const donutProg = interpolate(frame, [40, 160], [0, 0.82], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });
  const circ = 2 * Math.PI * 82;

  return (
    <AbsoluteFill style={{ backgroundColor: "#090F1C", padding: "110px 76px" }}>
      <TrilhaComFade arquivo="blueprint-cinetico-01.wav" />
      <GraoSutil opacidade={0.025} id="grao03" />

      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          fontFamily: FONTES.mono,
          fontSize: 20,
          color: "#34D399",
        }}
      >
        <span>ANALYTICS VIVO // 03</span>
        <span>NAVY + CORAL + INDIGO</span>
      </div>

      <div style={{ marginTop: 28 }}>
        <div
          style={{
            fontFamily: FONTES.mono,
            fontSize: 20,
            color: "#94A3B8",
          }}
        >
          VOLUME PROCESSADO EM LOTE
        </div>
        <div
          style={{
            fontFamily: FONTES.sans,
            fontWeight: 800,
            fontSize: 88,
            color: "#F8FAFC",
            letterSpacing: -3,
            fontVariantNumeric: "tabular-nums",
            marginTop: 8,
          }}
        >
          {`R$ ${receita}`}
        </div>
      </div>

      {/* Card de Barras */}
      <div
        style={{
          marginTop: 34,
          padding: 34,
          borderRadius: 24,
          backgroundColor: "#111A2E",
          border: "1px solid rgba(148,163,184,0.14)",
          boxShadow: "0 28px 60px rgba(0,0,0,0.45)",
        }}
      >
        <div
          style={{
            fontFamily: FONTES.sans,
            fontWeight: 700,
            fontSize: 28,
            color: "#F8FAFC",
            marginBottom: 24,
          }}
        >
          Desempenho Semanal
        </div>
        <div
          style={{
            height: 260,
            display: "flex",
            alignItems: "flex-end",
            gap: 18,
          }}
        >
          {barras.map((b, i) => {
            const pBarra = interpolate(frame - i * 10, [15, 70], [0, 1], {
              extrapolateLeft: "clamp",
              extrapolateRight: "clamp",
              easing: CURVA_PRO,
            });
            const cor =
              i === barras.length - 1
                ? "#34D399"
                : i % 2 === 0
                ? "#818CF8"
                : "#FB7185";
            return (
              <div
                key={i}
                style={{
                  flex: 1,
                  height: `${Math.max(6, b * pBarra * 100)}%`,
                  borderRadius: "12px 12px 4px 4px",
                  backgroundColor: cor,
                }}
              />
            );
          })}
        </div>
      </div>

      {/* Card Donut + KPIs */}
      <div
        style={{
          marginTop: 28,
          padding: 34,
          borderRadius: 24,
          backgroundColor: "#111A2E",
          border: "1px solid rgba(148,163,184,0.14)",
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
        }}
      >
        <svg width="200" height="200" viewBox="0 0 200 200">
          <circle
            cx="100"
            cy="100"
            r="82"
            fill="none"
            stroke="#1E293B"
            strokeWidth="22"
          />
          <circle
            cx="100"
            cy="100"
            r="82"
            fill="none"
            stroke="#34D399"
            strokeWidth="22"
            strokeLinecap="round"
            strokeDasharray={circ}
            strokeDashoffset={circ * (1 - donutProg)}
            transform="rotate(-90 100 100)"
          />
          <text
            x="100"
            y="110"
            textAnchor="middle"
            fill="#F8FAFC"
            fontSize="36"
            fontWeight="800"
            fontFamily={FONTES.sans}
          >
            {`${Math.round(donutProg * 100)}%`}
          </text>
        </svg>

        <div style={{ display: "flex", flexDirection: "column", gap: 18 }}>
          <div>
            <div style={{ fontFamily: FONTES.mono, fontSize: 18, color: "#94A3B8" }}>
              RETENCAO MEDIA
            </div>
            <div style={{ fontFamily: FONTES.sans, fontWeight: 800, fontSize: 40, color: "#34D399" }}>
              82,4%
            </div>
          </div>
          <div>
            <div style={{ fontFamily: FONTES.mono, fontSize: 18, color: "#94A3B8" }}>
              PULSO DE AUDIO
            </div>
            <div style={{ fontFamily: FONTES.sans, fontWeight: 800, fontSize: 34, color: "#FB7185" }}>
              {`${Math.round(bass * 100)} dB`}
            </div>
          </div>
        </div>
      </div>
    </AbsoluteFill>
  );
};

// ============================================================================
// 04. SWISS POP COLORIDO (Claro Creme + Laranja/Azul Klein/Amarelo - 450f = 15s)
// ============================================================================
export const Lab04SwissPop: React.FC = () => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const slideCard = (delay: number) =>
    spring({
      frame: Math.max(0, frame - delay),
      fps,
      config: { damping: 18, stiffness: 160 },
    });

  return (
    <AbsoluteFill style={{ backgroundColor: "#FFFDF7", padding: "110px 76px" }}>
      <TrilhaComFade arquivo="editorial-dinamica-01.wav" />

      <TransitionSeries>
        <TransitionSeries.Sequence durationInFrames={235}>
          <AbsoluteFill
            style={{
              backgroundColor: "#FFFDF7",
              padding: "110px 76px",
              display: "flex",
              flexDirection: "column",
              justifyContent: "space-between",
            }}
          >
            <div
              style={{
                fontFamily: FONTES.space,
                fontWeight: 700,
                fontSize: 24,
                color: "#111111",
                letterSpacing: 1.5,
              }}
            >
              SWISS POP // 04
            </div>

            <div>
              <div
                style={{
                  fontFamily: FONTES.space,
                  fontWeight: 700,
                  fontSize: 102,
                  lineHeight: 0.94,
                  color: "#111111",
                  letterSpacing: -3,
                }}
              >
                CORES
                <br />
                VIVAS.
              </div>
              <div
                style={{
                  marginTop: 28,
                  display: "grid",
                  gridTemplateColumns: "1fr 1fr",
                  gap: 20,
                }}
              >
                {[
                  { bg: "#EA580C", txt: "#FFFFFF", label: "IMPACTO" },
                  { bg: "#1D4ED8", txt: "#FFFFFF", label: "SISTEMA" },
                  { bg: "#EAB308", txt: "#111111", label: "RITMO" },
                  { bg: "#111111", txt: "#FFFDF7", label: "FORMA" },
                ].map((b, i) => {
                  const s = slideCard(i * 8);
                  return (
                    <div
                      key={b.label}
                      style={{
                        height: 220,
                        borderRadius: 24,
                        backgroundColor: b.bg,
                        color: b.txt,
                        padding: 28,
                        display: "flex",
                        alignItems: "flex-end",
                        fontFamily: FONTES.space,
                        fontWeight: 700,
                        fontSize: 34,
                        transform: `scale(${0.8 + s * 0.2})`,
                        opacity: s,
                      }}
                    >
                      {b.label}
                    </div>
                  );
                })}
              </div>
            </div>

            <div
              style={{
                fontFamily: FONTES.mono,
                fontSize: 20,
                color: "#111111",
              }}
            >
              SPACE GROTESK + TRANSITION SERIES
            </div>
          </AbsoluteFill>
        </TransitionSeries.Sequence>

        <TransitionSeries.Transition
          presentation={wipe({ direction: "from-left" })}
          timing={springTiming({ config: { damping: 200 }, durationInFrames: 20 })}
        />

        <TransitionSeries.Sequence durationInFrames={235}>
          <AbsoluteFill
            style={{
              backgroundColor: "#1D4ED8",
              padding: "110px 76px",
              display: "flex",
              flexDirection: "column",
              justifyContent: "space-between",
            }}
          >
            <div
              style={{
                fontFamily: FONTES.mono,
                fontSize: 22,
                color: "#FEF08A",
              }}
            >
              ATO 02 // ENERGIA CROMATICA
            </div>
            <div
              style={{
                fontFamily: FONTES.space,
                fontWeight: 700,
                fontSize: 96,
                lineHeight: 0.96,
                color: "#FFFFFF",
                letterSpacing: -3,
              }}
            >
              100%
              <br />
              MODULAR
              <br />
              EM REACT.
            </div>
            <div
              style={{
                padding: "24px 30px",
                borderRadius: 20,
                backgroundColor: "#EAB308",
                color: "#111111",
                fontFamily: FONTES.space,
                fontWeight: 700,
                fontSize: 32,
                textAlign: "center",
              }}
            >
              REMOTION 4.0 // CRF 14
            </div>
          </AbsoluteFill>
        </TransitionSeries.Sequence>
      </TransitionSeries>
    </AbsoluteFill>
  );
};

// ============================================================================
// 05. CODE TERMINAL + ZOOM CAMERA (Escuro GitHub Dark - 600f = 20s)
// ============================================================================
export const Lab05CodeTerminal: React.FC = () => {
  const frame = useCurrentFrame();
  const codigoCompleto = [
    "import { renderMedia } from '@remotion/renderer';",
    "",
    "export async function gerarMaster(props: Lote) {",
    "  const out = await renderMedia({",
    "    composition: 'LegoloopEstudio',",
    "    codec: 'h264',",
    "    crf: 14,",
    "    inputProps: props,",
    "  });",
    "  return { status: 'OK', driftMs: 0 };",
    "}",
  ].join("\n");

  const chars = Math.floor(
    interpolate(frame, [15, 290], [0, codigoCompleto.length], {
      extrapolateLeft: "clamp",
      extrapolateRight: "clamp",
    })
  );
  const textoVisivel = codigoCompleto.slice(0, chars);
  const zoom = interpolate(frame, [260, 420], [1, 1.12], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });
  const mostraSaida = frame >= 360;

  return (
    <AbsoluteFill style={{ backgroundColor: "#0D1117", padding: "110px 64px" }}>
      <TrilhaComFade arquivo="blueprint-cinetico-01.wav" />

      <div
        style={{
          fontFamily: FONTES.mono,
          fontSize: 20,
          color: "#58A6FF",
          marginBottom: 22,
        }}
      >
        CODE & TERMINAL // 05
      </div>

      <div
        style={{
          fontFamily: FONTES.sans,
          fontWeight: 800,
          fontSize: 64,
          color: "#F0F6FC",
          letterSpacing: -2,
          marginBottom: 34,
        }}
      >
        Video gerado como codigo
      </div>

      <div
        style={{
          borderRadius: 22,
          backgroundColor: "#161B22",
          border: "1px solid #30363D",
          boxShadow: "0 30px 70px rgba(0,0,0,0.65)",
          overflow: "hidden",
          transform: `scale(${zoom})`,
          transformOrigin: "center top",
        }}
      >
        <div
          style={{
            padding: "16px 24px",
            backgroundColor: "#0D1117",
            borderBottom: "1px solid #30363D",
            fontFamily: FONTES.mono,
            fontSize: 18,
            color: "#8B949E",
          }}
        >
          pipeline/render.ts
        </div>
        <pre
          style={{
            margin: 0,
            padding: 32,
            fontFamily: FONTES.mono,
            fontSize: 24,
            lineHeight: 1.55,
            color: "#E6EDF3",
            whiteSpace: "pre-wrap",
            minHeight: 520,
          }}
        >
          {textoVisivel}
          <span
            style={{
              backgroundColor: frame % 24 < 12 ? "#58A6FF" : "transparent",
              color: "#0D1117",
            }}
          >
            {" "}
          </span>
        </pre>
      </div>

      {mostraSaida && (
        <div
          style={{
            marginTop: 34,
            padding: "26px 30px",
            borderRadius: 18,
            backgroundColor: "rgba(35, 134, 54, 0.16)",
            border: "1px solid #3FB950",
            fontFamily: FONTES.mono,
            fontSize: 22,
            color: "#3FB950",
          }}
        >
          {"PASS 12/12 videos renderizados (CRF 14 // 0ms drift)"}
        </div>
      )}
    </AbsoluteFill>
  );
};
