import React from "react";
import {AbsoluteFill, Easing, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface AtelierTitleIntroSceneProps {
  brand: BrandTheme;
  eyebrow?: string;
  headlineTop?: string;
  headlineAccent?: string;
  subline?: string;
  chips?: string[];
  durationFrames?: number;
}

/**
 * AtelierTitleIntroScene — Estilo autoral Swiss Kinetic Editorial.
 * Contraste cirúrgico, grade arquitetural progressiva, logo nativo em palco neutro,
 * masked reveal tipográfico e painel lateral com destaque sequencial e sheen.
 */
export const AtelierTitleIntroScene: React.FC<AtelierTitleIntroSceneProps> = ({
  brand,
  eyebrow,
  headlineTop = "Divida contas em grupo",
  headlineAccent = "com precisão de centavos",
  subline = "Transferências mínimas, QR Code Pix EMVCo real e link público sem login.",
  chips = ["RATEIO EXATO", "PIX EMVCO", "WHATSAPP", "LINK /R/"],
  durationFrames,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height, durationInFrames} = useVideoConfig();
  const totalFrames = durationFrames ?? durationInFrames;
  const isWide = width > height;
  const isTall = height >= 1600; // 9:16 (1080x1920)
  const padX = isWide ? 110 : isTall ? 64 : 48;

  const easeOutExpo = Easing.bezier(0.16, 1, 0.3, 1);

  const gridProgress = interpolate(frame, [0, 22], [0, 1], {
    easing: easeOutExpo,
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const reveal1 = interpolate(frame, [6, 26], [105, 0], {
    easing: easeOutExpo,
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const reveal2 = interpolate(frame, [13, 34], [105, 0], {
    easing: easeOutExpo,
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const barWidth = interpolate(frame, [20, 44], [0, 100], {
    easing: easeOutExpo,
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const subOpacity = interpolate(frame, [24, 42], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const subY = interpolate(frame, [24, 42], [18, 0], {
    easing: easeOutExpo,
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const cardSpring = spring({
    frame: Math.max(0, frame - 16),
    fps,
    config: {mass: 0.9, damping: 16, stiffness: 130},
  });

  const activeChipIdx = Math.floor(Math.max(0, frame - 26) / 16) % Math.max(1, chips.length);
  const sheenX = interpolate(frame % 84, [0, 32, 84], [-220, 560, 560]);

  const outFade = interpolate(frame, [Math.max(0, totalFrames - 14), totalFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const colCount = 6;

  return (
    <AbsoluteFill
      style={{
        backgroundColor: brand.bg,
        fontFamily: brand.font,
        color: brand.text,
        overflow: "hidden",
        opacity: outFade,
      }}
    >
      {/* Grade arquitetural minimalista desenhada progressivamente */}
      <svg width={width} height={height} style={{position: "absolute", inset: 0}}>
        {Array.from({length: colCount - 1}).map((_, i) => {
          const x = ((i + 1) * width) / colCount;
          return (
            <line
              key={`v-${i}`}
              x1={x}
              y1={0}
              x2={x}
              y2={height * gridProgress}
              stroke="#FFFFFF"
              strokeOpacity="0.055"
              strokeWidth="1"
            />
          );
        })}
        {[0.2, 0.82].map((ratio, i) => (
          <line
            key={`h-${i}`}
            x1={0}
            y1={height * ratio}
            x2={width * gridProgress}
            y2={height * ratio}
            stroke="#FFFFFF"
            strokeOpacity="0.065"
            strokeWidth="1"
          />
        ))}
        {/* Linha de acento vertical fina à esquerda */}
        <line
          x1={padX}
          y1={isWide ? 216 : isTall ? 340 : 140}
          x2={padX}
          y2={(isWide ? 216 : isTall ? 340 : 140) + (isWide ? 520 : isTall ? 440 : 380) * gridProgress}
          stroke={brand.accent}
          strokeWidth="3"
        />
      </svg>

      {/* Cabeçalho editorial de metadados com logo em palco neutro */}
      <div
        style={{
          position: "absolute",
          top: isWide ? 72 : isTall ? 130 : 54,
          left: padX,
          right: padX,
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          opacity: gridProgress,
        }}
      >
        <div style={{display: "flex", alignItems: "center", gap: isTall ? 18 : 14}}>
          {brand.logoPath && (
            <div
              style={{
                width: isWide ? 46 : isTall ? 58 : 38,
                height: isWide ? 46 : isTall ? 58 : 38,
                borderRadius: isTall ? 14 : 10,
                backgroundColor: "rgba(255,255,255,0.06)",
                border: `1px solid ${brand.accent}55`,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                overflow: "hidden",
              }}
            >
              <Img src={staticFile(brand.logoPath)} style={{width: isWide ? 34 : isTall ? 44 : 28, height: isWide ? 34 : isTall ? 44 : 28, objectFit: "contain"}} />
            </div>
          )}
          <div style={{fontSize: isWide ? 22 : isTall ? 28 : 18, fontWeight: 700, letterSpacing: "-0.02em"}}>{brand.brandName}</div>
        </div>
        <div
          style={{
            display: "flex",
            alignItems: "center",
            gap: 10,
            padding: isWide ? "8px 18px" : isTall ? "10px 20px" : "6px 14px",
            borderRadius: 999,
            border: "1px solid rgba(255,255,255,0.14)",
            backgroundColor: "rgba(255,255,255,0.03)",
            fontFamily: "monospace",
            fontSize: isWide ? 15 : isTall ? 15 : 12,
            letterSpacing: "0.14em",
            color: brand.muted,
          }}
        >
          <span
            style={{
              width: 8,
              height: 8,
              borderRadius: "50%",
              backgroundColor: brand.accent,
              opacity: 0.65 + Math.sin(frame / 8) * 0.35,
            }}
          />
          {eyebrow || brand.badge}
        </div>
      </div>

      {/* Bloco principal tipográfico */}
      <div
        style={{
          position: "absolute",
          top: isWide ? 235 : isTall ? 340 : 140,
          left: isWide ? 154 : isTall ? padX + 24 : padX + 16,
          right: padX,
          display: "flex",
          flexDirection: isWide ? "row" : "column",
          justifyContent: "space-between",
          alignItems: "flex-start",
          gap: isWide ? 64 : 24,
        }}
      >
        <div style={{flex: 1, maxWidth: isWide ? 1120 : "100%"}}>
          <div style={{overflow: "hidden", paddingBottom: 8}}>
            <div
              style={{
                fontSize: isWide ? 94 : isTall ? 76 : 54,
                fontWeight: 800,
                letterSpacing: "-0.04em",
                lineHeight: 1.04,
                color: brand.text,
                transform: `translateY(${reveal1}%)`,
              }}
            >
              {headlineTop}
            </div>
          </div>

          <div style={{overflow: "hidden", paddingBottom: 14}}>
            <div
              style={{
                fontSize: isWide ? 94 : isTall ? 76 : 54,
                fontWeight: 800,
                letterSpacing: "-0.04em",
                lineHeight: 1.04,
                color: brand.accent,
                transform: `translateY(${reveal2}%)`,
              }}
            >
              {headlineAccent}
            </div>
          </div>

          {/* Barra cinética limpa de assinatura */}
          <div
            style={{
              marginTop: isWide ? 22 : isTall ? 28 : 14,
              width: isWide ? 340 : isTall ? 320 : 220,
              height: isTall ? 5 : 4,
              backgroundColor: "rgba(255,255,255,0.1)",
              borderRadius: 2,
              overflow: "hidden",
            }}
          >
            <div
              style={{
                width: `${barWidth}%`,
                height: "100%",
                backgroundColor: brand.accent,
              }}
            />
          </div>

          <div
            style={{
              marginTop: isWide ? 28 : isTall ? 32 : 18,
              fontSize: isWide ? 30 : isTall ? 26 : 20,
              fontWeight: 400,
              lineHeight: 1.48,
              color: brand.muted,
              maxWidth: isWide ? 880 : "100%",
              opacity: subOpacity,
              transform: `translateY(${subY}px)`,
            }}
          >
            {subline}
          </div>
        </div>

        {/* Cartão de módulos para layout 16:9 e 4:5/1:1 (quando não for tall 9:16) */}
        {!isTall && (
          <div
            style={{
              position: "relative",
              width: isWide ? 390 : "100%",
              padding: isWide ? 32 : 20,
              borderRadius: 20,
              backgroundColor: "rgba(255,255,255,0.035)",
              border: "1px solid rgba(255,255,255,0.12)",
              transform: `translateY(${interpolate(cardSpring, [0, 1], [36, 0])}px)`,
              opacity: cardSpring,
              overflow: "hidden",
            }}
          >
            <div
              style={{
                position: "absolute",
                top: -80,
                left: sheenX,
                width: 140,
                height: 560,
                background: "linear-gradient(90deg, transparent, rgba(255,255,255,0.08), transparent)",
                transform: "rotate(20deg)",
                pointerEvents: "none",
              }}
            />
            <div
              style={{
                fontFamily: "monospace",
                fontSize: 13,
                letterSpacing: "0.18em",
                color: brand.accent,
                marginBottom: isWide ? 22 : 14,
              }}
            >
              ARQUITETURA DO PRODUTO
            </div>
            <div style={{display: "flex", flexDirection: isWide ? "column" : "row", flexWrap: "wrap", gap: isWide ? 14 : 10}}>
              {chips.map((chip, idx) => {
                const chipSpring = spring({
                  frame: Math.max(0, frame - (22 + idx * 6)),
                  fps,
                  config: {damping: 16, stiffness: 150},
                });
                const isActive = frame >= 28 && idx === activeChipIdx;
                return (
                  <div
                    key={chip}
                    style={{
                      flex: isWide ? "none" : "1 1 calc(50% - 10px)",
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "space-between",
                      padding: isWide ? "15px 18px" : "10px 14px",
                      borderRadius: 12,
                      backgroundColor: isActive ? `${brand.accent}1A` : "rgba(255,255,255,0.03)",
                      border: `1px solid ${isActive ? `${brand.accent}88` : "rgba(255,255,255,0.08)"}`,
                      opacity: chipSpring,
                      transform: `translateX(${interpolate(chipSpring, [0, 1], [24, 0])}px)`,
                    }}
                  >
                    <span style={{fontSize: isWide ? 17 : 14, fontWeight: 700, letterSpacing: "0.06em", color: brand.text}}>
                      {chip}
                    </span>
                    <span style={{fontFamily: "monospace", fontSize: isWide ? 14 : 12, color: isActive ? brand.accent2 : brand.accent}}>
                      0{idx + 1}
                    </span>
                  </div>
                );
              })}
            </div>
          </div>
        )}
      </div>

      {/* Cartão de módulos para layout 9:16 (preenche a metade inferior respeitando safe zones de Reels) */}
      {isTall && (
        <div
          style={{
            position: "absolute",
            bottom: 240,
            left: padX,
            right: padX,
            padding: "28px 30px",
            borderRadius: 24,
            backgroundColor: "rgba(255,255,255,0.035)",
            border: `1.5px solid ${brand.accent}44`,
            boxShadow: `0 24px 60px rgba(0,0,0,0.5), 0 0 36px ${brand.accent}18`,
            transform: `translateY(${interpolate(cardSpring, [0, 1], [40, 0])}px)`,
            opacity: cardSpring,
            overflow: "hidden",
          }}
        >
          <div
            style={{
              position: "absolute",
              top: -80,
              left: sheenX,
              width: 160,
              height: 600,
              background: "linear-gradient(90deg, transparent, rgba(255,255,255,0.09), transparent)",
              transform: "rotate(20deg)",
              pointerEvents: "none",
            }}
          />
          <div
            style={{
              fontFamily: "monospace",
              fontSize: 15,
              letterSpacing: "0.22em",
              color: brand.accent,
              marginBottom: 20,
            }}
          >
            ARQUITETURA DO PRODUTO
          </div>
          <div style={{display: "grid", gridTemplateColumns: "1fr 1fr", gap: 14}}>
            {chips.map((chip, idx) => {
              const chipSpring = spring({
                frame: Math.max(0, frame - (22 + idx * 6)),
                fps,
                config: {damping: 16, stiffness: 150},
              });
              const isActive = frame >= 28 && idx === activeChipIdx;
              return (
                <div
                  key={chip}
                  style={{
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "space-between",
                    padding: "18px 20px",
                    borderRadius: 14,
                    backgroundColor: isActive ? `${brand.accent}22` : "rgba(255,255,255,0.03)",
                    border: `1px solid ${isActive ? `${brand.accent}AA` : "rgba(255,255,255,0.09)"}`,
                    opacity: chipSpring,
                    transform: `translateX(${interpolate(chipSpring, [0, 1], [24, 0])}px)`,
                  }}
                >
                  <span style={{fontSize: 16, fontWeight: 700, letterSpacing: "0.04em", color: brand.text}}>
                    {chip}
                  </span>
                  <span style={{fontFamily: "monospace", fontSize: 14, color: isActive ? brand.accent2 : brand.accent, fontWeight: 700}}>
                    0{idx + 1}
                  </span>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {/* Rodapé técnico discreto */}
      <div
        style={{
          position: "absolute",
          bottom: isWide ? 58 : isTall ? 160 : 34,
          left: padX,
          right: padX,
          display: "flex",
          justifyContent: "space-between",
          fontFamily: "monospace",
          fontSize: isWide ? 16 : isTall ? 14 : 12,
          letterSpacing: "0.14em",
          color: brand.muted,
          opacity: subOpacity,
        }}
      >
        <span>{brand.handle.toUpperCase()}</span>
        <span>{brand.tagline.toUpperCase()}</span>
      </div>
    </AbsoluteFill>
  );
};
