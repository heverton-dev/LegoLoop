import React from "react";
import {
  AbsoluteFill,
  Audio,
  Easing,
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
import { loadFont as loadJakarta } from "@remotion/google-fonts/PlusJakartaSans";
import { loadFont as loadSerif } from "@remotion/google-fonts/InstrumentSerif";
import { loadFont as loadMono } from "@remotion/google-fonts/JetBrainsMono";

const jakarta = loadJakarta("normal", {
  weights: ["300", "500", "700", "800"],
  subsets: ["latin"],
});
const serifItalic = loadSerif("italic", {
  weights: ["400"],
  subsets: ["latin"],
});
const mono = loadMono("normal", {
  weights: ["400", "600"],
  subsets: ["latin"],
});

export type RemotionProStudioProps = {
  theme: "dark" | "light";
  titulo?: string;
};

type Paleta = {
  bg: string;
  surface1: string;
  surface2: string;
  border: string;
  borderHighlight: string;
  textPrimary: string;
  textSecondary: string;
  emeraldText: string;
  emeraldGraphic: string;
  emeraldSoft: string;
  btnBg: string;
  btnText: string;
  shadowCard: string;
  shadowFloat: string;
  gridLine: string;
  ambientGlow: string;
};

const PALETAS: Record<"dark" | "light", Paleta> = {
  dark: {
    bg: "#080D0B",
    surface1: "#101915",
    surface2: "#15221C",
    border: "rgba(236, 245, 240, 0.10)",
    borderHighlight: "inset 0 1px 0 rgba(255, 255, 255, 0.08)",
    textPrimary: "#F3F7F5",
    textSecondary: "#B4C8BF",
    emeraldText: "#34D399",
    emeraldGraphic: "#10B981",
    emeraldSoft: "rgba(52, 211, 153, 0.12)",
    btnBg: "#34D399",
    btnText: "#05130E",
    shadowCard:
      "0 36px 72px -18px rgba(0, 0, 0, 0.72), 0 12px 28px -8px rgba(0, 0, 0, 0.45)",
    shadowFloat: "0 20px 44px -10px rgba(0, 0, 0, 0.65)",
    gridLine: "rgba(236, 245, 240, 0.035)",
    ambientGlow: "rgba(16, 185, 129, 0.09)",
  },
  light: {
    bg: "#F5F7F6",
    surface1: "#FFFFFF",
    surface2: "#EBF1EE",
    border: "rgba(10, 22, 18, 0.09)",
    borderHighlight: "inset 0 1px 0 rgba(255, 255, 255, 0.9)",
    textPrimary: "#091511",
    textSecondary: "#283E35",
    emeraldText: "#054E3A",
    emeraldGraphic: "#059669",
    emeraldSoft: "rgba(5, 78, 58, 0.09)",
    btnBg: "#054E3A",
    btnText: "#FFFFFF",
    shadowCard:
      "0 28px 60px -16px rgba(10, 22, 18, 0.12), 0 6px 18px -4px rgba(10, 22, 18, 0.06)",
    shadowFloat:
      "0 18px 36px -10px rgba(10, 22, 18, 0.14), 0 4px 12px -2px rgba(10, 22, 18, 0.06)",
    gridLine: "rgba(10, 22, 18, 0.04)",
    ambientGlow: "rgba(5, 150, 105, 0.07)",
  },
};

const CURVA_PRO = Easing.bezier(0.22, 1, 0.36, 1);

const RevelarLinha: React.FC<{
  delay?: number;
  children: React.ReactNode;
}> = ({ delay = 0, children }) => {
  const frame = useCurrentFrame();
  const t = interpolate(frame - delay, [0, 22], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });
  return (
    <div style={{ overflow: "hidden" }}>
      <div
        style={{
          transform: `translateY(${(1 - t) * 105}%)`,
          opacity: interpolate(t, [0, 0.4, 1], [0, 1, 1]),
        }}
      >
        {children}
      </div>
    </div>
  );
};

