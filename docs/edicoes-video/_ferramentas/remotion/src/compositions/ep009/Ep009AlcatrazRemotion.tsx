// Autor: Heverton Eduardo Peres | Licenca: MIT
import React, { useMemo } from "react";
import {
  AbsoluteFill,
  Audio,
  Img,
  interpolate,
  spring,
  staticFile,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import { CURVA_PRO, FONTES, GraoSutil } from "../showcase/shared";
import { VOICE_SEGMENTS, WORDS, WordItem } from "./ep009Data";

export interface Ep009Props {
  mostrarLegenda?: boolean;
}

const TOTAL_CENAS = 32;
const CROSSFADE_FRAMES = 10;

// Paleta emocional para vinheta, borda e destaque da legenda
const PALETA_EMOCAO: Record<string, { acento: string; vinheta: string }> = {
  gancho: { acento: "#10B981", vinheta: "rgba(6, 78, 59, 0.35)" },
  narrativo: { acento: "#E5E7EB", vinheta: "rgba(15, 23, 42, 0.32)" },
  suspense: { acento: "#34D399", vinheta: "rgba(2, 44, 34, 0.48)" },
  urgencia: { acento: "#F59E0B", vinheta: "rgba(69, 26, 3, 0.42)" },
  climax: { acento: "#EF4444", vinheta: "rgba(69, 10, 10, 0.46)" },
  introspectivo: { acento: "#94A3B8", vinheta: "rgba(15, 23, 42, 0.45)" },
  desfecho: { acento: "#10B981", vinheta: "rgba(6, 78, 59, 0.38)" },
};

// Seis padroes de camera Ken Burns alternados por indice de cena
function calcularTransformCena(
  idx: number,
  progresso: number
): { scale: number; tx: number; ty: number } {
  const padrao = idx % 6;
  const p = Math.max(0, Math.min(1, progresso));
  switch (padrao) {
    case 0: // push-in
      return { scale: interpolate(p, [0, 1], [1.02, 1.12]), tx: 0, ty: 0 };
    case 1: // pull-out
      return { scale: interpolate(p, [0, 1], [1.13, 1.03]), tx: 0, ty: 0 };
    case 2: // pan-left
      return { scale: 1.1, tx: interpolate(p, [0, 1], [28, -28]), ty: 0 };
    case 3: // pan-right
      return { scale: 1.1, tx: interpolate(p, [0, 1], [-28, 28]), ty: 0 };
    case 4: // tilt vertical sutil
      return { scale: 1.11, tx: 0, ty: interpolate(p, [0, 1], [24, -24]) };
    default: // climax zoom diagonal
      return {
        scale: interpolate(p, [0, 1], [1.04, 1.15]),
        tx: interpolate(p, [0, 1], [-14, 14]),
        ty: interpolate(p, [0, 1], [10, -10]),
      };
  }
}

export const Ep009AlcatrazRemotion: React.FC<Ep009Props> = ({
  mostrarLegenda = true,
}) => {
  const frame = useCurrentFrame();
  const { fps, durationInFrames } = useVideoConfig();
  const tempoSeg = frame / fps;

  // Segmento de voz ativo para modular vinheta e cor
  const segmentoAtual = useMemo(() => {
    return (
      VOICE_SEGMENTS.find((s) => tempoSeg >= s.start && tempoSeg <= s.end) ??
      VOICE_SEGMENTS[VOICE_SEGMENTS.length - 1]
    );
  }, [tempoSeg]);

  const paleta = PALETA_EMOCAO[segmentoAtual?.emotion ?? "narrativo"] ?? PALETA_EMOCAO.narrativo;

  // Duracao uniforme de cada batida visual entre as 32 cenas
  const framesPorCena = durationInFrames / TOTAL_CENAS;
  const cenaAtualIdx = Math.min(
    TOTAL_CENAS - 1,
    Math.floor(frame / framesPorCena)
  );
  const frameNaCena = frame - cenaAtualIdx * framesPorCena;
  const progCena = frameNaCena / framesPorCena;

  // Janela de crossfade com a cena anterior nos primeiros CROSSFADE_FRAMES
  const emCrossfade = cenaAtualIdx > 0 && frameNaCena < CROSSFADE_FRAMES;
  const opacidadeAtual = emCrossfade
    ? interpolate(frameNaCena, [0, CROSSFADE_FRAMES], [0, 1], {
        easing: CURVA_PRO,
        extrapolateLeft: "clamp",
        extrapolateRight: "clamp",
      })
    : 1;

  // Agrupamento de palavras por blocos de 4 para legenda cinetica WCAG AAA
  const blocosLegenda = useMemo(() => {
    const blocos: WordItem[][] = [];
    for (let i = 0; i < WORDS.length; i += 4) {
      blocos.push(WORDS.slice(i, i + 4));
    }
    return blocos;
  }, []);

  const blocoAtivo = useMemo(() => {
    return blocosLegenda.find((bloco) => {
      const ini = bloco[0].start;
      const fim = bloco[bloco.length - 1].end + 0.18;
      return tempoSeg >= ini && tempoSeg <= fim;
    });
  }, [blocosLegenda, tempoSeg]);

  // Titulo de abertura (frames 0..75)
  const opacidadeTitulo =
    frame <= 75
      ? interpolate(frame, [0, 14, 58, 75], [0, 1, 1, 0], {
          easing: CURVA_PRO,
          extrapolateLeft: "clamp",
          extrapolateRight: "clamp",
        })
      : 0;

  const progressoGeral = Math.min(1, frame / Math.max(1, durationInFrames - 1));

  // Timings do Card CTA retro-ink-editorial (alinhado ao original 04-montagem-v2)
  const CTA_HIDE_BADGE_FRAME = Math.round(76.95 * fps);
  const CTA_BACKDROP_FRAME = Math.round(77.1 * fps);
  const CTA_CARD_FRAME = Math.round(77.15 * fps);

  const opacidadeBadge = interpolate(
    frame,
    [CTA_HIDE_BADGE_FRAME, CTA_HIDE_BADGE_FRAME + 8],
    [1, 0],
    { extrapolateLeft: "clamp", extrapolateRight: "clamp" }
  );

  const opacidadeBackdrop = interpolate(
    frame,
    [CTA_BACKDROP_FRAME, CTA_BACKDROP_FRAME + 11],
    [0, 1],
    { easing: CURVA_PRO, extrapolateLeft: "clamp", extrapolateRight: "clamp" }
  );

  const progressoCard =
    frame >= CTA_CARD_FRAME
      ? spring({
          frame: frame - CTA_CARD_FRAME,
          fps,
          config: { damping: 11, stiffness: 190, mass: 0.85 },
        })
      : 0;

  const opacidadeCard = interpolate(
    frame,
    [CTA_CARD_FRAME, CTA_CARD_FRAME + 10],
    [0, 1],
    { extrapolateLeft: "clamp", extrapolateRight: "clamp" }
  );
  const translateYCard = interpolate(progressoCard, [0, 1], [44, 0]);
  const scaleCard = interpolate(progressoCard, [0, 1], [0.95, 1]);

  const renderCena = (idx: number, prog: number, opacity: number) => {
    const num = String(idx + 1).padStart(2, "0");
    const { scale, tx, ty } = calcularTransformCena(idx, prog);
    return (
      <AbsoluteFill style={{ opacity }}>
        <Img
          src={staticFile(`ep009/scene-${num}.png`)}
          style={{
            width: "100%",
            height: "100%",
            objectFit: "cover",
            transform: `translate3d(${tx}px, ${ty}px, 0) scale(${scale})`,
            filter: "contrast(1.06) saturate(1.04)",
          }}
        />
      </AbsoluteFill>
    );
  };

  return (
    <AbsoluteFill style={{ backgroundColor: "#05070A", overflow: "hidden" }}>
      <Audio src={staticFile("ep009/audio_master_v2.wav")} />

      {/* Cena anterior durante o crossfade */}
      {emCrossfade && renderCena(cenaAtualIdx - 1, 1, 1)}

      {/* Cena ativa */}
      {renderCena(cenaAtualIdx, progCena, opacidadeAtual)}

      {/* Vinheta atmosferica modulada por emocao */}
      <AbsoluteFill
        style={{
          background: `radial-gradient(circle at 50% 42%, transparent 38%, ${paleta.vinheta} 78%, rgba(2, 6, 12, 0.88) 100%)`,
          pointerEvents: "none",
        }}
      />

      {/* Degrade inferior para contraste WCAG AAA das legendas */}
      <AbsoluteFill
        style={{
          background:
            "linear-gradient(180deg, rgba(2,6,12,0.52) 0%, transparent 18%, transparent 62%, rgba(2,6,12,0.92) 100%)",
          pointerEvents: "none",
        }}
      />

      {/* Grao cinematografico sutil */}
      <GraoSutil opacidade={0.045} id="ep009-grao" />

      {/* Barra de progresso hairline no topo */}
      <div
        style={{
          position: "absolute",
          top: 0,
          left: 0,
          width: `${progressoGeral * 100}%`,
          height: 5,
          backgroundColor: paleta.acento,
          boxShadow: `0 0 14px ${paleta.acento}`,
        }}
      />

      {/* Badge superior minimalista */}
      <div
        style={{
          position: "absolute",
          top: 56,
          left: 56,
          display: "flex",
          alignItems: "center",
          gap: 12,
          padding: "10px 20px",
          borderRadius: 999,
          backgroundColor: "rgba(5, 7, 10, 0.72)",
          border: "1px solid rgba(255, 255, 255, 0.16)",
          opacity: opacidadeBadge,
        }}
      >
        <div
          style={{
            width: 9,
            height: 9,
            borderRadius: "50%",
            backgroundColor: paleta.acento,
          }}
        />
        <span
          style={{
            fontFamily: FONTES.mono,
            fontSize: 21,
            fontWeight: 600,
            letterSpacing: "0.14em",
            color: "#F8FAFC",
          }}
        >
          {"ALCATRAZ // 1962"}
        </span>
      </div>

      {/* Titulo de abertura (frames 0..75) */}
      {opacidadeTitulo > 0 && (
        <div
          style={{
            position: "absolute",
            top: 220,
            left: 56,
            right: 56,
            opacity: opacidadeTitulo,
            transform: `translateY(${interpolate(opacidadeTitulo, [0, 1], [18, 0])}px)`,
          }}
        >
          <div
            style={{
              fontFamily: FONTES.mono,
              fontSize: 22,
              fontWeight: 600,
              letterSpacing: "0.22em",
              color: "#34D399",
              marginBottom: 12,
            }}
          >
            {"ARQUIVO CONFIDENCIAL"}
          </div>
          <div
            style={{
              fontFamily: FONTES.sans,
              fontSize: 74,
              fontWeight: 800,
              lineHeight: 1.02,
              letterSpacing: "-0.02em",
              color: "#FFFFFF",
              textShadow: "0 10px 32px rgba(0, 0, 0, 0.85)",
            }}
          >
            {"A FUGA DE ALCATRAZ"}
          </div>
        </div>
      )}

      {/* Legenda cinetica palavra a palavra (safe zone inferior) */}
      {mostrarLegenda && blocoAtivo && frame < CTA_HIDE_BADGE_FRAME && (
        <div
          style={{
            position: "absolute",
            bottom: 230,
            left: 60,
            right: 60,
            display: "flex",
            justifyContent: "center",
          }}
        >
          <div
            style={{
              display: "flex",
              flexWrap: "wrap",
              justifyContent: "center",
              gap: "10px 14px",
              padding: "18px 28px",
              borderRadius: 20,
              backgroundColor: "rgba(3, 7, 18, 0.86)",
              border: "1px solid rgba(255, 255, 255, 0.14)",
              boxShadow: "0 16px 40px rgba(0, 0, 0, 0.65)",
              maxWidth: 940,
            }}
          >
            {blocoAtivo.map((item, idx) => {
              const ativa = tempoSeg >= item.start && tempoSeg <= item.end + 0.08;
              const passada = tempoSeg > item.end + 0.08;
              return (
                <span
                  key={`${item.start}-${idx}`}
                  style={{
                    fontFamily: FONTES.sans,
                    fontSize: 44,
                    fontWeight: 800,
                    lineHeight: 1.16,
                    color: ativa
                      ? "#34D399"
                      : passada
                        ? "#F8FAFC"
                        : "rgba(241, 245, 249, 0.72)",
                    transform: ativa ? "scale(1.06)" : "scale(1)",
                    transition: "transform 80ms ease-out",
                    textShadow: "0 2px 10px rgba(0,0,0,0.8)",
                  }}
                >
                  {item.word}
                </span>
              );
            })}
          </div>
        </div>
      )}

      {/* Backdrop e Card CTA retro-ink-editorial no desfecho */}
      {frame >= CTA_BACKDROP_FRAME && (
        <AbsoluteFill
          style={{
            background:
              "radial-gradient(circle at 50% 48%, rgba(20, 30, 56, 0.42), rgba(7, 10, 18, 0.90))",
            opacity: opacidadeBackdrop,
            pointerEvents: "none",
          }}
        />
      )}

      {frame >= CTA_CARD_FRAME && (
        <div
          style={{
            position: "absolute",
            left: 86,
            right: 86,
            top: 590,
            padding: "62px 50px 56px",
            borderRadius: 18,
            background:
              "radial-gradient(circle at 50% 18%, rgba(255, 159, 67, 0.16), transparent 62%), radial-gradient(rgba(247, 198, 94, 0.05) 1.5px, transparent 1.5px), radial-gradient(circle at 50% 30%, #23335E, #141B2D 68%, #0C1222 100%)",
            backgroundSize: "100% 100%, 14px 14px, 100% 100%",
            border: "3px solid #090D16",
            boxShadow:
              "inset 0 0 0 3px #F7C65E, inset 0 0 0 9px rgba(247, 198, 94, 0.16), inset 0 0 48px rgba(255, 159, 67, 0.14), 0 30px 84px rgba(0, 0, 0, 0.78)",
            textAlign: "center",
            fontFamily: FONTES.sans,
            color: "#F8FAFC",
            opacity: opacidadeCard,
            transform: `translateY(${translateYCard}px) scale(${scaleCard})`,
          }}
        >
          <div
            style={{
              display: "inline-block",
              padding: "8px 28px",
              borderTop: "2px solid rgba(247, 198, 94, 0.65)",
              borderBottom: "2px solid rgba(247, 198, 94, 0.65)",
              color: "#F7C65E",
              fontSize: 22,
              fontWeight: 800,
              letterSpacing: "3.5px",
              textTransform: "uppercase",
              marginBottom: 26,
            }}
          >
            {"CASO ABERTO • 1962"}
          </div>
          <div
            style={{
              fontSize: 56,
              fontWeight: 900,
              lineHeight: 1.12,
              letterSpacing: "0.5px",
              marginBottom: 18,
              color: "#F8FAFC",
              textShadow: "0 3px 12px rgba(0, 0, 0, 0.65)",
            }}
          >
            {"Sobreviveram ou não?"}
          </div>
          <div
            style={{
              fontSize: 29,
              fontStyle: "italic",
              color: "#CBD5E1",
              lineHeight: 1.38,
              marginBottom: 42,
            }}
          >
            {"Deixe sua teoria nos comentários e siga para o próximo mistério."}
          </div>
          <div
            style={{
              display: "inline-block",
              padding: "23px 62px",
              borderRadius: 999,
              background:
                "radial-gradient(circle at 35% 28%, #FFE08A, #F7C65E 58%, #D9821E 100%)",
              border: "3px solid #090D16",
              color: "#0C1222",
              fontSize: 26,
              fontWeight: 900,
              letterSpacing: "2px",
            }}
          >
            {"SEGUIR & COMENTAR"}
          </div>
        </div>
      )}
    </AbsoluteFill>
  );
};
