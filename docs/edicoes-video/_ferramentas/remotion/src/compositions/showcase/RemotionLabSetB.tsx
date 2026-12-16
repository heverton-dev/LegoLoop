import React from "react";
import {
  AbsoluteFill,
  interpolate,
  spring,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import {
  CURVA_PRO,
  FONTES,
  GraoSutil,
  RevelarLinha,
  TrilhaComFade,
  useEspectro,
} from "./shared";

// ============================================================================
// 06. BLUEPRINT DAG (Claro Tecnico #F4F7FB + Azul Cobalto #1E40AF - 540f = 18s)
// ============================================================================
export const Lab06BlueprintDAG: React.FC = () => {
  const frame = useCurrentFrame();
  const pulso = (frame % 90) / 90;
  const nos = [
    { id: "01", nome: "Preflight Ambiente", y: 120 },
    { id: "02", nome: "Estudo & Estilo", y: 310 },
    { id: "03", nome: "Roteiro + Voz", y: 500 },
    { id: "04", nome: "Render Remotion", y: 690 },
    { id: "05", nome: "Clean Feed Master", y: 880 },
  ];

  return (
    <AbsoluteFill style={{ backgroundColor: "#F4F7FB", padding: "110px 76px" }}>
      <TrilhaComFade arquivo="blueprint-cinetico-01.wav" />
      <AbsoluteFill
        style={{
          backgroundImage:
            "linear-gradient(to right, rgba(30,64,175,0.06) 1px, transparent 1px), linear-gradient(to bottom, rgba(30,64,175,0.06) 1px, transparent 1px)",
          backgroundSize: "60px 60px",
        }}
      />

      <div
        style={{
          fontFamily: FONTES.mono,
          fontSize: 20,
          color: "#1E40AF",
          fontWeight: 600,
        }}
      >
        BLUEPRINT DAG // 06
      </div>

      <div
        style={{
          fontFamily: FONTES.sans,
          fontWeight: 800,
          fontSize: 64,
          color: "#0F172A",
          letterSpacing: -2,
          marginTop: 14,
        }}
      >
        Fluxo de Nos Conectados
      </div>

      <div style={{ position: "relative", flex: 1, marginTop: 40 }}>
        <svg
          width="928"
          height="1020"
          style={{ position: "absolute", inset: 0 }}
        >
          <line
            x1="110"
            y1="150"
            x2="110"
            y2="910"
            stroke="#93C5FD"
            strokeWidth="4"
            strokeDasharray="10 8"
          />
          <circle
            cx="110"
            cy={150 + pulso * 760}
            r="11"
            fill="#1E40AF"
          />
        </svg>

        {nos.map((no, i) => {
          const op = interpolate(frame - i * 24, [0, 30], [0, 1], {
            extrapolateLeft: "clamp",
            extrapolateRight: "clamp",
            easing: CURVA_PRO,
          });
          return (
            <div
              key={no.id}
              style={{
                position: "absolute",
                top: no.y,
                left: 64,
                right: 0,
                padding: "26px 32px",
                borderRadius: 20,
                backgroundColor: "#FFFFFF",
                border: "1px solid rgba(30,64,175,0.22)",
                boxShadow: "0 16px 36px rgba(15,23,42,0.08)",
                opacity: op,
                transform: `translateX(${(1 - op) * 40}px)`,
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
              }}
            >
              <div>
                <div
                  style={{
                    fontFamily: FONTES.mono,
                    fontSize: 18,
                    color: "#1E40AF",
                    fontWeight: 600,
                  }}
                >
                  {`ETAPA ${no.id}`}
                </div>
                <div
                  style={{
                    fontFamily: FONTES.sans,
                    fontWeight: 700,
                    fontSize: 32,
                    color: "#0F172A",
                    marginTop: 4,
                  }}
                >
                  {no.nome}
                </div>
              </div>
              <div
                style={{
                  padding: "8px 16px",
                  borderRadius: 999,
                  backgroundColor: "#DBEAFE",
                  color: "#1E40AF",
                  fontFamily: FONTES.mono,
                  fontSize: 18,
                  fontWeight: 600,
                }}
              >
                VALIDADO
              </div>
            </div>
          );
        })}
      </div>
    </AbsoluteFill>
  );
};

// ============================================================================
// 07. PODCAST / AUDIOGRAMA KARAOKE (Escuro Obsidiana + Esmeralda - 480f = 16s)
// ============================================================================
export const Lab07PodcastKaraoke: React.FC = () => {
  const frame = useCurrentFrame();
  const { spectrum, bass } = useEspectro("futurista-pulse-01.wav", 32);
  const palavras = [
    "Cada",
    "palavra",
    "do",
    "roteiro",
    "acende",
    "em",
    "sincronia",
    "exata",
    "com",
    "a",
    "voz",
    "real.",
  ];
  const ativa = Math.min(
    palavras.length - 1,
    Math.floor(
      interpolate(frame, [20, 440], [0, palavras.length], {
        extrapolateLeft: "clamp",
        extrapolateRight: "clamp",
      })
    )
  );

  return (
    <AbsoluteFill style={{ backgroundColor: "#0C0A0F", padding: "120px 76px" }}>
      <TrilhaComFade arquivo="futurista-pulse-01.wav" />
      <GraoSutil opacidade={0.03} id="grao07" />

      <div
        style={{
          fontFamily: FONTES.mono,
          fontSize: 20,
          color: "#FBBF24",
          textAlign: "center",
        }}
      >
        AUDIOGRAMA + KARAOKE // 07
      </div>

      {/* Anel reativo */}
      <div
        style={{
          marginTop: 70,
          alignSelf: "center",
          width: 300,
          height: 300,
          borderRadius: "50%",
          border: "4px solid #34D399",
          transform: `scale(${1 + bass * 0.25})`,
          boxShadow: `0 0 ${30 + bass * 60}px rgba(52,211,153,0.32)`,
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          justifyContent: "center",
        }}
      >
        <span style={{ fontFamily: FONTES.mono, fontSize: 20, color: "#94A3B8" }}>
          VOICE SYNC
        </span>
        <span
          style={{
            fontFamily: FONTES.sans,
            fontWeight: 800,
            fontSize: 54,
            color: "#F8FAFC",
          }}
        >
          {`${Math.round(bass * 100)}%`}
        </span>
      </div>

      {/* Espectro simetrico */}
      <div
        style={{
          height: 150,
          marginTop: 60,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          gap: 10,
        }}
      >
        {spectrum.map((v, i) => (
          <div
            key={i}
            style={{
              width: 10,
              height: Math.max(12, Math.min(140, v * 360)),
              borderRadius: 999,
              backgroundColor: i % 3 === 0 ? "#FBBF24" : "#34D399",
            }}
          />
        ))}
      </div>

      {/* Legenda palavra a palavra */}
      <div
        style={{
          marginTop: 70,
          display: "flex",
          flexWrap: "wrap",
          gap: 16,
          justifyContent: "center",
        }}
      >
        {palavras.map((p, idx) => {
          const isAtiva = idx === ativa;
          const jaFoi = idx < ativa;
          return (
            <span
              key={idx}
              style={{
                fontFamily: FONTES.sans,
                fontWeight: 800,
                fontSize: 52,
                padding: "6px 16px",
                borderRadius: 14,
                backgroundColor: isAtiva ? "#34D399" : "transparent",
                color: isAtiva ? "#05130E" : jaFoi ? "#F8FAFC" : "#475569",
              }}
            >
              {p}
            </span>
          );
        })}
      </div>
    </AbsoluteFill>
  );
};

// ============================================================================
// 08. SPLIT-SCREEN COMPARATIVO (Claro + Escuro com ClipPath - 480f = 16s)
// ============================================================================
export const Lab08SplitCompare: React.FC = () => {
  const frame = useCurrentFrame();
  const divisor = interpolate(
    frame,
    [20, 140, 260, 380],
    [15, 85, 50, 50],
    {
      extrapolateLeft: "clamp",
      extrapolateRight: "clamp",
      easing: CURVA_PRO,
    }
  );

  return (
    <AbsoluteFill>
      <TrilhaComFade arquivo="editorial-dinamica-01.wav" />

      {/* Camada Base: Claro (Fluxo Manual) */}
      <AbsoluteFill
        style={{
          backgroundColor: "#F5F7F6",
          padding: "130px 76px",
          justifyContent: "space-between",
        }}
      >
        <div style={{ fontFamily: FONTES.mono, fontSize: 22, color: "#475569" }}>
          ANTES // FLUXO MANUAL
        </div>
        <div>
          <div
            style={{
              fontFamily: FONTES.sans,
              fontWeight: 800,
              fontSize: 112,
              color: "#0F172A",
              letterSpacing: -4,
            }}
          >
            6 horas
          </div>
          <div style={{ fontFamily: FONTES.sans, fontSize: 38, color: "#334155" }}>
            Edicao manual sem padrao repetivel
          </div>
        </div>
        <div style={{ fontFamily: FONTES.mono, fontSize: 20, color: "#64748B" }}>
          SPLIT COMPARE // CLIP-PATH
        </div>
      </AbsoluteFill>

      {/* Camada Superior: Escuro Esmeralda (Remotion) recortada */}
      <AbsoluteFill
        style={{
          backgroundColor: "#080D0B",
          padding: "130px 76px",
          justifyContent: "space-between",
          clipPath: `inset(0 0 0 ${divisor}%)`,
        }}
      >
        <div style={{ fontFamily: FONTES.mono, fontSize: 22, color: "#34D399" }}>
          DEPOIS // LEGOLOOP REMOTION
        </div>
        <div>
          <div
            style={{
              fontFamily: FONTES.sans,
              fontWeight: 800,
              fontSize: 112,
              color: "#34D399",
              letterSpacing: -4,
            }}
          >
            28 seg
          </div>
          <div style={{ fontFamily: FONTES.sans, fontSize: 38, color: "#E2E8F0" }}>
            Render deterministico via JSON + CRF 14
          </div>
        </div>
        <div style={{ fontFamily: FONTES.mono, fontSize: 20, color: "#B4C8BF" }}>
          ESCALA EM LOTE AUTOMATICA
        </div>
      </AbsoluteFill>

      {/* Linha divisoria vertical */}
      <div
        style={{
          position: "absolute",
          top: 0,
          bottom: 0,
          left: `${divisor}%`,
          width: 4,
          backgroundColor: "#34D399",
          boxShadow: "0 0 24px rgba(52,211,153,0.7)",
        }}
      />
    </AbsoluteFill>
  );
};

// ============================================================================
// 09. TIMELINE DOCUMENTAL (Escuro Sepia/Ouro - 600f = 20s)
// ============================================================================
export const Lab09TimelineDoc: React.FC = () => {
  const frame = useCurrentFrame();
  const scrollY = interpolate(frame, [20, 560], [0, -760], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });

  const marcos = [
    {
      ano: "2024",
      titulo: "Scripts isolados",
      desc: "Primeiros testes em Python e FFmpeg quadro a quadro.",
    },
    {
      ano: "2025",
      titulo: "Padrao LegoLoop",
      desc: "Unificacao de roteiro, voz e ativos em estrutura DAG.",
    },
    {
      ano: "2026",
      titulo: "Estudio Remotion",
      desc: "Componentes React com contraste AAA e render em lote.",
    },
  ];

  return (
    <AbsoluteFill style={{ backgroundColor: "#110E0B", padding: "110px 76px" }}>
      <TrilhaComFade arquivo="editorial-dinamica-01.wav" />
      <GraoSutil opacidade={0.035} id="grao09" />

      <div
        style={{
          fontFamily: FONTES.mono,
          fontSize: 20,
          color: "#E6C280",
          letterSpacing: 2,
          zIndex: 10,
        }}
      >
        STORYTELLING DOCUMENTAL // 09
      </div>

      <div style={{ overflow: "hidden", flex: 1, marginTop: 32 }}>
        <div
          style={{
            transform: `translateY(${scrollY}px)`,
            display: "flex",
            flexDirection: "column",
            gap: 90,
            paddingTop: 40,
          }}
        >
          {marcos.map((m) => (
            <div
              key={m.ano}
              style={{
                borderLeft: "3px solid #E6C280",
                paddingLeft: 36,
                display: "flex",
                flexDirection: "column",
                gap: 14,
              }}
            >
              <div
                style={{
                  fontFamily: FONTES.serifItalic,
                  fontStyle: "italic",
                  fontSize: 104,
                  color: "#E6C280",
                  lineHeight: 0.95,
                }}
              >
                {m.ano}
              </div>
              <div
                style={{
                  fontFamily: FONTES.sans,
                  fontWeight: 800,
                  fontSize: 52,
                  color: "#FAF5EC",
                }}
              >
                {m.titulo}
              </div>
              <div
                style={{
                  fontFamily: FONTES.sans,
                  fontWeight: 300,
                  fontSize: 32,
                  color: "#D6CBB8",
                  lineHeight: 1.4,
                }}
              >
                {m.desc}
              </div>
            </div>
          ))}
        </div>
      </div>
    </AbsoluteFill>
  );
};