const CabecalhoEditorial: React.FC<{
  p: Paleta;
  ato: string;
  temaLabel: string;
}> = ({ p, ato, temaLabel }) => {
  return (
    <div
      style={{
        position: "absolute",
        top: 92,
        left: 76,
        right: 76,
        display: "flex",
        justifyContent: "space-between",
        alignItems: "center",
        paddingBottom: 20,
        borderBottom: `1px solid ${p.border}`,
      }}
    >
      <div style={{ display: "flex", alignItems: "center", gap: 14 }}>
        <div
          style={{
            width: 10,
            height: 10,
            borderRadius: "50%",
            backgroundColor: p.emeraldGraphic,
          }}
        />
        <span
          style={{
            fontFamily: jakarta.fontFamily,
            fontWeight: 700,
            fontSize: 22,
            letterSpacing: 1.4,
            color: p.textPrimary,
          }}
        >
          LEGOLOOP ESTUDIO
        </span>
      </div>
      <div
        style={{
          fontFamily: mono.fontFamily,
          fontWeight: 600,
          fontSize: 19,
          color: p.emeraldText,
          letterSpacing: 0.8,
          fontVariantNumeric: "tabular-nums",
        }}
      >
        {`${ato}  //  ${temaLabel}`}
      </div>
    </div>
  );
};

