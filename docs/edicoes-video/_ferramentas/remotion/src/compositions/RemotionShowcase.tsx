import React from "react";
import {
  AbsoluteFill,
  interpolate,
  spring,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";

const COLORS = {
  bgTop: "#09080B",
  bgBottom: "#0F172A",
  card: "rgba(15, 23, 42, 0.86)",
  border: "rgba(56, 189, 248, 0.35)",
  cyan: "#38BDF8",
  mint: "#34D399",
  amber: "#FACC15",
  coral: "#FB7185",
  text: "#F8FAFC",
  muted: "#94A3B8",
};

const METRICS = [
  { label: "UI / SaaS React", remotion: 96, hyperframes: 74, color: COLORS.cyan },
  { label: "Dados / Graficos", remotion: 95, hyperframes: 78, color: COLORS.mint },
  { label: "Lote Param. JSON", remotion: 98, hyperframes: 80, color: COLORS.amber },
  { label: "Setup Leve HTML", remotion: 68, hyperframes: 96, color: COLORS.coral },
];

const JSON_LINES = [
  '{',
  '  "motor": "remotion",',
  '  "template": "ui-saas-explainer",',
  '  "props": "words.json + roteiro_voz.json",',
  '  "crf": 14,',
  '  "clean_feed": true',
  '}',
];

export const RemotionShowcase: React.FC = () => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  // Ato 1 (0..95), Ato 2 (95..205), Ato 3 (205..300)
  const act1Opacity = interpolate(frame, [0, 12, 82, 95], [0, 1, 1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const act2Opacity = interpolate(frame, [90, 105, 192, 205], [0, 1, 1, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const act3Opacity = interpolate(frame, [200, 215, 290, 300], [0, 1, 1, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  const badgeScale = spring({ frame, fps, config: { damping: 14, stiffness: 160 } });
  const titleY = interpolate(
    spring({ frame: Math.max(0, frame - 6), fps, config: { damping: 15, stiffness: 130 } }),
    [0, 1],
    [48, 0]
  );

  const progressWidth = interpolate(frame, [0, 300], [0, 940], {
    extrapolateRight: "clamp",
  });

  const typedChars = Math.floor(
    interpolate(frame, [100, 165], [0, JSON_LINES.join("\n").length], {
      extrapolateLeft: "clamp",
      extrapolateRight: "clamp",
    })
  );
  const typedJson = JSON_LINES.join("\n").slice(0, typedChars);

  const svgDraw = interpolate(frame, [215, 255], [420, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });

  return (
    <AbsoluteFill
      style={{
        background: `radial-gradient(circle at 50% 20%, #132238 0%, ${COLORS.bgTop} 68%)`,
        fontFamily: "'Segoe UI', system-ui, sans-serif",
        color: COLORS.text,
        padding: "110px 70px 260px 70px",
        boxSizing: "border-box",
      }}
    >
      {/* Topo fixo: badge de fase + barra de progresso */}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: 22,
        }}
      >
        <div
          style={{
            fontFamily: "Consolas, monospace",
            fontSize: 22,
            letterSpacing: 2,
            color: COLORS.cyan,
            fontWeight: 700,
          }}
        >
          LEGOLOOP · BENCHMARK REMOTION 4.0
        </div>
        <div
          style={{
            fontFamily: "Consolas, monospace",
            fontSize: 22,
            color: COLORS.muted,
          }}
        >
          {String(Math.floor(frame / fps)).padStart(2, "0")}s / 10s
        </div>
      </div>

      <div
        style={{
          width: 940,
          height: 6,
          backgroundColor: "rgba(148,163,184,0.18)",
          borderRadius: 999,
          overflow: "hidden",
          marginBottom: 48,
        }}
      >
        <div
          style={{
            width: progressWidth,
            height: "100%",
            background: `linear-gradient(90deg, ${COLORS.cyan}, ${COLORS.mint})`,
            borderRadius: 999,
          }}
        />
      </div>

      {/* ATO 1: Hook Cinetico + KPIs */}
      {frame < 98 && (
        <div
          style={{
            position: "absolute",
            top: 250,
            left: 70,
            right: 70,
            opacity: act1Opacity,
          }}
        >
          <div
            style={{
              display: "inline-block",
              padding: "12px 24px",
              borderRadius: 999,
              border: `2px solid ${COLORS.cyan}`,
              backgroundColor: "rgba(56, 189, 248, 0.12)",
              color: COLORS.cyan,
              fontFamily: "Consolas, monospace",
              fontSize: 24,
              fontWeight: 700,
              transform: `scale(${badgeScale})`,
              marginBottom: 38,
            }}
          >
            REMOTION 4.0 · DATA-DRIVEN REACT
          </div>

          <h1
            style={{
              fontSize: 78,
              lineHeight: 1.08,
              fontWeight: 800,
              margin: "0 0 28px 0",
              transform: `translateY(${titleY}px)`,
            }}
          >
            Video programavel
            <br />
            <span style={{ color: COLORS.cyan }}>frame a frame</span> em React.
          </h1>

          <p
            style={{
              fontSize: 34,
              lineHeight: 1.4,
              color: COLORS.muted,
              margin: "0 0 56px 0",
            }}
          >
            Componentes TypeScript alimentados direto por roteiro.json e words.json.
          </p>

          <div style={{ display: "flex", gap: 24 }}>
            {[
              { k: "FPS", v: "30", c: COLORS.cyan, d: 18 },
              { k: "QUALIDADE", v: "CRF 14", c: COLORS.mint, d: 26 },
              { k: "SYNC", v: "0 ms", c: COLORS.amber, d: 34 },
            ].map((item) => {
              const s = spring({
                frame: Math.max(0, frame - item.d),
                fps,
                config: { damping: 14, stiffness: 150 },
              });
              return (
                <div
                  key={item.k}
                  style={{
                    flex: 1,
                    backgroundColor: COLORS.card,
                    border: `2px solid ${item.c}`,
                    borderRadius: 24,
                    padding: "30px 24px",
                    transform: `scale(${s})`,
                  }}
                >
                  <div
                    style={{
                      fontFamily: "Consolas, monospace",
                      fontSize: 22,
                      color: COLORS.muted,
                      marginBottom: 10,
                    }}
                  >
                    {item.k}
                  </div>
                  <div style={{ fontSize: 48, fontWeight: 800, color: item.c }}>
                    {item.v}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {/* ATO 2: Terminal Props JSON + Grafico Spring */}
      {frame >= 88 && frame < 208 && (
        <div
          style={{
            position: "absolute",
            top: 230,
            left: 70,
            right: 70,
            opacity: act2Opacity,
          }}
        >
          <div
            style={{
              fontFamily: "Consolas, monospace",
              fontSize: 24,
              color: COLORS.mint,
              marginBottom: 16,
              fontWeight: 700,
            }}
          >
            ATO 2 · PROPS TIPADAS + GRAFICO SPRING()
          </div>
          <h2 style={{ fontSize: 54, margin: "0 0 32px 0", fontWeight: 800 }}>
            Onde o Remotion ganha
          </h2>

          {/* Terminal Code Card */}
          <div
            style={{
              backgroundColor: "#05070B",
              border: `2px solid ${COLORS.border}`,
              borderRadius: 22,
              padding: "26px 30px",
              marginBottom: 38,
            }}
          >
            <div
              style={{
                display: "flex",
                gap: 10,
                marginBottom: 18,
                alignItems: "center",
              }}
            >
              <div style={{ width: 14, height: 14, borderRadius: 99, background: COLORS.coral }} />
              <div style={{ width: 14, height: 14, borderRadius: 99, background: COLORS.amber }} />
              <div style={{ width: 14, height: 14, borderRadius: 99, background: COLORS.mint }} />
              <span
                style={{
                  marginLeft: 12,
                  fontFamily: "Consolas, monospace",
                  fontSize: 20,
                  color: COLORS.muted,
                }}
              >
                render-props.json
              </span>
            </div>
            <pre
              style={{
                margin: 0,
                fontFamily: "Consolas, monospace",
                fontSize: 27,
                lineHeight: 1.45,
                color: COLORS.cyan,
                whiteSpace: "pre-wrap",
                minHeight: 230,
              }}
            >
              {typedJson}
            </pre>
          </div>

          {/* Grafico comparativo animado */}
          <div
            style={{
              backgroundColor: COLORS.card,
              border: `2px solid rgba(148,163,184,0.22)`,
              borderRadius: 22,
              padding: "30px 32px",
            }}
          >
            <div style={{ fontSize: 26, fontWeight: 700, marginBottom: 24 }}>
              Indice de aderencia por caso de uso (%)
            </div>
            {METRICS.map((m, idx) => {
              const barSpring = spring({
                frame: Math.max(0, frame - (110 + idx * 8)),
                fps,
                config: { damping: 16, stiffness: 120 },
              });
              return (
                <div key={m.label} style={{ marginBottom: 22 }}>
                  <div
                    style={{
                      display: "flex",
                      justifyContent: "space-between",
                      fontSize: 24,
                      marginBottom: 8,
                    }}
                  >
                    <span>{m.label}</span>
                    <span style={{ fontFamily: "Consolas, monospace", color: m.color }}>
                      Remotion {m.remotion}% · HF {m.hyperframes}%
                    </span>
                  </div>
                  <div
                    style={{
                      height: 18,
                      backgroundColor: "rgba(148,163,184,0.16)",
                      borderRadius: 999,
                      overflow: "hidden",
                    }}
                  >
                    <div
                      style={{
                        width: `${m.remotion * barSpring}%`,
                        height: "100%",
                        backgroundColor: m.color,
                        borderRadius: 999,
                      }}
                    />
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {/* ATO 3: Integracao no LegoLoop Video Estudio */}
      {frame >= 198 && (
        <div
          style={{
            position: "absolute",
            top: 230,
            left: 70,
            right: 70,
            opacity: act3Opacity,
          }}
        >
          <div
            style={{
              fontFamily: "Consolas, monospace",
              fontSize: 24,
              color: COLORS.amber,
              marginBottom: 16,
              fontWeight: 700,
            }}
          >
            ATO 3 · INTEGRACAO NO PIPELINE DAG
          </div>
          <h2 style={{ fontSize: 54, margin: "0 0 38px 0", fontWeight: 800 }}>
            Onde entra no Estudio
          </h2>

          {[
            {
              step: "e04 · ROTEIRO + VOZ",
              desc: "Entrega words.json + roteiro_voz.json + audio WAV",
              color: COLORS.cyan,
              delay: 206,
            },
            {
              step: "e07 · RENDER REMOTION",
              desc: "Recebe --props e renderiza UI / graficos em CRF 14",
              color: COLORS.mint,
              delay: 220,
            },
            {
              step: "e08 · CLEAN FEED + .SRT",
              desc: "Exporta MP4 sem legenda queimada + 08_entrega.json",
              color: COLORS.amber,
              delay: 234,
            },
          ].map((node, i) => {
            const s = spring({
              frame: Math.max(0, frame - node.delay),
              fps,
              config: { damping: 14, stiffness: 140 },
            });
            return (
              <React.Fragment key={node.step}>
                <div
                  style={{
                    backgroundColor: COLORS.card,
                    border: `2px solid ${node.color}`,
                    borderRadius: 24,
                    padding: "30px 32px",
                    transform: `translateY(${(1 - s) * 28}px)`,
                    opacity: s,
                  }}
                >
                  <div
                    style={{
                      fontFamily: "Consolas, monospace",
                      fontSize: 24,
                      color: node.color,
                      fontWeight: 700,
                      marginBottom: 8,
                    }}
                  >
                    {node.step}
                  </div>
                  <div style={{ fontSize: 30, color: COLORS.text }}>{node.desc}</div>
                </div>
                {i < 2 && (
                  <div style={{ display: "flex", justifyContent: "center", height: 48 }}>
                    <svg width="20" height="48">
                      <line
                        x1="10"
                        y1="0"
                        x2="10"
                        y2="48"
                        stroke={COLORS.cyan}
                        strokeWidth="4"
                        strokeDasharray="48"
                        strokeDashoffset={Math.max(0, svgDraw / 9)}
                      />
                    </svg>
                  </div>
                )}
              </React.Fragment>
            );
          })}

          <div
            style={{
              marginTop: 52,
              padding: "26px 32px",
              borderRadius: 22,
              border: `2px solid ${COLORS.mint}`,
              backgroundColor: "rgba(52, 211, 153, 0.1)",
              textAlign: "center",
              fontSize: 32,
              fontWeight: 700,
              color: COLORS.mint,
            }}
          >
            LegoLoop Video Estudio · Clean Feed Pronto
          </div>
        </div>
      )}
    </AbsoluteFill>
  );
};
