import React from "react";
import {
  AbsoluteFill,
  Audio,
  interpolate,
  spring,
  staticFile,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import { TransitionSeries, springTiming } from "@remotion/transitions";
import { slide } from "@remotion/transitions/slide";
import { wipe } from "@remotion/transitions/wipe";
import { fade } from "@remotion/transitions/fade";
import { useAudioData, visualizeAudio } from "@remotion/media-utils";

export type RemotionMaxPowerProps = {
  titulo: string;
  loteQtd: number;
  crf: number;
};

const CORES = {
  fundo: "#06080F",
  fundoCard: "rgba(15, 23, 42, 0.78)",
  borda: "rgba(56, 189, 248, 0.28)",
  ciano: "#38BDF8",
  menta: "#34D399",
  ambar: "#FACC15",
  violeta: "#A78BFA",
  texto: "#F8FAFC",
  subtexto: "#94A3B8",
};

const FONTE_SANS = "'Inter', 'Segoe UI', system-ui, -apple-system, sans-serif";
const FONTE_MONO = "'JetBrains Mono', 'Consolas', monospace";

const CabecalhoEstudio: React.FC<{ etapa: string; bass: number }> = ({
  etapa,
  bass,
}) => {
  const pulso = 1 + bass * 0.35;
  return (
    <div
      style={{
        position: "absolute",
        top: 96,
        left: 76,
        right: 76,
        display: "flex",
        justifyContent: "space-between",
        alignItems: "center",
        zIndex: 20,
      }}
    >
      <div
        style={{
          display: "flex",
          alignItems: "center",
          gap: 14,
          padding: "10px 20px",
          borderRadius: 999,
          backgroundColor: "rgba(15, 23, 42, 0.85)",
          border: `1px solid ${CORES.borda}`,
        }}
      >
        <div
          style={{
            width: 12,
            height: 12,
            borderRadius: "50%",
            backgroundColor: CORES.menta,
            transform: `scale(${pulso})`,
            boxShadow: `0 0 ${12 + bass * 20}px ${CORES.menta}`,
          }}
        />
        <span
          style={{
            fontFamily: FONTE_MONO,
            fontSize: 22,
            fontWeight: 700,
            color: CORES.texto,
            letterSpacing: 1.5,
          }}
        >
          LEGOLOOP VIDEO ESTUDIO
        </span>
      </div>
      <div
        style={{
          padding: "10px 18px",
          borderRadius: 999,
          backgroundColor: "rgba(56, 189, 248, 0.14)",
          border: `1px solid ${CORES.ciano}`,
          fontFamily: FONTE_MONO,
          fontSize: 20,
          fontWeight: 600,
          color: CORES.ciano,
        }}
      >
        {etapa}
      </div>
    </div>
  );
};

// Cena 1: Abertura Cinetica 3D + Espectro Reativo ao Audio Real
const CenaAberturaCinetica: React.FC<{
  titulo: string;
  spectrum: number[];
  bass: number;
}> = ({ titulo, spectrum, bass }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const entrada = spring({
    frame,
    fps,
    config: { damping: 14, stiffness: 120 },
  });

  const rotX = interpolate(entrada, [0, 1], [22, 6]) + Math.sin(frame / 18) * 2;
  const rotY =
    interpolate(entrada, [0, 1], [-18, -5]) + Math.cos(frame / 22) * 3;
  const escala = 0.92 + entrada * 0.08 + bass * 0.035;

  const palavras = ["RENDER", "DETERMINISTICO", "EM", "REACT", "4.0"];
  const palavraAtiva = Math.min(
    palavras.length - 1,
    Math.floor(interpolate(frame, [15, 92], [0, palavras.length], {
      extrapolateLeft: "clamp",
      extrapolateRight: "clamp",
    }))
  );

  return (
    <AbsoluteFill
      style={{
        padding: "200px 76px 260px 76px",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
      }}
    >
      <CabecalhoEstudio etapa="01 / AUDIO REATIVO" bass={bass} />

      <div
        style={{
          marginTop: 36,
          display: "flex",
          flexDirection: "column",
          gap: 24,
        }}
      >
        <span
          style={{
            fontFamily: FONTE_MONO,
            fontSize: 24,
            color: CORES.ambar,
            letterSpacing: 3,
            fontWeight: 700,
          }}
        >
          REMOTION MAX POWER // CRF 14
        </span>
        <div
          style={{
            fontFamily: FONTE_SANS,
            fontSize: 78,
            fontWeight: 900,
            lineHeight: 1.04,
            color: CORES.texto,
            letterSpacing: -2,
          }}
        >
          {titulo}
        </div>
        <div style={{ display: "flex", flexWrap: "wrap", gap: 14, marginTop: 8 }}>
          {palavras.map((p, idx) => {
            const ativo = idx === palavraAtiva;
            const passado = idx < palavraAtiva;
            return (
              <span
                key={p}
                style={{
                  fontFamily: FONTE_SANS,
                  fontSize: 32,
                  fontWeight: 800,
                  padding: "8px 18px",
                  borderRadius: 12,
                  backgroundColor: ativo
                    ? CORES.ciano
                    : passado
                    ? "rgba(52, 211, 153, 0.16)"
                    : "rgba(30, 41, 59, 0.7)",
                  color: ativo
                    ? "#04121F"
                    : passado
                    ? CORES.menta
                    : CORES.subtexto,
                  transform: ativo ? "scale(1.06)" : "scale(1)",
                }}
              >
                {p}
              </span>
            );
          })}
        </div>
      </div>

      {/* Cartao 3D glassmorfico com anel reativo ao grave */}
      <div
        style={{
          perspective: 1200,
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
        }}
      >
        <div
          style={{
            width: "100%",
            padding: 36,
            borderRadius: 28,
            backgroundColor: CORES.fundoCard,
            border: `2px solid rgba(56, 189, 248, ${0.35 + bass * 0.55})`,
            boxShadow: `0 28px 80px rgba(0, 0, 0, 0.65), 0 0 ${
              30 + bass * 70
            }px rgba(56, 189, 248, ${0.22 + bass * 0.38})`,
            transform: `rotateX(${rotX}deg) rotateY(${rotY}deg) scale(${escala})`,
            display: "flex",
            flexDirection: "column",
            gap: 28,
          }}
        >
          <div
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
            }}
          >
            <div>
              <div
                style={{
                  fontFamily: FONTE_MONO,
                  fontSize: 20,
                  color: CORES.subtexto,
                }}
              >
                TRILHA REAL // FUTURISTA-PULSE-01.WAV
              </div>
              <div
                style={{
                  fontFamily: FONTE_SANS,
                  fontSize: 34,
                  fontWeight: 800,
                  color: CORES.texto,
                  marginTop: 6,
                }}
              >
                Espectro FFT 32 Bandas
              </div>
            </div>
            <div
              style={{
                width: 82,
                height: 82,
                borderRadius: "50%",
                border: `4px solid ${CORES.menta}`,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                transform: `scale(${1 + bass * 0.28})`,
                boxShadow: `0 0 ${16 + bass * 35}px ${CORES.menta}`,
                fontFamily: FONTE_MONO,
                fontSize: 22,
                fontWeight: 800,
                color: CORES.menta,
              }}
            >
              {Math.round(bass * 100)}%
            </div>
          </div>

          {/* Barras do espectro de audio */}
          <div
            style={{
              height: 210,
              display: "flex",
              alignItems: "flex-end",
              justifyContent: "space-between",
              gap: 8,
              padding: "16px 12px 0 12px",
              borderRadius: 18,
              backgroundColor: "rgba(2, 6, 23, 0.72)",
              border: "1px solid rgba(148, 163, 184, 0.14)",
            }}
          >
            {spectrum.map((valor, i) => {
              const altura = Math.max(12, Math.min(184, valor * 420));
              const cor =
                i < 8
                  ? CORES.ciano
                  : i < 18
                  ? CORES.menta
                  : i < 26
                  ? CORES.violeta
                  : CORES.ambar;
              return (
                <div
                  key={i}
                  style={{
                    flex: 1,
                    height: altura,
                    borderRadius: "8px 8px 3px 3px",
                    background: `linear-gradient(180deg, ${cor} 0%, rgba(15,23,42,0.4) 100%)`,
                    boxShadow: `0 0 12px ${cor}55`,
                  }}
                />
              );
            })}
          </div>
        </div>
      </div>

      <div
        style={{
          fontFamily: FONTE_MONO,
          fontSize: 22,
          color: CORES.subtexto,
          textAlign: "center",
        }}
      >
        SINCRONIA FRAME-A-FRAME // USEAUDIODATA + VISUALIZEAUDIO
      </div>
    </AbsoluteFill>
  );
};