// Ato 1: Tipografia com pesos distintos + Cartao elevado com Waveform Arquitetonico
const AtoAberturaEditorial: React.FC<{
  p: Paleta;
  temaLabel: string;
  spectrum: number[];
  bass: number;
}> = ({ p, temaLabel, spectrum, bass }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const linhaLargura = interpolate(frame, [10, 44], [0, 100], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });

  const cardEntrada = spring({
    frame: Math.max(0, frame - 14),
    fps,
    config: { damping: 26, stiffness: 140, mass: 0.9 },
  });

  // Parallax sutil em 3 planos
  const parallaxFundo = interpolate(frame, [0, 116], [0, -14]);
  const parallaxCard = interpolate(frame, [0, 116], [8, -10]);
  const parallaxBadge = interpolate(frame, [0, 116], [16, -20]);

  return (
    <AbsoluteFill
      style={{
        padding: "210px 76px 260px 76px",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
      }}
    >
      <CabecalhoEditorial p={p} ato="01" temaLabel={temaLabel} />

      <div style={{ transform: `translateY(${parallaxFundo}px)` }}>
        <RevelarLinha delay={2}>
          <span
            style={{
              fontFamily: mono.fontFamily,
              fontWeight: 600,
              fontSize: 20,
              color: p.emeraldText,
              letterSpacing: 2.2,
            }}
          >
            {"DIRECAO DE ARTE // CONTRASTE WCAG AAA > 8:1"}
          </span>
        </RevelarLinha>

        <div style={{ marginTop: 26 }}>
          <RevelarLinha delay={8}>
            <div
              style={{
                fontFamily: jakarta.fontFamily,
                fontWeight: 300,
                fontSize: 82,
                lineHeight: 1.04,
                letterSpacing: -2.4,
                color: p.textSecondary,
              }}
            >
              Precisao visual
            </div>
          </RevelarLinha>
          <RevelarLinha delay={14}>
            <div
              style={{
                fontFamily: jakarta.fontFamily,
                fontWeight: 800,
                fontSize: 86,
                lineHeight: 1.04,
                letterSpacing: -2.8,
                color: p.textPrimary,
              }}
            >
              em cada{" "}
              <span
                style={{
                  fontFamily: serifItalic.fontFamily,
                  fontStyle: "italic",
                  fontWeight: 400,
                  fontSize: 96,
                  color: p.emeraldText,
                  letterSpacing: -1,
                }}
              >
                frame.
              </span>
            </div>
          </RevelarLinha>
        </div>

        <div
          style={{
            marginTop: 32,
            height: 2,
            width: `${linhaLargura}%`,
            backgroundColor: p.emeraldGraphic,
            opacity: 0.75,
          }}
        />
      </div>

      {/* Cartao elevado com profundidade fisica + waveform minimalista */}
      <div style={{ position: "relative", transform: `translateY(${parallaxCard}px)` }}>
        <div
          style={{
            padding: "38px 36px",
            borderRadius: 24,
            backgroundColor: p.surface1,
            border: `1px solid ${p.border}`,
            boxShadow: `${p.shadowCard}, ${p.borderHighlight}`,
            transform: `translateY(${(1 - cardEntrada) * 32}px)`,
            opacity: cardEntrada,
            display: "flex",
            flexDirection: "column",
            gap: 28,
          }}
        >
          <div
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "flex-end",
            }}
          >
            <div>
              <div
                style={{
                  fontFamily: mono.fontFamily,
                  fontWeight: 600,
                  fontSize: 18,
                  color: p.textSecondary,
                  letterSpacing: 1.2,
                }}
              >
                SINCRONIA ACUSTICA REAL
              </div>
              <div
                style={{
                  fontFamily: jakarta.fontFamily,
                  fontWeight: 700,
                  fontSize: 32,
                  color: p.textPrimary,
                  marginTop: 6,
                }}
              >
                Esmeralda Waveform 32B
              </div>
            </div>

            <div
              style={{
                fontFamily: mono.fontFamily,
                fontWeight: 600,
                fontSize: 28,
                color: p.emeraldText,
                fontVariantNumeric: "tabular-nums",
              }}
            >
              {`${Math.round(bass * 100)
                .toString()
                .padStart(2, "0")}%`}
            </div>
          </div>

          {/* Barras arquitetonicas finas */}
          <div
            style={{
              height: 170,
              padding: "20px 22px",
              borderRadius: 16,
              backgroundColor: p.surface2,
              border: `1px solid ${p.border}`,
              display: "flex",
              alignItems: "center",
              justifyContent: "space-between",
              gap: 10,
            }}
          >
            {spectrum.map((v, idx) => {
              const h = Math.max(14, Math.min(130, v * 360));
              const opacidade = idx % 2 === 0 ? 1 : 0.65;
              return (
                <div
                  key={idx}
                  style={{
                    width: 6,
                    height: h,
                    borderRadius: 999,
                    backgroundColor: p.emeraldGraphic,
                    opacity: opacidade,
                  }}
                />
              );
            })}
          </div>
        </div>

        {/* Badge flutuante em plano de profundidade frontal */}
        <div
          style={{
            position: "absolute",
            right: 28,
            top: -24 + parallaxBadge * 0.4,
            padding: "10px 18px",
            borderRadius: 999,
            backgroundColor: p.btnBg,
            color: p.btnText,
            fontFamily: mono.fontFamily,
            fontWeight: 600,
            fontSize: 18,
            boxShadow: p.shadowFloat,
            fontVariantNumeric: "tabular-nums",
          }}
        >
          30 FPS // CRF 14
        </div>
      </div>

      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          fontFamily: mono.fontFamily,
          fontSize: 19,
          color: p.textSecondary,
        }}
      >
        <span>MOTOR: REMOTION 4.0.548</span>
        <span>TRILHA: FUTURISTA-PULSE-01</span>
      </div>
    </AbsoluteFill>
  );
};