// ============================================================================
// 10. WIDESCREEN 16:9 PITCH DECK (1920x1080 - 540f = 18s)
// ============================================================================
export const Lab10WidescreenPitch: React.FC = () => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const { spectrum, bass } = useEspectro("futurista-pulse-01.wav", 32);
  const entrada = spring({
    frame,
    fps,
    config: { damping: 24, stiffness: 120 },
  });

  return (
    <AbsoluteFill
      style={{
        backgroundColor: "#070B12",
        padding: "88px 110px",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
      }}
    >
      <TrilhaComFade arquivo="futurista-pulse-01.wav" />
      <GraoSutil opacidade={0.025} id="grao10" />

      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          fontFamily: FONTES.mono,
          fontSize: 22,
          color: "#34D399",
        }}
      >
        <span>LEGOLOOP // WIDESCREEN 16:9 PITCH</span>
        <span>1920 x 1080 @ 30FPS</span>
      </div>

      {/* Layout em 2 colunas */}
      <div
        style={{
          display: "flex",
          gap: 64,
          alignItems: "center",
          flex: 1,
        }}
      >
        <div style={{ flex: 1.1 }}>
          <RevelarLinha delay={4}>
            <div
              style={{
                fontFamily: FONTES.sans,
                fontWeight: 300,
                fontSize: 66,
                color: "#CBD5E1",
              }}
            >
              Escala horizontal
            </div>
          </RevelarLinha>
          <RevelarLinha delay={10}>
            <div
              style={{
                fontFamily: FONTES.sans,
                fontWeight: 800,
                fontSize: 82,
                color: "#F8FAFC",
                letterSpacing: -2.5,
                lineHeight: 1.02,
              }}
            >
              para YouTube e{" "}
              <span
                style={{
                  fontFamily: FONTES.serifItalic,
                  fontStyle: "italic",
                  fontWeight: 400,
                  color: "#34D399",
                }}
              >
                Pitch Decks.
              </span>
            </div>
          </RevelarLinha>
          <div
            style={{
              marginTop: 32,
              display: "flex",
              gap: 24,
            }}
          >
            {[
              { rotulo: "CUSTO POR RENDER", val: "R$ 0,00" },
              { rotulo: "QUALIDADE", val: "CRF 14" },
            ].map((m) => (
              <div
                key={m.rotulo}
                style={{
                  padding: "22px 28px",
                  borderRadius: 18,
                  backgroundColor: "#111827",
                  border: "1px solid rgba(52,211,153,0.28)",
                }}
              >
                <div style={{ fontFamily: FONTES.mono, fontSize: 16, color: "#94A3B8" }}>
                  {m.rotulo}
                </div>
                <div style={{ fontFamily: FONTES.sans, fontWeight: 800, fontSize: 36, color: "#34D399", marginTop: 6 }}>
                  {m.val}
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Coluna Direita: Painel Reativo */}
        <div
          style={{
            flex: 0.9,
            height: 520,
            borderRadius: 28,
            padding: 36,
            backgroundColor: "#0F172A",
            border: "1px solid rgba(139,92,246,0.35)",
            boxShadow: `0 30px 70px rgba(0,0,0,0.6), 0 0 ${24 + bass * 45}px rgba(16,185,129,0.2)`,
            transform: `scale(${0.94 + entrada * 0.06})`,
            display: "flex",
            flexDirection: "column",
            justifyContent: "space-between",
          }}
        >
          <div style={{ fontFamily: FONTES.mono, fontSize: 20, color: "#A78BFA" }}>
            ESPECTRO AO VIVO // 24 BANDAS
          </div>
          <div
            style={{
              height: 300,
              display: "flex",
              alignItems: "flex-end",
              gap: 10,
            }}
          >
            {spectrum.map((v, i) => (
              <div
                key={i}
                style={{
                  flex: 1,
                  height: `${Math.max(10, Math.min(100, v * 280))}%`,
                  borderRadius: "8px 8px 3px 3px",
                  backgroundColor: i % 2 === 0 ? "#10B981" : "#8B5CF6",
                }}
              />
            ))}
          </div>
          <div style={{ fontFamily: FONTES.mono, fontSize: 18, color: "#94A3B8" }}>
            PROPS JSON // SINCRONIA DETERMINISTICA
          </div>
        </div>
      </div>

      <div
        style={{
          fontFamily: FONTES.mono,
          fontSize: 18,
          color: "#64748B",
        }}
      >
        HEVERTON EDUARDO PERES // MIT // LEGOLOOP VIDEO ESTUDIO
      </div>
    </AbsoluteFill>
  );
};