// Cena 2: Simulacao de UI SaaS em 3D + Cursor Animado clicando em lote
const CenaSimulacaoUI: React.FC<{ loteQtd: number; crf: number; bass: number }> = ({
  loteQtd,
  crf,
  bass,
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const cardSpring = spring({
    frame,
    fps,
    config: { damping: 16, stiffness: 100 },
  });

  // Trajetoria do cursor: entra pela esquerda, vai ate o botao e clica no frame 46
  const cursorX = interpolate(frame, [0, 38, 46, 90], [180, 620, 620, 650], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const cursorY = interpolate(frame, [0, 38, 46, 90], [1160, 748, 748, 765], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const clicou = frame >= 46;
  const rippleProgresso = interpolate(frame, [46, 72], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const progressoLote = interpolate(frame, [48, 102], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const videosProntos = Math.round(progressoLote * loteQtd);

  const rotX = interpolate(cardSpring, [0, 1], [16, 7]);
  const rotY = interpolate(cardSpring, [0, 1], [14, -4]);

  return (
    <AbsoluteFill
      style={{
        padding: "200px 76px 260px 76px",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
      }}
    >
      <CabecalhoEstudio etapa="02 / UI SAAS + CURSOR" bass={bass} />

      <div style={{ marginTop: 28 }}>
        <span
          style={{
            fontFamily: FONTE_MONO,
            fontSize: 22,
            color: CORES.menta,
            letterSpacing: 2.5,
            fontWeight: 700,
          }}
        >
          COMPONENTES REACT REAIS EM VIDEO
        </span>
        <div
          style={{
            fontFamily: FONTE_SANS,
            fontSize: 64,
            fontWeight: 900,
            color: CORES.texto,
            lineHeight: 1.08,
            marginTop: 10,
          }}
        >
          Simulacao de App e Lote JSON
        </div>
      </div>

      {/* Painel SaaS em perspectiva 3D */}
      <div style={{ perspective: 1300, position: "relative" }}>
        <div
          style={{
            borderRadius: 30,
            padding: 34,
            backgroundColor: "rgba(15, 23, 42, 0.92)",
            border: `2px solid ${clicou ? CORES.menta : CORES.borda}`,
            boxShadow: `0 30px 90px rgba(0,0,0,0.75), 0 0 40px ${
              clicou ? "rgba(52,211,153,0.22)" : "rgba(56,189,248,0.18)"
            }`,
            transform: `rotateX(${rotX}deg) rotateY(${rotY}deg) scale(${
              0.94 + cardSpring * 0.06
            })`,
            display: "flex",
            flexDirection: "column",
            gap: 26,
          }}
        >
          {/* Barra superior da janela */}
          <div
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
              borderBottom: "1px solid rgba(148,163,184,0.16)",
              paddingBottom: 18,
            }}
          >
            <div style={{ display: "flex", gap: 10 }}>
              <div style={{ width: 14, height: 14, borderRadius: "50%", backgroundColor: "#EF4444" }} />
              <div style={{ width: 14, height: 14, borderRadius: "50%", backgroundColor: "#F59E0B" }} />
              <div style={{ width: 14, height: 14, borderRadius: "50%", backgroundColor: "#10B981" }} />
            </div>
            <span style={{ fontFamily: FONTE_MONO, fontSize: 20, color: CORES.subtexto }}>
              legoloop-studio.local // pipeline-batch
            </span>
          </div>

          {/* Linha de status + botao alvo */}
          <div
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
              gap: 20,
            }}
          >
            <div>
              <div style={{ fontFamily: FONTE_SANS, fontSize: 30, fontWeight: 800, color: CORES.texto }}>
                Fila de Renderizacao
              </div>
              <div style={{ fontFamily: FONTE_MONO, fontSize: 20, color: CORES.subtexto, marginTop: 4 }}>
                {clicou ? "PROCESSANDO PROPS.JSON..." : "AGUARDANDO DISPARO"}
              </div>
            </div>

            <div
              style={{
                position: "relative",
                padding: "18px 28px",
                borderRadius: 16,
                backgroundColor: clicou ? CORES.menta : CORES.ciano,
                color: "#04121F",
                fontFamily: FONTE_SANS,
                fontSize: 24,
                fontWeight: 900,
                transform:
                  frame >= 45 && frame <= 50 ? "scale(0.93)" : "scale(1)",
                boxShadow: `0 0 28px ${clicou ? CORES.menta : CORES.ciano}66`,
              }}
            >
              {clicou ? `Renderizando (${videosProntos}/${loteQtd})` : `Renderizar Lote (${loteQtd}x)`}
              {clicou && rippleProgresso < 1 && (
                <div
                  style={{
                    position: "absolute",
                    inset: -24 * rippleProgresso,
                    borderRadius: 28,
                    border: `3px solid ${CORES.menta}`,
                    opacity: 1 - rippleProgresso,
                  }}
                />
              )}
            </div>
          </div>

          {/* Barra de progresso principal */}
          <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
            <div style={{ display: "flex", justifyContent: "space-between", fontFamily: FONTE_MONO, fontSize: 20 }}>
              <span style={{ color: CORES.subtexto }}>PROGRESSO GLOBAL</span>
              <span style={{ color: CORES.menta, fontWeight: 700 }}>
                {Math.round(progressoLote * 100)}%
              </span>
            </div>
            <div
              style={{
                height: 22,
                borderRadius: 999,
                backgroundColor: "rgba(2, 6, 23, 0.9)",
                overflow: "hidden",
                border: "1px solid rgba(148,163,184,0.2)",
              }}
            >
              <div
                style={{
                  width: `${Math.max(4, progressoLote * 100)}%`,
                  height: "100%",
                  borderRadius: 999,
                  background: `linear-gradient(90deg, ${CORES.ciano}, ${CORES.menta})`,
                }}
              />
            </div>
          </div>

          {/* 3 Cards de telemetria */}
          <div style={{ display: "flex", gap: 18 }}>
            {[
              { rotulo: "VIDEOS", valor: `${videosProntos}/${loteQtd}`, cor: CORES.ciano },
              { rotulo: "QUALIDADE", valor: `CRF ${crf}`, cor: CORES.ambar },
              { rotulo: "DRIFT", valor: "0ms", cor: CORES.menta },
            ].map((item) => (
              <div
                key={item.rotulo}
                style={{
                  flex: 1,
                  padding: "20px 18px",
                  borderRadius: 18,
                  backgroundColor: "rgba(2, 6, 23, 0.72)",
                  border: "1px solid rgba(148,163,184,0.16)",
                }}
              >
                <div style={{ fontFamily: FONTE_MONO, fontSize: 18, color: CORES.subtexto }}>
                  {item.rotulo}
                </div>
                <div style={{ fontFamily: FONTE_SANS, fontSize: 36, fontWeight: 900, color: item.cor, marginTop: 6 }}>
                  {item.valor}
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Cursor vetorial SVG animado */}
        <svg
          width="54"
          height="54"
          viewBox="0 0 24 24"
          style={{
            position: "absolute",
            left: cursorX - 76,
            top: cursorY - 580,
            filter: "drop-shadow(0 8px 16px rgba(0,0,0,0.8))",
            pointerEvents: "none",
          }}
        >
          <path
            d="M4 2L20 11.5L12.5 13.5L9.5 21L4 2Z"
            fill="#FFFFFF"
            stroke="#0F172A"
            strokeWidth="1.5"
            strokeLinejoin="round"
          />
        </svg>
      </div>

      <div style={{ fontFamily: FONTE_MONO, fontSize: 22, color: CORES.subtexto, textAlign: "center" }}>
        DADOS INJETADOS VIA --PROPS=LOTE.JSON
      </div>
    </AbsoluteFill>
  );
};

// Cena 3: Grafico SVG Procedural + Ponto Luminoso + Tooltip
const CenaDadosSVG: React.FC<{ loteQtd: number; bass: number }> = ({
  loteQtd,
  bass,
}) => {
  const frame = useCurrentFrame();

  const progressoLinha = interpolate(frame, [10, 82], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  // Pontos da curva (viewBox 860 x 360)
  const pontos = [
    [30, 310],
    [165, 270],
    [300, 215],
    [435, 195],
    [570, 120],
    [705, 85],
    [830, 38],
  ];

  const caminhoD =
    "M 30 310 C 110 295, 130 275, 165 270 C 230 260, 250 225, 300 215 C 365 205, 390 205, 435 195 C 500 180, 520 135, 570 120 C 635 100, 665 95, 705 85 C 760 72, 795 50, 830 38";

  const idxFloat = progressoLinha * (pontos.length - 1);
  const idx0 = Math.floor(idxFloat);
  const idx1 = Math.min(pontos.length - 1, idx0 + 1);
  const frac = idxFloat - idx0;
  const dotX = pontos[idx0][0] + (pontos[idx1][0] - pontos[idx0][0]) * frac;
  const dotY = pontos[idx0][1] + (pontos[idx1][1] - pontos[idx0][1]) * frac;
  const scoreAtual = interpolate(progressoLinha, [0, 1], [7.8, 9.8]).toFixed(1);

  return (
    <AbsoluteFill
      style={{
        padding: "200px 76px 260px 76px",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
      }}
    >
      <CabecalhoEstudio etapa="03 / SVG DATA-DRIVEN" bass={bass} />

      <div style={{ marginTop: 28 }}>
        <span
          style={{
            fontFamily: FONTE_MONO,
            fontSize: 22,
            color: CORES.violeta,
            letterSpacing: 2.5,
            fontWeight: 700,
          }}
        >
          VISUALIZACAO PROCEDURAL DE METRICAS
        </span>
        <div
          style={{
            fontFamily: FONTE_SANS,
            fontSize: 64,
            fontWeight: 900,
            color: CORES.texto,
            lineHeight: 1.08,
            marginTop: 10,
          }}
        >
          Curva de Qualidade em Lote
        </div>
      </div>

      {/* Card do Grafico SVG */}
      <div
        style={{
          padding: 32,
          borderRadius: 28,
          backgroundColor: CORES.fundoCard,
          border: `1px solid ${CORES.borda}`,
          boxShadow: "0 26px 70px rgba(0,0,0,0.6)",
          display: "flex",
          flexDirection: "column",
          gap: 24,
        }}
      >
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
          <div>
            <div style={{ fontFamily: FONTE_MONO, fontSize: 20, color: CORES.subtexto }}>
              SCORE MEDIO DO MOTOR
            </div>
            <div style={{ fontFamily: FONTE_SANS, fontSize: 56, fontWeight: 900, color: CORES.menta }}>
              {scoreAtual} / 10
            </div>
          </div>
          <div
            style={{
              padding: "12px 20px",
              borderRadius: 14,
              backgroundColor: "rgba(167, 139, 250, 0.16)",
              border: `1px solid ${CORES.violeta}`,
              fontFamily: FONTE_MONO,
              fontSize: 20,
              color: CORES.violeta,
            }}
          >
            {`{ "lote": ${loteQtd}, "meta": ">= 9.5" }`}
          </div>
        </div>

        <svg width="864" height="380" viewBox="0 0 860 360" style={{ overflow: "visible" }}>
          <defs>
            <linearGradient id="gradCurva" x1="0" y1="0" x2="1" y2="0">
              <stop offset="0%" stopColor={CORES.ciano} />
              <stop offset="100%" stopColor={CORES.menta} />
            </linearGradient>
          </defs>

          {/* Grade de fundo */}
          {[70, 150, 230, 310].map((y) => (
            <line
              key={y}
              x1="20"
              y1={y}
              x2="840"
              y2={y}
              stroke="rgba(148, 163, 184, 0.16)"
              strokeDasharray="6 6"
            />
          ))}

          {/* Linha de meta 9.5 */}
          <line x1="20" y1="90" x2="840" y2="90" stroke={CORES.ambar} strokeWidth="2" strokeDasharray="10 6" />
          <text x="26" y="78" fill={CORES.ambar} fontSize="18" fontFamily={FONTE_MONO} fontWeight="700">
            META OFICIAL: 9.5
          </text>

          {/* Curva principal */}
          <path
            d={caminhoD}
            fill="none"
            stroke="url(#gradCurva)"
            strokeWidth="7"
            strokeLinecap="round"
            strokeDasharray="1100"
            strokeDashoffset={1100 * (1 - progressoLinha)}
          />

          {/* Ponto luminoso + tooltip */}
          <circle cx={dotX} cy={dotY} r={16 + bass * 8} fill="rgba(52, 211, 153, 0.25)" />
          <circle cx={dotX} cy={dotY} r="9" fill={CORES.menta} stroke="#FFFFFF" strokeWidth="3" />

          <g transform={`translate(${Math.min(680, Math.max(40, dotX - 70))}, ${Math.max(10, dotY - 68)})`}>
            <rect width="146" height="46" rx="10" fill="#0F172A" stroke={CORES.menta} strokeWidth="2" />
            <text x="73" y="30" textAnchor="middle" fill={CORES.texto} fontSize="20" fontFamily={FONTE_MONO} fontWeight="700">
              NOTA {scoreAtual}
            </text>
          </g>
        </svg>
      </div>

      <div style={{ fontFamily: FONTE_MONO, fontSize: 22, color: CORES.subtexto, textAlign: "center" }}>
        ZERO FRAMES PERDIDOS // STROKEDASHOFFSET DETERMINISTICO
      </div>
    </AbsoluteFill>
  );
};

// Cena 4: Grafo animado do pipeline LegoLoop + Fechamento limpo
const CenaPipelineOutro: React.FC<{ bass: number }> = ({ bass }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const entrada = spring({ frame, fps, config: { damping: 15, stiffness: 110 } });
  const pulsoX = interpolate(frame, [10, 75], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const nos = [
    { id: "e04", titulo: "Roteiro + Voz", sub: "words.json + voice.wav", cor: CORES.ciano },
    { id: "e07", titulo: "Remotion Max Power", sub: "React 4.0 + CRF 14", cor: CORES.menta },
    { id: "e08", titulo: "Clean Feed Master", sub: "MP4 9:16 + .srt", cor: CORES.ambar },
  ];

  return (
    <AbsoluteFill
      style={{
        padding: "200px 76px 260px 76px",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
      }}
    >
      <CabecalhoEstudio etapa="04 / PIPELINE DAG" bass={bass} />

      <div style={{ marginTop: 28 }}>
        <span
          style={{
            fontFamily: FONTE_MONO,
            fontSize: 22,
            color: CORES.ambar,
            letterSpacing: 2.5,
            fontWeight: 700,
          }}
        >
          INTEGRACAO DIRETA NO VIDEO ESTUDIO
        </span>
        <div
          style={{
            fontFamily: FONTE_SANS,
            fontSize: 64,
            fontWeight: 900,
            color: CORES.texto,
            lineHeight: 1.08,
            marginTop: 10,
          }}
        >
          Do JSON ao Master Final
        </div>
      </div>

      {/* Nos conectados verticalmente */}
      <div style={{ display: "flex", flexDirection: "column", gap: 36, position: "relative" }}>
        {nos.map((no, idx) => {
          const atraso = spring({
            frame: Math.max(0, frame - idx * 10),
            fps,
            config: { damping: 15, stiffness: 120 },
          });
          return (
            <div
              key={no.id}
              style={{
                padding: "28px 32px",
                borderRadius: 24,
                backgroundColor: CORES.fundoCard,
                border: `2px solid ${no.cor}`,
                boxShadow: `0 16px 40px rgba(0,0,0,0.5), 0 0 24px ${no.cor}33`,
                transform: `translateY(${(1 - atraso) * 35}px) scale(${0.95 + atraso * 0.05})`,
                opacity: atraso,
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
              }}
            >
              <div>
                <div style={{ fontFamily: FONTE_MONO, fontSize: 20, color: no.cor, fontWeight: 700 }}>
                  ETAPA {no.id.toUpperCase()}
                </div>
                <div style={{ fontFamily: FONTE_SANS, fontSize: 36, fontWeight: 900, color: CORES.texto, marginTop: 4 }}>
                  {no.titulo}
                </div>
                <div style={{ fontFamily: FONTE_MONO, fontSize: 20, color: CORES.subtexto, marginTop: 6 }}>
                  {no.sub}
                </div>
              </div>
              <div
                style={{
                  width: 64,
                  height: 64,
                  borderRadius: 18,
                  backgroundColor: `${no.cor}22`,
                  border: `2px solid ${no.cor}`,
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  fontFamily: FONTE_MONO,
                  fontSize: 22,
                  fontWeight: 800,
                  color: no.cor,
                }}
              >
                OK
              </div>
            </div>
          );
        })}

        {/* Pulso de energia indicando fluxo */}
        <div
          style={{
            height: 8,
            borderRadius: 999,
            backgroundColor: "rgba(30,41,59,0.8)",
            overflow: "hidden",
            marginTop: 8,
          }}
        >
          <div
            style={{
              width: `${pulsoX * 100}%`,
              height: "100%",
              background: `linear-gradient(90deg, ${CORES.ciano}, ${CORES.menta}, ${CORES.ambar})`,
            }}
          />
        </div>
      </div>

      <div
        style={{
          textAlign: "center",
          opacity: entrada,
        }}
      >
        <div style={{ fontFamily: FONTE_SANS, fontSize: 40, fontWeight: 900, color: CORES.texto }}>
          LegoLoop Video Estudio
        </div>
        <div style={{ fontFamily: FONTE_MONO, fontSize: 22, color: CORES.menta, marginTop: 6 }}>
          {"BENCHMARK DE POTENCIA MAXIMA // AVALIACAO >= 9.5"}
        </div>
      </div>
    </AbsoluteFill>
  );
};

export const RemotionMaxPower: React.FC<RemotionMaxPowerProps> = ({
  titulo,
  loteQtd,
  crf,
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const audioSrc = staticFile("futurista-pulse-01.wav");
  const audioData = useAudioData(audioSrc);

  const spectrum = audioData
    ? visualizeAudio({
        fps,
        frame,
        audioData,
        numberOfSamples: 32,
      })
    : new Array(32).fill(0.06);

  const bass =
    (spectrum[0] + spectrum[1] + spectrum[2] + spectrum[3]) / 4 || 0;

  return (
    <AbsoluteFill style={{ backgroundColor: CORES.fundo, overflow: "hidden" }}>
      <Audio
        src={audioSrc}
        volume={(f) =>
          interpolate(f, [0, 15, 360, 390], [0, 0.85, 0.85, 0], {
            extrapolateLeft: "clamp",
            extrapolateRight: "clamp",
          })
        }
      />

      {/* Halo ambiente reativo ao grave da trilha */}
      <AbsoluteFill
        style={{
          background: `radial-gradient(circle at 50% 34%, rgba(56,189,248,${
            0.16 + bass * 0.28
          }) 0%, rgba(167,139,250,${0.08 + bass * 0.14}) 42%, rgba(6,8,15,0) 75%)`,
          pointerEvents: "none",
        }}
      />

      {/* Soma das cenas: 116 + 114 + 112 + 102 = 444; 3 transicoes * 18 = 54; liquido = 390f */}
      <TransitionSeries>
        <TransitionSeries.Sequence durationInFrames={116}>
          <CenaAberturaCinetica titulo={titulo} spectrum={spectrum} bass={bass} />
        </TransitionSeries.Sequence>

        <TransitionSeries.Transition
          presentation={slide({ direction: "from-right" })}
          timing={springTiming({
            config: { damping: 200 },
            durationInFrames: 18,
          })}
        />

        <TransitionSeries.Sequence durationInFrames={114}>
          <CenaSimulacaoUI loteQtd={loteQtd} crf={crf} bass={bass} />
        </TransitionSeries.Sequence>

        <TransitionSeries.Transition
          presentation={wipe({ direction: "from-bottom-left" })}
          timing={springTiming({
            config: { damping: 200 },
            durationInFrames: 18,
          })}
        />

        <TransitionSeries.Sequence durationInFrames={112}>
          <CenaDadosSVG loteQtd={loteQtd} bass={bass} />
        </TransitionSeries.Sequence>

        <TransitionSeries.Transition
          presentation={fade()}
          timing={springTiming({
            config: { damping: 200 },
            durationInFrames: 18,
          })}
        />

        <TransitionSeries.Sequence durationInFrames={102}>
          <CenaPipelineOutro bass={bass} />
        </TransitionSeries.Sequence>
      </TransitionSeries>
    </AbsoluteFill>
  );
};
