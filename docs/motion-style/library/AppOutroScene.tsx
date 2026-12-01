import React from "react";
import { AbsoluteFill, Img, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";
import { EditorialGridBg } from "./EditorialGridBg";
import { SceneMotionWrap } from "./SceneMotionWrap";

export interface AppOutroSceneProps {
  durationInFrames?: number;
  logoSrc: string;
  studioLabel?: string;
  appName: string;
  platformsText: string;
  domain: string;
  footerText: string;
  accentColor?: string;
  vertical?: boolean;
}

/** Fechamento editorial padrão Studio Apps com logo 1px, lockup 900/300, pílula de domínio e selo inferior */
export const AppOutroScene: React.FC<AppOutroSceneProps> = ({
  durationInFrames = 324,
  logoSrc,
  studioLabel = "Studio",
  appName,
  platformsText,
  domain,
  footerText,
  accentColor = "#7C2D12",
  vertical = false,
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const s1 = spring({ frame: Math.max(0, frame - 6), fps, config: { damping: 14, stiffness: 200 } });
  const s2 = spring({ frame: Math.max(0, frame - 24), fps, config: { damping: 15, stiffness: 185 } });
  const s3 = spring({ frame: Math.max(0, frame - 44), fps, config: { damping: 16, stiffness: 175 } });
  const camScale = interpolate(frame, [0, durationInFrames], [1.0, 1.05], { extrapolateRight: "clamp" });

  const logoSize = vertical ? 156 : 148;

  return (
    <SceneMotionWrap durationInFrames={durationInFrames} enterFrom="zoom">
      <EditorialGridBg padding={vertical ? 56 : 80}>
        <AbsoluteFill
          style={{
            alignItems: "center",
            justifyContent: "center",
            transform: `scale(${camScale})`,
          }}
        >
          <div
            style={{
              display: "flex",
              flexDirection: "column",
              alignItems: "center",
              textAlign: "center",
              gap: 20,
            }}
          >
            <div style={{ transform: `scale(${s1})`, opacity: s1 }}>
              <div
                style={{
                  width: logoSize,
                  height: logoSize,
                  borderRadius: Math.round(logoSize * 0.24),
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
                  src={logoSrc}
                  style={{ width: logoSize, height: logoSize, objectFit: "cover", display: "block" }}
                />
              </div>
            </div>

            <div style={{ fontSize: vertical ? 62 : 78, letterSpacing: "-0.03em", color: "#09090B", opacity: s1 }}>
              <span style={{ fontWeight: 900 }}>{studioLabel}</span>
              <span style={{ fontWeight: 300, letterSpacing: "-0.02em", marginLeft: 16 }}>{appName}</span>
            </div>

            <div style={{ fontSize: vertical ? 26 : 30, color: "#3F3F46", maxWidth: 880, opacity: s2 }}>
              {platformsText}
            </div>

            <div
              style={{
                marginTop: 6,
                background: "#09090B",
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
              {domain}
            </div>
            <div
              style={{
                fontFamily: "'JetBrains Mono', monospace",
                fontSize: 16,
                color: accentColor,
                fontWeight: 700,
                opacity: s3,
              }}
            >
              {footerText}
            </div>
          </div>
        </AbsoluteFill>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};