// Ato 2: Interface SaaS com Profundidade Real + Cursor Suave
const AtoInterfaceEstudio: React.FC<{ p: Paleta; temaLabel: string }> = ({
  p,
  temaLabel,
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const painelSpring = spring({
    frame,
    fps,
    config: { damping: 26, stiffness: 135, mass: 0.9 },
  });

  const cursorX = interpolate(frame, [6, 42, 48, 96], [140, 680, 680, 705], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });
  const cursorY = interpolate(frame, [6, 42, 48, 96], [900, 326, 326, 342], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });

  const clicou = frame >= 48;
  const progresso = interpolate(frame, [50, 102], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });
  const prontos = Math.round(progresso * 12);

  return (
    <AbsoluteFill
      style={{
        padding: "210px 76px 260px 76px",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
      }}
    >
      <CabecalhoEditorial p={p} ato="02" temaLabel={temaLabel} />

      <div>
        <RevelarLinha delay={2}>
          <span
            style={{
              fontFamily: mono.fontFamily,
              fontWeight: 600,
              fontSize: 20,
              color: p.emeraldText,
              letterSpacing: 2,
            }}
          >
            ARQUITETURA DE COMPONENTES
          </span>
        </RevelarLinha>
        <RevelarLinha delay={8}>
          <div
            style={{
              fontFamily: jakarta.fontFamily,
              fontWeight: 800,
              fontSize: 64,
              lineHeight: 1.08,
              letterSpacing: -1.8,
              color: p.textPrimary,
              marginTop: 14,
            }}
          >
            Producao em lote{" "}
            <span
              style={{
                fontFamily: serifItalic.fontFamily,
                fontStyle: "italic",
                fontWeight: 400,
                color: p.emeraldText,
              }}
            >
              deterministica
            </span>
          </div>
        </RevelarLinha>
      </div>

      {/* Painel principal com elevacao fisica */}
      <div style={{ position: "relative" }}>
        <div
          style={{
            padding: 36,
            borderRadius: 26,
            backgroundColor: p.surface1,
            border: `1px solid ${p.border}`,
            boxShadow: `${p.shadowCard}, ${p.borderHighlight}`,
            transform: `translateY(${(1 - painelSpring) * 28}px) scale(${
              0.97 + painelSpring * 0.03
            })`,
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
              paddingBottom: 20,
              borderBottom: `1px solid ${p.border}`,
            }}
          >
            <div style={{ display: "flex", flexDirection: "column", gap: 4 }}>
              <span
                style={{
                  fontFamily: jakarta.fontFamily,
                  fontWeight: 700,
                  fontSize: 28,
                  color: p.textPrimary,
                }}
              >
                Lote Clean Feed
              </span>
              <span
                style={{
                  fontFamily: mono.fontFamily,
                  fontSize: 18,
                  color: p.textSecondary,
                }}
              >
                {clicou ? "RENDERIZANDO PROPS.JSON" : "PRONTO PARA EXPORTAR"}
              </span>
            </div>

            <div
              style={{
                padding: "16px 26px",
                borderRadius: 14,
                backgroundColor: p.btnBg,
                color: p.btnText,
                fontFamily: jakarta.fontFamily,
                fontWeight: 700,
                fontSize: 22,
                transform:
                  frame >= 46 && frame <= 52 ? "scale(0.95)" : "scale(1)",
                boxShadow: p.shadowFloat,
              }}
            >
              {clicou ? `Exportando ${prontos}/12` : "Exportar Master"}
            </div>
          </div>

          {/* Barra de progresso limpa */}
          <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                fontFamily: mono.fontFamily,
                fontSize: 19,
                fontVariantNumeric: "tabular-nums",
              }}
            >
              <span style={{ color: p.textSecondary }}>PROGRESSO DO LOTE</span>
              <span style={{ color: p.emeraldText, fontWeight: 600 }}>
                {`${Math.round(progresso * 100)}%`}
              </span>
            </div>
            <div
              style={{
                height: 14,
                borderRadius: 999,
                backgroundColor: p.surface2,
                overflow: "hidden",
                border: `1px solid ${p.border}`,
              }}
            >
              <div
                style={{
                  width: `${Math.max(3, progresso * 100)}%`,
                  height: "100%",
                  borderRadius: 999,
                  backgroundColor: p.emeraldGraphic,
                }}
              />
            </div>
          </div>

          {/* Grade de metricas com contraste AAA */}
          <div style={{ display: "flex", gap: 18 }}>
            {[
              { rotulo: "EPISODIOS", valor: `${prontos}/12` },
              { rotulo: "COMPRESSAO", valor: "CRF 14" },
              { rotulo: "DERIVA", valor: "0.0 ms" },
            ].map((m) => (
              <div
                key={m.rotulo}
                style={{
                  flex: 1,
                  padding: "20px 18px",
                  borderRadius: 16,
                  backgroundColor: p.surface2,
                  border: `1px solid ${p.border}`,
                }}
              >
                <div
                  style={{
                    fontFamily: mono.fontFamily,
                    fontSize: 17,
                    color: p.textSecondary,
                  }}
                >
                  {m.rotulo}
                </div>
                <div
                  style={{
                    fontFamily: jakarta.fontFamily,
                    fontWeight: 800,
                    fontSize: 34,
                    color: p.textPrimary,
                    marginTop: 8,
                    fontVariantNumeric: "tabular-nums",
                  }}
                >
                  {m.valor}
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Cursor vetorial discreto */}
        <svg
          width="46"
          height="46"
          viewBox="0 0 24 24"
          style={{
            position: "absolute",
            left: cursorX,
            top: cursorY - 220,
            filter: "drop-shadow(0 8px 14px rgba(0,0,0,0.35))",
            pointerEvents: "none",
          }}
        >
          <path
            d="M4 2L19.5 11L12.5 13L9.5 20.5L4 2Z"
            fill={p.textPrimary}
            stroke={p.bg}
            strokeWidth="1.5"
            strokeLinejoin="round"
          />
        </svg>
      </div>

      <div
        style={{
          fontFamily: mono.fontFamily,
          fontSize: 19,
          color: p.textSecondary,
        }}
      >
        PIPELINE: 02-ROTEIRO-VOZ -&gt; 07-RENDER-QC -&gt; 08-ENTREGA
      </div>
    </AbsoluteFill>
  );
};

