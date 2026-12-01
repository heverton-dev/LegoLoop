import React from "react";
import { Img } from "remotion";

/**
 * Mockups de dispositivo (regra permanente: toda captura de tela de app entra dentro de um mockup).
 * Cinco tipos: desktop (monitor/notebook), tablet na horizontal e na vertical, celular na horizontal e na vertical.
 * A tela tem a proporcao da captura (nunca recorta informacao): desktop 16:9, tablet 1640x2360, celular 780x1688.
 * Bordas finas uniformes (1px), sem emojis. `children` entra por cima da tela (anel de destaque, cursor, selo),
 * posicionado em % da tela.
 */
export type MockupKind =
  | "desktop"
  | "tablet-landscape"
  | "tablet-portrait"
  | "phone-landscape"
  | "phone-portrait";

const ASPECT: Record<MockupKind, number> = {
  desktop: 16 / 9,
  "tablet-portrait": 1640 / 2360,
  "tablet-landscape": 2360 / 1640,
  "phone-portrait": 780 / 1688,
  "phone-landscape": 1688 / 780,
};

const BEZEL: Record<MockupKind, number> = {
  desktop: 14,
  "tablet-portrait": 16,
  "tablet-landscape": 16,
  "phone-portrait": 11,
  "phone-landscape": 11,
};

const RADIUS: Record<MockupKind, number> = {
  desktop: 18,
  "tablet-portrait": 30,
  "tablet-landscape": 30,
  "phone-portrait": 42,
  "phone-landscape": 42,
};

const BASE_H = 16; // base do notebook/monitor (so desktop)

/** Medidas externas (largura/altura totais) para o layout acomodar o mockup. */
export const mockupSize = (kind: MockupKind, width: number) => {
  const b = BEZEL[kind];
  const sw = width - 2 * b;
  const sh = sw / ASPECT[kind];
  const base = kind === "desktop" ? BASE_H : 0;
  return { width, height: sh + 2 * b + base, screenW: sw, screenH: sh, bezel: b };
};

/** Largura externa que faz o mockup caber em uma altura total. */
export const mockupWidthForHeight = (kind: MockupKind, height: number) => {
  const b = BEZEL[kind];
  const base = kind === "desktop" ? BASE_H : 0;
  return (height - 2 * b - base) * ASPECT[kind] + 2 * b;
};

export interface DeviceMockupProps {
  kind: MockupKind;
  /** Largura externa em px */
  width: number;
  /** Arquivo da captura (resolvido por quem chama, ex.: staticFile) */
  src: string;
  mode?: "light" | "dark";
  /** Sobreposicoes posicionadas em % da tela (anel, cursor, selo) */
  children?: React.ReactNode;
  style?: React.CSSProperties;
}

export const DeviceMockup: React.FC<DeviceMockupProps> = ({ kind, width, src, mode = "light", children, style }) => {
  const m = mockupSize(kind, width);
  const isDark = mode === "dark";
  const body = isDark ? "#18181B" : "#111827";
  const edge = isDark ? "#52525B" : "#94A3B8";
  const radius = RADIUS[kind];
  const isPhone = kind.startsWith("phone");
  const portrait = kind.endsWith("portrait");
  const lidH = m.height - (kind === "desktop" ? BASE_H : 0);

  return (
    <div style={{ width: m.width, height: m.height, position: "relative", flexShrink: 0, ...style }}>
      <div
        style={{
          width: m.width,
          height: lidH,
          background: body,
          border: `1px solid ${edge}`,
          borderRadius: radius,
          boxSizing: "border-box",
          padding: m.bezel,
          boxShadow: "0 24px 60px rgba(17,24,39,0.22)",
          position: "relative",
        }}
      >
        <div
          style={{
            position: "relative",
            width: m.screenW,
            height: m.screenH,
            borderRadius: Math.max(6, radius - m.bezel),
            overflow: "hidden",
            background: "#FFFFFF",
          }}
        >
          <Img src={src} style={{ width: "100%", height: "100%", objectFit: "fill", display: "block" }} />
          {children}
        </div>
        {/* camera frontal / ilha dinamica */}
        {kind === "desktop" && (
          <div style={{ position: "absolute", top: 5, left: "50%", width: 6, height: 6, marginLeft: -3, borderRadius: 3, background: "#3F3F46" }} />
        )}
        {isPhone && portrait && (
          <div style={{ position: "absolute", top: 16, left: "50%", width: 54, height: 7, marginLeft: -27, borderRadius: 4, background: "#000000" }} />
        )}
        {isPhone && !portrait && (
          <div style={{ position: "absolute", left: 16, top: "50%", width: 7, height: 54, marginTop: -27, borderRadius: 4, background: "#000000" }} />
        )}
      </div>
      {kind === "desktop" && (
        <div
          style={{
            position: "absolute",
            left: -m.width * 0.05,
            bottom: 0,
            width: m.width * 1.1,
            height: BASE_H,
            background: isDark ? "#27272A" : "#CBD5E1",
            border: `1px solid ${edge}`,
            borderRadius: "2px 2px 18px 18px",
            boxSizing: "border-box",
          }}
        >
          <div style={{ margin: "0 auto", width: "16%", height: 6, background: edge, borderRadius: "0 0 8px 8px" }} />
        </div>
      )}
    </div>
  );
};

export const DesktopMockup: React.FC<Omit<DeviceMockupProps, "kind">> = (p) => <DeviceMockup kind="desktop" {...p} />;
export const TabletMockup: React.FC<Omit<DeviceMockupProps, "kind"> & { orientation?: "landscape" | "portrait" }> = ({
  orientation = "portrait",
  ...p
}) => <DeviceMockup kind={orientation === "landscape" ? "tablet-landscape" : "tablet-portrait"} {...p} />;
export const PhoneMockup: React.FC<Omit<DeviceMockupProps, "kind"> & { orientation?: "landscape" | "portrait" }> = ({
  orientation = "portrait",
  ...p
}) => <DeviceMockup kind={orientation === "landscape" ? "phone-landscape" : "phone-portrait"} {...p} />;

/** Anel de destaque em % da tela (borda uniforme, sem zoom que corte informacao). */
export const FocusRing: React.FC<{ x: number; y: number; w: number; h: number; opacity?: number; color?: string }> = ({
  x,
  y,
  w,
  h,
  opacity = 1,
  color = "#312E81",
}) => (
  <div
    style={{
      position: "absolute",
      left: `${x}%`,
      top: `${y}%`,
      width: `${w}%`,
      height: `${h}%`,
      border: `3px solid ${color}`,
      borderRadius: 10,
      boxShadow: "0 0 0 4px rgba(250,204,21,0.85)",
      opacity,
      boxSizing: "border-box",
    }}
  />
);
