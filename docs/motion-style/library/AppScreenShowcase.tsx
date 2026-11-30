import React from "react";
import {
  AbsoluteFill,
  Img,
  interpolate,
  spring,
  staticFile,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import {BrandTheme, Highlight} from "./theme";

export interface ScreenFocusPoint {
  xPct: number; // 0..100 (ponto horizontal de foco na tela)
  yPct: number; // 0..100 (ponto vertical de foco na tela)
  zoom: number; // ex.: 1.0 a 1.85
  callout?: string;
}

export interface AppScreenShowcaseProps {
  brand: BrandTheme;
  imagePath: string; // caminho relativo dentro de public/, ex.: "screens/studio-bi-01.png"
  afterClickImagePath?: string; // estado real apos o clique interativo do cursor
  kicker?: string;
  prefix: string;
  highlight: string;
  urlBar?: string;
  focus?: ScreenFocusPoint;
  durationFrames?: number;
}

export const AppScreenShowcase: React.FC<AppScreenShowcaseProps> = ({
  brand,
  imagePath,
  afterClickImagePath,
  kicker = "INTERFACE REAL EM AÇÃO",
  prefix,
  highlight,
  urlBar,
  focus = {xPct: 50, yPct: 45, zoom: 1.35, callout: ""},
  durationFrames = 180,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;
  const isTall = height >= 1600;
  const frameWidth = isWide ? Math.min(1480, width * 0.85) : width * 0.92;
  const frameHeight = isWide ? Math.min(820, height * 0.74) : (isTall ? 680 : height * 0.54);
  const frameMarginTop = isWide ? 120 : (isTall ? -90 : 120);

  const enter = spring({frame, fps, config: {damping: 15, stiffness: 135}});
  const exit = interpolate(frame, [durationFrames - 15, durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  // Movimento suave de câmera: entra em plano geral 3D e dá zoom cirúrgico no ponto de foco
  const focusProgress = spring({
    frame: Math.max(0, frame - 26),
    fps,
    config: {damping: 18, stiffness: 90},
  });
  const currentZoom =
    interpolate(focusProgress, [0, 1], [1.0, focus.zoom]) +
    interpolate(frame, [0, durationFrames], [0, 0.05]);
  const rotY = interpolate(focusProgress, [0, 1], [-8, -1.5]) + Math.sin(frame / 36) * 0.9;
  const rotX = interpolate(focusProgress, [0, 1], [6, 1.2]) + Math.cos(frame / 42) * 0.6;
  const panX = interpolate(focusProgress, [0, 1], [0, (50 - focus.xPct) * 0.55]);
  const panY = interpolate(focusProgress, [0, 1], [0, (50 - focus.yPct) * 0.55]);
  const sheenX = interpolate(frame, [0, durationFrames], [-40, 140]);

  // Cursor deslocando até o ponto de foco e clicando com ripple + troca real de estado
  const clickFrame = Math.min(durationFrames - 40, 68);
  const cursorP = spring({frame: Math.max(0, frame - 18), fps, config: {damping: 16, stiffness: 115}});
  const curX = interpolate(cursorP, [0, 1], [82, focus.xPct]);
  const curY = interpolate(cursorP, [0, 1], [85, focus.yPct]);
  const isClicking = frame >= clickFrame && frame <= clickFrame + 6;
  const clickRecoil = isClicking ? 0.994 : 1.0;
  const afterOpacity = afterClickImagePath
    ? interpolate(frame, [clickFrame + 2, clickFrame + 10], [0, 1], {
        extrapolateLeft: "clamp",
        extrapolateRight: "clamp",
      })
    : 0;
  const rippleProgress = interpolate(frame, [clickFrame, clickFrame + 26], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const rippleProgress2 = interpolate(frame, [clickFrame + 5, clickFrame + 31], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const titleSpring = spring({frame: Math.max(0, frame - 4), fps, config: {mass: 0.7, damping: 15, stiffness: 160}});

  return (
    <AbsoluteFill style={{justifyContent: "center", alignItems: "center", opacity: enter * exit}}>
      {/* Cabeçalho compacto no topo com masked reveal */}
      <div style={{position: "absolute", top: isWide ? 44 : isTall ? 140 : 36, width: "100%", textAlign: "center", zIndex: 3, padding: "0 32px"}}>
        <div
          style={{
            fontFamily: "monospace",
            fontSize: isWide ? 18 : isTall ? 16 : 13,
            color: brand.accent,
            letterSpacing: "0.2em",
            opacity: titleSpring,
          }}
        >
          ● {kicker}
        </div>
        <div style={{overflow: "hidden", marginTop: 6}}>
          <div
            style={{
              fontSize: isWide ? 54 : isTall ? 48 : 36,
              fontWeight: 800,
              letterSpacing: "-0.02em",
              lineHeight: 1.1,
              transform: `translateY(${interpolate(titleSpring, [0, 1], [105, 0])}%)`,
            }}
          >
            {prefix} <Highlight brand={brand}>{highlight}</Highlight>
          </div>
        </div>
      </div>

      {/* Moldura 3D da janela real da aplicação (preserva 100% cores nativas da interface) */}
      <div
        style={{
          marginTop: frameMarginTop,
          width: frameWidth,
          height: frameHeight,
          perspective: 1600,
        }}
      >
        <div
          style={{
            width: "100%",
            height: "100%",
            borderRadius: 22,
            overflow: "hidden",
            background: brand.panel,
            border: `2px solid ${brand.accent}66`,
            boxShadow: `0 36px 90px rgba(0,0,0,0.65), 0 0 42px ${brand.accent}28`,
            transform: `rotateY(${rotY}deg) rotateX(${rotX}deg) scale(${interpolate(enter, [0, 1], [0.9, 1]) * clickRecoil})`,
            position: "relative",
          }}
        >
          {/* Barra superior de janela minimalista */}
          <div
            style={{
              height: 44,
              background: "rgba(9, 14, 24, 0.94)",
              borderBottom: `1px solid ${brand.accent}33`,
              display: "flex",
              alignItems: "center",
              padding: "0 20px",
              gap: 10,
              zIndex: 2,
              position: "relative",
            }}
          >
            <div style={{width: 12, height: 12, borderRadius: 99, background: "#EF4444"}} />
            <div style={{width: 12, height: 12, borderRadius: 99, background: "#F59E0B"}} />
            <div style={{width: 12, height: 12, borderRadius: 99, background: brand.statusOk}} />
            <div
              style={{
                marginLeft: 18,
                fontFamily: "monospace",
                fontSize: 16,
                color: brand.muted,
                background: "rgba(255,255,255,0.05)",
                padding: "4px 16px",
                borderRadius: 8,
              }}
            >
              {urlBar || brand.handle}
            </div>
          </div>

          {/* Viewport da captura real com pan + zoom cirúrgico */}
          <div style={{position: "relative", width: "100%", height: "calc(100% - 44px)", overflow: "hidden"}}>
            <div
              style={{
                width: "100%",
                height: "100%",
                transform: `scale(${currentZoom}) translate(${panX}%, ${panY}%)`,
                transformOrigin: `${focus.xPct}% ${focus.yPct}%`,
                position: "relative",
              }}
            >
              <Img
                src={staticFile(imagePath)}
                style={{width: "100%", height: "100%", objectFit: "cover", objectPosition: "top left"}}
              />
              {afterClickImagePath && afterOpacity > 0 && (
                <Img
                  src={staticFile(afterClickImagePath)}
                  style={{
                    position: "absolute",
                    inset: 0,
                    width: "100%",
                    height: "100%",
                    objectFit: "cover",
                    objectPosition: "top left",
                    opacity: afterOpacity,
                  }}
                />
              )}

              {/* Duplo ripple de clique no foco */}
              {rippleProgress > 0 && rippleProgress < 1 && (
                <div
                  style={{
                    position: "absolute",
                    left: `${focus.xPct}%`,
                    top: `${focus.yPct}%`,
                    width: 24 + rippleProgress * 92,
                    height: 24 + rippleProgress * 92,
                    borderRadius: 999,
                    border: `3px solid ${brand.accent}`,
                    transform: "translate(-50%, -50%)",
                    opacity: 1 - rippleProgress,
                    boxShadow: `0 0 24px ${brand.accent}`,
                  }}
                />
              )}
              {rippleProgress2 > 0 && rippleProgress2 < 1 && (
                <div
                  style={{
                    position: "absolute",
                    left: `${focus.xPct}%`,
                    top: `${focus.yPct}%`,
                    width: 16 + rippleProgress2 * 130,
                    height: 16 + rippleProgress2 * 130,
                    borderRadius: 999,
                    border: `2px solid ${brand.accent2}`,
                    transform: "translate(-50%, -50%)",
                    opacity: (1 - rippleProgress2) * 0.7,
                  }}
                />
              )}

              {/* Cursor animado */}
              <svg
                width={34}
                height={34}
                viewBox="0 0 24 24"
                style={{
                  position: "absolute",
                  left: `${curX}%`,
                  top: `${curY}%`,
                  transform: isClicking ? "scale(0.82)" : "scale(1)",
                  filter: "drop-shadow(0 4px 10px rgba(0,0,0,0.85))",
                }}
              >
                <path d="M4 2 L20 12 L13 14 L10 21 Z" fill="#FFFFFF" stroke="#0F172A" strokeWidth="1.5" />
              </svg>
            </div>

            {/* Brilho especular suave atravessando a tela */}
            <div
              style={{
                position: "absolute",
                inset: 0,
                background: `linear-gradient(115deg, transparent ${sheenX - 15}%, rgba(255,255,255,0.06) ${sheenX}%, transparent ${sheenX + 15}%)`,
                pointerEvents: "none",
              }}
            />

            {/* Callout flutuante interno para formato horizontal ou quadrado */}
            {!isTall && focus.callout && (
              <div
                style={{
                  position: "absolute",
                  right: isWide ? 32 : 16,
                  bottom: isWide ? 28 : 16,
                  maxWidth: isWide ? "80%" : "90%",
                  padding: isWide ? "14px 26px" : "10px 16px",
                  borderRadius: 14,
                  background: "rgba(7, 12, 24, 0.90)",
                  border: `1.5px solid ${brand.accent}`,
                  boxShadow: `0 12px 32px rgba(0,0,0,0.6), 0 0 20px ${brand.accent}44`,
                  fontFamily: "monospace",
                  fontSize: isWide ? 20 : 13,
                  color: brand.text,
                  opacity: focusProgress,
                  transform: `translateY(${interpolate(focusProgress, [0, 1], [16, 0])}px)`,
                }}
              >
                <span style={{color: brand.accent}}>▸ </span>
                {focus.callout}
              </div>
            )}
          </div>
        </div>
      </div>

      {/* Card de Callout flutuante externo para layout vertical 9:16 (preenche o terço inferior respeitando safe zone de Reels) */}
      {isTall && focus.callout && (
        <div
          style={{
            position: "absolute",
            bottom: 240,
            left: "5%",
            right: "5%",
            padding: "24px 28px",
            borderRadius: 22,
            background: "rgba(9, 14, 24, 0.94)",
            border: `1.5px solid ${brand.accent}`,
            boxShadow: `0 24px 60px rgba(0,0,0,0.65), 0 0 36px ${brand.accent}33`,
            opacity: focusProgress,
            transform: `translateY(${interpolate(focusProgress, [0, 1], [24, 0])}px)`,
          }}
        >
          <div
            style={{
              fontFamily: "monospace",
              fontSize: 14,
              letterSpacing: "0.18em",
              color: brand.accent,
              marginBottom: 10,
              display: "flex",
              alignItems: "center",
              gap: 8,
            }}
          >
            <span style={{width: 8, height: 8, borderRadius: "50%", backgroundColor: brand.statusOk}} />
            DESTAQUE DA INTERFACE
          </div>
          <div
            style={{
              fontSize: 26,
              fontWeight: 700,
              color: brand.text,
              lineHeight: 1.38,
              letterSpacing: "-0.01em",
            }}
          >
            {focus.callout}
          </div>
        </div>
      )}
    </AbsoluteFill>
  );
};