// Ato 3: Infografico Editorial de Precisao
const AtoInfograficoEditorial: React.FC<{ p: Paleta; temaLabel: string }> = ({
  p,
  temaLabel,
}) => {
  const frame = useCurrentFrame();

  const progresso = interpolate(frame, [8, 78], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });

  const nota = interpolate(progresso, [0, 1], [7.9, 9.8]).toFixed(1);
  const caminho =
    "M 24 290 C 120 278, 175 245, 250 232 C 330 218, 390 198, 460 176 C 540 150, 610 112, 690 88 C 750 70, 795 48, 836 32";

  return (
    <AbsoluteFill
      style={{
        padding: "210px 76px 260px 76px",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
      }}
    >
      <CabecalhoEditorial p={p} ato="03" temaLabel={temaLabel} />

      <div>
        <RevelarLinha delay={2}>
          <span
            style={{
              fontFamily: mono.fontFamily,
              fontWeight: 600,
              fontSize: 20,
              color: p.emeraldText,
              letterSpacing: 2,
            }}
          >
            CURVA DE CONSISTENCIA
          </span>
        </RevelarLinha>
        <div
          style={{
            display: "flex",
            alignItems: "baseline",
            gap: 20,
            marginTop: 14,
          }}
        >
          <span
            style={{
              fontFamily: jakarta.fontFamily,
              fontWeight: 800,
              fontSize: 108,
              lineHeight: 1,
              letterSpacing: -4,
              color: p.textPrimary,
              fontVariantNumeric: "tabular-nums",
            }}
          >
            {nota.replace(".", ",")}
          </span>
          <span
            style={{
              fontFamily: jakarta.fontFamily,
              fontWeight: 300,
              fontSize: 44,
              color: p.textSecondary,
            }}
          >
            / 10,0
          </span>
        </div>
      </div>

      {/* Card do Grafico Editorial */}
      <div
        style={{
          padding: 36,
          borderRadius: 26,
          backgroundColor: p.surface1,
          border: `1px solid ${p.border}`,
          boxShadow: `${p.shadowCard}, ${p.borderHighlight}`,
        }}
      >
        <svg width="856" height="330" viewBox="0 0 860 330">
          {[70, 145, 220, 290].map((y) => (
            <line
              key={y}
              x1="20"
              y1={y}
              x2="840"
              y2={y}
              stroke={p.border}
              strokeWidth="1.5"
            />
          ))}

          {/* Linha de meta 9,5 */}
          <line
            x1="20"
            y1="82"
            x2="840"
            y2="82"
            stroke={p.emeraldText}
            strokeWidth="1.5"
            strokeDasharray="8 6"
          />
          <text
            x="24"
            y="68"
            fill={p.emeraldText}
            fontSize="18"
            fontFamily={mono.fontFamily}
            fontWeight="600"
          >
            META MINIMA: 9,5
          </text>

          <path
            d={caminho}
            fill="none"
            stroke={p.emeraldGraphic}
            strokeWidth="6"
            strokeLinecap="round"
            strokeDasharray="1000"
            strokeDashoffset={1000 * (1 - progresso)}
          />
        </svg>
      </div>

      <div style={{ display: "flex", gap: 20 }}>
        {[
          { titulo: "CONTRASTE TEXTO", valor: "> 9,0 : 1" },
          { titulo: "PADRAO ACESSIVEL", valor: "WCAG AAA" },
        ].map((card) => (
          <div
            key={card.titulo}
            style={{
              flex: 1,
              padding: "24px 26px",
              borderRadius: 20,
              backgroundColor: p.surface1,
              border: `1px solid ${p.border}`,
              boxShadow: p.shadowFloat,
            }}
          >
            <div
              style={{
                fontFamily: mono.fontFamily,
                fontSize: 18,
                color: p.textSecondary,
              }}
            >
              {card.titulo}
            </div>
            <div
              style={{
                fontFamily: jakarta.fontFamily,
                fontWeight: 800,
                fontSize: 34,
                color: p.emeraldText,
                marginTop: 8,
              }}
            >
              {card.valor}
            </div>
          </div>
        ))}
      </div>
    </AbsoluteFill>
  );
};

