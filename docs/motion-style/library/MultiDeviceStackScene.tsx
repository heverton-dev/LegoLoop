import React from "react";
import { Img, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";
import { EditorialGridBg } from "./EditorialGridBg";
import { SceneMotionWrap } from "./SceneMotionWrap";

export interface ArchNodeItem {
  title: string;
  sub: string;
  cor: string;
  delay: number;
}

export interface MultiDeviceStackSceneProps {
  durationInFrames?: number;
  badgeText: string;
  headlineStart: string;
  headlineAccent: string;
  desktopSrc: string;
  tabletSrc: string;
  mobileSrc: string;
  archNodes: ArchNodeItem[];
  accentColor?: string;
  accent2Color?: string;
  vertical?: boolean;
}

/** Palco multiplataforma com 3 dispositivos reais (Desktop, Tablet, Celular) e faixa de arquitetura */
export const MultiDeviceStackScene: React.FC<MultiDeviceStackSceneProps> = ({
  durationInFrames = 435,
  badgeText,
  headlineStart,
  headlineAccent,
  desktopSrc,
  tabletSrc,
  mobileSrc,
  archNodes,
  accentColor = "#7C2D12",
  accent2Color = "#312E81",
  vertical = false,
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const deskSp = spring({ frame: Math.max(0, frame - 8), fps, config: { damping: 16, stiffness: 180 } });
  const tabSp = spring({ frame: Math.max(0, frame - 55), fps, config: { damping: 15, stiffness: 190 } });
  const mobSp = spring({ frame: Math.max(0, frame - 105), fps, config: { damping: 14, stiffness: 200 } });

  const driftYDesk = Math.sin(frame * 0.04) * 4;
  const driftYTab = Math.sin(frame * 0.05 + 1.2) * 6;
  const driftYMob = Math.sin(frame * 0.06 + 2.4) * 7;
  const camScale = interpolate(frame, [0, durationInFrames], [1.0, 1.05], { extrapolateRight: "clamp" });

  return (
    <SceneMotionWrap durationInFrames={durationInFrames} enterFrom="right">
      <EditorialGridBg padding={vertical ? 40 : 56}>
        <div
          style={{
            display: "flex",
            flexDirection: "column",
            height: "100%",
            justifyContent: "space-between",
            transform: `scale(${camScale})`,
          }}
        >
          <div style={{ textAlign: "center" }}>
            <div
              style={{
                display: "inline-flex",
                alignItems: "center",
                gap: 10,
                background: "#FFFFFF",
                border: "1.5px solid #E4E4E7",
                borderRadius: 999,
                padding: "9px 18px",
                fontFamily: "'JetBrains Mono', 'Noto Sans Mono', monospace",
                fontSize: 16,
                fontWeight: 700,
                letterSpacing: "0.04em",
                color: accent2Color,
                textTransform: "uppercase",
              }}
            >
              <span style={{ width: 10, height: 10, borderRadius: 2, background: accent2Color }} />
              {badgeText}
            </div>
            <div
              style={{
                marginTop: 10,
                fontSize: vertical ? 38 : 48,
                fontWeight: 900,
                letterSpacing: "-0.025em",
                color: "#09090B",
              }}
            >
              {headlineStart} <span style={{ color: accentColor }}>{headlineAccent}</span>
            </div>
          </div>

          <div style={{ flex: 1, position: "relative", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <div
              style={{
                position: "absolute",
                left: vertical ? 24 : 56,
                top: vertical ? 30 : 18,
                width: vertical ? 920 : 1120,
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                opacity: deskSp,
                transform: `translateY(${interpolate(deskSp, [0, 1], [36, 0]) + driftYDesk}px) scale(${interpolate(deskSp, [0, 1], [0.94, 1])})`,
              }}
            >
              <div
                style={{
                  width: "100%",
                  background: "#18181B",
                  borderRadius: 20,
                  padding: 12,
                  boxShadow: "0 28px 70px rgba(9,9,11,0.22)",
                }}
              >
                <div style={{ width: "100%", aspectRatio: "16 / 9", borderRadius: 10, overflow: "hidden", background: "#FFFFFF" }}>
                  <Img src={desktopSrc} style={{ width: "100%", height: "100%", objectFit: "cover", objectPosition: "top center", display: "block" }} />
                </div>
              </div>
              <div style={{ width: 140, height: 28, background: "#D4D4D8" }} />
              <div style={{ width: 320, height: 10, background: "#A1A1AA", borderRadius: 99 }} />
            </div>

            <div
              style={{
                position: "absolute",
                right: vertical ? 80 : 210,
                bottom: vertical ? 110 : 18,
                width: vertical ? 410 : 420,
                background: "#18181B",
                borderRadius: 26,
                padding: 12,
                boxShadow: "0 28px 70px rgba(9,9,11,0.28)",
                opacity: tabSp,
                transform: `translateY(${interpolate(tabSp, [0, 1], [44, 0]) + driftYTab}px) scale(${interpolate(tabSp, [0, 1], [0.92, 1])})`,
              }}
            >
              <div style={{ width: "100%", aspectRatio: "1640 / 2360", borderRadius: 16, overflow: "hidden", background: "#FFFFFF" }}>
                <Img src={tabletSrc} style={{ width: "100%", height: "100%", objectFit: "cover", objectPosition: "top center", display: "block" }} />
              </div>
            </div>

            <div
              style={{
                position: "absolute",
                right: vertical ? 24 : 52,
                bottom: vertical ? 40 : 8,
                width: vertical ? 260 : 250,
                background: "#09090B",
                borderRadius: 34,
                padding: 9,
                border: "2px solid #3F3F46",
                boxShadow: "0 30px 72px rgba(9,9,11,0.34)",
                opacity: mobSp,
                transform: `translateY(${interpolate(mobSp, [0, 1], [52, 0]) + driftYMob}px) scale(${interpolate(mobSp, [0, 1], [0.9, 1])})`,
              }}
            >
              <div style={{ width: 58, height: 10, borderRadius: 99, background: "#27272A", margin: "2px auto 6px" }} />
              <div style={{ width: "100%", aspectRatio: "780 / 1688", borderRadius: 24, overflow: "hidden", background: "#FFFFFF" }}>
                <Img src={mobileSrc} style={{ width: "100%", height: "100%", objectFit: "cover", objectPosition: "top center", display: "block" }} />
              </div>
            </div>
          </div>

          <div
            style={{
              display: "flex",
              justifyContent: "center",
              alignItems: "center",
              gap: 16,
              flexWrap: "wrap",
              marginTop: 8,
            }}
          >
            {archNodes.map((n, idx) => {
              const sp = spring({ frame: Math.max(0, frame - n.delay), fps, config: { damping: 14, stiffness: 200 } });
              return (
                <React.Fragment key={n.title}>
                  <div
                    style={{
                      background: "#FFFFFF",
                      border: "1.5px solid #94A3B8",
                      borderRadius: 14,
                      padding: "12px 20px",
                      display: "flex",
                      alignItems: "center",
                      gap: 12,
                      opacity: sp,
                      transform: `translateY(${interpolate(sp, [0, 1], [16, 0])}px)`,
                      boxShadow: "0 8px 20px rgba(9,9,11,0.06)",
                    }}
                  >
                    <div style={{ width: 12, height: 12, borderRadius: 3, background: n.cor, border: "1px solid #09090B" }} />
                    <div>
                      <div style={{ fontSize: 18, fontWeight: 800, color: "#09090B" }}>{n.title}</div>
                      <div style={{ fontFamily: "'JetBrains Mono', monospace", fontSize: 13, color: "#3F3F46" }}>
                        {n.sub}
                      </div>
                    </div>
                  </div>
                  {idx < archNodes.length - 1 && (
                    <div style={{ fontFamily: "'JetBrains Mono', monospace", fontSize: 22, fontWeight: 900, color: "#3F3F46", opacity: sp }}>
                      →
                    </div>
                  )}
                </React.Fragment>
              );
            })}
          </div>
        </div>
      </EditorialGridBg>
    </SceneMotionWrap>
  );
};
