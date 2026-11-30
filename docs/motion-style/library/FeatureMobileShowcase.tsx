import React from "react";
import {AbsoluteFill, Img, interpolate, spring, staticFile, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme} from "./theme";

export interface FeatureTapStepItem {
  label: string;
  x_pct: number;
  y_pct: number;
  before_screen_path: string;
  after_screen_path: string;
}

export interface FeatureMobileShowcaseProps {
  brand: BrandTheme;
  headline: string;
  accent: string;
  steps: FeatureTapStepItem[];
  durationFrames?: number;
}

/**
 * FeatureMobileShowcase — Ato 2 nativo 9:16 (1080x1920) com chassi smartphone 390:844.
 * Encaixa capturas mobile reais (390x844 @2x = 780x1688) sem corte e sem barras pretas,
 * executando indicador tatil iOS e troca real de tela dentro da Safe Zone de Reels.
 */
export const FeatureMobileShowcase: React.FC<FeatureMobileShowcaseProps> = ({
  brand,
  headline,
  accent,
  steps,
  durationFrames,
}) => {
  const frame = useCurrentFrame();
  const {fps, durationInFrames} = useVideoConfig();
  const total = durationFrames ?? durationInFrames;

  const safeLeft = 64;
  const safeRight = 116;
  const safeTop = 148;
  const safeBottom = 228;

  // Chassi proporcional exato a 390x844: 554 x 1199
  const phoneW = 554;
  const phoneH = 1199;
  const centerX = (1080 - safeRight + safeLeft) / 2;

  const safeSteps = steps.length > 0 ? steps : [{label: "", x_pct: 50, y_pct: 50, before_screen_path: "", after_screen_path: ""}];
  const segLen = Math.max(30, Math.floor(total / safeSteps.length));
  const stepIdx = Math.min(safeSteps.length - 1, Math.floor(frame / segLen));
  const localFrame = frame - stepIdx * segLen;
  const currentStep = safeSteps[stepIdx];

  const enter = spring({frame, fps, config: {damping: 16, stiffness: 140}});
  const outFade = interpolate(frame, [Math.max(0, total - 10), total], [1, 0], {extrapolateLeft: "clamp", extrapolateRight: "clamp"});

  const tapFrame = Math.min(segLen - 24, Math.max(18, Math.floor(segLen * 0.42)));
  const moveP = spring({frame: Math.max(0, localFrame - 4), fps, config: {damping: 16, stiffness: 120}});
  const touchX = interpolate(moveP, [0, 1], [72, currentStep.x_pct]);
  const touchY = interpolate(moveP, [0, 1], [78, currentStep.y_pct]);
  const isTapping = localFrame >= tapFrame && localFrame <= tapFrame + 8;

  const afterOpacity = currentStep.after_screen_path
    ? interpolate(localFrame, [tapFrame + 2, tapFrame + 12], [0, 1], {extrapolateLeft: "clamp", extrapolateRight: "clamp"})
    : 0;
  const ripple = interpolate(localFrame, [tapFrame, tapFrame + 24], [0, 1], {extrapolateLeft: "clamp", extrapolateRight: "clamp"});
  const focusZoom = 1.0;

  return (
    <AbsoluteFill style={{backgroundColor: brand.bg, color: brand.text, fontFamily: brand.font, opacity: enter * outFade, overflow: "hidden"}}>
      {/* Cabecalho compacto na Safe Zone superior */}
      <div
        style={{
          position: "absolute",
          top: safeTop,
          left: safeLeft,
          right: safeRight,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          gap: 16,
        }}
      >
        <div style={{fontSize: 42, fontWeight: 800, letterSpacing: "-0.03em", lineHeight: 1.08}}>
          <span>{headline} </span>
          <span style={{color: brand.accent}}>{accent}</span>
        </div>
        <div
          style={{
            padding: "8px 18px",
            borderRadius: 999,
            backgroundColor: `${brand.accent}20`,
            border: `1.5px solid ${brand.accent}`,
            fontFamily: "monospace",
            fontSize: 16,
            fontWeight: 700,
            color: brand.accent,
            whiteSpace: "nowrap",
          }}
        >
          PASSO {stepIdx + 1}/{safeSteps.length}
        </div>
      </div>

      {/* Chassi Smartphone 390:844 centralizado no eixo optico seguro */}
      <div
        style={{
          position: "absolute",
          top: safeTop + 112,
          left: centerX - phoneW / 2,
          width: phoneW,
          height: phoneH,
          borderRadius: 52,
          padding: 12,
          backgroundColor: "#0B1120",
          border: `2px solid ${brand.accent}77`,
          boxShadow: `0 36px 90px rgba(0,0,0,0.68), 0 0 44px ${brand.accent}24`,
          transform: `scale(${interpolate(enter, [0, 1], [0.92, 1]) * (isTapping ? 0.992 : 1)})`,
        }}
      >
        <div style={{position: "relative", width: "100%", height: "100%", borderRadius: 42, overflow: "hidden", backgroundColor: brand.panel}}>
          {/* Dynamic Island discreta */}
          <div
            style={{
              position: "absolute",
              top: 12,
              left: "50%",
              transform: "translateX(-50%)",
              width: 118,
              height: 26,
              borderRadius: 999,
              backgroundColor: "#050811",
              zIndex: 4,
            }}
          />

          <div
            style={{
              position: "relative",
              width: "100%",
              height: "100%",
              transform: `scale(${focusZoom})`,
              transformOrigin: `${currentStep.x_pct}% ${currentStep.y_pct}%`,
            }}
          >
            {currentStep.before_screen_path && (
              <Img src={staticFile(currentStep.before_screen_path)} style={{width: "100%", height: "100%", objectFit: "cover"}} />
            )}
            {currentStep.after_screen_path && afterOpacity > 0 && (
              <Img
                src={staticFile(currentStep.after_screen_path)}
                style={{position: "absolute", inset: 0, width: "100%", height: "100%", objectFit: "cover", opacity: afterOpacity}}
              />
            )}

            {/* Ripple de toque mobile */}
            {ripple > 0 && ripple < 1 && (
              <div
                style={{
                  position: "absolute",
                  left: `${currentStep.x_pct}%`,
                  top: `${currentStep.y_pct}%`,
                  width: 34 + ripple * 110,
                  height: 34 + ripple * 110,
                  borderRadius: 999,
                  border: `3px solid ${brand.accent}`,
                  transform: "translate(-50%, -50%)",
                  opacity: 1 - ripple,
                }}
              />
            )}

            {/* Indicador tatil circular (padrao mobile, sem cursor desktop) */}
            <div
              style={{
                position: "absolute",
                left: `${touchX}%`,
                top: `${touchY}%`,
                width: 46,
                height: 46,
                borderRadius: 999,
                backgroundColor: `${brand.accent}55`,
                border: "3px solid #FFFFFF",
                boxShadow: "0 6px 20px rgba(0,0,0,0.55)",
                transform: `translate(-50%, -50%) scale(${isTapping ? 0.78 : 1})`,
              }}
            />
          </div>
        </div>
      </div>

      {/* Pilula de acao na base da Safe Zone */}
      {currentStep.label && (
        <div
          style={{
            position: "absolute",
            bottom: safeBottom,
            left: safeLeft,
            right: safeRight,
            padding: "18px 26px",
            borderRadius: 20,
            backgroundColor: "rgba(9, 14, 24, 0.94)",
            border: `1.5px solid ${brand.accent}`,
            boxShadow: "0 18px 44px rgba(0,0,0,0.55)",
            display: "flex",
            alignItems: "center",
            gap: 14,
          }}
        >
          <span style={{width: 12, height: 12, borderRadius: 999, backgroundColor: brand.statusOk, flexShrink: 0}} />
          <span style={{fontSize: 25, fontWeight: 700, color: brand.text}}>{currentStep.label}</span>
        </div>
      )}
    </AbsoluteFill>
  );
};