// Ato 4: Assinatura Minimalista de Estudio
const AtoAssinaturaFinal: React.FC<{ p: Paleta; temaLabel: string }> = ({
  p,
  temaLabel,
}) => {
  const frame = useCurrentFrame();
  const traco = interpolate(frame, [6, 52], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });

  return (
    <AbsoluteFill
      style={{
        padding: "210px 76px 260px 76px",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
        alignItems: "center",
      }}
    >
      <CabecalhoEditorial p={p} ato="04" temaLabel={temaLabel} />

      <div />

      <div
        style={{
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          textAlign: "center",
          gap: 28,
        }}
      >
        {/* Selo geometrico minimalista */}
        <svg width="140" height="140" viewBox="0 0 140 140">
          <rect
            x="16"
            y="16"
            width="108"
            height="108"
            rx="28"
            fill={p.surface1}
            stroke={p.emeraldGraphic}
            strokeWidth="3"
            strokeDasharray="440"
            strokeDashoffset={440 * (1 - traco)}
          />
          <path
            d="M48 72L64 88L96 52"
            fill="none"
            stroke={p.emeraldText}
            strokeWidth="6"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeDasharray="90"
            strokeDashoffset={90 * (1 - traco)}
          />
        </svg>

        <RevelarLinha delay={16}>
          <div
            style={{
              fontFamily: jakarta.fontFamily,
              fontWeight: 800,
              fontSize: 64,
              letterSpacing: -2,
              color: p.textPrimary,
            }}
          >
            LegoLoop{" "}
            <span
              style={{
                fontFamily: serifItalic.fontFamily,
                fontStyle: "italic",
                fontWeight: 400,
                color: p.emeraldText,
              }}
            >
              Estudio
            </span>
          </div>
        </RevelarLinha>

        <RevelarLinha delay={24}>
          <div
            style={{
              fontFamily: mono.fontFamily,
              fontWeight: 600,
              fontSize: 21,
              color: p.textSecondary,
              letterSpacing: 1.5,
            }}
          >
            {"ESMERALDA AAA // PROVA PROFISSIONAL"}
          </div>
        </RevelarLinha>
      </div>

      <div
        style={{
          fontFamily: mono.fontFamily,
          fontSize: 18,
          color: p.textSecondary,
        }}
      >
        HEVERTON EDUARDO PERES // MIT
      </div>
    </AbsoluteFill>
  );
};

