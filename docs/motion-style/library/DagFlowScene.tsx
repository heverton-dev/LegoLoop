import React from "react";
import {AbsoluteFill, Easing, interpolate, spring, useCurrentFrame, useVideoConfig} from "remotion";
import {BrandTheme, Highlight} from "./theme";

export interface DagNodeItem {
  id: string;
  title: string;
  sub: string;
}

export interface DagFlowProps {
  brand: BrandTheme;
  prefix: string;
  highlight: string;
  suffix?: string;
  nodes: DagNodeItem[];
  durationFrames?: number;
}

/**
 * DagFlowScene v2
 * Evoluído por legoloop-motion-audit (inspirado em Magic UI Animated Beam):
 * - Masked reveal na headline + esfera luminosa (beam) percorrendo a trilha entre os nós
 * - Badge de status ✓ acendendo ao vivo + elevação sutil no nó recém-ativado
 */
export const DagFlowScene: React.FC<DagFlowProps> = ({
  brand,
  prefix,
  highlight,
  suffix = "",
  nodes,
  durationFrames = 180,
}) => {
  const frame = useCurrentFrame();
  const {fps, width, height} = useVideoConfig();
  const isWide = width > height;
  const isTall = height >= 1600; // 9:16
  const enter = spring({frame, fps, config: {mass: 0.85, damping: 15, stiffness: 150}});
  const exit = interpolate(frame, [durationFrames - 15, durationFrames], [1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const progress = interpolate(frame, [14, durationFrames - 32], [0, 1], {
    easing: Easing.bezier(0.22, 1, 0.36, 1),
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <AbsoluteFill style={{justifyContent: "center", alignItems: "center", opacity: enter * exit}}>
      <div style={{overflow: "hidden", marginBottom: isWide ? 90 : isTall ? 60 : 36}}>
        <div
          style={{
            fontSize: isWide ? 68 : isTall ? 50 : 44,
            fontWeight: 800,
            textAlign: "center",
            padding: "0 32px",
            transform: `translateY(${interpolate(enter, [0, 1], [105, 0])}%)`,
          }}
        >
          {prefix} <Highlight brand={brand}>{highlight}</Highlight> {suffix}
        </div>
      </div>

      {isWide ? (
        <div style={{position: "relative", width: "84%", display: "flex", justifyContent: "space-between", alignItems: "center"}}>
          {/* Trilha + Animated Beam Horizontal */}
          <div style={{position: "absolute", left: "6%", right: "6%", top: "50%", height: 4, background: "#1E293B", zIndex: 0}}>
            <div
              style={{
                height: "100%",
                width: `${progress * 100}%`,
                background: `linear-gradient(90deg, ${brand.accent}, ${brand.accent2})`,
                boxShadow: `0 0 20px ${brand.accent}`,
                position: "relative",
              }}
            >
              <div
                style={{
                  position: "absolute",
                  right: -8,
                  top: -6,
                  width: 16,
                  height: 16,
                  borderRadius: 999,
                  background: brand.accent2,
                  boxShadow: `0 0 24px ${brand.accent}`,
                }}
              />
            </div>
          </div>

          {nodes.map((n, ni) => {
            const ns = spring({frame: Math.max(0, frame - 6 - ni * 16), fps, config: {mass: 0.8, damping: 14, stiffness: 160}});
            const threshold = ni / Math.max(1, nodes.length - 1);
            const active = progress >= threshold - 0.03;
            return (
              <div
                key={ni}
                style={{
                  width: 340,
                  borderRadius: 22,
                  background: brand.panel,
                  border: `2px solid ${active ? brand.accent : "#334155"}`,
                  boxShadow: active ? `0 20px 50px rgba(0,0,0,0.5), 0 0 38px ${brand.accent}44` : "0 14px 36px rgba(0,0,0,0.4)",
                  padding: 28,
                  zIndex: 1,
                  transform: `scale(${interpolate(ns, [0, 1], [0.84, 1])}) translateY(${active ? -6 : 0}px)`,
                  opacity: ns,
                }}
              >
                <div style={{display: "flex", justifyContent: "space-between", alignItems: "center"}}>
                  <div style={{fontFamily: "monospace", fontSize: 18, color: brand.accent}}>ETAPA {n.id}</div>
                  <div
                    style={{
                      width: 26,
                      height: 26,
                      borderRadius: 999,
                      background: active ? brand.accent : "#1E293B",
                      color: active ? brand.bg : brand.muted,
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "center",
                      fontSize: 15,
                      fontWeight: 900,
                    }}
                  >
                    {active ? "✓" : ni + 1}
                  </div>
                </div>
                <div style={{fontSize: 34, fontWeight: 800, marginTop: 10}}>{n.title}</div>
                <div style={{fontSize: 22, color: brand.muted, marginTop: 8}}>{n.sub}</div>
              </div>
            );
          })}
        </div>
      ) : isTall ? (
        /* Layout Vertical 9:16 com Trilha Vertical */
        <div style={{position: "relative", width: "88%", maxWidth: 860, display: "flex", flexDirection: "column", gap: 22}}>
          <div style={{position: "absolute", left: 34, top: 24, bottom: 24, width: 4, background: "#1E293B", zIndex: 0}}>
            <div
              style={{
                width: "100%",
                height: `${progress * 100}%`,
                background: `linear-gradient(180deg, ${brand.accent}, ${brand.accent2})`,
                boxShadow: `0 0 20px ${brand.accent}`,
                position: "relative",
              }}
            >
              <div
                style={{
                  position: "absolute",
                  bottom: -8,
                  left: -6,
                  width: 16,
                  height: 16,
                  borderRadius: 999,
                  background: brand.accent2,
                  boxShadow: `0 0 24px ${brand.accent}`,
                }}
              />
            </div>
          </div>

          {nodes.map((n, ni) => {
            const ns = spring({frame: Math.max(0, frame - 6 - ni * 14), fps, config: {mass: 0.8, damping: 14, stiffness: 160}});
            const threshold = ni / Math.max(1, nodes.length - 1);
            const active = progress >= threshold - 0.03;
            return (
              <div
                key={ni}
                style={{
                  position: "relative",
                  marginLeft: 68,
                  borderRadius: 20,
                  background: brand.panel,
                  border: `2px solid ${active ? brand.accent : "#334155"}`,
                  boxShadow: active ? `0 16px 40px rgba(0,0,0,0.5), 0 0 30px ${brand.accent}33` : "0 10px 24px rgba(0,0,0,0.4)",
                  padding: "20px 24px",
                  zIndex: 1,
                  transform: `scale(${interpolate(ns, [0, 1], [0.88, 1])})`,
                  opacity: ns,
                }}
              >
                <div style={{display: "flex", justifyContent: "space-between", alignItems: "center"}}>
                  <div style={{fontFamily: "monospace", fontSize: 16, color: brand.accent}}>ETAPA {n.id}</div>
                  <div
                    style={{
                      width: 24,
                      height: 24,
                      borderRadius: 999,
                      background: active ? brand.accent : "#1E293B",
                      color: active ? brand.bg : brand.muted,
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "center",
                      fontSize: 14,
                      fontWeight: 900,
                    }}
                  >
                    {active ? "✓" : ni + 1}
                  </div>
                </div>
                <div style={{fontSize: 28, fontWeight: 800, marginTop: 6}}>{n.title}</div>
                <div style={{fontSize: 20, color: brand.muted, marginTop: 4}}>{n.sub}</div>
              </div>
            );
          })}
        </div>
      ) : (
        /* Layout Grid 2x2 para 4:5 e 1:1 */
        <div style={{width: "90%", maxWidth: 940, display: "grid", gridTemplateColumns: "1fr 1fr", gap: 18}}>
          {nodes.map((n, ni) => {
            const ns = spring({frame: Math.max(0, frame - 6 - ni * 12), fps, config: {mass: 0.8, damping: 14, stiffness: 160}});
            const threshold = ni / Math.max(1, nodes.length - 1);
            const active = progress >= threshold - 0.03;
            return (
              <div
                key={ni}
                style={{
                  borderRadius: 18,
                  background: brand.panel,
                  border: `2px solid ${active ? brand.accent : "#334155"}`,
                  boxShadow: active ? `0 16px 40px rgba(0,0,0,0.5), 0 0 30px ${brand.accent}33` : "0 10px 24px rgba(0,0,0,0.4)",
                  padding: "20px 24px",
                  transform: `scale(${interpolate(ns, [0, 1], [0.88, 1])})`,
                  opacity: ns,
                }}
              >
                <div style={{display: "flex", justifyContent: "space-between", alignItems: "center"}}>
                  <div style={{fontFamily: "monospace", fontSize: 15, color: brand.accent}}>ETAPA {n.id}</div>
                  <div
                    style={{
                      width: 24,
                      height: 24,
                      borderRadius: 999,
                      background: active ? brand.accent : "#1E293B",
                      color: active ? brand.bg : brand.muted,
                      display: "flex",
                      alignItems: "center",
                      justifyContent: "center",
                      fontSize: 14,
                      fontWeight: 900,
                    }}
                  >
                    {active ? "✓" : ni + 1}
                  </div>
                </div>
                <div style={{fontSize: 26, fontWeight: 800, marginTop: 6}}>{n.title}</div>
                <div style={{fontSize: 18, color: brand.muted, marginTop: 4}}>{n.sub}</div>
              </div>
            );
          })}
        </div>
      )}
    </AbsoluteFill>
  );
};