export const RemotionProStudio: React.FC<RemotionProStudioProps> = ({
  theme = "dark",
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const p = PALETAS[theme];
  const temaLabel = theme === "dark" ? "ESCURO" : "CLARO";

  const audioSrc = staticFile("futurista-pulse-01.wav");
  const audioData = useAudioData(audioSrc);

  const spectrum = audioData
    ? visualizeAudio({
        fps,
        frame,
        audioData,
        numberOfSamples: 32,
      })
    : new Array(32).fill(0.05);

  const bass =
    (spectrum[0] + spectrum[1] + spectrum[2] + spectrum[3]) / 4 || 0;

  return (
    <AbsoluteFill style={{ backgroundColor: p.bg, overflow: "hidden" }}>
      <Audio
        src={audioSrc}
        volume={(f) =>
          interpolate(f, [0, 15, 360, 390], [0, 0.85, 0.85, 0], {
            extrapolateLeft: "clamp",
            extrapolateRight: "clamp",
          })
        }
      />

      {/* Iluminacao suave de estudio no topo */}
      <AbsoluteFill
        style={{
          background: `radial-gradient(circle at 50% 18%, ${p.ambientGlow} 0%, transparent 65%)`,
          pointerEvents: "none",
        }}
      />

      {/* Grid arquitetonico hairline bem sutil */}
      <AbsoluteFill
        style={{
          backgroundImage: `linear-gradient(to right, ${p.gridLine} 1px, transparent 1px), linear-gradient(to bottom, ${p.gridLine} 1px, transparent 1px)`,
          backgroundSize: "90px 90px",
          pointerEvents: "none",
        }}
      />

      {/* Grao cinematografico sutil */}
      <svg
        width="100%"
        height="100%"
        style={{
          position: "absolute",
          inset: 0,
          opacity: 0.025,
          pointerEvents: "none",
        }}
      >
        <filter id="graoEstudio">
          <feTurbulence
            type="fractalNoise"
            baseFrequency="0.8"
            numOctaves="3"
            stitchTiles="stitch"
          />
        </filter>
        <rect width="100%" height="100%" filter="url(#graoEstudio)" />
      </svg>

      {/* 116 + 114 + 112 + 102 - 3*18 = 390 frames (13.0s @ 30fps) */}
      <TransitionSeries>
        <TransitionSeries.Sequence durationInFrames={116}>
          <AtoAberturaEditorial
            p={p}
            temaLabel={temaLabel}
            spectrum={spectrum}
            bass={bass}
          />
        </TransitionSeries.Sequence>

        <TransitionSeries.Transition
          presentation={slide({ direction: "from-right" })}
          timing={springTiming({
            config: { damping: 200 },
            durationInFrames: 18,
          })}
        />

        <TransitionSeries.Sequence durationInFrames={114}>
          <AtoInterfaceEstudio p={p} temaLabel={temaLabel} />
        </TransitionSeries.Sequence>

        <TransitionSeries.Transition
          presentation={wipe({ direction: "from-bottom-left" })}
          timing={springTiming({
            config: { damping: 200 },
            durationInFrames: 18,
          })}
        />

        <TransitionSeries.Sequence durationInFrames={112}>
          <AtoInfograficoEditorial p={p} temaLabel={temaLabel} />
        </TransitionSeries.Sequence>

        <TransitionSeries.Transition
          presentation={fade()}
          timing={springTiming({
            config: { damping: 200 },
            durationInFrames: 18,
          })}
        />

        <TransitionSeries.Sequence durationInFrames={102}>
          <AtoAssinaturaFinal p={p} temaLabel={temaLabel} />
        </TransitionSeries.Sequence>
      </TransitionSeries>
    </AbsoluteFill>
  );
};
